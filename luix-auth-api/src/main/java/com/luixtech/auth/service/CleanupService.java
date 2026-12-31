package com.luixtech.auth.service;

import com.luixtech.auth.repository.AuthorizationRepository;
import com.luixtech.auth.repository.LoginAttemptRepository;
import lombok.RequiredArgsConstructor;
import lombok.extern.slf4j.Slf4j;
import org.springframework.beans.factory.annotation.Value;
import org.springframework.scheduling.annotation.Scheduled;
import org.springframework.stereotype.Service;

import java.time.Duration;
import java.time.Instant;

/** Spring Session removes its expired sessions itself. */
@Service
@RequiredArgsConstructor
@Slf4j
public class CleanupService {

    private final AuthorizationRepository authorizationRepository;
    private final LoginAttemptRepository loginAttemptRepository;

    @Value("${server.servlet.session.timeout}")
    private Duration sessionTimeout;

    @Scheduled(fixedDelayString = "PT1H", initialDelayString = "PT1M")
    public void deleteExpired() {
        int authorizations = authorizationRepository.deleteExpired(sessionTimeout);
        int attempts = loginAttemptRepository.deleteOlderThan(Instant.now().minus(LoginService.LOCK_TIME));
        log.info("Deleted {} expired authorizations and {} old sign-in attempts.", authorizations, attempts);
    }
}
