package com.luixtech.auth.config;

import com.luixtech.auth.exception.EntityAlreadyExistsException;
import com.luixtech.auth.exception.EntityNotFoundException;
import com.luixtech.auth.exception.LoginException;
import com.luixtech.boot.web.ApiError;
import com.luixtech.boot.web.LuixRestExceptionHandler;
import org.springframework.http.HttpStatus;
import org.springframework.http.ResponseEntity;
import org.springframework.web.bind.annotation.ExceptionHandler;
import org.springframework.web.bind.annotation.RestControllerAdvice;

@RestControllerAdvice
public class GlobalExceptionHandler extends LuixRestExceptionHandler {

    @ExceptionHandler(LoginException.class)
    public ResponseEntity<ApiError> handleLoginException(LoginException ex) {
        return ResponseEntity.status(ex.getReason().getStatus())
                .body(ApiError.of(ex.getReason().name(), ex.getMessage()));
    }

    @ExceptionHandler(EntityNotFoundException.class)
    public ResponseEntity<ApiError> handleEntityNotFoundException(EntityNotFoundException ex) {
        return ResponseEntity.status(HttpStatus.NOT_FOUND)
                .body(ApiError.of("NOT_FOUND", ex.getMessage()));
    }

    @ExceptionHandler(EntityAlreadyExistsException.class)
    public ResponseEntity<ApiError> handleEntityAlreadyExistsException(EntityAlreadyExistsException ex) {
        return ResponseEntity.status(HttpStatus.CONFLICT)
                .body(ApiError.of("ENTITY_ALREADY_EXISTS", ex.getMessage()));
    }
}
