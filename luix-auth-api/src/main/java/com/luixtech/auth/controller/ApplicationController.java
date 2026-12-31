package com.luixtech.auth.controller;

import com.luixtech.auth.dto.ApplicationDTO;
import com.luixtech.auth.dto.ApplicationRequestDTO;
import com.luixtech.auth.dto.ApplicationSecretDTO;
import com.luixtech.auth.service.ApplicationService;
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

import java.util.List;

@RestController
@RequestMapping("/api/applications")
@RequiredArgsConstructor
@Tag(name = "Application Management", description = "Applications that sign in with Luix Auth, only for administrators")
public class ApplicationController {

    private final ApplicationService applicationService;

    @Operation(summary = "Get all applications")
    @GetMapping
    public ResponseEntity<List<ApplicationDTO>> getAll() {
        return ResponseEntity.ok(applicationService.getAll().stream().map(ApplicationDTO::of).toList());
    }

    @Operation(summary = "Create an application", description = "The secret is only in this answer")
    @PostMapping
    public ResponseEntity<ApplicationSecretDTO> create(@RequestBody ApplicationRequestDTO request) {
        return ResponseEntity.status(HttpStatus.CREATED).body(applicationService.create(request));
    }

    @Operation(summary = "Update an application")
    @PutMapping("/{id}")
    public ResponseEntity<ApplicationDTO> update(@PathVariable String id, @RequestBody ApplicationRequestDTO request) {
        return ResponseEntity.ok(ApplicationDTO.of(applicationService.update(id, request)));
    }

    @Operation(summary = "Replace the secret of an application")
    @PostMapping("/{id}/secret")
    public ResponseEntity<ApplicationSecretDTO> rotateSecret(@PathVariable String id) {
        return ResponseEntity.ok(applicationService.rotateSecret(id));
    }

    @Operation(summary = "Delete an application")
    @DeleteMapping("/{id}")
    public ResponseEntity<Void> delete(@PathVariable String id) {
        applicationService.delete(id);
        return ResponseEntity.noContent().build();
    }
}
