package com.luixtech.auth.exception;

import lombok.Getter;
import org.springframework.http.HttpStatus;

/** Somebody could not sign in. */
@Getter
public class LoginException extends RuntimeException {

    private final Reason reason;

    public LoginException(Reason reason) {
        super(reason.message);
        this.reason = reason;
    }

    @Getter
    public enum Reason {
        INVALID_CREDENTIALS(HttpStatus.UNAUTHORIZED, "The username or password is incorrect"),
        ACCOUNT_DISABLED(HttpStatus.FORBIDDEN, "This account is disabled"),
        ACCESS_DENIED(HttpStatus.FORBIDDEN, "There is no account with this email address"),
        TOO_MANY_ATTEMPTS(HttpStatus.TOO_MANY_REQUESTS, "Too many failed attempts, try again in 15 minutes");

        private final HttpStatus status;
        private final String message;

        Reason(HttpStatus status, String message) {
            this.status = status;
            this.message = message;
        }
    }
}
