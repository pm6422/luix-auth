package com.luixtech.auth.dto;

import lombok.AllArgsConstructor;
import lombok.Data;
import lombok.ToString;

/** The secret is only shown once. */
@Data
@AllArgsConstructor
public class ApplicationSecretDTO {
    private String clientId;
    /** Null for applications in the browser. */
    @ToString.Exclude
    private String clientSecret;
}
