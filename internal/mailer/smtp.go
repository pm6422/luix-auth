// Package mailer provides SMTP email delivery and rendering for the 8 email template usage types (aligned with Logto).
// Security:
//   - HTML template variables are escaped via html.EscapeString to prevent XSS in email bodies;
//   - All email headers (From, To, Reply-To, Subject) forbid CR/LF characters to prevent SMTP header injection;
//   - Minimum TLS version is enforced to TLS 1.2.
package mailer

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"html"
	"mime"
	"net"
	"net/smtp"
	"regexp"
	"strings"
	"time"
)

// Supported email template usage identifiers (aligned with Logto v1.47.0).
const (
	UsageSignIn                 = "SignIn"
	UsageRegister               = "Register"
	UsageForgotPassword         = "ForgotPassword"
	UsageOrganizationInvitation = "OrganizationInvitation"
	UsageGeneric                = "Generic"
	UsageBindNewIdentifier      = "BindNewIdentifier"
	UsageMfaVerification        = "MfaVerification"
	UsageBindMfa                = "BindMfa"
)

var (
	// ErrInvalidConfig indicates an incomplete SMTP configuration or invalid port.
	ErrInvalidConfig = errors.New("mailer: invalid SMTP configuration")
	// ErrHeaderInjection indicates that an email header contains forbidden CR/LF characters.
	ErrHeaderInjection = errors.New("mailer: header contains forbidden CR/LF characters")
	// ErrTemplateNotFound indicates no matching email template was found.
	ErrTemplateNotFound = errors.New("mailer: email template not found")

	placeholderRe = regexp.MustCompile(`\{\{\s*([a-zA-Z0-9_]+)\s*\}\}`)
)

// EmailTemplate defines the content for a single email template type.
type EmailTemplate struct {
	UsageType   string `json:"usageType"`
	ContentType string `json:"contentType"`
	Subject     string `json:"subject"`
	Content     string `json:"content"`
}

// SMTPConfig stores connector SMTP settings and custom templates (AES-256-GCM encrypted in the database).
type SMTPConfig struct {
	Host      string          `json:"host"`
	Port      int             `json:"port"`
	Username  string          `json:"username"`
	Password  string          `json:"password"`
	FromEmail string          `json:"fromEmail"`
	FromName  string          `json:"fromName"`
	ReplyTo   string          `json:"replyTo"`
	Secure    bool            `json:"secure"`
	Templates []EmailTemplate `json:"templates,omitempty"`
}

// DefaultTemplates returns the default English HTML email templates for all 8 usage types.
func DefaultTemplates(siteName string) []EmailTemplate {
	if strings.TrimSpace(siteName) == "" {
		siteName = "Luix Passport"
	}
	return []EmailTemplate{
		{
			UsageType:   UsageSignIn,
			ContentType: "text/html",
			Subject:     fmt.Sprintf("[%s] Sign-in verification code", siteName),
			Content:     fmt.Sprintf(`<p>Hello,</p><p>You are signing in to <strong>%s</strong>. Your verification code is: <strong style="font-size:20px;letter-spacing:2px;">{{code}}</strong>.</p><p>This code expires in 10 minutes. If you did not request this, you can safely ignore this email.</p>`, html.EscapeString(siteName)),
		},
		{
			UsageType:   UsageRegister,
			ContentType: "text/html",
			Subject:     fmt.Sprintf("[%s] Registration verification code", siteName),
			Content:     fmt.Sprintf(`<p>Hello,</p><p>Welcome to <strong>%s</strong>. Your email verification code is: <strong style="font-size:20px;letter-spacing:2px;">{{code}}</strong>.</p><p>This code expires in 10 minutes. If you did not request this, you can safely ignore this email.</p>`, html.EscapeString(siteName)),
		},
		{
			UsageType:   UsageForgotPassword,
			ContentType: "text/html",
			Subject:     fmt.Sprintf("[%s] Password reset code", siteName),
			Content:     fmt.Sprintf(`<p>Hello,</p><p>You are resetting your password for <strong>%s</strong>. Your verification code is: <strong style="font-size:20px;letter-spacing:2px;">{{code}}</strong>.</p><p>This code expires in 10 minutes. If you did not request this, please review your account security immediately.</p>`, html.EscapeString(siteName)),
		},
		{
			UsageType:   UsageOrganizationInvitation,
			ContentType: "text/html",
			Subject:     fmt.Sprintf("[%s] Organization invitation", siteName),
			Content:     fmt.Sprintf(`<p>Hello,</p><p>You have been invited to join the organization <strong>{{organizationName}}</strong> on <strong>%s</strong>.</p><p><a href="{{link}}">Click here to accept the invitation</a></p>`, html.EscapeString(siteName)),
		},
		{
			UsageType:   UsageGeneric,
			ContentType: "text/html",
			Subject:     fmt.Sprintf("[%s] Test and notification email", siteName),
			Content:     fmt.Sprintf(`<p>Hello,</p><p>This is a notification email from <strong>%s</strong>. Your verification/reference code is: <strong>{{code}}</strong>.</p>`, html.EscapeString(siteName)),
		},
		{
			UsageType:   UsageBindNewIdentifier,
			ContentType: "text/html",
			Subject:     fmt.Sprintf("[%s] Verify new email address", siteName),
			Content:     fmt.Sprintf(`<p>Hello,</p><p>You are binding a new email address to your <strong>%s</strong> account. Your verification code is: <strong style="font-size:20px;letter-spacing:2px;">{{code}}</strong>.</p>`, html.EscapeString(siteName)),
		},
		{
			UsageType:   UsageMfaVerification,
			ContentType: "text/html",
			Subject:     fmt.Sprintf("[%s] Multi-factor verification code", siteName),
			Content:     fmt.Sprintf(`<p>Hello,</p><p>Your multi-factor sign-in verification code for <strong>%s</strong> is: <strong style="font-size:20px;letter-spacing:2px;">{{code}}</strong>.</p>`, html.EscapeString(siteName)),
		},
		{
			UsageType:   UsageBindMfa,
			ContentType: "text/html",
			Subject:     fmt.Sprintf("[%s] Bind multi-factor authentication", siteName),
			Content:     fmt.Sprintf(`<p>Hello,</p><p>You are adding a multi-factor authentication method to your <strong>%s</strong> account. Your verification code is: <strong style="font-size:20px;letter-spacing:2px;">{{code}}</strong>.</p>`, html.EscapeString(siteName)),
		},
	}
}

// FindTemplate looks up a custom template matching usage first, falling back to the built-in default template.
func FindTemplate(cfg SMTPConfig, usage string) (EmailTemplate, error) {
	target := strings.TrimSpace(usage)
	for _, tpl := range cfg.Templates {
		if strings.EqualFold(strings.TrimSpace(tpl.UsageType), target) {
			return normalizeTemplate(tpl), nil
		}
	}
	for _, tpl := range DefaultTemplates("Luix Passport") {
		if strings.EqualFold(tpl.UsageType, target) {
			return tpl, nil
		}
	}
	return EmailTemplate{}, fmt.Errorf("%w: %s", ErrTemplateNotFound, target)
}

// RenderTemplate renders the email subject and body.
// Security:
//   - Escapes all substituted variables with html.EscapeString when contentType is text/html to prevent XSS;
//   - Returns ErrHeaderInjection if the rendered subject contains \r or \n.
func RenderTemplate(tpl EmailTemplate, vars map[string]string) (subject, body string, err error) {
	tpl = normalizeTemplate(tpl)
	subject = placeholderRe.ReplaceAllStringFunc(tpl.Subject, func(m string) string {
		key := placeholderRe.FindStringSubmatch(m)[1]
		if v, ok := vars[key]; ok {
			return v
		}
		return m
	})
	if err := validateHeaderValue("subject", subject); err != nil {
		return "", "", err
	}

	isHTML := strings.HasPrefix(strings.ToLower(tpl.ContentType), "text/html")
	body = placeholderRe.ReplaceAllStringFunc(tpl.Content, func(m string) string {
		key := placeholderRe.FindStringSubmatch(m)[1]
		v, ok := vars[key]
		if !ok {
			return m
		}
		if isHTML {
			return html.EscapeString(v)
		}
		return v
	})
	return subject, body, nil
}

// Send delivers the template email for usageType using the configured SMTP server.
// Supports implicit TLS (Secure=true, e.g. port 465) and STARTTLS (Secure=false, e.g. port 587).
func Send(ctx context.Context, cfg SMTPConfig, toEmail, usageType string, vars map[string]string) error {
	if err := validateSMTPConfig(cfg); err != nil {
		return err
	}
	toEmail = strings.TrimSpace(toEmail)
	if toEmail == "" {
		return fmt.Errorf("%w: recipient email is required", ErrInvalidConfig)
	}
	if err := validateHeaderValue("to", toEmail); err != nil {
		return err
	}

	tpl, err := FindTemplate(cfg, usageType)
	if err != nil {
		return err
	}
	subject, body, err := RenderTemplate(tpl, vars)
	if err != nil {
		return err
	}

	msg := buildMessage(cfg, toEmail, tpl.ContentType, subject, body)
	addr := net.JoinHostPort(strings.TrimSpace(cfg.Host), fmt.Sprintf("%d", cfg.Port))
	tlsCfg := &tls.Config{
		MinVersion: tls.VersionTLS12,
		ServerName: strings.TrimSpace(cfg.Host),
	}

	conn, err := dialSMTP(ctx, addr, cfg.Secure, tlsCfg)
	if err != nil {
		return fmt.Errorf("mailer: dial SMTP %s: %w", addr, err)
	}
	defer func() { _ = conn.Close() }()

	if deadline, ok := ctx.Deadline(); ok {
		_ = conn.SetDeadline(deadline)
	}

	client, err := smtp.NewClient(conn, strings.TrimSpace(cfg.Host))
	if err != nil {
		return fmt.Errorf("mailer: init SMTP client: %w", err)
	}
	defer func() { _ = client.Quit() }()

	if !cfg.Secure {
		if ok, _ := client.Extension("STARTTLS"); ok {
			if err := client.StartTLS(tlsCfg); err != nil {
				return fmt.Errorf("mailer: STARTTLS failed: %w", err)
			}
		}
	}

	if strings.TrimSpace(cfg.Username) != "" {
		auth := smtp.PlainAuth("", cfg.Username, cfg.Password, strings.TrimSpace(cfg.Host))
		if err := client.Auth(auth); err != nil {
			return fmt.Errorf("mailer: SMTP auth failed: %w", err)
		}
	}

	if err := client.Mail(strings.TrimSpace(cfg.FromEmail)); err != nil {
		return fmt.Errorf("mailer: MAIL FROM failed: %w", err)
	}
	if err := client.Rcpt(toEmail); err != nil {
		return fmt.Errorf("mailer: RCPT TO failed: %w", err)
	}
	wc, err := client.Data()
	if err != nil {
		return fmt.Errorf("mailer: DATA command failed: %w", err)
	}
	if _, err := wc.Write(msg); err != nil {
		_ = wc.Close()
		return fmt.Errorf("mailer: write message body: %w", err)
	}
	if err := wc.Close(); err != nil {
		return fmt.Errorf("mailer: finalize message body: %w", err)
	}
	return nil
}

// SendTest sends a test email using the Generic template so the admin console can verify SMTP connectivity.
func SendTest(ctx context.Context, cfg SMTPConfig, toEmail string) error {
	return Send(ctx, cfg, toEmail, UsageGeneric, map[string]string{
		"code": "123456",
	})
}

func dialSMTP(ctx context.Context, addr string, implicitTLS bool, tlsCfg *tls.Config) (net.Conn, error) {
	dialer := &net.Dialer{Timeout: 10 * time.Second}
	if implicitTLS {
		td := &tls.Dialer{NetDialer: dialer, Config: tlsCfg}
		return td.DialContext(ctx, "tcp", addr)
	}
	return dialer.DialContext(ctx, "tcp", addr)
}

func validateSMTPConfig(cfg SMTPConfig) error {
	if strings.TrimSpace(cfg.Host) == "" {
		return fmt.Errorf("%w: host is required", ErrInvalidConfig)
	}
	if cfg.Port < 1 || cfg.Port > 65535 {
		return fmt.Errorf("%w: port must be between 1 and 65535", ErrInvalidConfig)
	}
	if strings.TrimSpace(cfg.FromEmail) == "" {
		return fmt.Errorf("%w: fromEmail is required", ErrInvalidConfig)
	}
	for name, val := range map[string]string{
		"fromEmail": cfg.FromEmail,
		"fromName":  cfg.FromName,
		"replyTo":   cfg.ReplyTo,
	} {
		if err := validateHeaderValue(name, val); err != nil {
			return err
		}
	}
	return nil
}

func validateHeaderValue(name, val string) error {
	if strings.ContainsAny(val, "\r\n") {
		return fmt.Errorf("%w: %s", ErrHeaderInjection, name)
	}
	return nil
}

func normalizeTemplate(tpl EmailTemplate) EmailTemplate {
	if strings.TrimSpace(tpl.ContentType) == "" {
		tpl.ContentType = "text/html"
	}
	return tpl
}

func buildMessage(cfg SMTPConfig, toEmail, contentType, subject, body string) []byte {
	from := strings.TrimSpace(cfg.FromEmail)
	if name := strings.TrimSpace(cfg.FromName); name != "" {
		from = fmt.Sprintf("%s <%s>", mime.QEncoding.Encode("utf-8", name), from)
	}
	var b strings.Builder
	b.WriteString("From: " + from + "\r\n")
	b.WriteString("To: " + toEmail + "\r\n")
	if replyTo := strings.TrimSpace(cfg.ReplyTo); replyTo != "" {
		b.WriteString("Reply-To: " + replyTo + "\r\n")
	}
	b.WriteString("Subject: " + mime.QEncoding.Encode("utf-8", subject) + "\r\n")
	b.WriteString("Date: " + time.Now().UTC().Format(time.RFC1123Z) + "\r\n")
	b.WriteString("MIME-Version: 1.0\r\n")
	b.WriteString(fmt.Sprintf("Content-Type: %s; charset=UTF-8\r\n", contentType))
	b.WriteString("\r\n")
	b.WriteString(body)
	return []byte(b.String())
}
