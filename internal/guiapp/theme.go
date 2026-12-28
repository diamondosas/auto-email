package guiapp

import "github.com/go-gui-org/go-gui/gui"

// buildTheme creates a pure monochrome theme using only black, white, and
// neutral shades of gray — high contrast, calm, and completely free of purple/blue.
func buildTheme(dark bool) gui.Theme {
	var cfg gui.ThemeCfg
	if dark {
		cfg = gui.ThemeDark.Cfg
		cfg.ColorBackground = gui.RGB(10, 10, 10)
		cfg.ColorPanel = gui.RGB(20, 20, 20)
		cfg.ColorInterior = gui.RGB(30, 30, 30)
		cfg.ColorHover = gui.RGB(42, 42, 42)
		cfg.ColorActive = gui.RGB(52, 52, 52)
		cfg.ColorBorder = gui.RGB(48, 48, 48)
		cfg.ColorBorderFocus = gui.RGB(200, 200, 200)
		cfg.ColorSeparator = gui.RGB(36, 36, 36)

		cfg.ColorAccent = gui.RGB(245, 245, 245)
		cfg.ColorAccentHover = gui.RGB(224, 224, 224)
		cfg.ColorAccentPressed = gui.RGB(200, 200, 200)
		cfg.ColorAccentSubtle = gui.RGB(40, 40, 40)
		cfg.ColorTextOnAccent = gui.RGB(10, 10, 10)

		cfg.ColorSelect = cfg.ColorAccent
		cfg.ColorTextOnSelect = cfg.ColorTextOnAccent

		cfg.ColorSuccess = gui.RGB(230, 230, 230)
		cfg.ColorSuccessSubtle = gui.RGB(36, 36, 36)
		cfg.ColorWarning = gui.RGB(160, 160, 160)
		cfg.ColorWarningSubtle = gui.RGB(34, 34, 34)
		cfg.ColorError = gui.RGB(210, 210, 210)
		cfg.ColorErrorSubtle = gui.RGB(44, 44, 44)
	} else {
		cfg = gui.ThemeLight.Cfg
		cfg.ColorBackground = gui.RGB(245, 245, 245)
		cfg.ColorPanel = gui.RGB(255, 255, 255)
		cfg.ColorInterior = gui.RGB(236, 236, 236)
		cfg.ColorHover = gui.RGB(224, 224, 224)
		cfg.ColorActive = gui.RGB(212, 212, 212)
		cfg.ColorBorder = gui.RGB(212, 212, 212)
		cfg.ColorBorderFocus = gui.RGB(30, 30, 30)
		cfg.ColorSeparator = gui.RGB(228, 228, 228)

		cfg.ColorAccent = gui.RGB(18, 18, 18)
		cfg.ColorAccentHover = gui.RGB(42, 42, 42)
		cfg.ColorAccentPressed = gui.RGB(64, 64, 64)
		cfg.ColorAccentSubtle = gui.RGB(228, 228, 228)
		cfg.ColorTextOnAccent = gui.RGB(250, 250, 250)

		cfg.ColorSelect = cfg.ColorAccent
		cfg.ColorTextOnSelect = cfg.ColorTextOnAccent

		cfg.ColorSuccess = gui.RGB(32, 32, 32)
		cfg.ColorSuccessSubtle = gui.RGB(232, 232, 232)
		cfg.ColorWarning = gui.RGB(105, 105, 105)
		cfg.ColorWarningSubtle = gui.RGB(235, 235, 235)
		cfg.ColorError = gui.RGB(45, 45, 45)
		cfg.ColorErrorSubtle = gui.RGB(226, 226, 226)
	}
	return gui.ThemeMaker(cfg)
}

// accentFG returns the high-contrast foreground color paired with ColorAccent.
func accentFG(dark bool) gui.Color {
	if dark {
		return gui.RGB(10, 10, 10)
	}
	return gui.RGB(250, 250, 250)
}

func applyTheme(w *gui.Window, dark bool) {
	w.SetTheme(buildTheme(dark))
}
