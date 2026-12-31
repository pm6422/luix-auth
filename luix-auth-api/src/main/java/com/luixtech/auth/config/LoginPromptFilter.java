package com.luixtech.auth.config;

import com.luixtech.auth.util.AuthPaths;
import jakarta.servlet.FilterChain;
import jakarta.servlet.ServletException;
import jakarta.servlet.http.HttpServletRequest;
import jakarta.servlet.http.HttpServletResponse;
import lombok.RequiredArgsConstructor;
import org.springframework.util.StringUtils;
import org.springframework.web.filter.OncePerRequestFilter;

import java.io.IOException;
import java.util.Set;

/**
 * Shows the sign-in page when an application asks for it, even if somebody is signed in. The current session stays
 * until another account has signed in.
 */
@RequiredArgsConstructor
class LoginPromptFilter extends OncePerRequestFilter {

    private final String appUrl;

    @Override
    protected void doFilterInternal(HttpServletRequest request, HttpServletResponse response, FilterChain chain)
            throws ServletException, IOException {
        if (AuthPaths.AUTHORIZE.equals(request.getRequestURI())) {
            Set<String> prompts = StringUtils.commaDelimitedListToSet(
                    StringUtils.replace(request.getParameter(AuthPaths.PROMPT), " ", ","));
            if (prompts.contains("login") || prompts.contains("select_account")) {
                response.sendRedirect(appUrl + AuthPaths.signInPage(
                        null, AuthPaths.authorizationRequest(request.getParameterMap())));
                return;
            }
        }
        chain.doFilter(request, response);
    }
}
