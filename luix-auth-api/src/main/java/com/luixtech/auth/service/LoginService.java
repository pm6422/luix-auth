package com.luixtech.auth.service;

import com.luixtech.auth.domain.AppUser;
import com.luixtech.auth.enums.SocialProvider;
import com.luixtech.auth.exception.LoginException;
import com.luixtech.auth.repository.AppUserRepository;
import com.luixtech.auth.repository.LoginAttemptRepository;
import com.luixtech.auth.repository.UserIdentityRepository;
import lombok.RequiredArgsConstructor;
import lombok.extern.slf4j.Slf4j;
import org.springframework.security.crypto.password.PasswordEncoder;
import org.springframework.stereotype.Service;
import org.springframework.util.StringUtils;

import java.time.Duration;
import java.time.Instant;
import java.util.Locale;
import java.util.Optional;

/** Finds out who is signing in. */
@Service
@RequiredArgsConstructor
@Slf4j
public class LoginService {

    public static final int MAX_ATTEMPTS = 5;
    public static final Duration LOCK_TIME = Duration.ofMinutes(15);
    private static final int MAX_LOGIN_LENGTH = 255;

    private final AppUserRepository appUserRepository;
    private final UserIdentityRepository userIdentityRepository;
    private final LoginAttemptRepository loginAttemptRepository;
    private final PasswordEncoder passwordEncoder;
    private String unknownUserHash;

    /** Not in one transaction: the attempt must be counted even if the password is wrong. */
    public AppUser loginWithPassword(String login, String password) {
        String normalized = login == null ? "" : login.trim().toLowerCase(Locale.ROOT);
        if (normalized.isEmpty() || normalized.length() > MAX_LOGIN_LENGTH || !StringUtils.hasLength(password)) {
            throw new LoginException(LoginException.Reason.INVALID_CREDENTIALS);
        }
        Optional<AppUser> user = normalized.contains("@")
                ? appUserRepository.findByEmail(normalized)
                : appUserRepository.findByUsername(normalized);
        checkPassword(user.orElse(null), normalized, password);
        return complete(user.orElseThrow());
    }

    /** Checks the password of a user who is signed in already. */
    public void verifyPassword(AppUser user, String password) {
        checkPassword(user, user.getUsername(), password == null ? "" : password);
    }

    /**
     * Signs in with an account that was used before, or connects it to the user with the same email address.
     *
     * @param verifiedEmail null when the provider did not verify an address
     */
    public AppUser loginWithSocialAccount(SocialProvider provider, String subject, String verifiedEmail, String picture) {
        Optional<AppUser> known = userIdentityRepository.findUserId(provider, subject)
                .flatMap(appUserRepository::findById);
        if (known.isPresent()) {
            return complete(known.get());
        }
        if (!StringUtils.hasText(verifiedEmail)) {
            throw new LoginException(LoginException.Reason.ACCESS_DENIED);
        }
        AppUser user = appUserRepository.findByEmail(verifiedEmail.trim().toLowerCase(Locale.ROOT))
                .orElseThrow(() -> new LoginException(LoginException.Reason.ACCESS_DENIED));
        complete(user);
        userIdentityRepository.save(user.getId(), provider, subject);
        if (!StringUtils.hasText(user.getPicture()) && StringUtils.hasText(picture)) {
            appUserRepository.updatePicture(user.getId(), picture);
        }
        log.info("Connected the {} account of user {}.", provider.getId(), user.getId());
        return user;
    }

    private void checkPassword(AppUser user, String login, String password) {
        // The username and the email address of a user share one limit
        String key = user != null ? "id:" + user.getId() : "login:" + login;
        if (!loginAttemptRepository.tryAttempt(key, MAX_ATTEMPTS, LOCK_TIME)) {
            log.warn("Too many failed sign-ins for [{}].", key);
            throw new LoginException(LoginException.Reason.TOO_MANY_ATTEMPTS);
        }
        boolean hasPassword = user != null && user.getPasswordHash() != null;
        // Takes the same time for unknown users, so that nobody can find out who exists
        String hash = hasPassword ? user.getPasswordHash() : getUnknownUserHash();
        if (!passwordEncoder.matches(password, hash) || !hasPassword) {
            throw new LoginException(LoginException.Reason.INVALID_CREDENTIALS);
        }
        loginAttemptRepository.deleteByKey(key);
    }

    private AppUser complete(AppUser user) {
        if (!user.isEnabled()) {
            throw new LoginException(LoginException.Reason.ACCOUNT_DISABLED);
        }
        appUserRepository.updateLastLoginAt(user.getId(), Instant.now());
        return user;
    }

    private String getUnknownUserHash() {
        if (unknownUserHash == null) {
            unknownUserHash = passwordEncoder.encode("nobody has this password");
        }
        return unknownUserHash;
    }
}
