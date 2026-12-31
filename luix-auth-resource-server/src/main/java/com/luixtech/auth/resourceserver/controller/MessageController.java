package com.luixtech.auth.resourceserver.controller;

import org.springframework.http.ResponseEntity;
import org.springframework.security.core.GrantedAuthority;
import org.springframework.security.oauth2.server.resource.authentication.JwtAuthenticationToken;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.RequestMapping;
import org.springframework.web.bind.annotation.RestController;

import java.util.List;
import java.util.Map;

@RestController
@RequestMapping("/api/messages")
public class MessageController {

    /** The caller is the ID of a user, or the client ID of an application without a user. */
    @GetMapping
    public ResponseEntity<Map<String, Object>> getAll(JwtAuthenticationToken authentication) {
        return ResponseEntity.ok(Map.of(
                "caller", authentication.getName(),
                "roles", authentication.getAuthorities().stream()
                        .map(GrantedAuthority::getAuthority)
                        .filter(authority -> authority.startsWith("ROLE_"))
                        .toList(),
                "messages", List.of("Hello from the resource server")));
    }
}
