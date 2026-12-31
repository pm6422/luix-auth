package com.luixtech.auth.client.controller;

import com.luixtech.auth.client.config.SecurityConfiguration;
import lombok.RequiredArgsConstructor;
import org.springframework.core.ParameterizedTypeReference;
import org.springframework.http.ResponseEntity;
import org.springframework.security.core.annotation.AuthenticationPrincipal;
import org.springframework.security.oauth2.client.web.client.RequestAttributeClientRegistrationIdResolver;
import org.springframework.security.oauth2.client.web.client.RequestAttributePrincipalResolver;
import org.springframework.security.oauth2.core.oidc.user.OidcUser;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.RestController;
import org.springframework.web.client.RestClient;

import java.util.Map;

@RestController
@RequiredArgsConstructor
public class SampleController {

    private final RestClient resourceServerClient;

    /** What can be opened. Everything else asks to sign in. */
    @GetMapping("/")
    public ResponseEntity<Map<String, String>> getOverview() {
        return ResponseEntity.ok(Map.of(
                "profile", "/api/profile",
                "messagesAsUser", "/api/messages",
                "messagesAsMachine", "/api/machine-messages",
                "signOut", "/logout"));
    }

    /** What Luix Auth tells about the user. */
    @GetMapping("/api/profile")
    public ResponseEntity<Map<String, Object>> getProfile(@AuthenticationPrincipal OidcUser user) {
        return ResponseEntity.ok(user.getClaims());
    }

    /** Calls the resource server with the access token of the user. */
    @GetMapping("/api/messages")
    public ResponseEntity<Map<String, Object>> getMessages() {
        return ResponseEntity.ok(resourceServerClient.get().uri("/api/messages")
                .attributes(RequestAttributeClientRegistrationIdResolver
                        .clientRegistrationId(SecurityConfiguration.USER_REGISTRATION))
                .retrieve()
                .body(new ParameterizedTypeReference<>() {
                }));
    }

    /** Calls the resource server with a token of the application itself. */
    @GetMapping("/api/machine-messages")
    public ResponseEntity<Map<String, Object>> getMachineMessages() {
        return ResponseEntity.ok(resourceServerClient.get().uri("/api/messages")
                .attributes(RequestAttributeClientRegistrationIdResolver
                        .clientRegistrationId(SecurityConfiguration.MACHINE_REGISTRATION))
                // One token for all users
                .attributes(RequestAttributePrincipalResolver.principal(SecurityConfiguration.MACHINE_REGISTRATION))
                .retrieve()
                .body(new ParameterizedTypeReference<>() {
                }));
    }
}
