package guiapp

import (
	"testing"

	"auto-email/internal/profile"
	"auto-email/internal/providers"

	"github.com/go-gui-org/go-gui/gui"
)

func TestAllTabsCleanAudit(t *testing.T) {
	store := profile.NewStore(t.TempDir())
	tabs := []string{TabCompose, TabRecipients, TabSMTP, TabTemplates}
	for _, tab := range tabs {
		t.Run(tab, func(t *testing.T) {
			a := NewApp(Options{
				Store:       store,
				InitialTab:  tab,
				OfflineMode: true,
			})
			w := gui.NewTestWindow(t, NewWindowCfg(a))
			w.FrameFn()
			if findings := w.TestFindings(gui.DebugAll); len(findings) > 0 {
				t.Fatalf("tab %q debug findings: %v", tab, findings)
			}
		})
	}
}

func TestProviderPresetSelection(t *testing.T) {
	a := NewApp(Options{OfflineMode: true})
	a.SelectProvider("outlook")
	if a.SMTPHost != "smtp.office365.com" || a.SMTPPort != "587" {
		t.Fatalf("unexpected outlook settings: host=%q port=%q", a.SMTPHost, a.SMTPPort)
	}
	p := providers.ByID("outlook")
	if p.AppPasswordURL == "" {
		t.Fatalf("expected AppPasswordURL for outlook")
	}
	a.SelectProvider("gmail")
	if a.SMTPHost != "smtp.gmail.com" {
		t.Fatalf("unexpected gmail host: %q", a.SMTPHost)
	}
	if providers.ByID("gmail").AppPasswordURL != "https://myaccount.google.com/apppasswords" {
		t.Fatalf("unexpected gmail app password url")
	}
}

func TestSessionSavedOnCloseAndRestored(t *testing.T) {
	store := profile.NewStore(t.TempDir())
	a := NewApp(Options{Store: store})
	a.ProfileName = "Saved Campaign"
	a.Subject = "Welcome {{.Name}}"
	a.SMTPUser = "sender@gmail.com"
	a.SMTPFrom = "sender@gmail.com"

	cfg := NewWindowCfg(a)
	w := gui.NewTestWindow(t, cfg)
	w.FrameFn()

	cfg.OnCloseRequest(w)

	restored := NewApp(Options{Store: store})
	if restored.ProfileName != "Saved Campaign" {
		t.Fatalf("expected restored ProfileName 'Saved Campaign', got %q", restored.ProfileName)
	}
	if restored.Subject != "Welcome {{.Name}}" {
		t.Fatalf("expected restored Subject 'Welcome {{.Name}}', got %q", restored.Subject)
	}
	if restored.SMTPUser != "sender@gmail.com" {
		t.Fatalf("expected restored SMTPUser 'sender@gmail.com', got %q", restored.SMTPUser)
	}
}

func TestPreviewAndVariableDetection(t *testing.T) {
	a := NewApp(Options{OfflineMode: true})
	a.RecipientsRaw = "email,name,plan\njane@example.com,Jane,Pro\n"
	a.Subject = "Hi {{.Name}}"
	a.Body = "Plan: {{index .Vars \"plan\"}}"
	a.Recompute()

	if a.PreviewErr != "" {
		t.Fatalf("unexpected preview error: %s", a.PreviewErr)
	}
	if a.PreviewSubject != "Hi Jane" || a.PreviewBody != "Plan: Pro" {
		t.Fatalf("unexpected preview: subject=%q body=%q", a.PreviewSubject, a.PreviewBody)
	}
	foundPlan := false
	for _, v := range a.DetectedVars {
		if v == `{{index .Vars "plan"}}` {
			foundPlan = true
		}
	}
	if !foundPlan {
		t.Fatalf("expected plan variable in %v", a.DetectedVars)
	}
}
