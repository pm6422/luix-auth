package service

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"fmt"
	"math/big"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/pm6422/luix-go/id"
	"github.com/pm6422/luix-passport/internal/db"
	"github.com/pm6422/luix-passport/internal/mailer"
)

const (
	// VerifyPurposeSignIn identifies a passwordless sign-in verification code.
	VerifyPurposeSignIn = "sign_in"
	// VerifyPurposeRegister identifies an email registration verification code.
	VerifyPurposeRegister = "register"
	// VerifyPurposeForgotPassword identifies a password reset verification code.
	VerifyPurposeForgotPassword = "forgot_password"
	// VerifyPurposeBindEmail identifies a verification code for binding a new email.
	VerifyPurposeBindEmail = "bind_email"
	// VerifyPurposeMFA identifies an email MFA challenge verification code.
	VerifyPurposeMFA = "mfa"
)

// EmailSendFunc sends a rendered template email through SMTP (swappable in tests).
type EmailSendFunc func(ctx context.Context, cfg mailer.SMTPConfig, toEmail, usageType string, vars map[string]string) error

// VerificationService manages one-time numeric email verification codes with rate limiting and constant-time checks.
type VerificationService struct {
	queries    *db.Queries
	connectors *ConnectorService
	settings   *SettingsService
	sendFn     EmailSendFunc
}

// NewVerificationService creates a VerificationService using mailer.Send by default.
func NewVerificationService(q *db.Queries, connectors *ConnectorService, settings *SettingsService) *VerificationService {
	return &VerificationService{
		queries:    q,
		connectors: connectors,
		settings:   settings,
		sendFn:     mailer.Send,
	}
}

// WithSender overrides the email delivery function (used in integration tests).
func (s *VerificationService) WithSender(fn EmailSendFunc) *VerificationService {
	if fn != nil {
		s.sendFn = fn
	}
	return s
}

// HasEmailConnector reports whether at least one SMTP email connector is enabled.
func (s *VerificationService) HasEmailConnector(ctx context.Context) bool {
	if s == nil || s.queries == nil {
		return false
	}
	_, err := s.firstEnabledEmailConnector(ctx)
	return err == nil
}

// SendEmailCode generates, persists (SHA-256 hashed), and emails a 6-digit verification code for the given purpose.
func (s *VerificationService) SendEmailCode(ctx context.Context, rawEmail, purpose string) error {
	email := strings.ToLower(strings.TrimSpace(rawEmail))
	if !isBasicEmail(email) {
		return fmt.Errorf("%w: valid email address is required", ErrInvalidInput)
	}
	purpose = strings.ToLower(strings.TrimSpace(purpose))
	usage, ok := purposeToMailerUsage(purpose)
	if !ok {
		return fmt.Errorf("%w: unsupported verification purpose %q", ErrInvalidInput, purpose)
	}

	now := time.Now().UTC()
	recentMin, err := s.queries.CountRecentVerificationCodes(ctx, db.CountRecentVerificationCodesParams{
		Lower:     email,
		Purpose:   purpose,
		CreatedAt: now.Add(-60 * time.Second),
	})
	if err != nil {
		return fmt.Errorf("service: check verification cooldown: %w", err)
	}
	if recentMin > 0 {
		return ErrRateLimited
	}
	recentHour, err := s.queries.CountRecentVerificationCodes(ctx, db.CountRecentVerificationCodesParams{
		Lower:     email,
		Purpose:   purpose,
		CreatedAt: now.Add(-1 * time.Hour),
	})
	if err != nil {
		return fmt.Errorf("service: check verification hourly quota: %w", err)
	}
	if recentHour >= 10 {
		return ErrRateLimited
	}

	conn, err := s.firstEnabledEmailConnector(ctx)
	if err != nil {
		return err
	}
	smtpCfg, err := s.connectors.GetSMTPConfig(conn)
	if err != nil {
		return err
	}

	policy, err := s.settings.GetSecurityPolicy(ctx)
	if err != nil {
		return err
	}
	ttlMinutes := policy.VerificationCodeTTLMinutes
	if ttlMinutes <= 0 {
		ttlMinutes = 10
	}
	maxAttempts := policy.VerificationCodeMaxAttempts
	if maxAttempts <= 0 {
		maxAttempts = 5
	}

	code, err := generateNumericCode()
	if err != nil {
		return fmt.Errorf("service: generate verification code: %w", err)
	}
	codeHash := hashVerificationCode(purpose, email, code)

	_ = s.queries.InvalidateVerificationCodesForTarget(ctx, db.InvalidateVerificationCodesForTargetParams{
		Lower:   email,
		Purpose: purpose,
	})
	if _, err := s.queries.CreateVerificationCode(ctx, db.CreateVerificationCodeParams{
		ID:          id.NextIDString(),
		Identifier:  email,
		Purpose:     purpose,
		CodeHash:    codeHash,
		MaxAttempts: int32(maxAttempts),
		ExpiresAt:   now.Add(time.Duration(ttlMinutes) * time.Minute),
	}); err != nil {
		return fmt.Errorf("service: persist verification code: %w", err)
	}

	if err := s.sendFn(ctx, smtpCfg, email, usage, map[string]string{"code": code}); err != nil {
		return fmt.Errorf("service: send verification email: %w", err)
	}
	return nil
}

// VerifyEmailCode checks the latest active verification code for (email, purpose) using constant-time comparison
// and atomically marks it consumed on success.
func (s *VerificationService) VerifyEmailCode(ctx context.Context, rawEmail, purpose, rawCode string) error {
	email := strings.ToLower(strings.TrimSpace(rawEmail))
	purpose = strings.ToLower(strings.TrimSpace(purpose))
	code := strings.TrimSpace(rawCode)
	if !isBasicEmail(email) || code == "" {
		return ErrInvalidVerificationCode
	}

	row, err := s.queries.GetLatestActiveVerificationCode(ctx, db.GetLatestActiveVerificationCodeParams{
		Lower:   email,
		Purpose: purpose,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrInvalidVerificationCode
		}
		return fmt.Errorf("service: load verification code: %w", err)
	}
	if row.Attempts >= row.MaxAttempts {
		return ErrInvalidVerificationCode
	}

	expected := hashVerificationCode(purpose, email, code)
	if subtle.ConstantTimeCompare([]byte(expected), []byte(row.CodeHash)) != 1 {
		_, _ = s.queries.IncrementVerificationCodeAttempts(ctx, row.ID)
		return ErrInvalidVerificationCode
	}

	n, err := s.queries.ConsumeVerificationCode(ctx, row.ID)
	if err != nil {
		return fmt.Errorf("service: consume verification code: %w", err)
	}
	if n == 0 {
		return ErrInvalidVerificationCode
	}
	return nil
}

func (s *VerificationService) firstEnabledEmailConnector(ctx context.Context) (*db.Connector, error) {
	rows, err := s.queries.ListConnectors(ctx, ConnectorCategoryEmail)
	if err != nil {
		return nil, fmt.Errorf("service: list email connectors: %w", err)
	}
	for i := range rows {
		if rows[i].Enabled {
			return &rows[i], nil
		}
	}
	return nil, ErrEmailConnectorMissing
}

func generateNumericCode() (string, error) {
	n, err := rand.Int(rand.Reader, big.NewInt(1_000_000))
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%06d", n.Int64()), nil
}

func hashVerificationCode(purpose, email, code string) string {
	sum := sha256.Sum256([]byte(purpose + ":" + strings.ToLower(strings.TrimSpace(email)) + ":" + strings.TrimSpace(code)))
	return hex.EncodeToString(sum[:])
}

func purposeToMailerUsage(purpose string) (string, bool) {
	switch purpose {
	case VerifyPurposeSignIn:
		return mailer.UsageSignIn, true
	case VerifyPurposeRegister:
		return mailer.UsageRegister, true
	case VerifyPurposeForgotPassword:
		return mailer.UsageForgotPassword, true
	case VerifyPurposeBindEmail:
		return mailer.UsageBindNewIdentifier, true
	case VerifyPurposeMFA:
		return mailer.UsageMfaVerification, true
	default:
		return "", false
	}
}

func isBasicEmail(email string) bool {
	at := strings.IndexByte(email, '@')
	return at > 0 && at < len(email)-1 && strings.Contains(email[at+1:], ".") && !strings.ContainsAny(email, " \t\r\n")
}
