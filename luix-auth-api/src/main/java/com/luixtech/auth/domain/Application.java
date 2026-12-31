package com.luixtech.auth.domain;

import com.luixtech.auth.enums.ApplicationType;
import lombok.AllArgsConstructor;
import lombok.Builder;
import lombok.Data;
import lombok.NoArgsConstructor;
import lombok.ToString;

import java.time.Instant;
import java.util.List;

/** An application that signs in with Luix Auth. */
@Data
@Builder
@NoArgsConstructor
@AllArgsConstructor
public class Application {

    private String id;

    private String clientId;

    /** Null for {@link ApplicationType#SPA}. */
    @ToString.Exclude
    private String clientSecretHash;

    private String name;

    private String description;

    private ApplicationType type;

    @Builder.Default
    private List<String> redirectUris = List.of();

    @Builder.Default
    private List<String> postLogoutRedirectUris = List.of();

    /** Audience of the access tokens. The client ID is used when empty. */
    @Builder.Default
    private List<String> apiResources = List.of();

    @Builder.Default
    private boolean enabled = true;

    private Instant createdAt;

    private Instant updatedAt;
}
