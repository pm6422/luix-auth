package com.luixtech.auth.controller;

import com.luixtech.auth.domain.AppUser;
import com.luixtech.auth.dto.CurrentUserDTO;
import com.luixtech.auth.dto.PasswordRequestDTO;
import com.luixtech.auth.exception.EntityNotFoundException;
import com.luixtech.auth.exception.LoginException;
import com.luixtech.auth.service.LoginService;
import com.luixtech.auth.service.UserService;
import com.luixtech.core.time.TimeZoneCatalog;
import com.luixtech.core.time.TimeZoneOption;
import io.swagger.v3.oas.annotations.Operation;
import io.swagger.v3.oas.annotations.tags.Tag;
import jakarta.servlet.http.HttpSession;
import lombok.RequiredArgsConstructor;
import org.springframework.http.ResponseEntity;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.PatchMapping;
import org.springframework.web.bind.annotation.PutMapping;
import org.springframework.web.bind.annotation.RequestBody;
import org.springframework.web.bind.annotation.RequestMapping;
import org.springframework.web.bind.annotation.RestController;

import java.security.Principal;
import java.util.List;
import java.util.Map;

@RestController
@RequestMapping("/api")
@RequiredArgsConstructor
@Tag(name = "Account", description = "The account of the signed-in user")
public class AccountController {

    private final UserService userService;
    private final LoginService loginService;

    @Operation(summary = "Get the current user")
    @GetMapping("/users/me")
    public ResponseEntity<CurrentUserDTO> getCurrentUser(Principal principal) {
        return ResponseEntity.ok(CurrentUserDTO.of(getUser(principal)));
    }

    @Operation(summary = "Change time zone and time format")
    @PatchMapping("/users/me")
    public ResponseEntity<CurrentUserDTO> updatePreferences(@RequestBody Map<String, String> preferences,
                                                            Principal principal) {
        return ResponseEntity.ok(CurrentUserDTO.of(userService.updatePreferences(principal.getName(), preferences)));
    }

    @Operation(summary = "Change the own password")
    @PutMapping("/users/me/password")
    public ResponseEntity<Void> changePassword(@RequestBody PasswordRequestDTO request,
                                               Principal principal,
                                               HttpSession session) {
        try {
            loginService.verifyPassword(getUser(principal), request.getCurrentPassword());
        } catch (LoginException e) {
            if (e.getReason() == LoginException.Reason.INVALID_CREDENTIALS) {
                // Not 401: the user is still signed in
                throw new IllegalArgumentException("The current password is incorrect");
            }
            throw e;
        }
        userService.changePassword(principal.getName(), request.getNewPassword(), session.getId());
        return ResponseEntity.noContent().build();
    }

    @Operation(summary = "Get the supported time zones")
    @GetMapping("/time-zones")
    public ResponseEntity<List<TimeZoneOption>> getTimeZones() {
        return ResponseEntity.ok(TimeZoneCatalog.listSupportedTimeZones());
    }

    private AppUser getUser(Principal principal) {
        return userService.findById(principal.getName())
                .orElseThrow(() -> new EntityNotFoundException("User not found"));
    }
}
