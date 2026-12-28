package guiapp

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/go-gui-org/go-gui/gui"
)

func recipientsView(w *gui.Window, a *App, theme gui.Theme) gui.View {
	countBadge := gui.Badge(gui.BadgeCfg{
		Label:   fmt.Sprintf("%d valid", len(a.ParsedRecipients)),
		Variant: gui.BadgeSuccess,
	})
	if a.RecipientsErr != "" {
		countBadge = gui.Badge(gui.BadgeCfg{
			Label:   "Invalid input",
			Variant: gui.BadgeError,
		})
	}

	var parsedRows []gui.View
	if a.RecipientsErr != "" {
		parsedRows = append(parsedRows,
			gui.Column(gui.ContainerCfg{
				Sizing:     gui.FillFit,
				Padding:    theme.PaddingMedium,
				Radius:     gui.RadiusSmall,
				Color:      theme.Cfg.ColorErrorSubtle,
				SizeBorder: gui.NoBorder,
				Content: []gui.View{
					gui.Text(gui.TextCfg{
						Text:      a.RecipientsErr,
						TextStyle: theme.TextStyleError,
						Mode:      gui.TextModeWrap,
					}),
				},
			}),
		)
	} else {
		limit := len(a.ParsedRecipients)
		if limit > 50 {
			limit = 50
		}
		for i := 0; i < limit; i++ {
			rec := a.ParsedRecipients[i]
			var extras []string
			for k, v := range rec.Vars {
				if k == "email" || k == "name" || v == "" {
					continue
				}
				extras = append(extras, fmt.Sprintf("%s=%s", k, v))
			}
			sort.Strings(extras)
			extraText := strings.Join(extras, "  ·  ")

			nameText := rec.Name
			if nameText == "" {
				nameText = "—"
			}

			rowItems := []gui.View{
				gui.Text(gui.TextCfg{
					Text:      fmt.Sprintf("%d", i+1),
					TextStyle: theme.TextStyleCaption,
				}),
				gui.Text(gui.TextCfg{
					Text:      rec.Email,
					TextStyle: theme.TextStyleBodySmall.Bold(),
				}),
				gui.Text(gui.TextCfg{
					Text:      nameText,
					TextStyle: theme.TextStyleSecondary,
				}),
			}
			if extraText != "" {
				rowItems = append(rowItems,
					gui.Row(gui.ContainerCfg{
						Sizing:     gui.FillFit,
						HAlign:     gui.HAlignEnd,
						Padding:    gui.NoPadding,
						SizeBorder: gui.NoBorder,
						Content: []gui.View{
							gui.Text(gui.TextCfg{
								Text:      extraText,
								TextStyle: theme.TextStyleCodeTiny,
							}),
						},
					}),
				)
			}

			parsedRows = append(parsedRows,
				gui.Row(gui.ContainerCfg{
					Sizing:     gui.FillFit,
					Spacing:    gui.SpacingMedium,
					VAlign:     gui.VAlignMiddle,
					Padding:    gui.NewPadding(gui.PadSmall, gui.PadMedium, gui.PadSmall, gui.PadMedium),
					Color:      theme.Cfg.ColorInterior,
					SizeBorder: gui.NoBorder,
					Radius:     gui.RadiusSmall,
					Content:    rowItems,
				}),
			)
		}
		if len(a.ParsedRecipients) > limit {
			parsedRows = append(parsedRows,
				gui.Text(gui.TextCfg{
					Text:      fmt.Sprintf("... and %d more recipient(s).", len(a.ParsedRecipients)-limit),
					TextStyle: theme.TextStyleCaption,
				}),
			)
		}
	}

	return gui.Row(gui.ContainerCfg{
		ID:         "recipients-layout",
		Sizing:     gui.FillFit,
		Spacing:    gui.SpacingLarge,
		VAlign:     gui.VAlignTop,
		Padding:    gui.NoPadding,
		SizeBorder: gui.NoBorder,
		Content: []gui.View{
			card("recipients-editor-card", theme,
				gui.Row(gui.ContainerCfg{
					Sizing:     gui.FillFit,
					VAlign:     gui.VAlignMiddle,
					Padding:    gui.NoPadding,
					SizeBorder: gui.NoBorder,
					Content: []gui.View{
						sectionHeading("Recipients", "Paste plain emails (one per line) or CSV rows with custom columns.", theme),
						countBadge,
					},
				}),
				gui.Row(gui.ContainerCfg{
					Sizing:     gui.FillFit,
					Spacing:    gui.SpacingSmall,
					Padding:    gui.NoPadding,
					SizeBorder: gui.NoBorder,
					Content: []gui.View{
						gui.Button(gui.ButtonCfg{
							ID:      "load-recipients-btn",
							Variant: gui.ButtonSecondary,
							Label:   "Load File",
							OnClick: func(ctx gui.EventCtx) {
								ctx.Window.NativeOpenDialog(gui.NativeOpenDialogCfg{
									Title: "Open recipients file",
									Filters: []gui.NativeFileFilter{
										{Name: "Recipients", Extensions: []string{"csv", "txt"}},
									},
									OnDone: func(res gui.NativeDialogResult, win *gui.Window) {
										if res.Status != gui.DialogOK || len(res.Paths) == 0 {
											return
										}
										path := res.Paths[0].Path
										data, err := os.ReadFile(path)
										if err != nil {
											win.Toast(gui.ToastCfg{Title: "Read failed", Body: err.Error(), Severity: gui.ToastError})
											return
										}
										st := gui.State[App](win)
										st.RecipientsFile = path
										st.RecipientsRaw = string(data)
										st.Recompute()
										_ = st.SaveSession()
										win.Toast(gui.ToastCfg{Title: "Recipients loaded", Body: filepath.Base(path), Severity: gui.ToastSuccess})
									},
								})
								ctx.Consume()
							},
						}),
						gui.Button(gui.ButtonCfg{
							ID:      "save-recipients-btn",
							Variant: gui.ButtonSecondary,
							Label:   "Save File",
							OnClick: func(ctx gui.EventCtx) {
								st := gui.State[App](ctx.Window)
								raw := st.RecipientsRaw
								ctx.Window.NativeSaveDialog(gui.NativeSaveDialogCfg{
									Title:            "Save recipients file",
									DefaultName:      "recipients.csv",
									DefaultExtension: "csv",
									ConfirmOverwrite: true,
									OnDone: func(res gui.NativeDialogResult, win *gui.Window) {
										if res.Status != gui.DialogOK || len(res.Paths) == 0 {
											return
										}
										path := res.Paths[0].Path
										if err := os.WriteFile(path, []byte(raw), 0o600); err != nil {
											win.Toast(gui.ToastCfg{Title: "Save failed", Body: err.Error(), Severity: gui.ToastError})
											return
										}
										gui.State[App](win).RecipientsFile = path
										win.Toast(gui.ToastCfg{Title: "Recipients saved", Body: filepath.Base(path), Severity: gui.ToastSuccess})
									},
								})
								ctx.Consume()
							},
						}),
						gui.Button(gui.ButtonCfg{
							ID:      "sample-recipients-btn",
							Variant: gui.ButtonGhost,
							Label:   "Use Sample",
							OnClick: func(ctx gui.EventCtx) {
								st := gui.State[App](ctx.Window)
								st.RecipientsRaw = sampleRecipients
								st.Recompute()
								ctx.Consume()
							},
						}),
						gui.Button(gui.ButtonCfg{
							ID:      "clear-recipients-btn",
							Variant: gui.ButtonGhost,
							Label:   "Clear",
							OnClick: func(ctx gui.EventCtx) {
								st := gui.State[App](ctx.Window)
								st.RecipientsRaw = ""
								st.Recompute()
								ctx.Consume()
							},
						}),
					},
				}),
				gui.Input(gui.InputCfg{
					ID:          "recipients-input",
					Mode:        gui.InputMultiline,
					Scrollable:  true,
					Text:        a.RecipientsRaw,
					Placeholder: "email,name,company\nalice@example.com,Alice,Example Corp",
					Sizing:      gui.FillFixed,
					Height:      280,
					TextStyle:   theme.TextStyleCode,
					OnTextChanged: func(val string, ctx gui.EventCtx) {
						st := gui.State[App](ctx.Window)
						st.RecipientsRaw = val
						st.Recompute()
						ctx.Consume()
					},
				}),
				gui.Text(gui.TextCfg{
					Text:      "Lines starting with # and blank lines are ignored. First CSV row sets variable names.",
					TextStyle: theme.TextStyleCaption,
				}),
			),

			card("recipients-preview-card", theme,
				sectionHeading("Parsed Preview", "Instant validation before anything is sent.", theme),
				gui.Column(gui.ContainerCfg{
					ID:         "recipients-parsed-list",
					Sizing:     gui.FillFixed,
					Height:     354,
					Spacing:    gui.SpacingSmall,
					Padding:    gui.NoPadding,
					SizeBorder: gui.NoBorder,
					Scrollable: true,
					Content:    parsedRows,
				}),
			),
		},
	})
}
