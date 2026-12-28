package guiapp

import (
	"fmt"
	"path/filepath"
	"strings"

	"auto-email/internal/profile"
	"auto-email/internal/recipients"

	"github.com/go-gui-org/go-gui/gui"
)

func templatesView(w *gui.Window, a *App, theme gui.Theme) gui.View {
	cliCmd := a.ActiveCLICommand()

	var savedRows []gui.View
	if len(a.SavedProfiles) == 0 {
		savedRows = append(savedRows,
			gui.Column(gui.ContainerCfg{
				Sizing:     gui.FillFit,
				Padding:    theme.PaddingMedium,
				Color:      theme.Cfg.ColorInterior,
				SizeBorder: gui.NoBorder,
				Radius:     gui.RadiusSmall,
				Content: []gui.View{
					gui.Text(gui.TextCfg{
						Text:      "No saved templates yet. Give your current setup a name above and click Save Template — your last session is already auto-saved before closing.",
						TextStyle: theme.TextStyleSecondary,
						Mode:      gui.TextModeWrap,
					}),
				},
			}),
		)
	} else {
		for i, entry := range a.SavedProfiles {
			e := entry
			recCount := 0
			if recs, err := recipients.Parse(e.Profile.RecipientsRaw); err == nil {
				recCount = len(recs)
			}
			provLabel := e.Profile.Provider
			if provLabel == "" {
				provLabel = "custom"
			}
			modeTxt := "live"
			if e.Profile.DryRun {
				modeTxt = "dry-run"
			}
			meta := fmt.Sprintf("%s  ·  %d recipient(s)  ·  %s  ·  %s",
				provLabel, recCount, modeTxt, e.Profile.UpdatedAt.Local().Format("2006-01-02 15:04"))

			savedRows = append(savedRows,
				gui.Row(gui.ContainerCfg{
					Sizing:     gui.FillFit,
					Spacing:    gui.SpacingMedium,
					VAlign:     gui.VAlignMiddle,
					Padding:    theme.PaddingMedium,
					Color:      theme.Cfg.ColorInterior,
					SizeBorder: gui.NoBorder,
					Radius:     gui.RadiusSmall,
					Content: []gui.View{
						gui.Column(gui.ContainerCfg{
							Sizing:     gui.FillFit,
							Spacing:    gui.SpacingTight,
							Padding:    gui.NoPadding,
							SizeBorder: gui.NoBorder,
							Content: []gui.View{
								gui.Text(gui.TextCfg{Text: e.Profile.Name, TextStyle: theme.TextStyleBody.Bold()}),
								gui.Text(gui.TextCfg{Text: meta, TextStyle: theme.TextStyleCaption}),
							},
						}),
						gui.Row(gui.ContainerCfg{
							Sizing:     gui.FitFit,
							Spacing:    gui.SpacingSmall,
							Padding:    gui.NoPadding,
							SizeBorder: gui.NoBorder,
							Content: []gui.View{
								gui.Button(gui.ButtonCfg{
									ID:      fmt.Sprintf("tmpl-load-%d", i),
									Variant: gui.ButtonSecondary,
									Label:   "Load",
									OnClick: func(ctx gui.EventCtx) {
										st := gui.State[App](ctx.Window)
										st.ApplyProfile(e.Profile, e.Path)
										_ = st.SaveSession()
										ctx.Window.Toast(gui.ToastCfg{
											Title:    "Template loaded",
											Body:     e.Profile.Name,
											Severity: gui.ToastSuccess,
										})
										ctx.Consume()
									},
								}),
								gui.Button(gui.ButtonCfg{
									ID:      fmt.Sprintf("tmpl-copy-cli-%d", i),
									Variant: gui.ButtonGhost,
									Label:   "Copy CLI",
									OnClick: func(ctx gui.EventCtx) {
										cmd := fmt.Sprintf("auto-email -cli -profile %s -json", shellQuote(e.Path))
										if e.Profile.DryRun {
											cmd = fmt.Sprintf("auto-email -cli -profile %s -dry-run -json", shellQuote(e.Path))
										}
										ctx.Window.SetClipboard(cmd)
										ctx.Window.Toast(gui.ToastCfg{
											Title:    "CLI command copied",
											Body:     e.Profile.Name,
											Severity: gui.ToastSuccess,
										})
										ctx.Consume()
									},
								}),
								gui.Button(gui.ButtonCfg{
									ID:        fmt.Sprintf("tmpl-delete-%d", i),
									Variant:   gui.ButtonGhost,
									A11YCfg:   gui.A11YCfg{A11YLabel: "Delete " + e.Profile.Name},
									OnClick: func(ctx gui.EventCtx) {
										st := gui.State[App](ctx.Window)
										if st.Store != nil {
											_ = st.Store.Delete(e.Path)
											st.ReloadProfiles()
											ctx.Window.Toast(gui.ToastCfg{
												Title:    "Template deleted",
												Body:     e.Profile.Name,
												Severity: gui.ToastInfo,
											})
										}
										ctx.Consume()
									},
									Content: []gui.View{
										gui.Text(gui.TextCfg{Text: gui.IconTrash, TextStyle: theme.TextStyleIconSmall}),
									},
								}),
							},
						}),
					},
				}),
			)
		}
	}

	sessionLoc := "In memory (offline mode)"
	if a.Store != nil {
		sessionLoc = a.Store.SessionPath()
	}

	return gui.Column(gui.ContainerCfg{
		ID:         "templates-layout",
		Sizing:     gui.FillFit,
		Spacing:    gui.SpacingMedium,
		Padding:    gui.NoPadding,
		SizeBorder: gui.NoBorder,
		Content: []gui.View{
			card("templates-save-card", theme,
				sectionHeading("Saved JSON Templates", "Save your full form (subject, body, recipients, SMTP host/user/port) as reusable JSON files — no retyping ever.", theme),
				gui.Row(gui.ContainerCfg{
					Sizing:     gui.FillFit,
					Spacing:    gui.SpacingSmall,
					VAlign:     gui.VAlignBottom,
					Padding:    gui.NoPadding,
					SizeBorder: gui.NoBorder,
					Content: []gui.View{
						gui.Input(gui.InputCfg{
							ID:          "profile-name-input",
							Label:       "Template Name",
							Text:        a.ProfileName,
							Placeholder: "e.g. Weekly Newsletter",
							Sizing:      gui.FillFit,
							OnTextChanged: func(val string, ctx gui.EventCtx) {
								gui.State[App](ctx.Window).ProfileName = val
								ctx.Consume()
							},
						}),
						gui.Button(gui.ButtonCfg{
							ID:         "save-profile-btn",
							Variant:    gui.ButtonSecondary,
							Color:      theme.Cfg.ColorAccentSubtle,
							SizeBorder: gui.NoBorder,
							Label:      "Save Template",
							OnClick: func(ctx gui.EventCtx) {
								st := gui.State[App](ctx.Window)
								if st.Store == nil {
									ctx.Window.Toast(gui.ToastCfg{Title: "Storage unavailable", Severity: gui.ToastError})
									ctx.Consume()
									return
								}
								name := strings.TrimSpace(st.ProfileName)
								if name == "" {
									ctx.Window.Toast(gui.ToastCfg{Title: "Enter a template name", Severity: gui.ToastWarning})
									ctx.Consume()
									return
								}
								path, err := st.Store.SaveNamed(st.ToProfile(name))
								if err != nil {
									ctx.Window.Toast(gui.ToastCfg{Title: "Save failed", Body: err.Error(), Severity: gui.ToastError})
									ctx.Consume()
									return
								}
								st.LoadedFrom = path
								st.ReloadProfiles()
								_ = st.SaveSession()
								ctx.Window.Toast(gui.ToastCfg{
									Title:    "JSON template saved",
									Body:     filepath.Base(path),
									Severity: gui.ToastSuccess,
								})
								ctx.Consume()
							},
						}),
						gui.Button(gui.ButtonCfg{
							ID:      "import-json-btn",
							Variant: gui.ButtonSecondary,
							Label:   "Import JSON",
							OnClick: func(ctx gui.EventCtx) {
								ctx.Window.NativeOpenDialog(gui.NativeOpenDialogCfg{
									Title: "Import JSON template",
									Filters: []gui.NativeFileFilter{
										{Name: "JSON templates", Extensions: []string{"json"}},
									},
									OnDone: func(res gui.NativeDialogResult, win *gui.Window) {
										if res.Status != gui.DialogOK || len(res.Paths) == 0 {
											return
										}
										path := res.Paths[0].Path
										p, err := profile.LoadFile(path)
										if err != nil {
											win.Toast(gui.ToastCfg{Title: "Import failed", Body: err.Error(), Severity: gui.ToastError})
											return
										}
										st := gui.State[App](win)
										st.ApplyProfile(p, path)
										_ = st.SaveSession()
										win.Toast(gui.ToastCfg{Title: "Template imported", Body: p.Name, Severity: gui.ToastSuccess})
									},
								})
								ctx.Consume()
							},
						}),
						gui.Button(gui.ButtonCfg{
							ID:      "export-json-btn",
							Variant: gui.ButtonSecondary,
							Label:   "Export JSON",
							OnClick: func(ctx gui.EventCtx) {
								st := gui.State[App](ctx.Window)
								snap := st.ToProfile(st.ProfileName)
								defName := "auto-email-template.json"
								if n := strings.TrimSpace(st.ProfileName); n != "" {
									defName = strings.ToLower(strings.ReplaceAll(n, " ", "-")) + ".json"
								}
								ctx.Window.NativeSaveDialog(gui.NativeSaveDialogCfg{
									Title:            "Export JSON template",
									DefaultName:      defName,
									DefaultExtension: "json",
									ConfirmOverwrite: true,
									OnDone: func(res gui.NativeDialogResult, win *gui.Window) {
										if res.Status != gui.DialogOK || len(res.Paths) == 0 {
											return
										}
										path := res.Paths[0].Path
										if err := profile.SaveFile(path, snap); err != nil {
											win.Toast(gui.ToastCfg{Title: "Export failed", Body: err.Error(), Severity: gui.ToastError})
											return
										}
										gui.State[App](win).LoadedFrom = path
										win.Toast(gui.ToastCfg{Title: "Exported JSON", Body: filepath.Base(path), Severity: gui.ToastSuccess})
									},
								})
								ctx.Consume()
							},
						}),
					},
				}),
				gui.Column(gui.ContainerCfg{
					Sizing:     gui.FillFit,
					Spacing:    gui.SpacingSmall,
					Padding:    gui.NoPadding,
					SizeBorder: gui.NoBorder,
					Content:    savedRows,
				}),
				gui.Text(gui.TextCfg{
					Text:      "Auto-saved session file: " + sessionLoc,
					TextStyle: theme.TextStyleCaption,
					Mode:      gui.TextModeWrap,
				}),
			),

			card("cli-agent-card", theme,
				sectionHeading("CLI & AI Agent Mode", "Run the exact same binary headlessly with structured JSON output. Agents can reuse any saved JSON template directly.", theme),
				gui.Row(gui.ContainerCfg{
					Sizing:     gui.FillFit,
					Spacing:    gui.SpacingSmall,
					VAlign:     gui.VAlignMiddle,
					Padding:    theme.PaddingMedium,
					Color:      theme.Cfg.ColorInterior,
					SizeBorder: gui.NoBorder,
					Radius:     gui.RadiusSmall,
					Content: []gui.View{
						gui.Text(gui.TextCfg{
							Text:      cliCmd,
							TextStyle: theme.TextStyleCodeSmall,
							Mode:      gui.TextModeWrap,
						}),
						gui.Button(gui.ButtonCfg{
							ID:      "copy-cli-btn",
							Variant: gui.ButtonSecondary,
							Label:   "Copy",
							OnClick: func(ctx gui.EventCtx) {
								ctx.Window.SetClipboard(cliCmd)
								ctx.Window.Toast(gui.ToastCfg{
									Title:    "Command copied",
									Body:     "Ready for terminal, CI, or AI agents.",
									Severity: gui.ToastSuccess,
								})
								ctx.Consume()
							},
						}),
					},
				}),
				gui.Text(gui.TextCfg{
					Text:      "Useful agent flags:  -cli  ·  -profile <name|path.json>  ·  -list-profiles  ·  -dry-run  ·  -json  ·  -recipients <file>  ·  -template <file>  ·  -subject <text>",
					TextStyle: theme.TextStyleCaption,
					Mode:      gui.TextModeWrap,
				}),
				gui.Text(gui.TextCfg{
					Text:      "Passwords are read from SMTP_PASS (or the env var named in smtp_pass_env) when running headlessly.",
					TextStyle: theme.TextStyleCaption,
					Mode:      gui.TextModeWrap,
				}),
			),
		},
	})
}
