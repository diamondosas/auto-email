package guiapp

import (
	"fmt"

	"github.com/go-gui-org/go-gui/gui"
)

func mainView(w *gui.Window) gui.View {
	theme := gui.CurrentTheme()
	a := gui.State[App](w)

	var body gui.View
	switch a.ActiveTab {
	case TabRecipients:
		body = recipientsView(w, a, theme)
	case TabSMTP:
		body = smtpView(w, a, theme)
	case TabTemplates:
		body = templatesView(w, a, theme)
	default:
		body = composeView(w, a, theme)
	}

	return gui.Column(gui.ContainerCfg{
		ID:         "root",
		Sizing:     gui.FillFill,
		Padding:    gui.NoPadding,
		Spacing:    gui.NoSpacing,
		SizeBorder: gui.NoBorder,
		Color:      theme.Cfg.ColorBackground,
		Content: []gui.View{
			headerBar(w, a, theme),
			gui.Separator(gui.SeparatorCfg{}),
			gui.Column(gui.ContainerCfg{
				ID:         "main-body",
				Sizing:     gui.FillFill,
				Padding:    gui.NewPadding(gui.PadMedium, gui.PadLarge, gui.PadMedium, gui.PadLarge),
				Spacing:    gui.SpacingMedium,
				SizeBorder: gui.NoBorder,
				Scrollable: true,
				Content:    []gui.View{body},
			}),
			gui.Separator(gui.SeparatorCfg{}),
			footerBar(w, a, theme),
		},
	})
}

func headerBar(w *gui.Window, a *App, theme gui.Theme) gui.View {
	recLabel := "Recipients"
	if len(a.ParsedRecipients) > 0 {
		recLabel = fmt.Sprintf("Recipients (%d)", len(a.ParsedRecipients))
	}

	themeIcon := gui.IconSunnyO
	themeTip := "Switch to light theme"
	if !a.IsDark {
		themeIcon = gui.IconMoon
		themeTip = "Switch to dark theme"
	}

	smtpPillLabel := "Setup SMTP"
	smtpPillColor := theme.Cfg.ColorWarningSubtle
	smtpDotColor := theme.Cfg.ColorWarning
	if a.SMTPTestOK {
		smtpPillLabel = "SMTP Verified"
		smtpPillColor = theme.Cfg.ColorSuccessSubtle
		smtpDotColor = theme.Cfg.ColorSuccess
	} else if a.IsSMTPReady() {
		smtpPillLabel = "SMTP Ready"
		smtpPillColor = theme.Cfg.ColorAccentSubtle
		smtpDotColor = theme.Cfg.ColorAccent
	}

	return gui.Row(gui.ContainerCfg{
		ID:         "header",
		Sizing:     gui.FillFit,
		Padding:    gui.NewPadding(gui.PadMedium, gui.PadLarge, gui.PadMedium, gui.PadLarge),
		Spacing:    gui.SpacingMedium,
		VAlign:     gui.VAlignMiddle,
		SizeBorder: gui.NoBorder,
		Color:      theme.Cfg.ColorPanel,
		Content: []gui.View{
			// Brand identity (clean text only — no logo box)
			gui.Column(gui.ContainerCfg{
				ID:         "brand",
				Sizing:     gui.FitFit,
				Spacing:    gui.NoSpacing,
				Padding:    gui.NoPadding,
				SizeBorder: gui.NoBorder,
				Content: []gui.View{
					gui.Text(gui.TextCfg{
						Text:      "Auto-Email",
						TextStyle: theme.TextStyleTitleSmall,
					}),
					gui.Text(gui.TextCfg{
						Text:      "Batch Mailer",
						TextStyle: theme.TextStyleCaption,
					}),
				},
			}),

			// Centered navigation
			gui.Row(gui.ContainerCfg{
				Sizing:     gui.FillFit,
				HAlign:     gui.HAlignCenter,
				Padding:    gui.NoPadding,
				SizeBorder: gui.NoBorder,
				Content: []gui.View{
					gui.SegmentedControl(gui.SegmentedControlCfg{
						ID:        "nav-tabs",
						Value:     a.ActiveTab,
						A11YCfg:   gui.A11YCfg{A11YLabel: "Workspace sections"},
						Options: []gui.SegmentOption{
							{Label: "Compose", Value: TabCompose, Icon: gui.IconMail},
							{Label: recLabel, Value: TabRecipients, Icon: gui.IconUsers},
							{Label: "SMTP", Value: TabSMTP, Icon: gui.IconKey},
							{Label: "Templates & CLI", Value: TabTemplates, Icon: gui.IconTerminal},
						},
						OnSelect: func(val string, ctx gui.EventCtx) {
							st := gui.State[App](ctx.Window)
							st.ActiveTab = val
							if val == TabTemplates {
								st.ReloadProfiles()
							}
							_ = st.SaveSession()
							ctx.Consume()
						},
					}),
				},
			}),

			// Right status pill & theme switch
			gui.Row(gui.ContainerCfg{
				ID:         "header-actions",
				Sizing:     gui.FitFit,
				Spacing:    gui.SpacingSmall,
				VAlign:     gui.VAlignMiddle,
				Padding:    gui.NoPadding,
				SizeBorder: gui.NoBorder,
				Content: []gui.View{
					gui.Button(gui.ButtonCfg{
						ID:         "smtp-status-pill",
						Variant:    gui.ButtonSecondary,
						Color:      smtpPillColor,
						SizeBorder: gui.NoBorder,
						Radius:     gui.RadiusPx(16),
						Padding:    gui.NewPadding(gui.PadSmall, gui.PadMedium, gui.PadSmall, gui.PadMedium),
						A11YCfg:    gui.A11YCfg{A11YLabel: smtpPillLabel},
						OnClick: func(ctx gui.EventCtx) {
							gui.State[App](ctx.Window).ActiveTab = TabSMTP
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
									gui.Badge(gui.BadgeCfg{Dot: true, Color: smtpDotColor}),
									gui.Text(gui.TextCfg{
										Text:      smtpPillLabel,
										TextStyle: theme.TextStyleBodySmall,
									}),
								},
							}),
						},
					}),
					gui.Button(gui.ButtonCfg{
						ID:        "theme-toggle",
						Variant:   gui.ButtonGhost,
						Padding:   gui.PaddingSmall,
						A11YCfg:   gui.A11YCfg{A11YLabel: themeTip},
						OnClick: func(ctx gui.EventCtx) {
							st := gui.State[App](ctx.Window)
							st.IsDark = !st.IsDark
							st.Settings.Dark = st.IsDark
							applyTheme(ctx.Window, st.IsDark)
							if !st.OfflineMode {
								_ = gui.SaveSettings(ctx.Window, st.Settings)
							}
							ctx.Consume()
						},
						Content: []gui.View{
							gui.Text(gui.TextCfg{
								Text:      themeIcon,
								TextStyle: theme.TextStyleIconMedium,
							}),
						},
					}),
				},
			}),
		},
	})
}

func footerBar(w *gui.Window, a *App, theme gui.Theme) gui.View {
	var leftContent []gui.View
	if a.Sending {
		pct := float32(0)
		if a.SendTotal > 0 {
			pct = float32(a.SendDone) / float32(a.SendTotal)
		}
		leftContent = append(leftContent,
			gui.Row(gui.ContainerCfg{
				Sizing:     gui.FitFit,
				Spacing:    gui.SpacingMedium,
				VAlign:     gui.VAlignMiddle,
				Padding:    gui.NoPadding,
				SizeBorder: gui.NoBorder,
				Content: []gui.View{
					gui.ProgressBar(gui.ProgressBarCfg{
						ID:       "send-progress",
						Width:    200,
						Percent:  pct,
						TextShow: true,
					}),
					gui.Text(gui.TextCfg{
						Text:      fmt.Sprintf("Processing %d of %d...", a.SendDone, a.SendTotal),
						TextStyle: theme.TextStyleBodySmall,
					}),
				},
			}),
		)
	} else if a.LastReport != nil {
		statusStyle := theme.TextStyleSuccess
		summary := fmt.Sprintf("Last run: %d of %d sent", a.LastReport.Sent, a.LastReport.Total)
		if a.LastReport.DryRun {
			summary = fmt.Sprintf("Dry run: %d of %d rendered cleanly", a.LastReport.Sent, a.LastReport.Total)
		}
		if a.LastReport.Failed > 0 {
			statusStyle = theme.TextStyleError
			summary = fmt.Sprintf("Last run: %d sent, %d failed of %d", a.LastReport.Sent, a.LastReport.Failed, a.LastReport.Total)
		}
		leftContent = append(leftContent,
			gui.Row(gui.ContainerCfg{
				Sizing:     gui.FitFit,
				Spacing:    gui.SpacingSmall,
				VAlign:     gui.VAlignMiddle,
				Padding:    gui.NoPadding,
				SizeBorder: gui.NoBorder,
				Content: []gui.View{
					gui.Text(gui.TextCfg{Text: summary, TextStyle: statusStyle}),
					gui.Button(gui.ButtonCfg{
						ID:      "view-log-btn",
						Variant: gui.ButtonGhost,
						Label:   "View Log",
						Padding: gui.NewPadding(gui.PadSmall, gui.PadSmall, gui.PadSmall, gui.PadSmall),
						OnClick: func(ctx gui.EventCtx) {
							showLogDialog(ctx.Window)
							ctx.Consume()
						},
					}),
				},
			}),
		)
	} else {
		modeNote := "Dry Run enabled (safe preview)"
		if !a.DryRun {
			modeNote = "Live SMTP send"
		}
		info := fmt.Sprintf("%s  ·  %s", a.LastSavedLabel, modeNote)
		leftContent = append(leftContent,
			gui.Text(gui.TextCfg{
				Text:      info,
				TextStyle: theme.TextStyleSecondary,
			}),
		)
	}

	ctaLabel := "Run Dry Preview"
	if !a.DryRun {
		count := len(a.ParsedRecipients)
		if count == 1 {
			ctaLabel = "Send 1 Email"
		} else {
			ctaLabel = fmt.Sprintf("Send %d Emails", count)
		}
	}

	var rightButtons []gui.View
	rightButtons = append(rightButtons,
		gui.Switch(gui.SwitchCfg{
			ID:       "dry-run-toggle",
			Label:    "Dry Run",
			Selected: a.DryRun,
			OnClick: func(ctx gui.EventCtx) {
				st := gui.State[App](ctx.Window)
				st.DryRun = !st.DryRun
				_ = st.SaveSession()
				ctx.Consume()
			},
		}),
	)

	if a.Sending {
		rightButtons = append(rightButtons,
			gui.Button(gui.ButtonCfg{
				ID:      "cancel-send-btn",
				Variant: gui.ButtonDanger,
				Label:   "Cancel",
				OnClick: func(ctx gui.EventCtx) {
					st := gui.State[App](ctx.Window)
					if st.cancelSendFn != nil {
						st.cancelSendFn()
					}
					ctx.Consume()
				},
			}),
		)
	} else {
		rightButtons = append(rightButtons,
			gui.Button(gui.ButtonCfg{
				ID:        "primary-run-btn",
				Variant:   gui.ButtonPrimary,
				Label:     ctaLabel,
				A11YCfg:   gui.A11YCfg{A11YLabel: ctaLabel},
				OnClick: func(ctx gui.EventCtx) {
					st := gui.State[App](ctx.Window)
					if st.DryRun {
						st.startBatchRun(ctx.Window)
					} else {
						confirmLiveSend(ctx.Window, st)
					}
					ctx.Consume()
				},
			}),
		)
	}

	return gui.Row(gui.ContainerCfg{
		ID:         "footer",
		Sizing:     gui.FillFit,
		Padding:    gui.NewPadding(gui.PadMedium, gui.PadLarge, gui.PadMedium, gui.PadLarge),
		Spacing:    gui.SpacingMedium,
		VAlign:     gui.VAlignMiddle,
		SizeBorder: gui.NoBorder,
		Color:      theme.Cfg.ColorPanel,
		Content: []gui.View{
			gui.Row(gui.ContainerCfg{
				Sizing:     gui.FillFit,
				VAlign:     gui.VAlignMiddle,
				Padding:    gui.NoPadding,
				SizeBorder: gui.NoBorder,
				Content:    leftContent,
			}),
			gui.Row(gui.ContainerCfg{
				Sizing:     gui.FitFit,
				Spacing:    gui.SpacingMedium,
				VAlign:     gui.VAlignMiddle,
				Padding:    gui.NoPadding,
				SizeBorder: gui.NoBorder,
				Content:    rightButtons,
			}),
		},
	})
}

func confirmLiveSend(w *gui.Window, a *App) {
	a.Recompute()
	if len(a.ParsedRecipients) == 0 {
		w.Toast(gui.ToastCfg{Title: "No valid recipients", Body: a.RecipientsErr, Severity: gui.ToastWarning})
		a.ActiveTab = TabRecipients
		return
	}
	if !a.IsSMTPReady() {
		w.Toast(gui.ToastCfg{Title: "SMTP setup needed", Body: "Add your SMTP host and sender address first.", Severity: gui.ToastWarning})
		a.ActiveTab = TabSMTP
		return
	}
	count := len(a.ParsedRecipients)
	from := a.SMTPFrom
	if from == "" {
		from = a.SMTPUser
	}
	w.Dialog(gui.DialogCfg{
		ID:            "confirm-send-dialog",
		DialogType:    gui.DialogConfirm,
		Title:         fmt.Sprintf("Send %d email(s)?", count),
		Body:          fmt.Sprintf("This will deliver real emails via %s as %s. Toggle Dry Run on if you only want to preview.", a.SMTPHost, from),
		DefaultButton: gui.DialogButtonNo,
		OnOkYes: func(win *gui.Window) {
			gui.State[App](win).startBatchRun(win)
		},
	})
}

func showLogDialog(w *gui.Window) {
	w.Dialog(gui.DialogCfg{
		ID:         "send-log-dialog",
		DialogType: gui.DialogCustom,
		Title:      "Batch Run Log",
		Width:      620,
		Height:     380,
		CustomView: func(win *gui.Window) gui.View {
			theme := gui.CurrentTheme()
			st := gui.State[App](win)
			var rows []gui.View
			for _, r := range st.SendLogs {
				badgeVar := gui.BadgeInfo
				badgeTxt := "DRY-RUN"
				detail := r.Subject
				switch r.Status {
				case "sent":
					badgeVar = gui.BadgeSuccess
					badgeTxt = "SENT"
				case "failed":
					badgeVar = gui.BadgeError
					badgeTxt = "FAIL"
					detail = r.Error
				}
				rows = append(rows, gui.Row(gui.ContainerCfg{
					Sizing:     gui.FillFit,
					Spacing:    gui.SpacingSmall,
					VAlign:     gui.VAlignMiddle,
					Padding:    gui.PaddingSmall,
					Color:      theme.Cfg.ColorInterior,
					SizeBorder: gui.NoBorder,
					Radius:     gui.RadiusSmall,
					Content: []gui.View{
						gui.Badge(gui.BadgeCfg{Label: badgeTxt, Variant: badgeVar}),
						gui.Text(gui.TextCfg{Text: r.Email, TextStyle: theme.TextStyleBodySmall.Bold()}),
						gui.Text(gui.TextCfg{Text: detail, TextStyle: theme.TextStyleSecondary, Mode: gui.TextModeWrap}),
					},
				}))
			}
			if len(rows) == 0 {
				rows = append(rows, gui.Text(gui.TextCfg{Text: "No entries yet.", TextStyle: theme.TextStyleSecondary}))
			}
			return gui.Column(gui.ContainerCfg{
				ID:         "log-scroll",
				Sizing:     gui.FillFill,
				Spacing:    gui.SpacingSmall,
				Padding:    gui.NoPadding,
				SizeBorder: gui.NoBorder,
				Scrollable: true,
				Content:    rows,
			})
		},
	})
}

func card(id string, theme gui.Theme, content ...gui.View) gui.View {
	return gui.Column(gui.ContainerCfg{
		ID:          id,
		Sizing:      gui.FillFit,
		Padding:     theme.PaddingLarge,
		Spacing:     gui.SpacingMedium,
		Color:       theme.Cfg.ColorPanel,
		ColorBorder: theme.Cfg.ColorBorder,
		SizeBorder:  gui.BorderThin,
		Radius:      gui.RadiusMedium,
		Content:     content,
	})
}

func sectionHeading(title, subtitle string, theme gui.Theme) gui.View {
	items := []gui.View{
		gui.Text(gui.TextCfg{Text: title, TextStyle: theme.TextStyleTitleSmall}),
	}
	if subtitle != "" {
		items = append(items, gui.Text(gui.TextCfg{
			Text:      subtitle,
			TextStyle: theme.TextStyleSecondary,
			Mode:      gui.TextModeWrap,
		}))
	}
	return gui.Column(gui.ContainerCfg{
		Sizing:     gui.FillFit,
		Spacing:    gui.SpacingTight,
		Padding:    gui.NoPadding,
		SizeBorder: gui.NoBorder,
		Content:    items,
	})
}

func iconStyle(base gui.TextStyle, color gui.Color) gui.TextStyle {
	base.Color = color
	return base
}
