package com.luixtech.auth.service;

import com.luixtech.auth.domain.Application;
import com.luixtech.auth.dto.ApplicationRequestDTO;
import com.luixtech.auth.dto.ApplicationSecretDTO;
import com.luixtech.auth.enums.ApplicationType;
import com.luixtech.auth.exception.EntityNotFoundException;
import com.luixtech.auth.repository.ApplicationRepository;
import com.luixtech.auth.repository.AuthorizationRepository;
import lombok.RequiredArgsConstructor;
import lombok.extern.slf4j.Slf4j;
import org.springframework.security.crypto.keygen.Base64StringKeyGenerator;
import org.springframework.security.crypto.keygen.StringKeyGenerator;
import org.springframework.security.crypto.password.PasswordEncoder;
import org.springframework.stereotype.Service;
import org.springframework.transaction.annotation.Transactional;
import org.springframework.util.StringUtils;

import java.net.URI;
import java.net.URISyntaxException;
import java.util.Base64;
import java.util.List;
import java.util.Optional;
import java.util.Set;
import java.util.UUID;
import java.util.stream.Collectors;

@Service
@RequiredArgsConstructor
@Transactional
@Slf4j
public class ApplicationService {

    private static final Set<String> LOOPBACK_HOSTS = Set.of("localhost", "127.0.0.1", "[::1]");

    private final ApplicationRepository applicationRepository;
    private final AuthorizationRepository authorizationRepository;
    private final PasswordEncoder passwordEncoder;
    private final StringKeyGenerator secretGenerator =
            new Base64StringKeyGenerator(Base64.getUrlEncoder().withoutPadding(), 36);

    @Transactional(readOnly = true)
    public List<Application> getAll() {
        return applicationRepository.findAll();
    }

    @Transactional(readOnly = true)
    public Optional<Application> findEnabledByClientId(String clientId) {
        return applicationRepository.findEnabledByClientId(clientId);
    }

    /** Browsers may call the token endpoint from these pages. */
    @Transactional(readOnly = true)
    public Set<String> getSpaOrigins() {
        return applicationRepository.findEnabledByType(ApplicationType.SPA).stream()
                .flatMap(application -> application.getRedirectUris().stream())
                .map(URI::create)
                .map(uri -> uri.getScheme() + "://" + uri.getAuthority())
                .collect(Collectors.toSet());
    }

    public ApplicationSecretDTO create(ApplicationRequestDTO request) {
        if (request.getType() == null) {
            throw new IllegalArgumentException("The type is required");
        }
        Application application = new Application();
        application.setClientId(UUID.randomUUID().toString());
        application.setType(request.getType());
        apply(application, request);
        String secret = request.getType() == ApplicationType.SPA ? null : renewSecret(application);
        applicationRepository.save(application);
        log.info("Created application {}.", application.getId());
        return new ApplicationSecretDTO(application.getClientId(), secret);
    }

    /** The type and the client ID stay the same. */
    public Application update(String id, ApplicationRequestDTO request) {
        Application application = require(id);
        boolean disabled = application.isEnabled() && Boolean.FALSE.equals(request.getEnabled());
        apply(application, request);
        applicationRepository.save(application);
        if (disabled) {
            authorizationRepository.deleteByApplicationId(id);
        }
        log.info("Updated application {}.", id);
        return application;
    }

    public ApplicationSecretDTO rotateSecret(String id) {
        Application application = require(id);
        if (application.getType() == ApplicationType.SPA) {
            throw new IllegalArgumentException("Applications in the browser have no secret");
        }
        String secret = renewSecret(application);
        applicationRepository.save(application);
        log.info("Rotated the secret of application {}.", id);
        return new ApplicationSecretDTO(application.getClientId(), secret);
    }

    public void delete(String id) {
        require(id);
        authorizationRepository.deleteByApplicationId(id);
        applicationRepository.deleteById(id);
        log.info("Deleted application {}.", id);
    }

    private Application require(String id) {
        return applicationRepository.findById(id)
                .orElseThrow(() -> new EntityNotFoundException("Application not found"));
    }

    private String renewSecret(Application application) {
        String secret = secretGenerator.generateKey();
        application.setClientSecretHash(passwordEncoder.encode(secret));
        return secret;
    }

    private void apply(Application application, ApplicationRequestDTO request) {
        String name = trim(request.getName());
        if (name.isEmpty() || name.length() > 100) {
            throw new IllegalArgumentException("The name needs 1 to 100 characters");
        }
        String description = trim(request.getDescription());
        if (description.length() > 500) {
            throw new IllegalArgumentException("The description can have up to 500 characters");
        }
        application.setName(name);
        application.setDescription(description.isEmpty() ? null : description);
        application.setApiResources(clean(request.getApiResources()));
        if (request.getEnabled() != null) {
            application.setEnabled(request.getEnabled());
        }
        if (application.getType() == ApplicationType.M2M) {
            return;
        }
        List<String> redirectUris = clean(request.getRedirectUris());
        if (redirectUris.isEmpty()) {
            throw new IllegalArgumentException("At least one redirect address is required");
        }
        List<String> postLogoutRedirectUris = clean(request.getPostLogoutRedirectUris());
        redirectUris.forEach(ApplicationService::validateRedirectUri);
        postLogoutRedirectUris.forEach(ApplicationService::validateRedirectUri);
        application.setRedirectUris(redirectUris);
        application.setPostLogoutRedirectUris(postLogoutRedirectUris);
    }

    private static void validateRedirectUri(String value) {
        try {
            URI uri = new URI(value);
            boolean secure = "https".equals(uri.getScheme())
                    || "http".equals(uri.getScheme()) && LOOPBACK_HOSTS.contains(uri.getHost());
            if (secure && uri.getHost() != null && uri.getRawUserInfo() == null && uri.getRawFragment() == null) {
                return;
            }
        } catch (URISyntaxException e) {
            // Reported below
        }
        throw new IllegalArgumentException(
                "Not a valid address: " + value + ". It must start with https://, or http://localhost, without #");
    }

    private static List<String> clean(List<String> values) {
        if (values == null) {
            return List.of();
        }
        return values.stream().filter(StringUtils::hasText).map(value -> value.trim()).distinct().toList();
    }

    private static String trim(String value) {
        return value == null ? "" : value.trim();
    }
}
