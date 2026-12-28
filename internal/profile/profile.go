package profile

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"auto-email/internal/config"
)

const (
	// CurrentVersion is the JSON schema version written for saved templates.
	CurrentVersion = 1

	appDirName      = "auto-email"
	profilesDirName = "profiles"
	sessionFileName = "last_session.json"
)

// Profile represents a saved JSON template containing form info, SMTP settings
// (without plaintext passwords by default), email content, and recipients.
type Profile struct {
	Version        int       `json:"version"`
	Name           string    `json:"name"`
	Provider       string    `json:"provider,omitempty"`
	SMTPHost       string    `json:"smtp_host,omitempty"`
	SMTPPort       int       `json:"smtp_port,omitempty"`
	SMTPUser       string    `json:"smtp_user,omitempty"`
	SMTPFrom       string    `json:"smtp_from,omitempty"`
	SMTPPassEnv    string    `json:"smtp_pass_env,omitempty"`
	TLSPolicy      string    `json:"tls_policy,omitempty"`
	Subject        string    `json:"subject"`
	BodyTemplate   string    `json:"body_template,omitempty"`
	TemplateFile   string    `json:"template_file,omitempty"`
	IsHTML         bool      `json:"is_html,omitempty"`
	RecipientsRaw  string    `json:"recipients_raw,omitempty"`
	RecipientsFile string    `json:"recipients_file,omitempty"`
	DryRun         bool      `json:"dry_run"`
	UpdatedAt      time.Time `json:"updated_at"`
}

// Entry pairs a loaded Profile with its path on disk.
type Entry struct {
	Path    string
	Profile Profile
}

// Store persists auto-saved session state and named JSON templates.
type Store struct {
	baseDir string
}

// DefaultStore returns a Store rooted at os.UserConfigDir()/auto-email.
func DefaultStore() (*Store, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return nil, fmt.Errorf("locate config directory: %w", err)
	}
	return NewStore(filepath.Join(dir, appDirName)), nil
}

// NewStore creates a Store rooted at baseDir.
func NewStore(baseDir string) *Store {
	return &Store{baseDir: baseDir}
}

// BaseDir returns the root directory used by this store.
func (s *Store) BaseDir() string {
	return s.baseDir
}

// SessionPath returns the path to the auto-saved last session JSON file.
func (s *Store) SessionPath() string {
	return filepath.Join(s.baseDir, sessionFileName)
}

// ProfilesDir returns the directory containing named JSON templates.
func (s *Store) ProfilesDir() string {
	return filepath.Join(s.baseDir, profilesDirName)
}

// LoadSession reads the last auto-saved form session. Returns (Profile{}, false, nil) if none exists yet.
func (s *Store) LoadSession() (Profile, bool, error) {
	p, err := LoadFile(s.SessionPath())
	if errors.Is(err, os.ErrNotExist) {
		return Profile{}, false, nil
	}
	if err != nil {
		return Profile{}, false, err
	}
	return p, true, nil
}

// SaveSession atomically persists the current form state so it can be restored on next launch.
func (s *Store) SaveSession(p Profile) error {
	p.Version = CurrentVersion
	if strings.TrimSpace(p.Name) == "" {
		p.Name = "Last Session"
	}
	p.UpdatedAt = time.Now().UTC()
	return SaveFile(s.SessionPath(), p)
}

// ProfilePath returns the canonical disk path for a named template.
func (s *Store) ProfilePath(name string) string {
	return filepath.Join(s.ProfilesDir(), slugify(name)+".json")
}

// SaveNamed saves a named JSON template into ProfilesDir and returns its path.
func (s *Store) SaveNamed(p Profile) (string, error) {
	name := strings.TrimSpace(p.Name)
	if name == "" {
		return "", errors.New("template name is required")
	}
	p.Name = name
	p.Version = CurrentVersion
	p.UpdatedAt = time.Now().UTC()
	path := s.ProfilePath(name)
	if err := SaveFile(path, p); err != nil {
		return "", err
	}
	return path, nil
}

// Delete removes a saved JSON template by name or file path.
func (s *Store) Delete(nameOrPath string) error {
	path := nameOrPath
	if !filepath.IsAbs(path) && !strings.ContainsRune(path, filepath.Separator) {
		path = s.ProfilePath(nameOrPath)
	}
	if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}

// List returns all saved named JSON templates sorted newest first.
func (s *Store) List() ([]Entry, error) {
	entries, err := os.ReadDir(s.ProfilesDir())
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read profiles directory: %w", err)
	}

	var out []Entry
	for _, de := range entries {
		if de.IsDir() || !strings.HasSuffix(strings.ToLower(de.Name()), ".json") {
			continue
		}
		path := filepath.Join(s.ProfilesDir(), de.Name())
		p, err := LoadFile(path)
		if err != nil {
			continue
		}
		if strings.TrimSpace(p.Name) == "" {
			p.Name = strings.TrimSuffix(de.Name(), filepath.Ext(de.Name()))
		}
		out = append(out, Entry{Path: path, Profile: p})
	}

	sort.Slice(out, func(i, j int) bool {
		if !out[i].Profile.UpdatedAt.Equal(out[j].Profile.UpdatedAt) {
			return out[i].Profile.UpdatedAt.After(out[j].Profile.UpdatedAt)
		}
		return strings.ToLower(out[i].Profile.Name) < strings.ToLower(out[j].Profile.Name)
	})
	return out, nil
}

// LoadByNameOrPath resolves a direct file path, or looks up a named template in ProfilesDir.
func (s *Store) LoadByNameOrPath(nameOrPath string) (Profile, string, error) {
	trimmed := strings.TrimSpace(nameOrPath)
	if trimmed == "" {
		return Profile{}, "", errors.New("profile name or path is required")
	}

	if _, err := os.Stat(trimmed); err == nil {
		p, err := LoadFile(trimmed)
		return p, trimmed, err
	}

	if s != nil {
		candidate := s.ProfilePath(trimmed)
		if _, err := os.Stat(candidate); err == nil {
			p, err := LoadFile(candidate)
			return p, candidate, err
		}
		list, err := s.List()
		if err == nil {
			for _, e := range list {
				if strings.EqualFold(e.Profile.Name, trimmed) {
					return e.Profile, e.Path, nil
				}
			}
		}
	}

	return Profile{}, "", fmt.Errorf("profile %q not found", nameOrPath)
}

// LoadFile reads and validates a Profile JSON file.
func LoadFile(path string) (Profile, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Profile{}, err
	}
	var p Profile
	if err := json.Unmarshal(data, &p); err != nil {
		return Profile{}, fmt.Errorf("parse profile %q: %w", path, err)
	}
	if p.SMTPPort == 0 {
		p.SMTPPort = 587
	}
	if p.TLSPolicy == "" {
		p.TLSPolicy = "mandatory"
	}
	if p.Version == 0 {
		p.Version = CurrentVersion
	}
	return p, nil
}

// SaveFile writes a Profile JSON file atomically with restrictive permissions.
func SaveFile(path string, p Profile) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return fmt.Errorf("create directory for %q: %w", path, err)
	}
	if p.Version == 0 {
		p.Version = CurrentVersion
	}
	if p.UpdatedAt.IsZero() {
		p.UpdatedAt = time.Now().UTC()
	}

	data, err := json.MarshalIndent(p, "", "  ")
	if err != nil {
		return fmt.Errorf("encode profile: %w", err)
	}
	data = append(data, '\n')

	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return fmt.Errorf("write temp profile %q: %w", tmp, err)
	}
	if err := os.Rename(tmp, path); err != nil {
		_ = os.Remove(tmp)
		return fmt.Errorf("commit profile %q: %w", path, err)
	}
	return nil
}

// ApplyToConfig overlays non-empty profile fields onto base Config.
// Passwords are never stored inside Profile JSON; if SMTPPassEnv is set, it is read from the environment.
func (p Profile) ApplyToConfig(base config.Config) config.Config {
	cfg := base
	if p.SMTPHost != "" {
		cfg.SMTPHost = strings.TrimSpace(p.SMTPHost)
	}
	if p.SMTPPort > 0 {
		cfg.SMTPPort = p.SMTPPort
	}
	if p.SMTPUser != "" {
		cfg.SMTPUser = strings.TrimSpace(p.SMTPUser)
	}
	if p.SMTPFrom != "" {
		cfg.SMTPFrom = strings.TrimSpace(p.SMTPFrom)
	}
	if p.SMTPPassEnv != "" {
		if val := os.Getenv(p.SMTPPassEnv); val != "" {
			cfg.SMTPPass = val
		}
	}
	if p.TLSPolicy != "" {
		cfg.TLSPolicy = strings.ToLower(strings.TrimSpace(p.TLSPolicy))
	}
	if p.Subject != "" {
		cfg.Subject = p.Subject
	}
	if p.TemplateFile != "" {
		cfg.TemplateFile = p.TemplateFile
	}
	if p.RecipientsFile != "" {
		cfg.RecipientsFile = p.RecipientsFile
	}
	cfg.DryRun = p.DryRun
	return cfg
}

// FromConfig creates a Profile snapshot from a Config value (excluding SMTPPass).
func FromConfig(name string, cfg config.Config) Profile {
	return Profile{
		Version:        CurrentVersion,
		Name:           name,
		SMTPHost:       cfg.SMTPHost,
		SMTPPort:       cfg.SMTPPort,
		SMTPUser:       cfg.SMTPUser,
		SMTPFrom:       cfg.SMTPFrom,
		TLSPolicy:      cfg.TLSPolicy,
		Subject:        cfg.Subject,
		TemplateFile:   cfg.TemplateFile,
		RecipientsFile: cfg.RecipientsFile,
		DryRun:         cfg.DryRun,
		UpdatedAt:      time.Now().UTC(),
	}
}

var nonSlug = regexp.MustCompile(`[^a-z0-9]+`)

func slugify(name string) string {
	s := strings.ToLower(strings.TrimSpace(name))
	s = nonSlug.ReplaceAllString(s, "-")
	s = strings.Trim(s, "-")
	if s == "" {
		return "template"
	}
	return s
}
