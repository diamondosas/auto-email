package mailer

import (
	"context"
	"fmt"
	"strings"

	"auto-email/internal/config"
	"github.com/wneessen/go-mail"
)

// Message represents a single outbound email.
type Message struct {
	From    string
	To      string
	Subject string
	Body    string
	IsHTML  bool
}

// Sender defines the transport contract for sending an email message.
type Sender interface {
	Send(ctx context.Context, msg Message) error
}

// SMTPMailer sends emails over SMTP using github.com/wneessen/go-mail.
type SMTPMailer struct {
	client *mail.Client
}

// SanitizePassword normalizes app passwords (e.g. Gmail displays 16-char codes with spaces).
func SanitizePassword(host, pass string) string {
	h := strings.ToLower(strings.TrimSpace(host))
	if strings.Contains(h, "gmail.") || strings.Contains(h, "googlemail.") {
		return strings.ReplaceAll(strings.TrimSpace(pass), " ", "")
	}
	return pass
}

// NewSMTPMailer initializes a go-mail SMTP client from configuration.
func NewSMTPMailer(cfg config.Config) (*SMTPMailer, error) {
	opts := []mail.Option{
		mail.WithPort(cfg.SMTPPort),
		mail.WithTLSPolicy(resolveTLSPolicy(cfg.TLSPolicy)),
	}

	if cfg.SMTPUser != "" {
		opts = append(opts,
			mail.WithSMTPAuth(mail.SMTPAuthAutoDiscover),
			mail.WithUsername(cfg.SMTPUser),
			mail.WithPassword(SanitizePassword(cfg.SMTPHost, cfg.SMTPPass)),
		)
	}

	client, err := mail.NewClient(cfg.SMTPHost, opts...)
	if err != nil {
		return nil, fmt.Errorf("create smtp client: %w", err)
	}

	return &SMTPMailer{client: client}, nil
}

// TestConnection dials the SMTP server, negotiates TLS, and authenticates without sending mail.
func (m *SMTPMailer) TestConnection(ctx context.Context) error {
	if err := m.client.DialWithContext(ctx); err != nil {
		return err
	}
	return m.client.Close()
}

// Send builds and delivers a single email message.
func (m *SMTPMailer) Send(ctx context.Context, msg Message) error {
	mimeMsg := mail.NewMsg()
	if err := mimeMsg.From(msg.From); err != nil {
		return fmt.Errorf("invalid from address %q: %w", msg.From, err)
	}
	if err := mimeMsg.To(msg.To); err != nil {
		return fmt.Errorf("invalid recipient address %q: %w", msg.To, err)
	}
	mimeMsg.Subject(msg.Subject)

	contentType := mail.TypeTextPlain
	if msg.IsHTML {
		contentType = mail.TypeTextHTML
	}
	mimeMsg.SetBodyString(contentType, msg.Body)

	if err := m.client.DialAndSendWithContext(ctx, mimeMsg); err != nil {
		return fmt.Errorf("send email to %s: %w", msg.To, err)
	}
	return nil
}

// ExplainSMTPError returns a friendly, actionable hint for common SMTP failures.
func ExplainSMTPError(err error) string {
	if err == nil {
		return ""
	}
	lower := strings.ToLower(err.Error())
	switch {
	case strings.Contains(lower, "535") || strings.Contains(lower, "badcredentials") || strings.Contains(lower, "username and password not accepted") || strings.Contains(lower, "authentication failed"):
		return "Authentication failed. Use an App Password (not your regular account password) and verify your username."
	case strings.Contains(lower, "534") || strings.Contains(lower, "application-specific"):
		return "Your provider requires an App Password for SMTP access. Click the App Password link above to create one."
	case strings.Contains(lower, "starttls") || strings.Contains(lower, "tls"):
		return "TLS negotiation failed. Try port 587 with 'mandatory' (STARTTLS) or check your provider's TLS setting."
	case strings.Contains(lower, "connection refused") || strings.Contains(lower, "no such host") || strings.Contains(lower, "i/o timeout"):
		return "Could not reach the SMTP server. Check the host, port, and your internet connection."
	default:
		return ""
	}
}

func resolveTLSPolicy(policy string) mail.TLSPolicy {
	switch strings.ToLower(strings.TrimSpace(policy)) {
	case "opportunistic":
		return mail.TLSOpportunistic
	case "none", "notls":
		return mail.NoTLS
	default:
		return mail.TLSMandatory
	}
}
