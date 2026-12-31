package com.luixtech.auth.controller;

import com.luixtech.auth.config.SocialClients;
import com.luixtech.auth.domain.Application;
import com.luixtech.auth.dto.AuthConfigDTO;
import com.luixtech.auth.dto.LoginRequestDTO;
import com.luixtech.auth.exception.EntityNotFoundException;
import com.luixtech.auth.service.ApplicationService;
import com.luixtech.auth.service.LoginService;
import com.luixtech.auth.service.LoginSessionService;
import io.swagger.v3.oas.annotations.Operation;
import io.swagger.v3.oas.annotations.tags.Tag;
import jakarta.servlet.http.HttpServletRequest;
import jakarta.servlet.http.HttpServletResponse;
import lombok.RequiredArgsConstructor;
import org.springframework.http.ResponseEntity;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.PostMapping;
import org.springframework.web.bind.annotation.RequestBody;
import org.springframework.web.bind.annotation.RequestMapping;
import org.springframework.web.bind.annotation.RequestParam;
import org.springframework.web.bind.annotation.RestController;

import java.util.Map;

@RestController
@RequestMapping("/api/auth")
@RequiredArgsConstructor
@Tag(name = "Sign-in", description = "Signing in to Luix Auth")
public class AuthController {

    private final LoginService loginService;
    private final LoginSessionService loginSessionService;
    private final ApplicationService applicationService;
    private final SocialClients socialClients;

    @Operation(summary = "How users can sign in")
    @GetMapping("/config")
    public ResponseEntity<AuthConfigDTO> getConfig() {
        return ResponseEntity.ok(new AuthConfigDTO("local", null, null, false, socialClients.getProviders()));
    }

    @Operation(summary = "Name of the application that the user signs in to")
    @GetMapping("/application")
    public ResponseEntity<Map<String, String>> getApplication(@RequestParam String clientId) {
        return applicationService.findEnabledByClientId(clientId)
                .map(Application::getName)
                .map(name -> ResponseEntity.ok(Map.of("name", name)))
                .orElseThrow(() -> new EntityNotFoundException("Application not found"));
    }

    @Operation(summary = "Sign in with username or email address")
    @PostMapping("/login")
    public ResponseEntity<Void> login(@RequestBody LoginRequestDTO request,
                                      HttpServletRequest servletRequest,
                                      HttpServletResponse servletResponse) {
        loginSessionService.start(
                loginService.loginWithPassword(request.getUsername(), request.getPassword()),
                servletRequest, servletResponse);
        return ResponseEntity.noContent().build();
    }
}
