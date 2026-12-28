package guiapp

import (
	"context"
	_ "embed"
	"errors"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"time"

	"auto-email/internal/app"
	"auto-email/internal/config"
	"auto-email/internal/mailer"
	"auto-email/internal/profile"
	"auto-email/internal/providers"
	"auto-email/internal/recipients"
	"auto-email/internal/template"

	"github.com/go-gui-org/go-gui/gui"
	"github.com/go-gui-org/go-gui/gui/appinfo"
)

//go:embed appinfo.toml
var manifest []byte

// Info is the embedded app identity used for OS keyring and settings persistence.
var Info = appinfo.MustParse(manifest)

const (
	secretKeySMTPPass = "smtp-password"

	TabCompose    = "compose"
	TabRecipients = "recipients"
	TabSMTP       = "smtp"
	TabTemplates  = "templates"
)

const sampleRecipients = `email,name,company
alice@example.com,Alice,Example Corp
bob@example.com,Bob,Acme Labs`

const sampleBody = `Hi {{if .Name}}{{.Name}}{{else}}there{{end}},

This is a message sent to {{.Email}}.
{{with index .Vars "company"}}Organization: {{.}}
{{end}}
Best regards,
Auto-Email`

// Settings holds lightweight UI preferences stored via gui.SaveSettings.
type Settings struct {
	Dark             bool `json:"dark"`
	RememberPassword bool `json:"remember_password"`
}

// App holds all GUI state for a single window. Mutated exclusively on the main thread.
type App struct {
	Store    *profile.Store
	Settings Settings

	ActiveTab string
	IsDark    bool

	// Form fields persisted as JSON templates / last session.
	ProfileName    string
	ProviderID     string
	SMTPHost       string
	SMTPPort       string
	SMTPUser       string
	SMTPPass       string
	SMTPFrom       string
	SMTPPassEnv    string
	TLSPolicy      string
	Subject        string
	Body           string
	TemplateFile   string
	IsHTML         bool
	RecipientsRaw  string
	RecipientsFile string
	DryRun         bool

	// Transient UI state.
	ShowPassword   bool
	KeyringStatus  string
	KeyringAvail   bool
	LoadedFrom     string
	LastSavedLabel string
	SavedProfiles  []profile.Entry

	// Derived validation & live preview state.
	ParsedRecipients []recipients.Recipient
	RecipientsErr    string
	DetectedVars     []string
	PreviewIndex     int
	PreviewSubject   string
	PreviewBody      string
	PreviewErr       string

	// SMTP test connection state.
	TestingSMTP bool
	SMTPTestOK  bool
	SMTPTestMsg string
	SMTPTestTip string

	// Batch run state.
	Sending      bool
	SendDone     int
	SendTotal    int
	SendSent     int
	SendFailed   int
	SendLogs     []app.Result
	SendErr      string
	LastReport   *app.Report
	cancelSendFn context.CancelFunc

	// Screenshot/test hook: skips OS keyring and disk writes when true.
	OfflineMode bool
}

// Options configures initial window startup state.
type Options struct {
	Store       *profile.Store
	InitialCfg  config.Config
	ProfilePath string
	InitialTab  string
	ForceLight  bool
	OfflineMode bool
}

// NewApp constructs a populated App state ready for NewWindowCfg.
func NewApp(opts Options) *App {
	store := opts.Store
	if store == nil && !opts.OfflineMode {
		store, _ = profile.DefaultStore()
	}

	tab := opts.InitialTab
	if tab == "" {
		tab = TabCompose
	}

	a := &App{
		Store: store,
		Settings: Settings{
			Dark:             !opts.ForceLight,
			RememberPassword: true,
		},
		ActiveTab:      tab,
		IsDark:         !opts.ForceLight,
		ProfileName:    "My Campaign",
		ProviderID:     "gmail",
		SMTPHost:       "smtp.gmail.com",
		SMTPPort:       "587",
		TLSPolicy:      "mandatory",
		Subject:        "Hello{{if .Name}}, {{.Name}}{{end}}!",
		Body:           sampleBody,
		RecipientsRaw:  sampleRecipients,
		DryRun:         true,
		KeyringAvail:   true,
		OfflineMode:    opts.OfflineMode,
		SMTPPassEnv:    "SMTP_PASS",
		LastSavedLabel: "Ready",
	}

	// Seed from initial config / .env if present.
	cfg := opts.InitialCfg
	if cfg.SMTPHost != "" {
		a.SMTPHost = cfg.SMTPHost
		a.ProviderID = providers.Detect(cfg.SMTPHost).ID
	}
	if cfg.SMTPPort > 0 {
		a.SMTPPort = strconv.Itoa(cfg.SMTPPort)
	}
	if cfg.SMTPUser != "" {
		a.SMTPUser = cfg.SMTPUser
	}
	if cfg.SMTPPass != "" {
		a.SMTPPass = cfg.SMTPPass
	}
	if cfg.SMTPFrom != "" {
		a.SMTPFrom = cfg.SMTPFrom
	}
	if cfg.TLSPolicy != "" {
		a.TLSPolicy = cfg.TLSPolicy
	}
	if cfg.Subject != "" {
		a.Subject = cfg.Subject
	}
	if cfg.RecipientsFile != "" {
		a.RecipientsFile = cfg.RecipientsFile
		if data, err := os.ReadFile(cfg.RecipientsFile); err == nil {
			a.RecipientsRaw = string(data)
		}
	}
	if cfg.TemplateFile != "" {
		a.TemplateFile = cfg.TemplateFile
		if data, err := os.ReadFile(cfg.TemplateFile); err == nil {
			a.Body = string(data)
			ext := strings.ToLower(filepath.Ext(cfg.TemplateFile))
			a.IsHTML = ext == ".html" || ext == ".htm"
		}
	}

	// Restore an explicit profile or the auto-saved last session.
	if !opts.OfflineMode {
		if opts.ProfilePath != "" {
			if p, path, err := store.LoadByNameOrPath(opts.ProfilePath); err == nil {
				a.ApplyProfile(p, path)
			}
		} else if store != nil {
			if p, ok, err := store.LoadSession(); err == nil && ok {
				a.ApplyProfile(p, store.SessionPath())
				a.LastSavedLabel = "Restored from last session"
			}
		}
		a.ReloadProfiles()
	}

	a.Recompute()
	return a
}

// NewWindowCfg builds the go-gui WindowCfg with auto-save on close and OS keyring loading.
func NewWindowCfg(a *App) gui.WindowCfg {
	return gui.WindowCfg{
		AppInfo:   Info,
		State:     a,
		Title:     "Auto-Email — Batch Mailer",
		Width:     1080,
		Height:    720,
		MinWidth:  860,
		MinHeight: 580,
		OnInit: func(w *gui.Window) {
			appState := gui.State[App](w)
			if !appState.OfflineMode {
				_ = gui.LoadSettings(w, &appState.Settings)
				appState.IsDark = appState.Settings.Dark
				appState.loadPasswordAsync(w)
			}
			applyTheme(w, appState.IsDark)
			appState.Recompute()
			w.SetView(mainView)
		},
		OnCloseRequest: func(w *gui.Window) {
			appState := gui.State[App](w)
			if appState.cancelSendFn != nil {
				appState.cancelSendFn()
			}
			if !appState.OfflineMode {
				_ = appState.SaveSession()
				_ = gui.SaveSettings(w, appState.Settings)
				appState.savePasswordSyncOnClose(w)
			}
			w.Close()
		},
	}
}

// ToProfile captures the current form fields into a JSON-serializable Profile.
// SMTPPass is intentionally excluded from JSON templates for security.
func (a *App) ToProfile(name string) profile.Profile {
	port, err := strconv.Atoi(strings.TrimSpace(a.SMTPPort))
	if err != nil || port < 1 || port > 65535 {
		port = 587
	}
	if strings.TrimSpace(name) == "" {
		name = strings.TrimSpace(a.ProfileName)
	}
	return profile.Profile{
		Version:        profile.CurrentVersion,
		Name:           name,
		Provider:       a.ProviderID,
		SMTPHost:       strings.TrimSpace(a.SMTPHost),
		SMTPPort:       port,
		SMTPUser:       strings.TrimSpace(a.SMTPUser),
		SMTPFrom:       strings.TrimSpace(a.SMTPFrom),
		SMTPPassEnv:    strings.TrimSpace(a.SMTPPassEnv),
		TLSPolicy:      strings.ToLower(strings.TrimSpace(a.TLSPolicy)),
		Subject:        a.Subject,
		BodyTemplate:   a.Body,
		TemplateFile:   strings.TrimSpace(a.TemplateFile),
		IsHTML:         a.IsHTML,
		RecipientsRaw:  a.RecipientsRaw,
		RecipientsFile: strings.TrimSpace(a.RecipientsFile),
		DryRun:         a.DryRun,
		UpdatedAt:      time.Now().UTC(),
	}
}

// ApplyProfile populates form fields from a saved Profile.
func (a *App) ApplyProfile(p profile.Profile, sourcePath string) {
	if p.Name != "" && p.Name != "Last Session" {
		a.ProfileName = p.Name
	}
	if p.SMTPHost != "" {
		a.SMTPHost = p.SMTPHost
	}
	if p.Provider != "" {
		a.ProviderID = p.Provider
	} else {
		a.ProviderID = providers.Detect(a.SMTPHost).ID
	}
	if p.SMTPPort > 0 {
		a.SMTPPort = strconv.Itoa(p.SMTPPort)
	}
	a.SMTPUser = p.SMTPUser
	a.SMTPFrom = p.SMTPFrom
	if p.SMTPPassEnv != "" {
		a.SMTPPassEnv = p.SMTPPassEnv
		if a.SMTPPass == "" {
			if envVal := os.Getenv(p.SMTPPassEnv); envVal != "" {
				a.SMTPPass = envVal
			}
		}
	}
	if p.TLSPolicy != "" {
		a.TLSPolicy = p.TLSPolicy
	}
	a.Subject = p.Subject
	a.IsHTML = p.IsHTML
	a.TemplateFile = p.TemplateFile
	if p.BodyTemplate != "" {
		a.Body = p.BodyTemplate
	} else if p.TemplateFile != "" {
		if data, err := os.ReadFile(p.TemplateFile); err == nil {
			a.Body = string(data)
		}
	}
	a.RecipientsFile = p.RecipientsFile
	if p.RecipientsRaw != "" {
		a.RecipientsRaw = p.RecipientsRaw
	} else if p.RecipientsFile != "" {
		if data, err := os.ReadFile(p.RecipientsFile); err == nil {
			a.RecipientsRaw = string(data)
		}
	}
	a.DryRun = p.DryRun
	a.LoadedFrom = sourcePath
	a.PreviewIndex = 0
	a.Recompute()
}

// SaveSession persists the current form state to last_session.json.
func (a *App) SaveSession() error {
	if a.Store == nil || a.OfflineMode {
		return nil
	}
	if err := a.Store.SaveSession(a.ToProfile(a.ProfileName)); err != nil {
		return err
	}
	a.LastSavedLabel = "Auto-saved " + time.Now().Format("15:04")
	return nil
}

// ReloadProfiles refreshes the saved named templates list from disk.
func (a *App) ReloadProfiles() {
	if a.Store == nil {
		a.SavedProfiles = nil
		return
	}
	entries, err := a.Store.List()
	if err != nil {
		return
	}
	a.SavedProfiles = entries
}

// SelectProvider applies an SMTP provider preset (host, port, TLS policy).
func (a *App) SelectProvider(id string) {
	p := providers.ByID(id)
	a.ProviderID = p.ID
	if p.Host != "" {
		a.SMTPHost = p.Host
	}
	if p.Port > 0 {
		a.SMTPPort = strconv.Itoa(p.Port)
	}
	if p.TLSPolicy != "" {
		a.TLSPolicy = p.TLSPolicy
	}
	a.SMTPTestMsg = ""
	a.SMTPTestTip = ""
	a.SMTPTestOK = false
}

// BuildConfig builds a runtime config.Config from the current form values.
func (a *App) BuildConfig() (config.Config, error) {
	port, err := strconv.Atoi(strings.TrimSpace(a.SMTPPort))
	if err != nil || port < 1 || port > 65535 {
		return config.Config{}, fmt.Errorf("invalid port %q (must be 1–65535)", a.SMTPPort)
	}
	from := strings.TrimSpace(a.SMTPFrom)
	if from == "" {
		from = strings.TrimSpace(a.SMTPUser)
	}
	pass := a.SMTPPass
	if pass == "" && strings.TrimSpace(a.SMTPPassEnv) != "" {
		pass = os.Getenv(strings.TrimSpace(a.SMTPPassEnv))
	}
	return config.Config{
		SMTPHost:       strings.TrimSpace(a.SMTPHost),
		SMTPPort:       port,
		SMTPUser:       strings.TrimSpace(a.SMTPUser),
		SMTPPass:       mailer.SanitizePassword(a.SMTPHost, pass),
		SMTPFrom:       from,
		TLSPolicy:      strings.ToLower(strings.TrimSpace(a.TLSPolicy)),
		RecipientsFile: strings.TrimSpace(a.RecipientsFile),
		TemplateFile:   strings.TrimSpace(a.TemplateFile),
		Subject:        a.Subject,
		DryRun:         a.DryRun,
	}, nil
}

// IsSMTPReady returns true when host, valid port, and sender address are configured.
func (a *App) IsSMTPReady() bool {
	if strings.TrimSpace(a.SMTPHost) == "" {
		return false
	}
	port, err := strconv.Atoi(strings.TrimSpace(a.SMTPPort))
	if err != nil || port < 1 || port > 65535 {
		return false
	}
	from := strings.TrimSpace(a.SMTPFrom)
	if from == "" {
		from = strings.TrimSpace(a.SMTPUser)
	}
	return from != ""
}

// Recompute parses recipients, detects template variables, and renders the live preview.
func (a *App) Recompute() {
	recs, err := recipients.Parse(a.RecipientsRaw)
	if err != nil {
		a.ParsedRecipients = nil
		a.RecipientsErr = err.Error()
		a.DetectedVars = []string{"{{.Name}}", "{{.Email}}"}
		a.PreviewIndex = 0
	} else {
		a.ParsedRecipients = recs
		a.RecipientsErr = ""
		if a.PreviewIndex >= len(recs) {
			a.PreviewIndex = len(recs) - 1
		}
		if a.PreviewIndex < 0 {
			a.PreviewIndex = 0
		}
		a.DetectedVars = detectVars(recs)
	}

	if strings.TrimSpace(a.Subject) == "" {
		a.PreviewErr = "Subject is required."
		a.PreviewSubject = ""
		a.PreviewBody = ""
		return
	}

	renderer, err := template.NewRendererFromString(a.Body, a.Subject, a.IsHTML)
	if err != nil {
		a.PreviewErr = err.Error()
		a.PreviewSubject = ""
		a.PreviewBody = ""
		return
	}

	sample := recipients.Recipient{
		Email: "alice@example.com",
		Name:  "Alice",
		Vars:  map[string]string{"email": "alice@example.com", "name": "Alice", "company": "Example Corp"},
	}
	if len(a.ParsedRecipients) > 0 {
		sample = a.ParsedRecipients[a.PreviewIndex]
	}

	rendered, err := renderer.Render(sample)
	if err != nil {
		a.PreviewErr = err.Error()
		a.PreviewSubject = ""
		a.PreviewBody = ""
		return
	}

	a.PreviewErr = ""
	a.PreviewSubject = rendered.Subject
	a.PreviewBody = rendered.Body
}

func detectVars(recs []recipients.Recipient) []string {
	seen := map[string]bool{
		"email": true,
		"name":  true,
	}
	var extras []string
	for _, r := range recs {
		for k := range r.Vars {
			if k == "" || seen[k] {
				continue
			}
			seen[k] = true
			extras = append(extras, k)
		}
	}
	sort.Strings(extras)
	out := []string{"{{.Name}}", "{{.Email}}"}
	for _, k := range extras {
		out = append(out, fmt.Sprintf("{{index .Vars %q}}", k))
	}
	return out
}

// ActiveCLICommand builds a ready-to-copy CLI invocation for scripts and AI agents.
func (a *App) ActiveCLICommand() string {
	profileRef := a.LoadedFrom
	if a.Store != nil && strings.TrimSpace(a.ProfileName) != "" {
		if path := a.Store.ProfilePath(a.ProfileName); fileExists(path) {
			profileRef = path
		}
	}
	if profileRef == "" && a.Store != nil {
		profileRef = a.Store.SessionPath()
	}

	var parts []string
	parts = append(parts, "auto-email", "-cli")
	if profileRef != "" {
		parts = append(parts, "-profile", shellQuote(profileRef))
	}
	if a.DryRun {
		parts = append(parts, "-dry-run")
	}
	parts = append(parts, "-json")
	return strings.Join(parts, " ")
}

func shellQuote(s string) string {
	if !strings.ContainsAny(s, " \t'\"$&|;()<>") {
		return s
	}
	return "'" + strings.ReplaceAll(s, "'", "'\\''") + "'"
}

func fileExists(path string) bool {
	st, err := os.Stat(path)
	return err == nil && !st.IsDir()
}

func (a *App) loadPasswordAsync(w *gui.Window) {
	if !a.Settings.RememberPassword {
		a.KeyringStatus = "Password saving disabled"
		return
	}
	go func() {
		pw, err := gui.LoadSecret(w, secretKeySMTPPass)
		w.QueueCommand(func(win *gui.Window) {
			st := gui.State[App](win)
			switch {
			case err == nil:
				if st.SMTPPass == "" {
					st.SMTPPass = string(pw)
				}
				clear(pw)
				st.KeyringAvail = true
				st.KeyringStatus = "Loaded from OS Keyring"
			case errors.Is(err, gui.ErrSecretNotFound):
				st.KeyringAvail = true
				st.KeyringStatus = "Stored securely in OS Keyring when saved"
			case errors.Is(err, gui.ErrSecretsUnsupported):
				st.KeyringAvail = false
				st.KeyringStatus = "OS Keyring unavailable — use SMTP_PASS env var"
			default:
				st.KeyringStatus = "Keyring: " + err.Error()
			}
		})
	}()
}

func (a *App) savePasswordAsync(w *gui.Window) {
	if a.OfflineMode {
		return
	}
	remember := a.Settings.RememberPassword
	pw := []byte(mailer.SanitizePassword(a.SMTPHost, a.SMTPPass))
	go func() {
		defer clear(pw)
		var status string
		var avail = true
		var err error
		if !remember || len(pw) == 0 {
			err = gui.DeleteSecret(w, secretKeySMTPPass)
			if errors.Is(err, gui.ErrSecretsUnsupported) {
				avail = false
				status = "OS Keyring unavailable — use SMTP_PASS env var"
			} else if err == nil {
				status = "No password stored in OS Keyring"
			}
		} else {
			err = gui.SaveSecret(w, secretKeySMTPPass, pw)
			switch {
			case err == nil:
				status = "Saved securely in OS Keyring"
			case errors.Is(err, gui.ErrSecretsUnsupported):
				avail = false
				status = "OS Keyring unavailable — use SMTP_PASS env var"
			default:
				status = "Keyring: " + err.Error()
			}
		}
		if status != "" {
			w.QueueCommand(func(win *gui.Window) {
				st := gui.State[App](win)
				st.KeyringAvail = avail
				st.KeyringStatus = status
			})
		}
	}()
}

func (a *App) savePasswordSyncOnClose(w *gui.Window) {
	if !a.Settings.RememberPassword || a.SMTPPass == "" {
		return
	}
	pw := []byte(mailer.SanitizePassword(a.SMTPHost, a.SMTPPass))
	defer clear(pw)
	_ = gui.SaveSecret(w, secretKeySMTPPass, pw)
}

func (a *App) startSMTPTest(w *gui.Window) {
	if a.TestingSMTP {
		return
	}
	cfg, err := a.BuildConfig()
	if err != nil {
		a.SMTPTestOK = false
		a.SMTPTestMsg = err.Error()
		a.SMTPTestTip = ""
		return
	}
	if cfg.SMTPHost == "" {
		a.SMTPTestOK = false
		a.SMTPTestMsg = "SMTP host is required."
		a.SMTPTestTip = ""
		return
	}

	_ = a.SaveSession()
	a.savePasswordAsync(w)
	a.TestingSMTP = true
	a.SMTPTestMsg = "Connecting to " + cfg.SMTPHost + "..."
	a.SMTPTestTip = ""
	a.SMTPTestOK = false

	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()

		m, err := mailer.NewSMTPMailer(cfg)
		if err == nil {
			err = m.TestConnection(ctx)
		}

		w.QueueCommand(func(win *gui.Window) {
			st := gui.State[App](win)
			st.TestingSMTP = false
			if err != nil {
				st.SMTPTestOK = false
				st.SMTPTestMsg = err.Error()
				st.SMTPTestTip = mailer.ExplainSMTPError(err)
				win.Toast(gui.ToastCfg{
					Title:    "SMTP connection failed",
					Body:     firstLine(err.Error()),
					Severity: gui.ToastError,
				})
				return
			}
			st.SMTPTestOK = true
			st.SMTPTestMsg = fmt.Sprintf("Connected & ready (%s:%d)", cfg.SMTPHost, cfg.SMTPPort)
			st.SMTPTestTip = ""
			win.Toast(gui.ToastCfg{
				Title:    "SMTP verified",
				Body:     fmt.Sprintf("Authenticated with %s:%d", cfg.SMTPHost, cfg.SMTPPort),
				Severity: gui.ToastSuccess,
			})
		})
	}()
}

func (a *App) startBatchRun(w *gui.Window) {
	if a.Sending {
		return
	}
	a.Recompute()
	if len(a.ParsedRecipients) == 0 {
		w.Toast(gui.ToastCfg{
			Title:    "No valid recipients",
			Body:     a.RecipientsErr,
			Severity: gui.ToastWarning,
		})
		a.ActiveTab = TabRecipients
		return
	}
	if a.PreviewErr != "" {
		w.Toast(gui.ToastCfg{
			Title:    "Fix template first",
			Body:     a.PreviewErr,
			Severity: gui.ToastWarning,
		})
		a.ActiveTab = TabCompose
		return
	}

	cfg, err := a.BuildConfig()
	if err != nil {
		w.Toast(gui.ToastCfg{Title: "Invalid configuration", Body: err.Error(), Severity: gui.ToastError})
		a.ActiveTab = TabSMTP
		return
	}
	if !cfg.DryRun && (cfg.SMTPHost == "" || cfg.SMTPFrom == "") {
		w.Toast(gui.ToastCfg{
			Title:    "SMTP setup needed",
			Body:     "Configure your SMTP host and sender address (or enable Dry Run).",
			Severity: gui.ToastWarning,
		})
		a.ActiveTab = TabSMTP
		return
	}

	renderer, err := template.NewRendererFromString(a.Body, a.Subject, a.IsHTML)
	if err != nil {
		w.Toast(gui.ToastCfg{Title: "Template error", Body: err.Error(), Severity: gui.ToastError})
		return
	}

	var sender mailer.Sender
	if !cfg.DryRun {
		m, err := mailer.NewSMTPMailer(cfg)
		if err != nil {
			w.Toast(gui.ToastCfg{Title: "SMTP error", Body: err.Error(), Severity: gui.ToastError})
			return
		}
		sender = m
	}

	_ = a.SaveSession()
	if !cfg.DryRun {
		a.savePasswordAsync(w)
	}

	recs := append([]recipients.Recipient(nil), a.ParsedRecipients...)
	ctx, cancel := context.WithCancel(context.Background())

	a.Sending = true
	a.SendDone = 0
	a.SendTotal = len(recs)
	a.SendSent = 0
	a.SendFailed = 0
	a.SendLogs = nil
	a.SendErr = ""
	a.LastReport = nil
	a.cancelSendFn = cancel

	go func() {
		runner := app.NewRunner(cfg, sender, renderer, nil)
		rep, runErr := runner.RunRecipients(ctx, recs, func(res app.Result) {
			w.QueueCommand(func(win *gui.Window) {
				st := gui.State[App](win)
				st.SendDone = res.Index
				if res.Status == "failed" {
					st.SendFailed++
				} else {
					st.SendSent++
				}
				st.SendLogs = append(st.SendLogs, res)
			})
		})

		w.QueueCommand(func(win *gui.Window) {
			st := gui.State[App](win)
			st.Sending = false
			st.cancelSendFn = nil
			st.LastReport = &rep
			if runErr != nil {
				st.SendErr = runErr.Error()
				win.Toast(gui.ToastCfg{
					Title:    "Batch finished with errors",
					Body:     fmt.Sprintf("%d sent, %d failed of %d", rep.Sent, rep.Failed, rep.Total),
					Severity: gui.ToastError,
				})
				return
			}
			label := "Emails sent"
			if cfg.DryRun {
				label = "Dry run complete"
			}
			win.Toast(gui.ToastCfg{
				Title:    label,
				Body:     fmt.Sprintf("%d of %d processed cleanly.", rep.Sent, rep.Total),
				Severity: gui.ToastSuccess,
			})
		})
	}()
}

func firstLine(s string) string {
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		s = s[:i]
	}
	if len(s) > 120 {
		return s[:117] + "..."
	}
	return s
}

func openURL(raw string) error {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil {
		return err
	}
	scheme := strings.ToLower(u.Scheme)
	if scheme != "http" && scheme != "https" {
		return fmt.Errorf("unsupported link scheme: %q", u.Scheme)
	}
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("open", u.String())
	case "linux":
		cmd = exec.Command("xdg-open", u.String())
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", u.String())
	default:
		return fmt.Errorf("cannot open browser on %s", runtime.GOOS)
	}
	return cmd.Start()
}
