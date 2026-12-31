package com.luixtech.auth.dto;

import com.luixtech.auth.enums.ApplicationType;
import lombok.Data;

import java.util.List;

@Data
public class ApplicationRequestDTO {
    private String name;
    private String description;
    /** Cannot be changed later. */
    private ApplicationType type;
    private List<String> redirectUris;
    private List<String> postLogoutRedirectUris;
    private List<String> apiResources;
    private Boolean enabled;
}
