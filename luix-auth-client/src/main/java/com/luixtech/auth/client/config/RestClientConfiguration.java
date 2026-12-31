package com.luixtech.auth.client.config;

import org.springframework.beans.factory.annotation.Value;
import org.springframework.context.annotation.Bean;
import org.springframework.context.annotation.Configuration;
import org.springframework.security.oauth2.client.OAuth2AuthorizedClientManager;
import org.springframework.security.oauth2.client.web.client.OAuth2ClientHttpRequestInterceptor;
import org.springframework.web.client.RestClient;

@Configuration
public class RestClientConfiguration {

    /** Adds the access token to each request, and gets a new one when it has expired. */
    @Bean
    public RestClient resourceServerClient(OAuth2AuthorizedClientManager authorizedClientManager,
                                           @Value("${application.url.resourceServerUrl}") String resourceServerUrl) {
        return RestClient.builder()
                .baseUrl(resourceServerUrl)
                .requestInterceptor(new OAuth2ClientHttpRequestInterceptor(authorizedClientManager))
                .build();
    }
}
