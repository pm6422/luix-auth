package com.luixtech.auth.service;

import com.luixtech.auth.domain.AppUser;
import com.luixtech.auth.dto.UserRequestDTO;
import com.luixtech.auth.exception.EntityAlreadyExistsException;
import com.luixtech.auth.exception.EntityNotFoundException;
import com.luixtech.auth.repository.AppUserRepository;
import com.luixtech.auth.repository.AuthorizationRepository;
import com.luixtech.auth.repository.UserIdentityRepository;
import com.luixtech.boot.user.AdminUserGuard;
import com.luixtech.core.time.TimeZoneCatalog;
import lombok.RequiredArgsConstructor;
import lombok.extern.slf4j.Slf4j;
import org.springframework.security.crypto.password.PasswordEncoder;
import org.springframework.stereotype.Service;
import org.springframework.transaction.annotation.Transactional;
import org.springframework.util.StringUtils;

import java.nio.charset.StandardCharsets;
import java.util.List;
import java.util.Locale;
import java.util.Map;
import java.util.Optional;
import java.util.Set;
import java.util.regex.Pattern;

@Service
@RequiredArgsConstructor
@Transactional
@Slf4j
public class UserService {

    public static final String DEFAULT_TIME_FORMAT = "24H";
    private static final Set<String> TIME_FORMATS = Set.of(DEFAULT_TIME_FORMAT, "12H", "ISO");
    private static final Pattern USERNAME = Pattern.compile("[a-z0-9][a-z0-9._-]{1,63}");
    private static final Pattern EMAIL = Pattern.compile("[^@\\s]+@[^@\\s]+\\.[^@\\s]+");
    private static final int MIN_PASSWORD_LENGTH = 8;
    /** BCrypt cannot use more. */
    private static final int MAX_PASSWORD_BYTES = 72;

    private final AppUserRepository appUserRepository;
    private final UserIdentityRepository userIdentityRepository;
    private final AuthorizationRepository authorizationRepository;
    private final LoginSessionService loginSessionService;
    private final PasswordEncoder passwordEncoder;

    @Transactional(readOnly = true)
    public List<AppUser> getAll() {
        return appUserRepository.findAll();
    }

    @Transactional(readOnly = true)
    public Optional<AppUser> findById(String id) {
        return appUserRepository.findById(id);
    }

    public AppUser create(UserRequestDTO request) {
        AppUser user = new AppUser();
        applyProfile(user, request);
        user.setRole(validRole(request.getRole()));
        user.setEnabled(request.getEnabled() == null || request.getEnabled());
        if (StringUtils.hasLength(request.getPassword())) {
            user.setPasswordHash(encodePassword(request.getPassword()));
        }
        appUserRepository.save(user);
        log.info("Created user {}.", user.getId());
        return user;
    }

    public AppUser update(String id, UserRequestDTO request, String actingUserId) {
        AppUser user = require(id);
        String previousEmail = user.getEmail();
        applyProfile(user, request);
        if (previousEmail != null && !previousEmail.equals(user.getEmail())) {
            // The connected accounts were found with the old address
            userIdentityRepository.deleteByUserId(id);
        }
        boolean signOut = false;
        if (request.getRole() != null && !request.getRole().equals(user.getRole())) {
            String role = validRole(request.getRole());
            AdminUserGuard.assertCanUpdateAuthorities(
                    user, List.of(role), actingUserId, appUserRepository::countActiveAdminsForUpdate);
            user.setRole(role);
            signOut = true;
        }
        if (request.getEnabled() != null && request.getEnabled() != user.isEnabled()) {
            AdminUserGuard.assertCanSetEnabled(
                    user, request.getEnabled(), actingUserId, appUserRepository::countActiveAdminsForUpdate);
            user.setEnabled(request.getEnabled());
            signOut = true;
        }
        if (StringUtils.hasLength(request.getPassword())) {
            if (id.equals(actingUserId)) {
                throw new IllegalArgumentException("Change your own password in the account settings");
            }
            user.setPasswordHash(encodePassword(request.getPassword()));
            signOut = true;
        }
        appUserRepository.save(user);
        if (signOut) {
            signOutEverywhere(id);
        }
        log.info("Updated user {}.", id);
        return user;
    }

    public int updateEnabled(List<String> ids, boolean enabled, String actingUserId) {
        int affected = 0;
        for (String id : distinct(ids)) {
            AppUser user = require(id);
            if (user.isEnabled() == enabled) {
                continue;
            }
            AdminUserGuard.assertCanSetEnabled(
                    user, enabled, actingUserId, appUserRepository::countActiveAdminsForUpdate);
            user.setEnabled(enabled);
            appUserRepository.save(user);
            signOutEverywhere(id);
            affected++;
        }
        log.info("Set enabled = {} for {} users.", enabled, affected);
        return affected;
    }

    public int delete(List<String> ids, String actingUserId) {
        List<String> distinctIds = distinct(ids);
        for (String id : distinctIds) {
            AdminUserGuard.assertCanDelete(
                    require(id), actingUserId, appUserRepository::countActiveAdminsForUpdate);
            appUserRepository.deleteById(id);
            signOutEverywhere(id);
        }
        log.info("Deleted {} users.", distinctIds.size());
        return distinctIds.size();
    }

    /** Keeps what the preferences leave out; a time zone of null follows the browser. */
    public AppUser updatePreferences(String id, Map<String, String> preferences) {
        AppUser user = require(id);
        if (preferences.containsKey("timeZoneId")) {
            String timeZoneId = preferences.get("timeZoneId");
            if (StringUtils.hasText(timeZoneId) && TimeZoneCatalog.parseValidZoneId(timeZoneId).isEmpty()) {
                throw new IllegalArgumentException("Unknown time zone");
            }
            user.setTimeZoneId(StringUtils.hasText(timeZoneId) ? timeZoneId.trim() : null);
        }
        if (preferences.containsKey("timeFormatId")) {
            String timeFormatId = preferences.get("timeFormatId");
            if (timeFormatId == null || !TIME_FORMATS.contains(timeFormatId)) {
                throw new IllegalArgumentException("Unknown time format");
            }
            user.setTimeFormatId(timeFormatId);
        }
        return appUserRepository.save(user);
    }

    /** Signs out the other browsers and all applications. */
    public void changePassword(String id, String newPassword, String currentSessionId) {
        AppUser user = require(id);
        user.setPasswordHash(encodePassword(newPassword));
        appUserRepository.save(user);
        authorizationRepository.deleteByUserId(id);
        loginSessionService.endOthers(id, currentSessionId);
        log.info("Changed the password of user {}.", id);
    }

    private void signOutEverywhere(String id) {
        authorizationRepository.deleteByUserId(id);
        loginSessionService.endAll(id);
    }

    private AppUser require(String id) {
        return appUserRepository.findById(id)
                .orElseThrow(() -> new EntityNotFoundException("User not found"));
    }

    private void applyProfile(AppUser user, UserRequestDTO request) {
        if (request.getUsername() != null || user.getId() == null) {
            String username = normalize(request.getUsername());
            if (username == null || !USERNAME.matcher(username).matches()) {
                throw new IllegalArgumentException(
                        "The username needs 2 to 64 letters, digits, dots, underscores or hyphens");
            }
            if (!username.equals(user.getUsername()) && appUserRepository.findByUsername(username).isPresent()) {
                throw new EntityAlreadyExistsException("The username is already in use");
            }
            user.setUsername(username);
        }
        if (request.getEmail() != null) {
            String email = normalize(request.getEmail());
            if (email != null && (email.length() > 255 || !EMAIL.matcher(email).matches())) {
                throw new IllegalArgumentException("The email address is not valid");
            }
            if (email != null && !email.equals(user.getEmail()) && appUserRepository.findByEmail(email).isPresent()) {
                throw new EntityAlreadyExistsException("The email address is already in use");
            }
            user.setEmail(email);
        }
        if (request.getName() != null) {
            String name = request.getName().trim();
            if (name.length() > 100) {
                throw new IllegalArgumentException("The name can have up to 100 characters");
            }
            user.setName(name.isEmpty() ? null : name);
        }
    }

    private String encodePassword(String password) {
        if (password == null || password.length() < MIN_PASSWORD_LENGTH) {
            throw new IllegalArgumentException("The password needs at least 8 characters");
        }
        if (password.getBytes(StandardCharsets.UTF_8).length > MAX_PASSWORD_BYTES) {
            throw new IllegalArgumentException("The password can have up to 72 characters");
        }
        return passwordEncoder.encode(password);
    }

    private static String validRole(String role) {
        if (role == null) {
            return AppUser.ROLE_USER;
        }
        if (!AppUser.ROLES.contains(role)) {
            throw new IllegalArgumentException("Unknown role");
        }
        return role;
    }

    private static List<String> distinct(List<String> ids) {
        if (ids == null || ids.isEmpty()) {
            throw new IllegalArgumentException("No users selected");
        }
        return ids.stream().distinct().sorted().toList();
    }

    private static String normalize(String value) {
        return StringUtils.hasText(value) ? value.trim().toLowerCase(Locale.ROOT) : null;
    }
}
