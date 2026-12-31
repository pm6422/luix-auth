package com.luixtech.auth.service;

import com.luixtech.auth.domain.AppUser;
import com.luixtech.boot.tx.TransactionAfterCommit;
import jakarta.servlet.http.HttpServletRequest;
import jakarta.servlet.http.HttpServletResponse;
import jakarta.servlet.http.HttpSession;
import lombok.RequiredArgsConstructor;
import org.springframework.security.authentication.UsernamePasswordAuthenticationToken;
import org.springframework.security.core.authority.AuthorityUtils;
import org.springframework.security.core.context.SecurityContext;
import org.springframework.security.core.context.SecurityContextHolder;
import org.springframework.security.web.context.HttpSessionSecurityContextRepository;
import org.springframework.security.web.context.SecurityContextRepository;
import org.springframework.session.FindByIndexNameSessionRepository;
import org.springframework.session.Session;
import org.springframework.stereotype.Service;

/** Starts and ends the browser sessions of the users. */
@Service
@RequiredArgsConstructor
public class LoginSessionService {

    private final FindByIndexNameSessionRepository<? extends Session> sessionRepository;
    private final SecurityContextRepository securityContextRepository = new HttpSessionSecurityContextRepository();

    /** The user ID is the name of the principal, so it becomes the subject of the tokens. */
    public void start(AppUser user, HttpServletRequest request, HttpServletResponse response) {
        HttpSession previous = request.getSession(false);
        if (previous != null) {
            previous.invalidate();
        }
        SecurityContext context = SecurityContextHolder.createEmptyContext();
        context.setAuthentication(UsernamePasswordAuthenticationToken.authenticated(
                user.getId(), null, AuthorityUtils.createAuthorityList(user.getAuthorities())));
        SecurityContextHolder.setContext(context);
        securityContextRepository.saveContext(context, request, response);
    }

    /** Ends all sessions of the user as soon as the change that requires it is stored. */
    public void endAll(String userId) {
        endOthers(userId, null);
    }

    public void endOthers(String userId, String currentSessionId) {
        TransactionAfterCommit.run(() -> sessionRepository.findByPrincipalName(userId).keySet().stream()
                .filter(sessionId -> !sessionId.equals(currentSessionId))
                .forEach(sessionRepository::deleteById));
    }
}
