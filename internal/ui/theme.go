package ui

import (
	"image/color"
	"os"
	"path/filepath"
	"sync"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"
)

// Version is shown in the title bar and About dialog. Override at build time
// with: go build -ldflags "-X envidev/internal/ui.Version=1.2.3".
var Version = "0.2.0"

var (
	themeOnce  sync.Once
	appTheme   fyne.Theme
	fontCache  map[string]fyne.Resource
	fontCacheM sync.Mutex
)

// LaragonTheme returns a flat, light Windows-style theme that approximates the
// Laragon look: gray chrome, square corners, Segoe UI and green accents.
func LaragonTheme() fyne.Theme {
	themeOnce.Do(func() {
		appTheme = &flatTheme{base: theme.LightTheme()}
	})
	return appTheme
}

type flatTheme struct {
	base fyne.Theme
}

var (
	colBackground  = color.NRGBA{R: 0xF3, G: 0xF3, B: 0xF3, A: 0xFF}
	colButton      = color.NRGBA{R: 0xE1, G: 0xE1, B: 0xE1, A: 0xFF}
	colForeground  = color.NRGBA{R: 0x21, G: 0x21, B: 0x21, A: 0xFF}
	colInput       = color.NRGBA{R: 0xFF, G: 0xFF, B: 0xFF, A: 0xFF}
	colInputBorder = color.NRGBA{R: 0xC0, G: 0xC0, B: 0xC0, A: 0xFF}
	colSeparator   = color.NRGBA{R: 0xD8, G: 0xD8, B: 0xD8, A: 0xFF}
	colGreen       = color.NRGBA{R: 0x2E, G: 0x7D, B: 0x32, A: 0xFF}
	colGreenLight  = color.NRGBA{R: 0xC8, G: 0xE6, B: 0xC9, A: 0xFF}
	colDisabled    = color.NRGBA{R: 0x9E, G: 0x9E, B: 0x9E, A: 0xFF}
	colDisabledBtn = color.NRGBA{R: 0xEC, G: 0xEC, B: 0xEC, A: 0xFF}
	colPlaceholder = color.NRGBA{R: 0x75, G: 0x75, B: 0x75, A: 0xFF}
	colError       = color.NRGBA{R: 0xC6, G: 0x28, B: 0x28, A: 0xFF}
	colWarning     = color.NRGBA{R: 0xEF, G: 0x6C, B: 0x00, A: 0xFF}
	colWhite       = color.NRGBA{R: 0xFF, G: 0xFF, B: 0xFF, A: 0xFF}
	colHeader      = color.NRGBA{R: 0xF7, G: 0xF7, B: 0xF7, A: 0xFF}
	colShadow      = color.NRGBA{R: 0x00, G: 0x00, B: 0x00, A: 0x18}
	colOverlay     = color.NRGBA{R: 0x00, G: 0x00, B: 0x00, A: 0x60}
	colHover       = color.NRGBA{R: 0x00, G: 0x00, B: 0x00, A: 0x0F}
	colPressed     = color.NRGBA{R: 0x00, G: 0x00, B: 0x00, A: 0x1E}
	colScroll      = color.NRGBA{R: 0x9E, G: 0x9E, B: 0x9E, A: 0xB0}
	colScrollBg    = color.NRGBA{R: 0x00, G: 0x00, B: 0x00, A: 0x00}
	colHyperlink   = color.NRGBA{R: 0x15, G: 0x65, B: 0xC0, A: 0xFF}
)

func (t *flatTheme) Color(name fyne.ThemeColorName, _ fyne.ThemeVariant) color.Color {
	switch name {
	case theme.ColorNameBackground:
		return colBackground
	case theme.ColorNameButton:
		return colButton
	case theme.ColorNameDisabledButton:
		return colDisabledBtn
	case theme.ColorNameForeground:
		return colForeground
	case theme.ColorNameForegroundOnPrimary, theme.ColorNameForegroundOnError,
		theme.ColorNameForegroundOnSuccess, theme.ColorNameForegroundOnWarning:
		return colWhite
	case theme.ColorNamePrimary, theme.ColorNameFocus:
		return colGreen
	case theme.ColorNameHyperlink:
		return colHyperlink
	case theme.ColorNameSelection:
		return colGreenLight
	case theme.ColorNameHover:
		return colHover
	case theme.ColorNamePressed:
		return colPressed
	case theme.ColorNameDisabled:
		return colDisabled
	case theme.ColorNamePlaceHolder:
		return colPlaceholder
	case theme.ColorNameInputBackground:
		return colInput
	case theme.ColorNameInputBorder:
		return colInputBorder
	case theme.ColorNameMenuBackground:
		return colWhite
	case theme.ColorNameOverlayBackground:
		return colOverlay
	case theme.ColorNameError:
		return colError
	case theme.ColorNameSuccess:
		return colGreen
	case theme.ColorNameWarning:
		return colWarning
	case theme.ColorNameSeparator:
		return colSeparator
	case theme.ColorNameShadow:
		return colShadow
	case theme.ColorNameHeaderBackground:
		return colHeader
	case theme.ColorNameScrollBar:
		return colScroll
	case theme.ColorNameScrollBarBackground:
		return colScrollBg
	case theme.ColorNameInnerWindowBorder, theme.ColorNameInnerWindowBorderInactive:
		return colInputBorder
	}
	return t.base.Color(name, theme.VariantLight)
}

func (t *flatTheme) Font(style fyne.TextStyle) fyne.Resource {
	if style.Monospace {
		if r := systemFont("consola.ttf"); r != nil {
			return r
		}
		return t.base.Font(style)
	}
	switch {
	case style.Bold && style.Italic:
		if r := systemFont("segoeuiz.ttf"); r != nil {
			return r
		}
	case style.Bold:
		if r := systemFont("segoeuib.ttf"); r != nil {
			return r
		}
	case style.Italic:
		if r := systemFont("segoeuii.ttf"); r != nil {
			return r
		}
	default:
		if r := systemFont("segoeui.ttf"); r != nil {
			return r
		}
	}
	return t.base.Font(style)
}

func (t *flatTheme) Icon(name fyne.ThemeIconName) fyne.Resource {
	return t.base.Icon(name)
}

func (t *flatTheme) Size(name fyne.ThemeSizeName) float32 {
	switch name {
	case theme.SizeNameText:
		return 14
	case theme.SizeNameHeadingText:
		return 20
	case theme.SizeNameSubHeadingText:
		return 16
	case theme.SizeNameCaptionText:
		return 12
	case theme.SizeNamePadding:
		return 6
	case theme.SizeNameInnerPadding:
		return 6
	case theme.SizeNameLineSpacing:
		return 4
	case theme.SizeNameInlineIcon:
		return 16
	case theme.SizeNameSeparatorThickness:
		return 1
	case theme.SizeNameInputBorder:
		return 1
	case theme.SizeNameButtonRadius:
		return 2
	case theme.SizeNameInputRadius:
		return 2
	case theme.SizeNameSelectionRadius:
		return 2
	case theme.SizeNameCardRadius:
		return 3
	case theme.SizeNameDialogRadius:
		return 4
	case theme.SizeNamePopupRadius, theme.SizeNameMenuRadius:
		return 2
	case theme.SizeNameScrollBarRadius:
		return 4
	}
	return t.base.Size(name)
}

// systemFont loads a font from the Windows font directory once and caches it.
// Returns nil when the font is not available (non-Windows builds fall back to
// the bundled Fyne font).
func systemFont(name string) fyne.Resource {
	fontCacheM.Lock()
	defer fontCacheM.Unlock()

	if r, ok := fontCache[name]; ok {
		return r
	}
	dir := os.Getenv("WINDIR")
	if dir == "" {
		dir = `C:\Windows`
	}
	path := filepath.Join(dir, "Fonts", name)
	data, err := os.ReadFile(path)
	if err != nil {
		if fontCache == nil {
			fontCache = map[string]fyne.Resource{}
		}
		fontCache[name] = nil
		return nil
	}
	r := fyne.NewStaticResource(name, data)
	if fontCache == nil {
		fontCache = map[string]fyne.Resource{}
	}
	fontCache[name] = r
	return r
}
