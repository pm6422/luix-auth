package com.luixtech.auth.config;

import com.luixtech.auth.util.AuthPaths;
import jakarta.servlet.http.HttpServletRequest;
import jakarta.servlet.http.HttpServletResponse;
import lombok.RequiredArgsConstructor;
import lombok.extern.slf4j.Slf4j;
import org.springframework.security.core.AuthenticationException;
import org.springframework.security.oauth2.core.OAuth2Error;
import org.springframework.security.oauth2.core.endpoint.OAuth2ParameterNames;
import org.springframework.security.oauth2.server.authorization.authentication.OAuth2AuthorizationCodeRequestAuthenticationException;
import org.springframework.security.oauth2.server.authorization.authentication.OAuth2AuthorizationCodeRequestAuthenticationToken;
import org.springframework.security.web.authentication.AuthenticationFailureHandler;
import org.springframework.util.StringUtils;
import org.springframework.web.util.UriComponentsBuilder;
import org.springframework.web.util.UriUtils;

import java.io.IOException;
import java.nio.charset.StandardCharsets;

/** Reports an error to the application, or to the user when the address of the application cannot be trusted. */
@RequiredArgsConstructor
@Slf4j
class AuthorizationErrorHandler implements AuthenticationFailureHandler {

    private final String appUrl;

    @Override
    public void onAuthenticationFailure(HttpServletRequest request, HttpServletResponse response,
                                        AuthenticationException exception) throws IOException {
        if (!(exception instanceof OAuth2AuthorizationCodeRequestAuthenticationException e)) {
            response.sendRedirect(appUrl + AuthPaths.REQUEST_ERROR_PAGE);
            return;
        }
        OAuth2Error error = e.getError();
        OAuth2AuthorizationCodeRequestAuthenticationToken token = e.getAuthorizationCodeRequestAuthentication();
        if (token == null || !StringUtils.hasText(token.getRedirectUri())) {
            log.warn("Rejected an authorization request: {}", error);
            response.sendRedirect(appUrl + AuthPaths.REQUEST_ERROR_PAGE);
            return;
        }
        UriComponentsBuilder redirect = UriComponentsBuilder.fromUriString(token.getRedirectUri())
                .queryParam(OAuth2ParameterNames.ERROR, error.getErrorCode());
        if (StringUtils.hasText(error.getDescription())) {
            redirect.queryParam(OAuth2ParameterNames.ERROR_DESCRIPTION, encode(error.getDescription()));
        }
        if (StringUtils.hasText(token.getState())) {
            redirect.queryParam(OAuth2ParameterNames.STATE, encode(token.getState()));
        }
        response.sendRedirect(redirect.build(true).toUriString());
    }

    private static String encode(String value) {
        return UriUtils.encode(value, StandardCharsets.UTF_8);
    }
}
