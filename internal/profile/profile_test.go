package profile

import (
	"os"
	"path/filepath"
	"testing"

	"auto-email/internal/config"
)

func TestStoreSessionAndNamedProfiles(t *testing.T) {
	store := NewStore(t.TempDir())

	if _, ok, err := store.LoadSession(); err != nil || ok {
		t.Fatalf("expected empty session, got ok=%v err=%v", ok, err)
	}

	sess := Profile{
		Name:          "Launch Update",
		Provider:      "gmail",
		SMTPHost:      "smtp.gmail.com",
		SMTPPort:      587,
		SMTPUser:      "alice@gmail.com",
		SMTPFrom:      "alice@gmail.com",
		SMTPPassEnv:   "CUSTOM_SMTP_PASS",
		TLSPolicy:     "mandatory",
		Subject:       "Hi {{.Name}}",
		BodyTemplate:  "Hello {{.Name}}!",
		RecipientsRaw: "email,name\nbob@example.com,Bob\n",
		DryRun:        true,
	}

	if err := store.SaveSession(sess); err != nil {
		t.Fatalf("SaveSession: %v", err)
	}

	got, ok, err := store.LoadSession()
	if err != nil || !ok {
		t.Fatalf("LoadSession: ok=%v err=%v", ok, err)
	}
	if got.Subject != sess.Subject || got.SMTPHost != sess.SMTPHost || got.RecipientsRaw != sess.RecipientsRaw {
		t.Fatalf("session mismatch: %+v", got)
	}

	path, err := store.SaveNamed(sess)
	if err != nil {
		t.Fatalf("SaveNamed: %v", err)
	}
	if filepath.Ext(path) != ".json" {
		t.Fatalf("expected .json path, got %q", path)
	}

	list, err := store.List()
	if err != nil || len(list) != 1 {
		t.Fatalf("List: len=%d err=%v", len(list), err)
	}

	byName, _, err := store.LoadByNameOrPath("Launch Update")
	if err != nil || byName.Name != "Launch Update" {
		t.Fatalf("LoadByNameOrPath by name failed: %v", err)
	}
	byPath, _, err := store.LoadByNameOrPath(path)
	if err != nil || byPath.Name != "Launch Update" {
		t.Fatalf("LoadByNameOrPath by path failed: %v", err)
	}

	t.Setenv("CUSTOM_SMTP_PASS", "app-secret-123")
	merged := byName.ApplyToConfig(config.Config{SMTPPort: 25})
	if merged.SMTPPass != "app-secret-123" || merged.SMTPPort != 587 || merged.SMTPHost != "smtp.gmail.com" {
		t.Fatalf("ApplyToConfig mismatch: %+v", merged)
	}

	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}
	if string(raw) == "" {
		t.Fatalf("saved JSON file is empty")
	}

	if err := store.Delete(path); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	list, err = store.List()
	if err != nil || len(list) != 0 {
		t.Fatalf("expected empty list after delete, got %d err=%v", len(list), err)
	}
}
