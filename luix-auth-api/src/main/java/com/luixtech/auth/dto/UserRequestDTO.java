package com.luixtech.auth.dto;

import lombok.Data;
import lombok.ToString;

/** Fields that are null stay unchanged. */
@Data
public class UserRequestDTO {
    private String username;
    private String email;
    private String name;
    @ToString.Exclude
    private String password;
    private String role;
    private Boolean enabled;
}
