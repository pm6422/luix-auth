package com.luixtech.auth.dto;

import lombok.Data;
import lombok.ToString;

@Data
public class LoginRequestDTO {
    /** Username or email address. */
    private String username;
    @ToString.Exclude
    private String password;
}
