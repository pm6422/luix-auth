package com.luixtech.auth.config;

import lombok.Data;
import lombok.Getter;
import org.springframework.boot.context.properties.ConfigurationProperties;
import org.springframework.stereotype.Component;
import org.springframework.validation.annotation.Validated;

/**
 * Properties specific to Application.
 *
 * <p>
 * Properties are configured in the application.yml file.
 * </p>
 */
@Component
@ConfigurationProperties(prefix = "application", ignoreUnknownFields = false)
@Validated
@Getter
public class ApplicationProperties {

    private final Url url = new Url();
    private final InitAdmin initAdmin = new InitAdmin();
    private final Social social = new Social();

    @Data
    public static class Url {
        /** Public address without a trailing slash, and the issuer of the tokens. */
        private String appUrl;
    }

    @Data
    public static class InitAdmin {
        private String username;
        private String password;
    }

    @Getter
    public static class Social {
        private final SocialClient google = new SocialClient();
        private final SocialClient github = new SocialClient();
    }

    @Data
    public static class SocialClient {
        private String clientId;
        private String clientSecret;
    }
}
