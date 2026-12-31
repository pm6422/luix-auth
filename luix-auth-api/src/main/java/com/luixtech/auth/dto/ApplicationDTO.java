package com.luixtech.auth.dto;

import com.luixtech.auth.domain.Application;
import com.luixtech.auth.enums.ApplicationType;
import lombok.Builder;
import lombok.Data;

import java.time.Instant;
import java.util.List;

@Data
@Builder
public class ApplicationDTO {
    private String id;
    private String clientId;
    private String name;
    private String description;
    private ApplicationType type;
    private List<String> redirectUris;
    private List<String> postLogoutRedirectUris;
    private List<String> apiResources;
    private boolean enabled;
    private Instant createdAt;
    private Instant updatedAt;

    public static ApplicationDTO of(Application application) {
        return ApplicationDTO.builder()
                .id(application.getId())
                .clientId(application.getClientId())
                .name(application.getName())
                .description(application.getDescription())
                .type(application.getType())
                .redirectUris(application.getRedirectUris())
                .postLogoutRedirectUris(application.getPostLogoutRedirectUris())
                .apiResources(application.getApiResources())
                .enabled(application.isEnabled())
                .createdAt(application.getCreatedAt())
                .updatedAt(application.getUpdatedAt())
                .build();
    }
}
