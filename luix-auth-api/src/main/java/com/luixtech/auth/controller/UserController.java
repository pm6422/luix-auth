package com.luixtech.auth.controller;

import com.luixtech.auth.dto.BatchRequestDTO;
import com.luixtech.auth.dto.BatchResultDTO;
import com.luixtech.auth.dto.UserDTO;
import com.luixtech.auth.dto.UserRequestDTO;
import com.luixtech.auth.service.UserService;
import io.swagger.v3.oas.annotations.Operation;
import io.swagger.v3.oas.annotations.tags.Tag;
import lombok.RequiredArgsConstructor;
import org.springframework.http.HttpStatus;
import org.springframework.http.ResponseEntity;
import org.springframework.web.bind.annotation.DeleteMapping;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.PathVariable;
import org.springframework.web.bind.annotation.PostMapping;
import org.springframework.web.bind.annotation.PutMapping;
import org.springframework.web.bind.annotation.RequestBody;
import org.springframework.web.bind.annotation.RequestMapping;
import org.springframework.web.bind.annotation.RestController;

import java.security.Principal;
import java.util.List;

@RestController
@RequestMapping("/api/users")
@RequiredArgsConstructor
@Tag(name = "User Management", description = "Users, only for administrators")
public class UserController {

    private final UserService userService;

    @Operation(summary = "Get all users")
    @GetMapping
    public ResponseEntity<List<UserDTO>> getAll() {
        return ResponseEntity.ok(userService.getAll().stream().map(UserDTO::of).toList());
    }

    @Operation(summary = "Create a user")
    @PostMapping
    public ResponseEntity<UserDTO> create(@RequestBody UserRequestDTO request) {
        return ResponseEntity.status(HttpStatus.CREATED).body(UserDTO.of(userService.create(request)));
    }

    @Operation(summary = "Update a user")
    @PutMapping("/{id}")
    public ResponseEntity<UserDTO> update(@PathVariable String id, @RequestBody UserRequestDTO request,
                                          Principal principal) {
        return ResponseEntity.ok(UserDTO.of(userService.update(id, request, principal.getName())));
    }

    @Operation(summary = "Delete a user")
    @DeleteMapping("/{id}")
    public ResponseEntity<Void> delete(@PathVariable String id, Principal principal) {
        userService.delete(List.of(id), principal.getName());
        return ResponseEntity.noContent().build();
    }

    @Operation(summary = "Enable or disable several users")
    @PutMapping("/batch/status")
    public ResponseEntity<BatchResultDTO> updateStatus(@RequestBody BatchRequestDTO request, Principal principal) {
        if (request.getEnabled() == null) {
            throw new IllegalArgumentException("The status is required");
        }
        return ResponseEntity.ok(new BatchResultDTO(
                userService.updateEnabled(request.getIds(), request.getEnabled(), principal.getName())));
    }

    @Operation(summary = "Delete several users")
    @PostMapping("/batch/delete")
    public ResponseEntity<BatchResultDTO> deleteAll(@RequestBody BatchRequestDTO request, Principal principal) {
        return ResponseEntity.ok(new BatchResultDTO(userService.delete(request.getIds(), principal.getName())));
    }
}
