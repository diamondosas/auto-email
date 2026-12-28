package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"

	"auto-email/internal/app"
	"auto-email/internal/config"
	"auto-email/internal/guiapp"
	"auto-email/internal/mailer"
	"auto-email/internal/profile"
	"auto-email/internal/recipients"
	"auto-email/internal/template"

	"github.com/go-gui-org/go-gui/gui"
	"github.com/go-gui-org/go-gui/gui/backend"
	"github.com/go-gui-org/go-gui/gui/backend/soft"
)

type cliFlags struct {
	guiMode      bool
	cliMode      bool
	jsonOut      bool
	listProfiles bool
	envFile      string
	profileRef   string
	saveProfile  string
	recipients   string
	template     string
	subject      string
	dryRun       bool
	screenshot   string
	tab          string
	light        bool
	visited      map[string]bool
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	var f cliFlags
	flag.BoolVar(&f.guiMode, "gui", false, "launch desktop GUI (default when no CLI flags are provided)")
	flag.BoolVar(&f.cliMode, "cli", false, "run in headless CLI mode (ideal for scripts and AI agents)")
	flag.BoolVar(&f.jsonOut, "json", false, "emit structured JSON output in CLI mode")
	flag.BoolVar(&f.listProfiles, "list-profiles", false, "list saved JSON templates and exit")
	flag.StringVar(&f.envFile, "env", ".env", "path to .env configuration file")
	flag.StringVar(&f.profileRef, "profile", "", "load a saved JSON template by name or file path")
	flag.StringVar(&f.saveProfile, "save-profile", "", "write the resolved settings to a JSON template file")
	flag.StringVar(&f.recipients, "recipients", "", "override RECIPIENTS_FILE path")
	flag.StringVar(&f.template, "template", "", "override TEMPLATE_FILE path")
	flag.StringVar(&f.subject, "subject", "", "override EMAIL_SUBJECT")
	flag.BoolVar(&f.dryRun, "dry-run", false, "render emails without sending via SMTP")
	flag.StringVar(&f.screenshot, "screenshot", "", "render the GUI to a PNG file and exit")
	flag.StringVar(&f.tab, "tab", guiapp.TabCompose, "initial GUI tab: compose, recipients, smtp, or templates")
	flag.BoolVar(&f.light, "light", false, "start GUI in light theme")
	flag.Parse()

	f.visited = make(map[string]bool)
	flag.Visit(func(fl *flag.Flag) {
		f.visited[fl.Name] = true
	})

	store, _ := profile.DefaultStore()

	if f.screenshot != "" {
		return renderScreenshot(f, store)
	}

	if f.listProfiles {
		return runListProfiles(store, f.jsonOut)
	}

	if shouldRunCLI(f) {
		return runCLI(f, store)
	}

	return runGUI(f, store)
}

func shouldRunCLI(f cliFlags) bool {
	if f.guiMode {
		return false
	}
	if f.cliMode || f.jsonOut || f.listProfiles || f.saveProfile != "" || f.dryRun {
		return true
	}
	for _, name := range []string{"env", "profile", "recipients", "template", "subject", "dry-run"} {
		if f.visited[name] {
			return true
		}
	}
	return false
}

func runGUI(f cliFlags, store *profile.Store) error {
	cfg, _ := config.Load(f.envFile)
	a := guiapp.NewApp(guiapp.Options{
		Store:       store,
		InitialCfg:  cfg,
		ProfilePath: f.profileRef,
		InitialTab:  f.tab,
		ForceLight:  f.light,
	})
	w := gui.NewWindow(guiapp.NewWindowCfg(a))
	backend.Run(w)
	return nil
}

func renderScreenshot(f cliFlags, store *profile.Store) error {
	cfg, _ := config.Load(f.envFile)
	a := guiapp.NewApp(guiapp.Options{
		Store:       store,
		InitialCfg:  cfg,
		InitialTab:  f.tab,
		ForceLight:  f.light,
		OfflineMode: true,
	})
	w := gui.NewWindow(guiapp.NewWindowCfg(a))
	out := filepath.Clean(f.screenshot)
	if dir := filepath.Dir(out); dir != "." {
		if err := os.MkdirAll(dir, 0o750); err != nil {
			return err
		}
	}
	if err := soft.RenderToPNG(w, 2, out); err != nil {
		return fmt.Errorf("render screenshot: %w", err)
	}
	fmt.Printf("wrote %s\n", out)
	return nil
}

func runListProfiles(store *profile.Store, asJSON bool) error {
	var list []profile.Entry
	if store != nil {
		var err error
		list, err = store.List()
		if err != nil {
			return err
		}
	}
	if asJSON {
		type jsonEntry struct {
			Name     string `json:"name"`
			Path     string `json:"path"`
			Provider string `json:"provider,omitempty"`
			Subject  string `json:"subject"`
			DryRun   bool   `json:"dry_run"`
		}
		out := make([]jsonEntry, 0, len(list))
		for _, e := range list {
			out = append(out, jsonEntry{
				Name:     e.Profile.Name,
				Path:     e.Path,
				Provider: e.Profile.Provider,
				Subject:  e.Profile.Subject,
				DryRun:   e.Profile.DryRun,
			})
		}
		return writeJSON(os.Stdout, map[string]any{
			"profiles_dir": storeDir(store),
			"count":        len(out),
			"profiles":     out,
		})
	}

	if len(list) == 0 {
		fmt.Printf("No saved profiles found in %s\n", storeDir(store))
		return nil
	}
	for _, e := range list {
		fmt.Printf("%s\t%s\n", e.Profile.Name, e.Path)
	}
	return nil
}

func runCLI(f cliFlags, store *profile.Store) error {
	cfg, err := config.Load(f.envFile)
	if err != nil {
		return emitCLIError(f.jsonOut, err)
	}

	var loadedProfile *profile.Profile
	if f.profileRef != "" {
		p, _, err := store.LoadByNameOrPath(f.profileRef)
		if err != nil {
			return emitCLIError(f.jsonOut, err)
		}
		cfg = p.ApplyToConfig(cfg)
		loadedProfile = &p
	}

	if f.visited["recipients"] {
		cfg.RecipientsFile = f.recipients
	}
	if f.visited["template"] {
		cfg.TemplateFile = f.template
	}
	if f.visited["subject"] {
		cfg.Subject = f.subject
	}
	if f.visited["dry-run"] {
		cfg.DryRun = f.dryRun
	}

	if f.saveProfile != "" {
		snap := profile.FromConfig(strings.TrimSuffix(filepath.Base(f.saveProfile), filepath.Ext(f.saveProfile)), cfg)
		if loadedProfile != nil {
			snap.Provider = loadedProfile.Provider
			snap.SMTPPassEnv = loadedProfile.SMTPPassEnv
			if !f.visited["template"] && loadedProfile.BodyTemplate != "" {
				snap.BodyTemplate = loadedProfile.BodyTemplate
				snap.IsHTML = loadedProfile.IsHTML
			}
			if !f.visited["recipients"] && loadedProfile.RecipientsRaw != "" {
				snap.RecipientsRaw = loadedProfile.RecipientsRaw
			}
		}
		if err := profile.SaveFile(f.saveProfile, snap); err != nil {
			return emitCLIError(f.jsonOut, err)
		}
	}

	// Build renderer (prefer inline body_template from JSON profile when not overridden by -template).
	var renderer *template.Renderer
	if loadedProfile != nil && !f.visited["template"] && loadedProfile.BodyTemplate != "" {
		renderer, err = template.NewRendererFromString(loadedProfile.BodyTemplate, cfg.Subject, loadedProfile.IsHTML)
	} else {
		if cfg.TemplateFile == "" {
			return emitCLIError(f.jsonOut, fmt.Errorf("template file path or inline body_template is required"))
		}
		renderer, err = template.NewRenderer(cfg.TemplateFile, cfg.Subject)
	}
	if err != nil {
		return emitCLIError(f.jsonOut, err)
	}

	// Load recipients (prefer inline recipients_raw from JSON profile when not overridden by -recipients).
	var recList []recipients.Recipient
	if loadedProfile != nil && !f.visited["recipients"] && loadedProfile.RecipientsRaw != "" {
		recList, err = recipients.Parse(loadedProfile.RecipientsRaw)
	} else {
		if cfg.RecipientsFile == "" {
			return emitCLIError(f.jsonOut, fmt.Errorf("recipients file path or inline recipients_raw is required"))
		}
		recList, err = recipients.Load(cfg.RecipientsFile)
	}
	if err != nil {
		return emitCLIError(f.jsonOut, err)
	}

	if strings.TrimSpace(cfg.Subject) == "" {
		return emitCLIError(f.jsonOut, fmt.Errorf("email subject is required"))
	}
	if !cfg.DryRun {
		if cfg.SMTPHost == "" {
			return emitCLIError(f.jsonOut, fmt.Errorf("SMTP_HOST is required when not running in dry-run mode"))
		}
		if cfg.SMTPFrom == "" {
			return emitCLIError(f.jsonOut, fmt.Errorf("SMTP_FROM is required when not running in dry-run mode"))
		}
	}

	var sender mailer.Sender
	if !cfg.DryRun {
		sender, err = mailer.NewSMTPMailer(cfg)
		if err != nil {
			return emitCLIError(f.jsonOut, err)
		}
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	var out io.Writer = os.Stdout
	if f.jsonOut {
		out = nil
	}

	runner := app.NewRunner(cfg, sender, renderer, out)
	rep, runErr := runner.RunRecipients(ctx, recList, nil)

	if f.jsonOut {
		status := "ok"
		errMsg := ""
		if runErr != nil {
			status = "error"
			errMsg = runErr.Error()
		}
		_ = writeJSON(os.Stdout, map[string]any{
			"status":  status,
			"error":   errMsg,
			"dry_run": rep.DryRun,
			"total":   rep.Total,
			"sent":    rep.Sent,
			"failed":  rep.Failed,
			"results": rep.Results,
		})
	}
	return runErr
}

func emitCLIError(asJSON bool, err error) error {
	if asJSON {
		_ = writeJSON(os.Stdout, map[string]any{
			"status": "error",
			"error":  err.Error(),
		})
	}
	return err
}

func writeJSON(w io.Writer, v any) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}

func storeDir(store *profile.Store) string {
	if store == nil {
		return ""
	}
	return store.ProfilesDir()
}
