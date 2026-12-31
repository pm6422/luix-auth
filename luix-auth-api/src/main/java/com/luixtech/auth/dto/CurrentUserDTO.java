package com.luixtech.auth.dto;

import com.fasterxml.jackson.annotation.JsonProperty;
import com.luixtech.auth.domain.AppUser;
import com.luixtech.auth.service.UserService;
import lombok.Builder;
import lombok.Data;

import java.util.List;

@Data
@Builder
public class CurrentUserDTO {
    private String id;
    private String username;
    private String name;
    private String email;
    private String picture;
    /** Null when times follow the browser. */
    private String timeZoneId;
    private String timeFormatId;
    private boolean enabled;
    private List<String> roleIds;
    @JsonProperty("isAdmin")
    private boolean admin;
    /** False for users who only sign in with Google or GitHub. */
    private boolean hasPassword;

    public static CurrentUserDTO of(AppUser user) {
        return CurrentUserDTO.builder()
                .id(user.getId())
                .username(user.getUsername())
                .name(user.getDisplayName())
                .email(user.getEmail())
                .picture(user.getPicture())
                .timeZoneId(user.getTimeZoneId())
                .timeFormatId(user.getTimeFormatId() != null
                        ? user.getTimeFormatId() : UserService.DEFAULT_TIME_FORMAT)
                .enabled(user.isEnabled())
                .roleIds(List.of(user.getRole()))
                .admin(AppUser.ROLE_ADMIN.equals(user.getRole()))
                .hasPassword(user.getPasswordHash() != null)
                .build();
    }
}
