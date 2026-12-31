package com.luixtech.auth.service;

import com.luixtech.auth.domain.AppUser;
import com.luixtech.auth.repository.AppUserRepository;
import lombok.RequiredArgsConstructor;
import org.springframework.security.oauth2.core.AuthorizationGrantType;
import org.springframework.security.oauth2.core.OAuth2AuthenticationException;
import org.springframework.security.oauth2.core.OAuth2ErrorCodes;
import org.springframework.security.oauth2.core.oidc.endpoint.OidcParameterNames;
import org.springframework.security.oauth2.jose.jws.SignatureAlgorithm;
import org.springframework.security.oauth2.server.authorization.OAuth2TokenType;
import org.springframework.security.oauth2.server.authorization.token.JwtEncodingContext;
import org.springframework.security.oauth2.server.authorization.token.OAuth2TokenCustomizer;
import org.springframework.stereotype.Service;

import java.util.ArrayList;
import java.util.List;

/** Fills the tokens. The user is read again each time, so a refreshed token has the current role. */
@Service
@RequiredArgsConstructor
public class TokenCustomizer implements OAuth2TokenCustomizer<JwtEncodingContext> {

    private static final String ACCESS_TOKEN_TYPE = "at+jwt";

    private final AppUserRepository appUserRepository;
    private final UserClaimsService userClaimsService;

    @Override
    public void customize(JwtEncodingContext context) {
        boolean accessToken = OAuth2TokenType.ACCESS_TOKEN.equals(context.getTokenType());
        if (accessToken) {
            context.getJwsHeader().algorithm(SignatureAlgorithm.ES384).type(ACCESS_TOKEN_TYPE);
            List<String> apiResources = context.getRegisteredClient().getClientSettings()
                    .getSetting(ApplicationClientRepository.API_RESOURCES);
            if (!apiResources.isEmpty()) {
                // Stored like the roles, see UserClaimsService
                context.getClaims().audience(new ArrayList<>(apiResources));
            }
        }
        if (AuthorizationGrantType.CLIENT_CREDENTIALS.equals(context.getAuthorizationGrantType())) {
            return;
        }
        AppUser user = appUserRepository.findById(context.getPrincipal().getName())
                .filter(found -> found.isEnabled())
                .orElseThrow(() -> new OAuth2AuthenticationException(OAuth2ErrorCodes.INVALID_GRANT));
        if (accessToken && context.getAuthorizedScopes().contains(UserClaimsService.ROLES)) {
            context.getClaims().claim(UserClaimsService.ROLES, userClaimsService.getRoles(user));
        } else if (OidcParameterNames.ID_TOKEN.equals(context.getTokenType().getValue())) {
            context.getClaims().claims(claims ->
                    claims.putAll(userClaimsService.getClaims(user, context.getAuthorizedScopes())));
        }
    }
}
