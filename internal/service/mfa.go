package service

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/go-webauthn/webauthn/protocol"
	"github.com/go-webauthn/webauthn/webauthn"
	"github.com/jackc/pgx/v5"
	"github.com/pm6422/luix-go/id"
	"github.com/pm6422/luix-passport/internal/crypto"
	"github.com/pm6422/luix-passport/internal/db"
	"github.com/pm6422/luix-passport/internal/security"
	qrcode "github.com/skip2/go-qrcode"
)

const (
	// TrustedDeviceCookieName is the HTTP-only cookie holding a trusted browser token for skipping MFA.
	TrustedDeviceCookieName = "luix_trusted_device"
	// MFAFactorTOTP identifies an authenticator-app TOTP factor.
	MFAFactorTOTP = "totp"
	// MFAFactorWebAuthn identifies a WebAuthn Passkey credential.
	MFAFactorWebAuthn = "webauthn"
	// MFAFactorEmail identifies email OTP as a second factor.
	MFAFactorEmail = "email"

	backupCodeCount = 10
)

// ErrInvalidMFACode indicates an invalid TOTP, email OTP, or backup recovery code.
var ErrInvalidMFACode = errors.New("service: invalid MFA verification code")

// MFAFactorView is the sanitized view of an enrolled MFA factor (never exposes TOTP secret or raw key material).
type MFAFactorView struct {
	ID         string     `json:"id"`
	UserID     string     `json:"userId"`
	FactorType string     `json:"factorType"`
	Name       string     `json:"name"`
	LastUsedAt *time.Time `json:"lastUsedAt,omitempty"`
	CreatedAt  time.Time  `json:"createdAt"`
}

// TrustedDeviceView represents a trusted browser entry for the admin console.
type TrustedDeviceView struct {
	ID         string    `json:"id"`
	UserID     string    `json:"userId"`
	DeviceName string    `json:"deviceName"`
	UserAgent  string    `json:"userAgent"`
	IPAddress  string    `json:"ipAddress"`
	LastUsedAt time.Time `json:"lastUsedAt"`
	ExpiresAt  time.Time `json:"expiresAt"`
	CreatedAt  time.Time `json:"createdAt"`
}

// TOTPSetupPayload holds enrollment data returned to the user before confirming TOTP setup.
type TOTPSetupPayload struct {
	Secret        string `json:"secret"`
	OtpauthURI    string `json:"otpauthUri"`
	QRCodeDataURL string `json:"qrCodeDataUrl"`
}

// MFAService manages TOTP, WebAuthn Passkeys, one-time backup codes, and trusted browser devices.
type MFAService struct {
	queries  *db.Queries
	cipher   *crypto.Cipher
	settings *SettingsService
	endpoint string
}

// NewMFAService creates a new MFAService.
func NewMFAService(q *db.Queries, cipher *crypto.Cipher, settings *SettingsService, endpoint string) *MFAService {
	return &MFAService{
		queries:  q,
		cipher:   cipher,
		settings: settings,
		endpoint: strings.TrimRight(strings.TrimSpace(endpoint), "/"),
	}
}

// ListUserFactors returns sanitized metadata for all verified MFA factors enrolled by userID.
func (s *MFAService) ListUserFactors(ctx context.Context, userID string) ([]MFAFactorView, error) {
	rows, err := s.queries.ListUserMFAFactors(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("service: list user MFA factors: %w", err)
	}
	out := make([]MFAFactorView, 0, len(rows))
	for _, r := range rows {
		out = append(out, MFAFactorView{
			ID:         r.ID,
			UserID:     r.UserID,
			FactorType: r.FactorType,
			Name:       r.Name,
			LastUsedAt: r.LastUsedAt,
			CreatedAt:  r.CreatedAt,
		})
	}
	return out, nil
}

// DeleteUserFactor deletes a single MFA factor belonging to userID.
func (s *MFAService) DeleteUserFactor(ctx context.Context, userID, factorID string) error {
	n, err := s.queries.DeleteUserMFAFactor(ctx, db.DeleteUserMFAFactorParams{
		ID:     factorID,
		UserID: userID,
	})
	if err != nil {
		return fmt.Errorf("service: delete MFA factor: %w", err)
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

// ResetUserMFA deletes all MFA factors, backup codes, and trusted devices for userID.
func (s *MFAService) ResetUserMFA(ctx context.Context, userID string) error {
	if err := s.queries.DeleteAllUserMFAFactors(ctx, userID); err != nil {
		return fmt.Errorf("service: delete all MFA factors: %w", err)
	}
	if err := s.queries.DeleteUserBackupCodes(ctx, userID); err != nil {
		return fmt.Errorf("service: delete backup codes: %w", err)
	}
	if err := s.queries.DeleteAllTrustedDevicesForUser(ctx, userID); err != nil {
		return fmt.Errorf("service: delete trusted devices: %w", err)
	}
	return nil
}

// CountUnusedBackupCodes returns the number of unconsumed backup recovery codes for userID.
func (s *MFAService) CountUnusedBackupCodes(ctx context.Context, userID string) (int64, error) {
	return s.queries.CountUnusedUserBackupCodes(ctx, userID)
}

// BeginTOTPEnrollment generates a fresh TOTP secret, otpauth URI, and base64 PNG QR code data URL.
func (s *MFAService) BeginTOTPEnrollment(user *db.User, siteName string) (*TOTPSetupPayload, error) {
	secret, err := security.GenerateTOTPSecret()
	if err != nil {
		return nil, err
	}
	account := user.ID
	if user.Email != nil && strings.TrimSpace(*user.Email) != "" {
		account = *user.Email
	} else if user.Username != nil && strings.TrimSpace(*user.Username) != "" {
		account = *user.Username
	}
	uri := security.BuildTOTPURI(siteName, account, secret)
	png, err := qrcode.Encode(uri, qrcode.Medium, 220)
	if err != nil {
		return nil, fmt.Errorf("service: encode TOTP QR code: %w", err)
	}
	return &TOTPSetupPayload{
		Secret:        secret,
		OtpauthURI:    uri,
		QRCodeDataURL: "data:image/png;base64," + base64.StdEncoding.EncodeToString(png),
	}, nil
}

// ConfirmTOTPEnrollment verifies the first TOTP code, encrypts and saves the factor, and issues backup codes if appropriate.
func (s *MFAService) ConfirmTOTPEnrollment(ctx context.Context, userID, name, secret, code string) ([]string, error) {
	if !security.VerifyTOTP(secret, code, time.Now().UTC()) {
		return nil, ErrInvalidMFACode
	}
	enc, err := s.cipher.Encrypt(strings.ToUpper(strings.TrimSpace(secret)))
	if err != nil {
		return nil, fmt.Errorf("service: encrypt TOTP secret: %w", err)
	}
	factorName := strings.TrimSpace(name)
	if factorName == "" {
		factorName = "Authenticator App"
	}
	if _, err := s.queries.CreateUserMFAFactor(ctx, db.CreateUserMFAFactorParams{
		ID:         id.NextIDString(),
		UserID:     userID,
		FactorType: MFAFactorTOTP,
		Name:       factorName,
		SecretEnc:  enc,
		Transports: []string{},
		Verified:   true,
	}); err != nil {
		return nil, fmt.Errorf("service: create TOTP factor: %w", err)
	}
	return s.maybeIssueInitialBackupCodes(ctx, userID)
}

// VerifyUserTOTP checks code against all verified TOTP factors owned by userID.
func (s *MFAService) VerifyUserTOTP(ctx context.Context, userID, code string) error {
	rows, err := s.queries.ListUserMFAFactors(ctx, userID)
	if err != nil {
		return fmt.Errorf("service: list TOTP factors: %w", err)
	}
	now := time.Now().UTC()
	for _, r := range rows {
		if r.FactorType != MFAFactorTOTP || r.SecretEnc == "" {
			continue
		}
		plain, err := s.cipher.Decrypt(r.SecretEnc)
		if err != nil {
			continue
		}
		if security.VerifyTOTP(plain, code, now) {
			_ = s.queries.UpdateUserMFAFactorUsage(ctx, db.UpdateUserMFAFactorUsageParams{
				ID:        r.ID,
				SignCount: r.SignCount,
			})
			return nil
		}
	}
	return ErrInvalidMFACode
}

// GenerateBackupCodes replaces any existing backup codes with 10 newly generated one-time recovery codes.
func (s *MFAService) GenerateBackupCodes(ctx context.Context, userID string) ([]string, error) {
	if err := s.queries.DeleteUserBackupCodes(ctx, userID); err != nil {
		return nil, fmt.Errorf("service: clear old backup codes: %w", err)
	}
	codes := make([]string, 0, backupCodeCount)
	for range backupCodeCount {
		raw := make([]byte, 5)
		if _, err := rand.Read(raw); err != nil {
			return nil, fmt.Errorf("service: generate backup code: %w", err)
		}
		hexStr := strings.ToUpper(hex.EncodeToString(raw))
		formatted := hexStr[:5] + "-" + hexStr[5:]
		if _, err := s.queries.CreateUserBackupCode(ctx, db.CreateUserBackupCodeParams{
			ID:       id.NextIDString(),
			UserID:   userID,
			CodeHash: hashBackupCode(userID, formatted),
		}); err != nil {
			return nil, fmt.Errorf("service: store backup code: %w", err)
		}
		codes = append(codes, formatted)
	}
	return codes, nil
}

// VerifyAndConsumeBackupCode checks code against the user's unused backup codes in constant time and consumes the match.
func (s *MFAService) VerifyAndConsumeBackupCode(ctx context.Context, userID, rawCode string) error {
	normalized := normalizeBackupCode(rawCode)
	if normalized == "" {
		return ErrInvalidMFACode
	}
	rows, err := s.queries.ListUnusedUserBackupCodes(ctx, userID)
	if err != nil {
		return fmt.Errorf("service: list unused backup codes: %w", err)
	}
	want := hashBackupCode(userID, normalized)
	for _, r := range rows {
		if subtle.ConstantTimeCompare([]byte(want), []byte(r.CodeHash)) == 1 {
			n, err := s.queries.ConsumeUserBackupCode(ctx, db.ConsumeUserBackupCodeParams{
				ID:     r.ID,
				UserID: userID,
			})
			if err != nil || n == 0 {
				return ErrInvalidMFACode
			}
			return nil
		}
	}
	return ErrInvalidMFACode
}

func (s *MFAService) maybeIssueInitialBackupCodes(ctx context.Context, userID string) ([]string, error) {
	policy, err := s.settings.GetMFAPolicy(ctx)
	if err != nil || !policy.BackupCodesEnabled {
		return nil, nil
	}
	count, err := s.queries.CountUnusedUserBackupCodes(ctx, userID)
	if err != nil || count > 0 {
		return nil, nil
	}
	return s.GenerateBackupCodes(ctx, userID)
}

type webauthnUserAdapter struct {
	user  *db.User
	creds []webauthn.Credential
}

func (u webauthnUserAdapter) WebAuthnID() []byte { return []byte(u.user.ID) }

func (u webauthnUserAdapter) WebAuthnName() string {
	if u.user.Email != nil && *u.user.Email != "" {
		return *u.user.Email
	}
	if u.user.Username != nil && *u.user.Username != "" {
		return *u.user.Username
	}
	return u.user.ID
}

func (u webauthnUserAdapter) WebAuthnDisplayName() string {
	if strings.TrimSpace(u.user.Name) != "" {
		return u.user.Name
	}
	return u.WebAuthnName()
}

func (u webauthnUserAdapter) WebAuthnCredentials() []webauthn.Credential { return u.creds }

func (s *MFAService) newWebAuthn(siteName string) (*webauthn.WebAuthn, error) {
	rpID := "localhost"
	origins := []string{"http://localhost:3011", "http://localhost:3013"}
	if s.endpoint != "" {
		if u, err := url.Parse(s.endpoint); err == nil && u.Hostname() != "" {
			rpID = u.Hostname()
			origins = []string{u.Scheme + "://" + u.Host}
			if rpID == "localhost" || rpID == "127.0.0.1" {
				origins = append(origins, "http://localhost:3013", "http://127.0.0.1:3013")
			}
		}
	}
	if strings.TrimSpace(siteName) == "" {
		siteName = "Luix Passport"
	}
	return webauthn.New(&webauthn.Config{
		RPDisplayName: siteName,
		RPID:          rpID,
		RPOrigins:     origins,
	})
}

func (s *MFAService) loadWebAuthnUser(ctx context.Context, user *db.User) (webauthnUserAdapter, map[string]string, error) {
	rows, err := s.queries.ListUserMFAFactors(ctx, user.ID)
	if err != nil {
		return webauthnUserAdapter{}, nil, err
	}
	creds := make([]webauthn.Credential, 0)
	factorIDByCred := make(map[string]string)
	for _, r := range rows {
		if r.FactorType != MFAFactorWebAuthn || r.CredentialID == nil || *r.CredentialID == "" {
			continue
		}
		rawID, err := base64.RawURLEncoding.DecodeString(*r.CredentialID)
		if err != nil {
			continue
		}
		transports := make([]protocol.AuthenticatorTransport, 0, len(r.Transports))
		for _, tr := range r.Transports {
			transports = append(transports, protocol.AuthenticatorTransport(tr))
		}
		creds = append(creds, webauthn.Credential{
			ID:        rawID,
			PublicKey: r.PublicKey,
			Transport: transports,
			Authenticator: webauthn.Authenticator{
				SignCount: uint32(r.SignCount),
			},
		})
		factorIDByCred[*r.CredentialID] = r.ID
	}
	return webauthnUserAdapter{user: user, creds: creds}, factorIDByCred, nil
}

// BeginPasskeyRegistration starts WebAuthn Passkey enrollment for user.
func (s *MFAService) BeginPasskeyRegistration(ctx context.Context, user *db.User, siteName string) (*protocol.CredentialCreation, *webauthn.SessionData, error) {
	wa, err := s.newWebAuthn(siteName)
	if err != nil {
		return nil, nil, err
	}
	waUser, _, err := s.loadWebAuthnUser(ctx, user)
	if err != nil {
		return nil, nil, err
	}
	return wa.BeginRegistration(waUser)
}

// FinishPasskeyRegistration verifies the WebAuthn attestation response and stores the new Passkey credential.
func (s *MFAService) FinishPasskeyRegistration(ctx context.Context, user *db.User, siteName, name string, sessData *webauthn.SessionData, r *http.Request) ([]string, error) {
	wa, err := s.newWebAuthn(siteName)
	if err != nil {
		return nil, err
	}
	waUser, _, err := s.loadWebAuthnUser(ctx, user)
	if err != nil {
		return nil, err
	}
	cred, err := wa.FinishRegistration(waUser, *sessData, r)
	if err != nil {
		return nil, fmt.Errorf("service: passkey registration failed: %w", err)
	}
	credID := base64.RawURLEncoding.EncodeToString(cred.ID)
	transports := make([]string, 0, len(cred.Transport))
	for _, tr := range cred.Transport {
		transports = append(transports, string(tr))
	}
	factorName := strings.TrimSpace(name)
	if factorName == "" {
		factorName = "Passkey"
	}
	if _, err := s.queries.CreateUserMFAFactor(ctx, db.CreateUserMFAFactorParams{
		ID:           id.NextIDString(),
		UserID:       user.ID,
		FactorType:   MFAFactorWebAuthn,
		Name:         factorName,
		SecretEnc:    "",
		CredentialID: &credID,
		PublicKey:    cred.PublicKey,
		SignCount:    int64(cred.Authenticator.SignCount),
		Transports:   transports,
		Verified:     true,
	}); err != nil {
		return nil, fmt.Errorf("service: save passkey credential: %w", err)
	}
	return s.maybeIssueInitialBackupCodes(ctx, user.ID)
}

// BeginPasskeyLogin generates WebAuthn assertion options for the user's registered Passkeys.
func (s *MFAService) BeginPasskeyLogin(ctx context.Context, user *db.User, siteName string) (*protocol.CredentialAssertion, *webauthn.SessionData, error) {
	wa, err := s.newWebAuthn(siteName)
	if err != nil {
		return nil, nil, err
	}
	waUser, _, err := s.loadWebAuthnUser(ctx, user)
	if err != nil {
		return nil, nil, err
	}
	if len(waUser.creds) == 0 {
		return nil, nil, ErrNotFound
	}
	return wa.BeginLogin(waUser)
}

// FinishPasskeyLogin verifies the WebAuthn assertion response and updates sign count and last-used timestamp.
func (s *MFAService) FinishPasskeyLogin(ctx context.Context, user *db.User, siteName string, sessData *webauthn.SessionData, r *http.Request) error {
	wa, err := s.newWebAuthn(siteName)
	if err != nil {
		return err
	}
	waUser, factorByCred, err := s.loadWebAuthnUser(ctx, user)
	if err != nil {
		return err
	}
	cred, err := wa.FinishLogin(waUser, *sessData, r)
	if err != nil {
		return ErrInvalidMFACode
	}
	credID := base64.RawURLEncoding.EncodeToString(cred.ID)
	if factorID, ok := factorByCred[credID]; ok {
		_ = s.queries.UpdateUserMFAFactorUsage(ctx, db.UpdateUserMFAFactorUsageParams{
			ID:        factorID,
			SignCount: int64(cred.Authenticator.SignCount),
		})
	}
	return nil
}

// IsTrustedDevice verifies that rawToken matches a valid, non-expired trusted device record owned by userID.
func (s *MFAService) IsTrustedDevice(ctx context.Context, userID, rawToken, ip string) bool {
	tok := strings.TrimSpace(rawToken)
	if userID == "" || tok == "" {
		return false
	}
	hash := hashTrustedToken(tok)
	row, err := s.queries.GetTrustedDeviceByTokenHash(ctx, hash)
	if err != nil {
		return false
	}
	if row.UserID != userID {
		return false
	}
	_ = s.queries.TouchTrustedDevice(ctx, db.TouchTrustedDeviceParams{
		ID:        row.ID,
		IpAddress: ip,
	})
	return true
}

// CreateTrustedDevice creates a random trusted-device token, stores its SHA-256 hash, and returns the raw cookie token.
func (s *MFAService) CreateTrustedDevice(ctx context.Context, userID, userAgent, ip string, ttlDays int) (string, error) {
	if ttlDays < 1 {
		ttlDays = 30
	}
	raw, err := crypto.RandomToken(32)
	if err != nil {
		return "", fmt.Errorf("service: generate trusted device token: %w", err)
	}
	expiresAt := time.Now().UTC().Add(time.Duration(ttlDays) * 24 * time.Hour)
	if _, err := s.queries.CreateTrustedDevice(ctx, db.CreateTrustedDeviceParams{
		ID:         id.NextIDString(),
		UserID:     userID,
		TokenHash:  hashTrustedToken(raw),
		DeviceName: summarizeDeviceName(userAgent),
		UserAgent:  truncateString(userAgent, 512),
		IpAddress:  ip,
		ExpiresAt:  expiresAt,
	}); err != nil {
		return "", fmt.Errorf("service: save trusted device: %w", err)
	}
	return raw, nil
}

// ListTrustedDevices returns all active trusted devices for userID.
func (s *MFAService) ListTrustedDevices(ctx context.Context, userID string) ([]TrustedDeviceView, error) {
	rows, err := s.queries.ListTrustedDevicesByUserID(ctx, userID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return []TrustedDeviceView{}, nil
		}
		return nil, fmt.Errorf("service: list trusted devices: %w", err)
	}
	out := make([]TrustedDeviceView, 0, len(rows))
	for _, r := range rows {
		out = append(out, TrustedDeviceView{
			ID:         r.ID,
			UserID:     r.UserID,
			DeviceName: r.DeviceName,
			UserAgent:  r.UserAgent,
			IPAddress:  r.IpAddress,
			LastUsedAt: r.LastUsedAt,
			ExpiresAt:  r.ExpiresAt,
			CreatedAt:  r.CreatedAt,
		})
	}
	return out, nil
}

// RevokeTrustedDevice removes a single trusted device record owned by userID.
func (s *MFAService) RevokeTrustedDevice(ctx context.Context, userID, deviceID string) error {
	n, err := s.queries.DeleteTrustedDevice(ctx, db.DeleteTrustedDeviceParams{
		ID:     deviceID,
		UserID: userID,
	})
	if err != nil {
		return fmt.Errorf("service: delete trusted device: %w", err)
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

// RevokeAllTrustedDevices deletes all trusted devices for userID.
func (s *MFAService) RevokeAllTrustedDevices(ctx context.Context, userID string) error {
	return s.queries.DeleteAllTrustedDevicesForUser(ctx, userID)
}

func normalizeBackupCode(raw string) string {
	cleaned := strings.ToUpper(strings.ReplaceAll(strings.ReplaceAll(strings.TrimSpace(raw), "-", ""), " ", ""))
	if len(cleaned) != 10 {
		return ""
	}
	return cleaned[:5] + "-" + cleaned[5:]
}

func hashBackupCode(userID, normalized string) string {
	sum := sha256.Sum256([]byte("backup:" + userID + ":" + normalizeBackupCode(normalized)))
	return hex.EncodeToString(sum[:])
}

func hashTrustedToken(raw string) string {
	sum := sha256.Sum256([]byte("trusted:" + strings.TrimSpace(raw)))
	return hex.EncodeToString(sum[:])
}

func summarizeDeviceName(ua string) string {
	lower := strings.ToLower(ua)
	browser := "Browser"
	switch {
	case strings.Contains(lower, "edg/"):
		browser = "Edge"
	case strings.Contains(lower, "chrome/"):
		browser = "Chrome"
	case strings.Contains(lower, "firefox/"):
		browser = "Firefox"
	case strings.Contains(lower, "safari/"):
		browser = "Safari"
	}
	osName := "Device"
	switch {
	case strings.Contains(lower, "iphone"):
		osName = "iPhone"
	case strings.Contains(lower, "ipad"):
		osName = "iPad"
	case strings.Contains(lower, "android"):
		osName = "Android"
	case strings.Contains(lower, "mac os") || strings.Contains(lower, "macintosh"):
		osName = "macOS"
	case strings.Contains(lower, "windows"):
		osName = "Windows"
	case strings.Contains(lower, "linux"):
		osName = "Linux"
	}
	return browser + " · " + osName
}
