package guiapp

import (
	"fmt"

	"auto-email/internal/providers"

	"github.com/go-gui-org/go-gui/gui"
)

func smtpView(w *gui.Window, a *App, theme gui.Theme) gui.View {
	preset := providers.ByID(a.ProviderID)

	var providerButtons []gui.View
	for _, p := range providers.Catalog() {
		prov := p
		selected := prov.ID == a.ProviderID
		color := theme.Cfg.ColorInterior
		border := gui.BorderThin
		if selected {
			color = theme.Cfg.ColorAccentSubtle
			border = gui.BorderPx(1)
		}
		btnCfg := gui.ButtonCfg{
			ID:         "provider-" + prov.ID,
			Variant:    gui.ButtonSecondary,
			Color:      color,
			SizeBorder: border,
			Label:      prov.Label,
			Padding:    gui.NewPadding(gui.PadSmall, gui.PadMedium, gui.PadSmall, gui.PadMedium),
			OnClick: func(ctx gui.EventCtx) {
				st := gui.State[App](ctx.Window)
				st.SelectProvider(prov.ID)
				_ = st.SaveSession()
				ctx.Consume()
			},
		}
		if selected {
			btnCfg.Content = []gui.View{
				gui.Text(gui.TextCfg{
					Text:      prov.Label,
					TextStyle: theme.TextStyleBodySmall.Bold(),
				}),
			}
			btnCfg.Label = ""
		}
		providerButtons = append(providerButtons, gui.Button(btnCfg))
	}

	// Contextual App Password Assistant card
	var stepViews []gui.View
	for i, s := range preset.Steps {
		stepViews = append(stepViews, gui.Row(gui.ContainerCfg{
			Sizing:     gui.FillFit,
			Spacing:    gui.SpacingSmall,
			VAlign:     gui.VAlignTop,
			Padding:    gui.NoPadding,
			SizeBorder: gui.NoBorder,
			Content: []gui.View{
				gui.Badge(gui.BadgeCfg{Label: fmt.Sprintf("%d", i+1), Variant: gui.BadgeInfo}),
				gui.Text(gui.TextCfg{
					Text:      s,
					TextStyle: theme.TextStyleBodySmall,
					Mode:      gui.TextModeWrap,
				}),
			},
		}))
	}

	assistantActions := []gui.View{}
	if preset.AppPasswordURL != "" {
		urlToOpen := preset.AppPasswordURL
		assistantActions = append(assistantActions,
			gui.Button(gui.ButtonCfg{
				ID:      "open-app-password-link",
				Variant: gui.ButtonPrimary,
				OnClick: func(ctx gui.EventCtx) {
					if err := openURL(urlToOpen); err != nil {
						ctx.Window.SetClipboard(urlToOpen)
						ctx.Window.Toast(gui.ToastCfg{
							Title:    "Link copied to clipboard",
							Body:     "Could not launch browser automatically. Paste the URL into your browser.",
							Severity: gui.ToastWarning,
						})
					} else {
						ctx.Window.Toast(gui.ToastCfg{
							Title:    "Opening browser...",
							Body:     urlToOpen,
							Severity: gui.ToastInfo,
						})
					}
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
							gui.Text(gui.TextCfg{Text: gui.IconLinkExternal, TextStyle: iconStyle(theme.TextStyleIconSmall, accentFG(a.IsDark))}),
							gui.Text(gui.TextCfg{Text: preset.LinkLabel, TextStyle: iconStyle(theme.TextStyleBodySmall.Bold(), accentFG(a.IsDark))}),
						},
					}),
				},
			}),
			gui.Button(gui.ButtonCfg{
				ID:      "copy-app-password-url",
				Variant: gui.ButtonSecondary,
				Label:   "Copy URL",
				OnClick: func(ctx gui.EventCtx) {
					ctx.Window.SetClipboard(urlToOpen)
					ctx.Window.Toast(gui.ToastCfg{
						Title:    "Copied URL",
						Body:     urlToOpen,
						Severity: gui.ToastSuccess,
					})
					ctx.Consume()
				},
			}),
		)
	}

	var testStatusViews []gui.View
	if a.SMTPTestMsg != "" {
		bg := theme.Cfg.ColorInterior
		ts := theme.TextStyleBodySmall
		switch {
		case a.TestingSMTP:
			bg = theme.Cfg.ColorAccentSubtle
		case a.SMTPTestOK:
			bg = theme.Cfg.ColorSuccessSubtle
			ts = theme.TextStyleSuccess
		default:
			bg = theme.Cfg.ColorErrorSubtle
			ts = theme.TextStyleError
		}
		box := []gui.View{
			gui.Text(gui.TextCfg{Text: a.SMTPTestMsg, TextStyle: ts, Mode: gui.TextModeWrap}),
		}
		if a.SMTPTestTip != "" {
			box = append(box, gui.Text(gui.TextCfg{
				Text:      "Tip: " + a.SMTPTestTip,
				TextStyle: theme.TextStyleBodySmall,
				Mode:      gui.TextModeWrap,
			}))
		}
		testStatusViews = append(testStatusViews,
			gui.Column(gui.ContainerCfg{
				Sizing:     gui.FillFit,
				Padding:    theme.PaddingMedium,
				Spacing:    gui.SpacingSmall,
				Color:      bg,
				SizeBorder: gui.NoBorder,
				Radius:     gui.RadiusSmall,
				Content:    box,
			}),
		)
	}

	eyeLabel := "Show"
	if a.ShowPassword {
		eyeLabel = "Hide"
	}

	keyringNote := a.KeyringStatus
	if keyringNote == "" {
		keyringNote = "Stored securely in OS Keyring (never written to exported JSON templates)."
	}

	compactCard := func(id string, content ...gui.View) gui.View {
		return gui.Column(gui.ContainerCfg{
			ID:          id,
			Sizing:      gui.FillFit,
			Padding:     gui.NewPadding(gui.PadMedium, gui.PadLarge, gui.PadMedium, gui.PadLarge),
			Spacing:     gui.SpacingSmall,
			Color:       theme.Cfg.ColorPanel,
			ColorBorder: theme.Cfg.ColorBorder,
			SizeBorder:  gui.BorderThin,
			Radius:      gui.RadiusMedium,
			Content:     content,
		})
	}

	return gui.Column(gui.ContainerCfg{
		ID:         "smtp-layout",
		Sizing:     gui.FillFit,
		Spacing:    gui.SpacingMedium,
		Padding:    gui.NoPadding,
		SizeBorder: gui.NoBorder,
		Content: []gui.View{
			compactCard("smtp-provider-card",
				sectionHeading("Choose Mail Provider", "Pick your provider to auto-fill SMTP settings and open its official App Password page.", theme),
				gui.Wrap(gui.ContainerCfg{
					Sizing:     gui.FillFit,
					Spacing:    gui.SpacingSmall,
					Padding:    gui.NoPadding,
					SizeBorder: gui.NoBorder,
					Content:    providerButtons,
				}),
				gui.Column(gui.ContainerCfg{
					Sizing:     gui.FillFit,
					Padding:    gui.NewPadding(gui.PadSmall, gui.PadMedium, gui.PadSmall, gui.PadMedium),
					Spacing:    gui.SpacingSmall,
					Color:      theme.Cfg.ColorInterior,
					SizeBorder: gui.NoBorder,
					Radius:     gui.RadiusSmall,
					Content: append([]gui.View{
						gui.Row(gui.ContainerCfg{
							Sizing:     gui.FillFit,
							Spacing:    gui.SpacingSmall,
							VAlign:     gui.VAlignMiddle,
							Padding:    gui.NoPadding,
							SizeBorder: gui.NoBorder,
							Content: []gui.View{
								gui.Text(gui.TextCfg{Text: gui.IconKey, TextStyle: theme.TextStyleIconSmall}),
								gui.Text(gui.TextCfg{Text: preset.Label + " App Password Setup", TextStyle: theme.TextStyleTitleSmall}),
								gui.Row(gui.ContainerCfg{
									Sizing:     gui.FillFit,
									HAlign:     gui.HAlignEnd,
									Padding:    gui.NoPadding,
									SizeBorder: gui.NoBorder,
									Content: []gui.View{
										gui.Text(gui.TextCfg{Text: preset.Hint, TextStyle: theme.TextStyleCaption}),
									},
								}),
							},
						}),
					}, append(stepViews,
						gui.Row(gui.ContainerCfg{
							Sizing:     gui.FillFit,
							Spacing:    gui.SpacingSmall,
							Padding:    gui.NoPadding,
							SizeBorder: gui.NoBorder,
							Content:    assistantActions,
						}),
					)...),
				}),
			),

			compactCard("smtp-credentials-card",
				sectionHeading("SMTP Connection", "Auto-saved before closing. Passwords stay in your OS Keyring — never in shared JSON templates.", theme),

				gui.Row(gui.ContainerCfg{
					Sizing:     gui.FillFit,
					Spacing:    gui.SpacingMedium,
					Padding:    gui.NoPadding,
					SizeBorder: gui.NoBorder,
					Content: []gui.View{
						gui.Input(gui.InputCfg{
							ID:          "smtp-host-input",
							Label:       "SMTP Host",
							Text:        a.SMTPHost,
							Placeholder: "smtp.gmail.com",
							Sizing:      gui.FillFit,
							OnTextChanged: func(val string, ctx gui.EventCtx) {
								st := gui.State[App](ctx.Window)
								st.SMTPHost = val
								st.SMTPTestOK = false
								ctx.Consume()
							},
						}),
						gui.Input(gui.InputCfg{
							ID:          "smtp-port-input",
							Label:       "Port",
							Text:        a.SMTPPort,
							Placeholder: "587",
							Sizing:      gui.FixedFit,
							Width:       110,
							OnTextChanged: func(val string, ctx gui.EventCtx) {
								st := gui.State[App](ctx.Window)
								st.SMTPPort = val
								st.SMTPTestOK = false
								ctx.Consume()
							},
						}),
						gui.Select(gui.SelectCfg{
							ID:       "smtp-tls-select",
							Label:    "TLS Policy",
							Selected: []string{a.TLSPolicy},
							Sizing:   gui.FixedFit,
							MinWidth: 190,
							Options: []gui.SelectOption{
								{Label: "Mandatory (STARTTLS)", Value: "mandatory"},
								{Label: "Opportunistic", Value: "opportunistic"},
								{Label: "None (local relay)", Value: "none"},
							},
							OnSelect: func(vals []string, ctx gui.EventCtx) {
								if len(vals) > 0 {
									st := gui.State[App](ctx.Window)
									st.TLSPolicy = vals[0]
									st.SMTPTestOK = false
								}
								ctx.Consume()
							},
						}),
					},
				}),

				gui.Row(gui.ContainerCfg{
					Sizing:     gui.FillFit,
					Spacing:    gui.SpacingMedium,
					Padding:    gui.NoPadding,
					SizeBorder: gui.NoBorder,
					Content: []gui.View{
						gui.Input(gui.InputCfg{
							ID:          "smtp-user-input",
							Label:       "Username (Email)",
							Text:        a.SMTPUser,
							Placeholder: "you@gmail.com",
							Keyboard:    gui.KeyboardEmail,
							Sizing:      gui.FillFit,
							OnTextChanged: func(val string, ctx gui.EventCtx) {
								st := gui.State[App](ctx.Window)
								prev := st.SMTPUser
								st.SMTPUser = val
								if st.SMTPFrom == "" || st.SMTPFrom == prev {
									st.SMTPFrom = val
								}
								st.SMTPTestOK = false
								ctx.Consume()
							},
						}),
						gui.Input(gui.InputCfg{
							ID:          "smtp-from-input",
							Label:       "From Address",
							Text:        a.SMTPFrom,
							Placeholder: "you@gmail.com",
							Keyboard:    gui.KeyboardEmail,
							Sizing:      gui.FillFit,
							OnTextChanged: func(val string, ctx gui.EventCtx) {
								st := gui.State[App](ctx.Window)
								st.SMTPFrom = val
								st.SMTPTestOK = false
								ctx.Consume()
							},
						}),
					},
				}),

				gui.Row(gui.ContainerCfg{
					Sizing:     gui.FillFit,
					Spacing:    gui.SpacingSmall,
					VAlign:     gui.VAlignBottom,
					Padding:    gui.NoPadding,
					SizeBorder: gui.NoBorder,
					Content: []gui.View{
						gui.Input(gui.InputCfg{
							ID:          "smtp-pass-input",
							Label:       "App Password",
							Text:        a.SMTPPass,
							IsPassword:  !a.ShowPassword && a.SMTPPass != "",
							Placeholder: "Paste 16-character app password",
							Sizing:      gui.FillFit,
							OnTextChanged: func(val string, ctx gui.EventCtx) {
								st := gui.State[App](ctx.Window)
								st.SMTPPass = val
								st.SMTPTestOK = false
								ctx.Consume()
							},
						}),
						gui.Button(gui.ButtonCfg{
							ID:      "toggle-pass-vis",
							Variant: gui.ButtonSecondary,
							Label:   eyeLabel,
							OnClick: func(ctx gui.EventCtx) {
								st := gui.State[App](ctx.Window)
								st.ShowPassword = !st.ShowPassword
								ctx.Consume()
							},
						}),
						gui.Input(gui.InputCfg{
							ID:          "smtp-pass-env-input",
							Label:       "CLI Env Var",
							Text:        a.SMTPPassEnv,
							Placeholder: "SMTP_PASS",
							Sizing:      gui.FixedFit,
							Width:       150,
							OnTextChanged: func(val string, ctx gui.EventCtx) {
								gui.State[App](ctx.Window).SMTPPassEnv = val
								ctx.Consume()
							},
						}),
					},
				}),

				gui.Row(gui.ContainerCfg{
					Sizing:     gui.FillFit,
					Spacing:    gui.SpacingMedium,
					VAlign:     gui.VAlignMiddle,
					Padding:    gui.NoPadding,
					SizeBorder: gui.NoBorder,
					Content: []gui.View{
						gui.Switch(gui.SwitchCfg{
							ID:       "remember-pass-toggle",
							Label:    "Remember password in OS Keyring",
							Selected: a.Settings.RememberPassword,
							OnClick: func(ctx gui.EventCtx) {
								st := gui.State[App](ctx.Window)
								st.Settings.RememberPassword = !st.Settings.RememberPassword
								if !st.OfflineMode {
									_ = gui.SaveSettings(ctx.Window, st.Settings)
								}
								st.savePasswordAsync(ctx.Window)
								ctx.Consume()
							},
						}),
						gui.Text(gui.TextCfg{
							Text:      keyringNote,
							TextStyle: theme.TextStyleCaption,
							Mode:      gui.TextModeWrap,
						}),
						gui.Row(gui.ContainerCfg{
							Sizing:     gui.FillFit,
							HAlign:     gui.HAlignEnd,
							Padding:    gui.NoPadding,
							SizeBorder: gui.NoBorder,
							Content: []gui.View{
								gui.Button(gui.ButtonCfg{
									ID:       "test-smtp-btn",
									Variant:  gui.ButtonSecondary,
									Label:    testButtonLabel(a.TestingSMTP),
									Disabled: a.TestingSMTP,
									OnClick: func(ctx gui.EventCtx) {
										gui.State[App](ctx.Window).startSMTPTest(ctx.Window)
										ctx.Consume()
									},
								}),
							},
						}),
					},
				}),

				gui.Column(gui.ContainerCfg{
					Sizing:     gui.FillFit,
					Padding:    gui.NoPadding,
					SizeBorder: gui.NoBorder,
					Content:    testStatusViews,
				}),
			),
		},
	})
}

func testButtonLabel(testing bool) string {
	if testing {
		return "Testing..."
	}
	return "Test Connection"
}
