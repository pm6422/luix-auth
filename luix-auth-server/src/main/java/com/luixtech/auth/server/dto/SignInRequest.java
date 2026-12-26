package com.luixtech.auth.server.dto;

import jakarta.validation.constraints.NotEmpty;
import lombok.Data;

@Data
public class SignInRequest {
    @NotEmpty
    private String username;
    @NotEmpty
    private String password;
}
