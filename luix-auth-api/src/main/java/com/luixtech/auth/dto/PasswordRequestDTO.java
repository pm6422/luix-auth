package com.luixtech.auth.dto;

import lombok.Data;
import lombok.ToString;

@Data
@ToString(onlyExplicitlyIncluded = true)
public class PasswordRequestDTO {
    private String currentPassword;
    private String newPassword;
}
