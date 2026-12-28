package ui

import (
	_ "embed"
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/theme"
)

// Theme is Stillwater's look: a Material 3 colour scheme built from a calm
// teal (light and dark, following the OS setting), the Roboto / Roboto Mono typefaces and the
// Material type scale. Fyne's built-in icons are already Material Design icons.
type Theme struct{}

//go:embed fonts/Roboto-Regular.ttf
var robotoRegular []byte

//go:embed fonts/Roboto-Bold.ttf
var robotoBold []byte

//go:embed fonts/Roboto-Italic.ttf
var robotoItalic []byte

//go:embed fonts/Roboto-BoldItalic.ttf
var robotoBoldItalic []byte

//go:embed fonts/RobotoMono-Regular.ttf
var robotoMono []byte

var (
	fontRegular    = fyne.NewStaticResource("Roboto-Regular.ttf", robotoRegular)
	fontBold       = fyne.NewStaticResource("Roboto-Bold.ttf", robotoBold)
	fontItalic     = fyne.NewStaticResource("Roboto-Italic.ttf", robotoItalic)
	fontBoldItalic = fyne.NewStaticResource("Roboto-BoldItalic.ttf", robotoBoldItalic)
	fontMono       = fyne.NewStaticResource("RobotoMono-Regular.ttf", robotoMono)
)

// App-specific colour roles, resolved per variant like Fyne's own names.
const (
	colorRail            fyne.ThemeColorName = "m3SurfaceContainer"
	colorCard            fyne.ThemeColorName = "m3SurfaceContainerLowest"
	colorOutlineVariant  fyne.ThemeColorName = "m3OutlineVariant"
	colorOnSurfaceVar    fyne.ThemeColorName = "m3OnSurfaceVariant"
	colorPrimaryCont     fyne.ThemeColorName = "m3PrimaryContainer"
	colorOnPrimaryCont   fyne.ThemeColorName = "m3OnPrimaryContainer"
	colorSecondaryCont   fyne.ThemeColorName = "m3SecondaryContainer"
	colorOnSecondaryCont fyne.ThemeColorName = "m3OnSecondaryContainer"
	colorNewBall         fyne.ThemeColorName = "newItemsBall"
)

// Card text sizes: the grid cards use a title and body 25% larger than the
// matching Material steps, for easier scanning. Named so only the cards grow,
// not the feed-header title, which keeps the standard sub-heading size.
const (
	sizeCardTitle fyne.ThemeSizeName = "stillwaterCardTitle"
	sizeCardBody  fyne.ThemeSizeName = "stillwaterCardBody"
)

func hex(v uint32) color.NRGBA {
	return color.NRGBA{uint8(v >> 24), uint8(v >> 16), uint8(v >> 8), uint8(v)}
}

// Stillwater scheme: Material 3 tonal-spot scheme generated (material-color-utilities)
// from the source colour #3E7A80, a muted deep teal like still water. Values are RRGGBBAA.
var m3 = map[fyne.ThemeVariant]map[fyne.ThemeColorName]uint32{
	theme.VariantLight: {
		theme.ColorNameBackground:          0xF6FAFAFF, // surface
		theme.ColorNameForeground:          0x2A3435FF, // on-surface
		theme.ColorNamePrimary:             0x1B696FFF,
		theme.ColorNameForegroundOnPrimary: 0xE8FDFFFF,
		theme.ColorNameButton:              0xE1EAEBFF, // surface-container-high
		theme.ColorNameDisabledButton:      0x2A34351F, // on-surface 12%
		theme.ColorNameDisabled:            0x2A343561, // on-surface 38%
		theme.ColorNameError:               0xA83836FF,
		theme.ColorNameForegroundOnError:   0xFFF7F6FF,
		theme.ColorNameFocus:               0x1B696F80,
		theme.ColorNameHover:               0x2A343514, // state layer 8%
		theme.ColorNamePressed:             0x2A34351F, // state layer 12%
		theme.ColorNameInputBackground:     0xDAE5E6FF, // surface-container-highest
		theme.ColorNameInputBorder:         0x727D7EFF, // outline
		theme.ColorNameMenuBackground:      0xE7EFF0FF, // surface-container
		theme.ColorNameOverlayBackground:   0xE1EAEBFF, // dialogs: surface-container-high
		theme.ColorNameHeaderBackground:    0xE1EAEBFF,
		theme.ColorNamePlaceHolder:         0x566162FF, // on-surface-variant
		theme.ColorNameScrollBar:           0x727D7E99,
		theme.ColorNameSelection:           0x1B696F33,
		theme.ColorNameSeparator:           0xA9B4B5FF, // outline-variant
		theme.ColorNameShadow:              0x00000033,
		theme.ColorNameHyperlink:           0x1B696FFF,
		colorRail:                          0xE7EFF0FF,
		colorCard:                          0xFFFFFFFF,
		colorOutlineVariant:                0xA9B4B5FF,
		colorOnSurfaceVar:                  0x566162FF,
		colorPrimaryCont:                   0xA2EFF5FF, // active indicator: brighter teal
		colorOnPrimaryCont:                 0x002022FF,
		colorSecondaryCont:                 0xCCE8EAFF, // rail actions: soft teal
		colorOnSecondaryCont:               0x3D5659FF,
		colorNewBall:                       0x2F7AD6FF, // calm, clear blue
	},
	theme.VariantDark: {
		theme.ColorNameBackground:          0x0A0F10FF,
		theme.ColorNameForeground:          0xDDE7E8FF,
		theme.ColorNamePrimary:             0x9CCFD5FF,
		theme.ColorNameForegroundOnPrimary: 0x0D474CFF,
		theme.ColorNameButton:              0x192122FF,
		theme.ColorNameDisabledButton:      0xDDE7E81F,
		theme.ColorNameDisabled:            0xDDE7E861,
		theme.ColorNameError:               0xFA746FFF,
		theme.ColorNameForegroundOnError:   0x490006FF,
		theme.ColorNameFocus:               0x9CCFD580,
		theme.ColorNameHover:               0xDDE7E814,
		theme.ColorNamePressed:             0xDDE7E81F,
		theme.ColorNameInputBackground:     0x1E2729FF,
		theme.ColorNameInputBorder:         0x6D7778FF,
		theme.ColorNameMenuBackground:      0x131B1CFF,
		theme.ColorNameOverlayBackground:   0x192122FF,
		theme.ColorNameHeaderBackground:    0x192122FF,
		theme.ColorNamePlaceHolder:         0xA2ADAEFF,
		theme.ColorNameScrollBar:           0x6D777899,
		theme.ColorNameSelection:           0x9CCFD533,
		theme.ColorNameSeparator:           0x3F4A4BFF,
		theme.ColorNameShadow:              0x00000066,
		theme.ColorNameHyperlink:           0x9CCFD5FF,
		colorRail:                          0x131B1CFF,
		colorCard:                          0x0E1415FF, // surface-container-low (lowest is pure black)
		colorOutlineVariant:                0x3F4A4BFF,
		colorOnSurfaceVar:                  0xA2ADAEFF,
		colorPrimaryCont:                   0x004F54FF, // active indicator: deeper teal
		colorOnPrimaryCont:                 0xBCEBF1FF,
		colorSecondaryCont:                 0x273F42FF, // rail actions: dim teal
		colorOnSecondaryCont:               0xAAC4C7FF,
		colorNewBall:                       0x7DB4F2FF,
	},
}

// Color resolves a colour role for the light or dark variant, falling back to
// Fyne's default theme for any role Stillwater does not override.
func (Theme) Color(n fyne.ThemeColorName, v fyne.ThemeVariant) color.Color {
	scheme, ok := m3[v]
	if !ok {
		scheme = m3[theme.VariantLight]
	}
	if c, ok := scheme[n]; ok {
		return hex(c)
	}
	return theme.DefaultTheme().Color(n, v)
}

// Font returns the Roboto face for the given text style (Roboto Mono for
// monospace), and Fyne's default for symbol fonts.
func (Theme) Font(s fyne.TextStyle) fyne.Resource {
	switch {
	case s.Monospace:
		return fontMono
	case s.Symbol:
		return theme.DefaultTheme().Font(s)
	case s.Bold && s.Italic:
		return fontBoldItalic
	case s.Bold:
		return fontBold
	case s.Italic:
		return fontItalic
	}
	return fontRegular
}

// Icon returns Fyne's default icon for the name; Fyne's built-ins are already
// Material Design icons, so Stillwater does not replace them.
func (Theme) Icon(n fyne.ThemeIconName) fyne.Resource { return theme.DefaultTheme().Icon(n) }

// Size follows the Material 3 type scale and shape tokens where Fyne has a matching size.
func (Theme) Size(n fyne.ThemeSizeName) float32 {
	switch n {
	case theme.SizeNameText:
		return 14 // body medium
	case theme.SizeNameHeadingText:
		return 24 // headline small
	case theme.SizeNameSubHeadingText:
		return 16 // title medium
	case theme.SizeNameCaptionText:
		return 12 // body small
	case sizeCardTitle:
		return 20 // title medium (16) + 25%
	case sizeCardBody:
		return 15 // body small (12) + 25%
	case theme.SizeNameInputRadius:
		return 12 // shape: medium
	case theme.SizeNameSelectionRadius:
		return 8
	}
	return theme.DefaultTheme().Size(n)
}

// scaledTheme wraps the Stillwater theme to enlarge text and/or widen line
// spacing for one subtree only (the cards' body, the reader), applied with
// container.NewThemeOverride. A zero field leaves that aspect unchanged.
type scaledTheme struct {
	fyne.Theme
	textScale   float32 // multiplies every text size when > 0
	lineSpacing float32 // absolute between-line spacing when > 0 (default is 4)
}

func (s scaledTheme) Size(n fyne.ThemeSizeName) float32 {
	switch n {
	case theme.SizeNameText, theme.SizeNameHeadingText, theme.SizeNameSubHeadingText,
		theme.SizeNameCaptionText, sizeCardTitle, sizeCardBody:
		if s.textScale > 0 {
			return s.Theme.Size(n) * s.textScale
		}
	case theme.SizeNameLineSpacing:
		if s.lineSpacing > 0 {
			return s.lineSpacing
		}
	}
	return s.Theme.Size(n)
}

// Text-comfort tuning for the two reading surfaces.
const (
	cardBodyLineSpacing = 7    // card excerpt: ~+15% line-height (base 4)
	readerTextScale     = 1.25 // reader: +25% on all headings and body
	readerLineSpacing   = 16   // reader: generous line-height for comfortable reading
)

var (
	cardBodyTheme = scaledTheme{Theme: Theme{}, lineSpacing: cardBodyLineSpacing}
	readerTheme   = scaledTheme{Theme: Theme{}, textScale: readerTextScale, lineSpacing: readerLineSpacing}
)

func col(n fyne.ThemeColorName) color.Color { return theme.Color(n) }

func roundRect(c color.Color, r float32) *canvas.Rectangle {
	x := canvas.NewRectangle(c)
	x.CornerRadius = r
	return x
}
