package com.luixtech.auth.dto;

import lombok.AllArgsConstructor;
import lombok.Data;

import java.util.List;

/** The same fields as in the other LuixTech apps, for the shared sign-in components. */
@Data
@AllArgsConstructor
public class AuthConfigDTO {
    private String mode;
    private String oidcLoginUrl;
    private String oidcOrigin;
    private boolean rolesManaged;
    /** The buttons below the password. */
    private List<String> socialProviders;
}
