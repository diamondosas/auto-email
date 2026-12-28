package config

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// Config holds SMTP and runtime settings for a batch email run.
type Config struct {
	SMTPHost       string
	SMTPPort       int
	SMTPUser       string
	SMTPPass       string
	SMTPFrom       string
	TLSPolicy      string
	RecipientsFile string
	TemplateFile   string
	Subject        string
	DryRun         bool
}

// Load reads an optional .env file and populates Config from environment variables.
func Load(envPath string) (Config, error) {
	if envPath != "" {
		if err := loadDotEnv(envPath); err != nil && !errors.Is(err, os.ErrNotExist) {
			return Config{}, fmt.Errorf("load env file %q: %w", envPath, err)
		}
	}

	port, err := parsePort(envOrDefault("SMTP_PORT", "587"))
	if err != nil {
		return Config{}, err
	}

	return Config{
		SMTPHost:       strings.TrimSpace(os.Getenv("SMTP_HOST")),
		SMTPPort:       port,
		SMTPUser:       strings.TrimSpace(os.Getenv("SMTP_USER")),
		SMTPPass:       os.Getenv("SMTP_PASS"),
		SMTPFrom:       strings.TrimSpace(os.Getenv("SMTP_FROM")),
		TLSPolicy:      strings.ToLower(envOrDefault("SMTP_TLS", "mandatory")),
		RecipientsFile: envOrDefault("RECIPIENTS_FILE", "email.txt"),
		TemplateFile:   envOrDefault("TEMPLATE_FILE", "templates/email.txt"),
		Subject:        envOrDefault("EMAIL_SUBJECT", "Hello from Auto-Email"),
	}, nil
}

// Validate checks that required fields are present for the selected run mode.
func (c Config) Validate() error {
	if c.RecipientsFile == "" {
		return errors.New("recipients file path is required")
	}
	if c.TemplateFile == "" {
		return errors.New("template file path is required")
	}
	if strings.TrimSpace(c.Subject) == "" {
		return errors.New("email subject is required")
	}
	if c.DryRun {
		return nil
	}
	if c.SMTPHost == "" {
		return errors.New("SMTP_HOST is required when not running in dry-run mode")
	}
	if c.SMTPFrom == "" {
		return errors.New("SMTP_FROM is required when not running in dry-run mode")
	}
	return nil
}

func envOrDefault(key, fallback string) string {
	if val := strings.TrimSpace(os.Getenv(key)); val != "" {
		return val
	}
	return fallback
}

func parsePort(raw string) (int, error) {
	port, err := strconv.Atoi(strings.TrimSpace(raw))
	if err != nil || port < 1 || port > 65535 {
		return 0, fmt.Errorf("invalid SMTP_PORT %q: must be between 1 and 65535", raw)
	}
	return port, nil
}

func loadDotEnv(path string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, val, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		val = strings.TrimSpace(val)
		val = trimQuotes(val)
		if key == "" {
			continue
		}
		// Preserve variables already set in the process environment.
		if _, exists := os.LookupEnv(key); !exists {
			_ = os.Setenv(key, val)
		}
	}
	return scanner.Err()
}

func trimQuotes(s string) string {
	if len(s) >= 2 {
		if (s[0] == '"' && s[len(s)-1] == '"') || (s[0] == '\'' && s[len(s)-1] == '\'') {
			return s[1 : len(s)-1]
		}
	}
	return s
}
