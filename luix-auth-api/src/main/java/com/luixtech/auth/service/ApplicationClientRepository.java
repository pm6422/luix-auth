package com.luixtech.auth.service;

import com.luixtech.auth.domain.Application;
import com.luixtech.auth.enums.ApplicationType;
import com.luixtech.auth.repository.ApplicationRepository;
import lombok.RequiredArgsConstructor;
import org.springframework.security.oauth2.core.AuthorizationGrantType;
import org.springframework.security.oauth2.core.ClientAuthenticationMethod;
import org.springframework.security.oauth2.jose.jws.SignatureAlgorithm;
import org.springframework.security.oauth2.server.authorization.client.RegisteredClient;
import org.springframework.security.oauth2.server.authorization.client.RegisteredClientRepository;
import org.springframework.security.oauth2.server.authorization.settings.ClientSettings;
import org.springframework.security.oauth2.server.authorization.settings.TokenSettings;
import org.springframework.stereotype.Service;

import java.time.Duration;

/** Shows the applications to Spring Authorization Server. */
@Service
@RequiredArgsConstructor
public class ApplicationClientRepository implements RegisteredClientRepository {

    public static final String API_RESOURCES = "application.api-resources";
    private static final Duration ACCESS_TOKEN_LIFETIME = Duration.ofHours(1);
    private static final Duration REFRESH_TOKEN_LIFETIME = Duration.ofDays(30);

    private final ApplicationRepository applicationRepository;

    /** Applications are only changed in the console. */
    @Override
    public void save(RegisteredClient registeredClient) {
        throw new UnsupportedOperationException();
    }

    /** Also finds disabled applications, because their stored tokens must stay readable. */
    @Override
    public RegisteredClient findById(String id) {
        return applicationRepository.findById(id).map(this::toClient).orElse(null);
    }

    @Override
    public RegisteredClient findByClientId(String clientId) {
        return applicationRepository.findEnabledByClientId(clientId).map(this::toClient).orElse(null);
    }

    private RegisteredClient toClient(Application application) {
        ApplicationType type = application.getType();
        RegisteredClient.Builder builder = RegisteredClient.withId(application.getId())
                .clientId(application.getClientId())
                .clientIdIssuedAt(application.getCreatedAt())
                .clientSecret(application.getClientSecretHash())
                .clientName(application.getName())
                .clientSettings(ClientSettings.builder()
                        .requireProofKey(type == ApplicationType.SPA)
                        .requireAuthorizationConsent(false)
                        .setting(API_RESOURCES, application.getApiResources())
                        .build())
                .tokenSettings(TokenSettings.builder()
                        .accessTokenTimeToLive(ACCESS_TOKEN_LIFETIME)
                        .refreshTokenTimeToLive(REFRESH_TOKEN_LIFETIME)
                        .reuseRefreshTokens(false)
                        .idTokenSignatureAlgorithm(SignatureAlgorithm.ES384)
                        .build());
        if (type == ApplicationType.SPA) {
            builder.clientAuthenticationMethod(ClientAuthenticationMethod.NONE);
        } else {
            builder.clientAuthenticationMethod(ClientAuthenticationMethod.CLIENT_SECRET_BASIC)
                    .clientAuthenticationMethod(ClientAuthenticationMethod.CLIENT_SECRET_POST);
        }
        if (type == ApplicationType.M2M) {
            return builder.authorizationGrantType(AuthorizationGrantType.CLIENT_CREDENTIALS).build();
        }
        if (type == ApplicationType.WEB) {
            // Browsers get none, because they cannot keep one safe
            builder.authorizationGrantType(AuthorizationGrantType.REFRESH_TOKEN);
        }
        return builder.authorizationGrantType(AuthorizationGrantType.AUTHORIZATION_CODE)
                .redirectUris(uris -> uris.addAll(application.getRedirectUris()))
                .postLogoutRedirectUris(uris -> uris.addAll(application.getPostLogoutRedirectUris()))
                .scopes(scopes -> scopes.addAll(UserClaimsService.SCOPES))
                .build();
    }
}
