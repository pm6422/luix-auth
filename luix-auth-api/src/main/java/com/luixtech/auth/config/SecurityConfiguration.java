package com.luixtech.auth.config;

import com.luixtech.auth.domain.AppUser;
import com.luixtech.auth.util.AuthPaths;
import com.luixtech.boot.web.ApiError;
import jakarta.servlet.DispatcherType;
import jakarta.servlet.http.HttpServletResponse;
import lombok.RequiredArgsConstructor;
import org.springframework.context.annotation.Bean;
import org.springframework.context.annotation.Configuration;
import org.springframework.core.annotation.Order;
import org.springframework.http.HttpStatus;
import org.springframework.http.MediaType;
import org.springframework.security.config.annotation.web.builders.HttpSecurity;
import org.springframework.security.config.annotation.web.configuration.EnableWebSecurity;
import org.springframework.security.web.SecurityFilterChain;
import org.springframework.security.web.savedrequest.NullRequestCache;
import tools.jackson.databind.ObjectMapper;

import java.io.IOException;

/** The API of the sign-in page and of the console. */
@Configuration
@EnableWebSecurity
@RequiredArgsConstructor
public class SecurityConfiguration {

    private final ApplicationProperties applicationProperties;
    private final SocialLoginConfigurer socialLoginConfigurer;
    private final ObjectMapper objectMapper;

    @Bean
    @Order(2)
    public SecurityFilterChain apiFilterChain(HttpSecurity http) throws Exception {
        socialLoginConfigurer.apply(http);
        http
                .authorizeHttpRequests(auth -> auth
                        .dispatcherTypeMatchers(DispatcherType.ASYNC, DispatcherType.ERROR).permitAll()
                        .requestMatchers("/api/auth/**", AuthPaths.SOCIAL_CALLBACK + "/**").permitAll()
                        // Disabled in production
                        .requestMatchers("/api-docs/**", "/v3/api-docs/**", "/swagger-ui/**").permitAll()
                        .requestMatchers("/management/health", "/management/health/liveness").permitAll()
                        .requestMatchers("/api/users/me", "/api/users/me/**", "/api/time-zones").authenticated()
                        .anyRequest().hasAuthority(AppUser.ROLE_ADMIN))
                // The shared sign-out sends a plain form without a token. The cookie is not sent from other sites.
                .csrf(csrf -> csrf.spa().ignoringRequestMatchers(AuthPaths.LOGOUT))
                .headers(AuthorizationServerConfiguration::configureHeaders)
                .requestCache(cache -> cache.requestCache(new NullRequestCache()))
                .logout(logout -> logout
                        .logoutUrl(AuthPaths.LOGOUT)
                        .logoutSuccessUrl(applicationProperties.getUrl().getAppUrl() + "/"))
                .exceptionHandling(exceptions -> exceptions
                        .authenticationEntryPoint((request, response, e) ->
                                writeError(response, HttpStatus.UNAUTHORIZED, "UNAUTHORIZED", "Authentication required"))
                        .accessDeniedHandler((request, response, e) ->
                                writeError(response, HttpStatus.FORBIDDEN, "ACCESS_DENIED", "Access denied")));
        return http.build();
    }

    private void writeError(HttpServletResponse response, HttpStatus status, String code, String message)
            throws IOException {
        if (response.isCommitted()) {
            return;
        }
        response.setStatus(status.value());
        response.setContentType(MediaType.APPLICATION_JSON_VALUE);
        objectMapper.writeValue(response.getOutputStream(), ApiError.of(code, message));
    }
}
