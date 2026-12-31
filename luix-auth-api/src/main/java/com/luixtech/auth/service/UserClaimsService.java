package com.luixtech.auth.service;

import com.luixtech.auth.domain.AppUser;
import org.springframework.security.oauth2.core.oidc.OidcScopes;
import org.springframework.security.oauth2.core.oidc.StandardClaimNames;
import org.springframework.stereotype.Service;

import java.util.ArrayList;
import java.util.LinkedHashMap;
import java.util.List;
import java.util.Locale;
import java.util.Map;
import java.util.Set;

/** What applications learn about a user, the same in the ID token and in the answer of the user info endpoint. */
@Service
public class UserClaimsService {

    public static final String ROLES = "roles";
    public static final String OFFLINE_ACCESS = "offline_access";
    public static final List<String> SCOPES =
            List.of(OidcScopes.OPENID, OidcScopes.PROFILE, OidcScopes.EMAIL, ROLES, OFFLINE_ACCESS);

    public Map<String, Object> getClaims(AppUser user, Set<String> scopes) {
        Map<String, Object> claims = new LinkedHashMap<>();
        if (scopes.contains(OidcScopes.PROFILE)) {
            claims.put(StandardClaimNames.NAME, user.getDisplayName());
            claims.put(StandardClaimNames.PREFERRED_USERNAME, user.getUsername());
            if (user.getPicture() != null) {
                claims.put(StandardClaimNames.PICTURE, user.getPicture());
            }
        }
        if (scopes.contains(OidcScopes.EMAIL) && user.getEmail() != null) {
            claims.put(StandardClaimNames.EMAIL, user.getEmail());
            // Only administrators enter addresses
            claims.put(StandardClaimNames.EMAIL_VERIFIED, true);
        }
        if (scopes.contains(ROLES)) {
            claims.put(ROLES, getRoles(user));
        }
        return claims;
    }

    /** Not an immutable list: Spring Authorization Server stores the claims and refuses to read such lists again. */
    public List<String> getRoles(AppUser user) {
        List<String> roles = new ArrayList<>();
        roles.add(user.getRole().substring("ROLE_".length()).toLowerCase(Locale.ROOT));
        return roles;
    }
}
