package com.luixtech.auth.dto;

import com.luixtech.auth.domain.AppUser;
import lombok.Builder;
import lombok.Data;

import java.time.Instant;
import java.util.List;

@Data
@Builder
public class UserDTO {
    private String id;
    private String username;
    private String email;
    private String name;
    private String picture;
    private List<String> roleIds;
    private boolean enabled;
    private Instant lastSignInAt;
    private Instant createdAt;
    private Instant updatedAt;

    public static UserDTO of(AppUser user) {
        return UserDTO.builder()
                .id(user.getId())
                .username(user.getUsername())
                .email(user.getEmail())
                .name(user.getDisplayName())
                .picture(user.getPicture())
                .roleIds(List.of(user.getRole()))
                .enabled(user.isEnabled())
                .lastSignInAt(user.getLastLoginAt())
                .createdAt(user.getCreatedAt())
                .updatedAt(user.getUpdatedAt())
                .build();
    }
}
