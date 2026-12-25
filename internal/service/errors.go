// Package service implements Luix Passport's core domain services (settings, key rotation, admin authentication, and initial bootstrap).
package service

import "errors"

var (
	// ErrNotFound indicates the requested resource does not exist.
	ErrNotFound = errors.New("service: resource not found")
	// ErrConflict indicates a uniqueness conflict (such as duplicate username, email, or identifier).
	ErrConflict = errors.New("service: resource already exists")
	// ErrInvalidCredentials indicates an invalid username/identifier or password.
	ErrInvalidCredentials = errors.New("service: invalid credentials")
	// ErrAccountLocked indicates the account or source IP is temporarily locked due to too many consecutive failures.
	ErrAccountLocked = errors.New("service: account temporarily locked")
	// ErrAccountDisabled indicates the account has been disabled or suspended by an administrator.
	ErrAccountDisabled = errors.New("service: account disabled")
	// ErrInvalidInput indicates invalid request parameters.
	ErrInvalidInput = errors.New("service: invalid input")
	// ErrSignUpDisabled indicates public self-registration is disabled.
	ErrSignUpDisabled = errors.New("service: public sign-up disabled")
	// ErrRateLimited indicates the caller exceeded the allowed request rate.
	ErrRateLimited = errors.New("service: rate limited")
	// ErrInvalidVerificationCode indicates a verification code is missing, wrong, expired, or exhausted.
	ErrInvalidVerificationCode = errors.New("service: invalid or expired verification code")
	// ErrEmailConnectorMissing indicates no enabled SMTP email connector is configured.
	ErrEmailConnectorMissing = errors.New("service: no enabled email connector configured")
)
