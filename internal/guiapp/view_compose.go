package guiapp

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/go-gui-org/go-gui/gui"
)

func composeView(w *gui.Window, a *App, theme gui.Theme) gui.View {
	return gui.Row(gui.ContainerCfg{
		ID:         "compose-layout",
		Sizing:     gui.FillFit,
		Spacing:    gui.SpacingLarge,
		VAlign:     gui.VAlignTop,
		Padding:    gui.NoPadding,
		SizeBorder: gui.NoBorder,
		Content: []gui.View{
			// Left column: Composer
			gui.Column(gui.ContainerCfg{
				ID:         "compose-left",
				Sizing:     gui.FillFit,
				Spacing:    gui.SpacingMedium,
				Padding:    gui.NoPadding,
				SizeBorder: gui.NoBorder,
				Content: []gui.View{
					composeEditorCard(w, a, theme),
				},
			}),
			// Right column: Live Preview + Readiness
			gui.Column(gui.ContainerCfg{
				ID:         "compose-right",
				Sizing:     gui.FixedFit,
				Width:      390,
				Spacing:    gui.SpacingMedium,
				Padding:    gui.NoPadding,
				SizeBorder: gui.NoBorder,
				Content: []gui.View{
					previewCard(a, theme),
					readinessCard(a, theme),
				},
			}),
		},
	})
}

func composeEditorCard(w *gui.Window, a *App, theme gui.Theme) gui.View {
	formatLabel := "HTML mode"

	var chips []gui.View
	for i, token := range a.DetectedVars {
		tok := token
		chips = append(chips, gui.Button(gui.ButtonCfg{
			ID:         fmt.Sprintf("var-chip-%d", i),
			Variant:    gui.ButtonSecondary,
			Color:      theme.Cfg.ColorAccentSubtle,
			SizeBorder: gui.NoBorder,
			Radius:     gui.RadiusSmall,
			Padding:    gui.NewPadding(gui.PadSmall, gui.PadSmall, gui.PadSmall, gui.PadSmall),
			OnClick: func(ctx gui.EventCtx) {
				st := gui.State[App](ctx.Window)
				if st.Body != "" && !strings.HasSuffix(st.Body, " ") && !strings.HasSuffix(st.Body, "\n") {
					st.Body += " "
				}
				st.Body += tok
				st.Recompute()
				ctx.Consume()
			},
			Content: []gui.View{
				gui.Text(gui.TextCfg{
					Text:      "+ " + tok,
					TextStyle: theme.TextStyleCodeTiny,
				}),
			},
		}))
	}

	return card("compose-editor-card", theme,
		gui.Row(gui.ContainerCfg{
			Sizing:     gui.FillFit,
			VAlign:     gui.VAlignMiddle,
			Padding:    gui.NoPadding,
			SizeBorder: gui.NoBorder,
			Content: []gui.View{
				sectionHeading("Compose Email", "Use Go template variables from your recipients CSV to personalize every message.", theme),
				gui.Button(gui.ButtonCfg{
					ID:      "load-template-file-btn",
					Variant: gui.ButtonSecondary,
					Padding: gui.NewPadding(gui.PadSmall, gui.PadMedium, gui.PadSmall, gui.PadMedium),
					OnClick: func(ctx gui.EventCtx) {
						ctx.Window.NativeOpenDialog(gui.NativeOpenDialogCfg{
							Title: "Open email template",
							Filters: []gui.NativeFileFilter{
								{Name: "Email templates", Extensions: []string{"txt", "html", "htm"}},
							},
							OnDone: func(res gui.NativeDialogResult, win *gui.Window) {
								if res.Status != gui.DialogOK || len(res.Paths) == 0 {
									return
								}
								path := res.Paths[0].Path
								data, err := os.ReadFile(path)
								if err != nil {
									win.Toast(gui.ToastCfg{Title: "Could not read file", Body: err.Error(), Severity: gui.ToastError})
									return
								}
								st := gui.State[App](win)
								st.TemplateFile = path
								st.Body = string(data)
								ext := strings.ToLower(filepath.Ext(path))
								st.IsHTML = ext == ".html" || ext == ".htm"
								st.Recompute()
								_ = st.SaveSession()
								win.Toast(gui.ToastCfg{Title: "Template loaded", Body: filepath.Base(path), Severity: gui.ToastSuccess})
							},
						})
						ctx.Consume()
					},
					Content: []gui.View{
						gui.Row(gui.ContainerCfg{
							Sizing:     gui.FitFit,
							Spacing:    gui.SpacingSmall,
							VAlign:     gui.VAlignMiddle,
							Padding:    gui.NoPadding,
							SizeBorder: gui.NoBorder,
							Content: []gui.View{
								gui.Text(gui.TextCfg{Text: gui.IconFolderOpen, TextStyle: theme.TextStyleIconSmall}),
								gui.Text(gui.TextCfg{Text: "Load File", TextStyle: theme.TextStyleBodySmall}),
							},
						}),
					},
				}),
			},
		}),

		gui.Input(gui.InputCfg{
			ID:          "subject-input",
			Label:       "Subject",
			Text:        a.Subject,
			Placeholder: "Hello{{if .Name}}, {{.Name}}{{end}}!",
			Sizing:      gui.FillFit,
			OnTextChanged: func(val string, ctx gui.EventCtx) {
				st := gui.State[App](ctx.Window)
				st.Subject = val
				st.Recompute()
				ctx.Consume()
			},
		}),

		gui.Row(gui.ContainerCfg{
			Sizing:     gui.FillFit,
			VAlign:     gui.VAlignMiddle,
			Padding:    gui.NoPadding,
			SizeBorder: gui.NoBorder,
			Content: []gui.View{
				gui.Text(gui.TextCfg{
					Text:      "Body",
					TextStyle: theme.TextStyleLabel,
				}),
				gui.Row(gui.ContainerCfg{
					Sizing:     gui.FillFit,
					HAlign:     gui.HAlignEnd,
					Padding:    gui.NoPadding,
					SizeBorder: gui.NoBorder,
					Content: []gui.View{
						gui.Switch(gui.SwitchCfg{
							ID:       "html-toggle",
							Label:    formatLabel,
							Selected: a.IsHTML,
							OnClick: func(ctx gui.EventCtx) {
								st := gui.State[App](ctx.Window)
								st.IsHTML = !st.IsHTML
								st.Recompute()
								ctx.Consume()
							},
						}),
					},
				}),
			},
		}),

		gui.Input(gui.InputCfg{
			ID:          "body-input",
			Mode:        gui.InputMultiline,
			Scrollable:  true,
			Text:        a.Body,
			Placeholder: "Write your email body here...",
			Sizing:      gui.FillFixed,
			Height:      260,
			TextStyle:   theme.TextStyleCode,
			OnTextChanged: func(val string, ctx gui.EventCtx) {
				st := gui.State[App](ctx.Window)
				st.Body = val
				st.Recompute()
				ctx.Consume()
			},
		}),

		gui.Column(gui.ContainerCfg{
			Sizing:     gui.FillFit,
			Spacing:    gui.SpacingSmall,
			Padding:    gui.NoPadding,
			SizeBorder: gui.NoBorder,
			Content: []gui.View{
				gui.Text(gui.TextCfg{
					Text:      "Click a variable to insert into body:",
					TextStyle: theme.TextStyleCaption,
				}),
				gui.Wrap(gui.ContainerCfg{
					Sizing:     gui.FillFit,
					Spacing:    gui.SpacingSmall,
					Padding:    gui.NoPadding,
					SizeBorder: gui.NoBorder,
					Content:    chips,
				}),
			},
		}),
	)
}

func previewCard(a *App, theme gui.Theme) gui.View {
	total := len(a.ParsedRecipients)
	recipientEmail := "alice@example.com (sample)"
	if total > 0 && a.PreviewIndex < total {
		recipientEmail = a.ParsedRecipients[a.PreviewIndex].Email
	}

	var previewContent []gui.View
	if a.PreviewErr != "" {
		previewContent = append(previewContent,
			gui.Column(gui.ContainerCfg{
				Sizing:     gui.FillFit,
				Padding:    theme.PaddingMedium,
				Radius:     gui.RadiusSmall,
				Color:      theme.Cfg.ColorErrorSubtle,
				SizeBorder: gui.NoBorder,
				Content: []gui.View{
					gui.Text(gui.TextCfg{
						Text:      a.PreviewErr,
						TextStyle: theme.TextStyleError,
						Mode:      gui.TextModeWrap,
					}),
				},
			}),
		)
	} else {
		previewContent = append(previewContent,
			gui.Column(gui.ContainerCfg{
				Sizing:     gui.FillFit,
				Padding:    theme.PaddingMedium,
				Spacing:    gui.SpacingSmall,
				Color:      theme.Cfg.ColorInterior,
				SizeBorder: gui.NoBorder,
				Radius:     gui.RadiusSmall,
				Content: []gui.View{
					gui.Row(gui.ContainerCfg{
						Sizing:     gui.FillFit,
						Spacing:    gui.SpacingSmall,
						Padding:    gui.NoPadding,
						SizeBorder: gui.NoBorder,
						Content: []gui.View{
							gui.Text(gui.TextCfg{Text: "To:", TextStyle: theme.TextStyleLabel}),
							gui.Text(gui.TextCfg{Text: recipientEmail, TextStyle: theme.TextStyleBodySmall}),
						},
					}),
					gui.Row(gui.ContainerCfg{
						Sizing:     gui.FillFit,
						Spacing:    gui.SpacingSmall,
						Padding:    gui.NoPadding,
						SizeBorder: gui.NoBorder,
						Content: []gui.View{
							gui.Text(gui.TextCfg{Text: "Subject:", TextStyle: theme.TextStyleLabel}),
							gui.Text(gui.TextCfg{
								Text:      a.PreviewSubject,
								TextStyle: theme.TextStyleBodySmall.Bold(),
								Mode:      gui.TextModeWrap,
							}),
						},
					}),
					gui.Separator(gui.SeparatorCfg{}),
					gui.Column(gui.ContainerCfg{
						ID:         "preview-body-scroll",
						Sizing:     gui.FillFixed,
						Height:     200,
						Padding:    gui.NoPadding,
						SizeBorder: gui.NoBorder,
						Scrollable: true,
						Content: []gui.View{
							gui.Text(gui.TextCfg{
								Text:      a.PreviewBody,
								TextStyle: theme.TextStyleBodySmall,
								Mode:      gui.TextModeWrap,
							}),
						},
					}),
				},
			}),
		)
	}

	var pager []gui.View
	if total > 1 {
		pager = append(pager,
			gui.Row(gui.ContainerCfg{
				Sizing:     gui.FitFit,
				Spacing:    gui.SpacingTight,
				VAlign:     gui.VAlignMiddle,
				Padding:    gui.NoPadding,
				SizeBorder: gui.NoBorder,
				Content: []gui.View{
					gui.Button(gui.ButtonCfg{
						ID:        "preview-prev",
						Variant:   gui.ButtonGhost,
						Padding:   gui.PaddingSmall,
						A11YCfg:   gui.A11YCfg{A11YLabel: "Previous recipient"},
						Disabled:  a.PreviewIndex <= 0,
						OnClick: func(ctx gui.EventCtx) {
							st := gui.State[App](ctx.Window)
							if st.PreviewIndex > 0 {
								st.PreviewIndex--
								st.Recompute()
							}
							ctx.Consume()
						},
						Content: []gui.View{
							gui.Text(gui.TextCfg{Text: gui.IconArrowLeft, TextStyle: theme.TextStyleIconXSmall}),
						},
					}),
					gui.Text(gui.TextCfg{
						Text:      fmt.Sprintf("%d / %d", a.PreviewIndex+1, total),
						TextStyle: theme.TextStyleCaption,
					}),
					gui.Button(gui.ButtonCfg{
						ID:        "preview-next",
						Variant:   gui.ButtonGhost,
						Padding:   gui.PaddingSmall,
						A11YCfg:   gui.A11YCfg{A11YLabel: "Next recipient"},
						Disabled:  a.PreviewIndex >= total-1,
						OnClick: func(ctx gui.EventCtx) {
							st := gui.State[App](ctx.Window)
							if st.PreviewIndex < len(st.ParsedRecipients)-1 {
								st.PreviewIndex++
								st.Recompute()
							}
							ctx.Consume()
						},
						Content: []gui.View{
							gui.Text(gui.TextCfg{Text: gui.IconArrowRight, TextStyle: theme.TextStyleIconXSmall}),
						},
					}),
				},
			}),
		)
	}

	return card("preview-card", theme,
		append([]gui.View{
			gui.Row(gui.ContainerCfg{
				Sizing:     gui.FillFit,
				VAlign:     gui.VAlignMiddle,
				Padding:    gui.NoPadding,
				SizeBorder: gui.NoBorder,
				Content: append([]gui.View{
					sectionHeading("Live Preview", "Exact output rendered per recipient.", theme),
				}, pager...),
			}),
		}, previewContent...)...,
	)
}

func readinessCard(a *App, theme gui.Theme) gui.View {
	checkItem := func(id string, ok bool, label, actionText, targetTab string) gui.View {
		dot := theme.Cfg.ColorWarning
		if ok {
			dot = theme.Cfg.ColorSuccess
		}
		row := []gui.View{
			gui.Badge(gui.BadgeCfg{Dot: true, Color: dot}),
			gui.Text(gui.TextCfg{Text: label, TextStyle: theme.TextStyleBodySmall}),
		}
		if actionText != "" {
			row = append(row,
				gui.Row(gui.ContainerCfg{
					Sizing:     gui.FillFit,
					HAlign:     gui.HAlignEnd,
					Padding:    gui.NoPadding,
					SizeBorder: gui.NoBorder,
					Content: []gui.View{
						gui.Button(gui.ButtonCfg{
							ID:      id,
							Variant: gui.ButtonGhost,
							Label:   actionText,
							Padding: gui.NewPadding(gui.PadSmall, gui.PadSmall, gui.PadSmall, gui.PadSmall),
							OnClick: func(ctx gui.EventCtx) {
								gui.State[App](ctx.Window).ActiveTab = targetTab
								ctx.Consume()
							},
						}),
					},
				}),
			)
		}
		return gui.Row(gui.ContainerCfg{
			Sizing:     gui.FillFit,
			Spacing:    gui.SpacingSmall,
			VAlign:     gui.VAlignMiddle,
			Padding:    gui.NoPadding,
			SizeBorder: gui.NoBorder,
			Content:    row,
		})
	}

	recOK := len(a.ParsedRecipients) > 0
	recLabel := fmt.Sprintf("%d valid recipient(s)", len(a.ParsedRecipients))
	recAction := ""
	if !recOK {
		recLabel = "Recipients need attention"
		recAction = "Fix"
	}

	tmplOK := a.PreviewErr == ""
	tmplLabel := "Template compiles cleanly"
	if !tmplOK {
		tmplLabel = "Template has an error"
	}

	smtpOK := a.IsSMTPReady()
	smtpLabel := fmt.Sprintf("SMTP ready (%s)", a.SMTPHost)
	smtpAction := ""
	if a.SMTPTestOK {
		smtpLabel = fmt.Sprintf("SMTP verified (%s)", a.SMTPHost)
	} else if !smtpOK {
		smtpLabel = "SMTP not configured yet"
		smtpAction = "Set up"
	}

	return card("readiness-card", theme,
		sectionHeading("Preflight Check", "", theme),
		checkItem("check-rec-btn", recOK, recLabel, recAction, TabRecipients),
		checkItem("check-tmpl-btn", tmplOK, tmplLabel, "", TabCompose),
		checkItem("check-smtp-btn", smtpOK, smtpLabel, smtpAction, TabSMTP),
	)
}
