package com.luixtech.auth.domain;

import com.luixtech.boot.oidc.OidcAccount;
import lombok.AllArgsConstructor;
import lombok.Builder;
import lombok.Data;
import lombok.NoArgsConstructor;
import lombok.ToString;

import java.time.Instant;
import java.util.Collection;
import java.util.List;

@Data
@Builder
@NoArgsConstructor
@AllArgsConstructor
public class AppUser implements OidcAccount {

    public static final String ROLE_ADMIN = "ROLE_ADMIN";
    public static final String ROLE_USER = "ROLE_USER";
    public static final List<String> ROLES = List.of(ROLE_ADMIN, ROLE_USER);

    private String id;

    private String username;

    private String email;

    private String name;

    private String picture;

    /** Null when the user only signs in with Google or GitHub. */
    @ToString.Exclude
    private String passwordHash;

    @Builder.Default
    private String role = ROLE_USER;

    @Builder.Default
    private boolean enabled = true;

    /** Null when times follow the browser. */
    private String timeZoneId;

    private String timeFormatId;

    private Instant lastLoginAt;

    private Instant createdAt;

    private Instant updatedAt;

    /** The ID is the subject of the tokens. */
    @Override
    public String getOidcSub() {
        return id;
    }

    @Override
    public Collection<String> getAuthorities() {
        return List.of(role);
    }

    public String getDisplayName() {
        return name != null && !name.isBlank() ? name : username;
    }
}
