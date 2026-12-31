package ui

import (
	_ "embed"
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"
)

// tok holds the colour tokens of theme Vault (dark), design-system/project/tokens.css.
var tok = struct {
	vault, ground, sunken, raised, hover, line, lineStrong    color.NRGBA
	ink, inkMuted, inkFaint                                   color.NRGBA
	key, onKey, keyText, keySoft, focus                       color.NRGBA
	charDigit, charSymbol                                     color.NRGBA
	danger, onDanger, dangerSoft, warn, onWarn, scrim, shadow color.NRGBA
}{
	vault:      color.NRGBA{0x07, 0x09, 0x0d, 0xff},
	ground:     color.NRGBA{0x0d, 0x11, 0x17, 0xff},
	sunken:     color.NRGBA{0x0a, 0x0e, 0x13, 0xff},
	raised:     color.NRGBA{0x14, 0x1a, 0x22, 0xff},
	hover:      color.NRGBA{0x1c, 0x24, 0x30, 0xff},
	line:       color.NRGBA{0x23, 0x2c, 0x38, 0xff},
	lineStrong: color.NRGBA{0x5b, 0x68, 0x78, 0xff},
	ink:        color.NRGBA{0xe9, 0xed, 0xf2, 0xff},
	inkMuted:   color.NRGBA{0xa2, 0xae, 0xbb, 0xff},
	inkFaint:   color.NRGBA{0x7d, 0x8a, 0x98, 0xff},
	key:        color.NRGBA{0x5f, 0xe3, 0xb4, 0xff},
	onKey:      color.NRGBA{0x04, 0x15, 0x0f, 0xff},
	keyText:    color.NRGBA{0x7f, 0xf0, 0xc6, 0xff},
	keySoft:    color.NRGBA{0x10, 0x30, 0x2a, 0xff},
	focus:      color.NRGBA{0x9f, 0xf5, 0xd6, 0xff},
	charDigit:  color.NRGBA{0x7f, 0xb2, 0xff, 0xff},
	charSymbol: color.NRGBA{0xff, 0xa3, 0x7c, 0xff},
	danger:     color.NRGBA{0xff, 0x6b, 0x6b, 0xff},
	onDanger:   color.NRGBA{0x1d, 0x04, 0x05, 0xff},
	dangerSoft: color.NRGBA{0x3a, 0x14, 0x18, 0xff},
	warn:       color.NRGBA{0xf2, 0xc5, 0x5c, 0xff},
	onWarn:     color.NRGBA{0x1d, 0x14, 0x04, 0xff},
	scrim:      color.NRGBA{0x03, 0x05, 0x08, 0xb8}, // 72 %
	shadow:     color.NRGBA{0x00, 0x00, 0x00, 0x8c}, // shadow-pop, 55 %
}

// Spacing, radius and size tokens.
const (
	space1, space2, space3, space4, space5 float32 = 4, 8, 12, 16, 20

	radiusXS, radiusSM, radiusMD, radiusLG float32 = 3, 6, 10, 16

	controlH     float32 = 44
	rowH         float32 = 56
	monogramSize float32 = 36
	paneWidth    float32 = 320
	dialogWidth  float32 = 420 // op-dialog max-width
	// ringRoom is the space a scroll leaves around its content for the focus ring, which is drawn
	// 4px outside a control; the scroll reaches the same distance out, so content does not move.
	ringRoom float32 = 6
)

// Colour names for text, so a Span can use a token Fyne has no name for.
const (
	colorInkMuted   fyne.ThemeColorName = "sandi-ink-muted"
	colorInkFaint   fyne.ThemeColorName = "sandi-ink-faint"
	colorKeyText    fyne.ThemeColorName = "sandi-key-text"
	colorOnKey      fyne.ThemeColorName = "sandi-on-key"
	colorOnDanger   fyne.ThemeColorName = "sandi-on-danger"
	colorCharDigit  fyne.ThemeColorName = "sandi-char-digit"
	colorCharSymbol fyne.ThemeColorName = "sandi-char-symbol"
	colorDanger     fyne.ThemeColorName = "sandi-danger"
)

// Type sizes from the tokens that Fyne has no name for.
const (
	sizeDisplay     fyne.ThemeSizeName = "sandi-display"      // 34
	sizeDialog      fyne.ThemeSizeName = "sandi-dialog-title" // 20
	sizeSmall       fyne.ThemeSizeName = "sandi-small"        // 14
	sizeLabel       fyne.ThemeSizeName = "sandi-label"        // 13
	sizeSecret      fyne.ThemeSizeName = "sandi-secret"       // 16
	sizeSecretLarge fyne.ThemeSizeName = "sandi-secret-large" // 22
)

var (
	//go:embed fonts/IBMPlexSans-Regular.ttf
	sansRegular []byte
	//go:embed fonts/IBMPlexSans-SemiBold.ttf
	sansSemiBold []byte
	//go:embed fonts/IBMPlexSans-Italic.ttf
	sansItalic []byte
	//go:embed fonts/IBMPlexSans-SemiBoldItalic.ttf
	sansSemiBoldItalic []byte
	//go:embed fonts/IBMPlexMono-Regular.ttf
	monoRegular []byte
	//go:embed fonts/IBMPlexMono-Medium.ttf
	monoMedium []byte
	//go:embed images/logo.png
	logoPNG []byte

	fontRegular        = fyne.NewStaticResource("IBMPlexSans-Regular.ttf", sansRegular)
	fontSemiBold       = fyne.NewStaticResource("IBMPlexSans-SemiBold.ttf", sansSemiBold)
	fontItalic         = fyne.NewStaticResource("IBMPlexSans-Italic.ttf", sansItalic)
	fontSemiBoldItalic = fyne.NewStaticResource("IBMPlexSans-SemiBoldItalic.ttf", sansSemiBoldItalic)
	fontMono           = fyne.NewStaticResource("IBMPlexMono-Regular.ttf", monoRegular)
	fontMonoMedium     = fyne.NewStaticResource("IBMPlexMono-Medium.ttf", monoMedium)

	imageLogo = fyne.NewStaticResource("logo.png", logoPNG)
)

// colors maps Fyne's colour names, and ours, to the tokens (design-system/project/README.md).
var colors = map[fyne.ThemeColorName]color.Color{
	theme.ColorNameBackground:          tok.ground,
	theme.ColorNameForeground:          tok.ink,
	theme.ColorNamePrimary:             tok.key,
	theme.ColorNameForegroundOnPrimary: tok.onKey,
	theme.ColorNameButton:              tok.raised,
	theme.ColorNameHover:               tok.hover,
	theme.ColorNamePressed:             tok.hover,
	theme.ColorNameInputBackground:     tok.sunken,
	theme.ColorNameInputBorder:         tok.lineStrong,
	theme.ColorNameFocus:               tok.focus,
	theme.ColorNameSelection:           tok.keySoft,
	theme.ColorNameSeparator:           tok.line,
	theme.ColorNamePlaceHolder:         tok.inkFaint,
	theme.ColorNameDisabled:            tok.inkFaint,
	theme.ColorNameDisabledButton:      tok.raised,
	theme.ColorNameError:               tok.danger,
	theme.ColorNameForegroundOnError:   tok.onDanger,
	theme.ColorNameWarning:             tok.warn,
	theme.ColorNameForegroundOnWarning: tok.onWarn,
	theme.ColorNameSuccess:             tok.key,
	theme.ColorNameForegroundOnSuccess: tok.onKey,
	theme.ColorNameOverlayBackground:   tok.raised,
	theme.ColorNameMenuBackground:      tok.raised,
	theme.ColorNameHeaderBackground:    tok.raised,
	theme.ColorNameShadow:              tok.scrim,
	theme.ColorNameScrollBar:           tok.lineStrong,
	theme.ColorNameHyperlink:           tok.keyText,
	colorInkMuted:                      tok.inkMuted,
	colorInkFaint:                      tok.inkFaint,
	colorKeyText:                       tok.keyText,
	colorOnKey:                         tok.onKey,
	colorOnDanger:                      tok.onDanger,
	colorCharDigit:                     tok.charDigit,
	colorCharSymbol:                    tok.charSymbol,
	colorDanger:                        tok.danger,
}

// sizes holds the size tokens. InnerPadding 12 makes Fyne's own inputs control-h (44) tall.
var sizes = map[fyne.ThemeSizeName]float32{
	theme.SizeNameText:            15, // body
	theme.SizeNameHeadingText:     22, // title
	theme.SizeNameSubHeadingText:  17, // heading
	theme.SizeNameCaptionText:     12, // caption
	theme.SizeNameInnerPadding:    space3,
	theme.SizeNamePadding:         space1,
	theme.SizeNameLineSpacing:     6,
	theme.SizeNameInputRadius:     radiusMD,
	theme.SizeNameSelectionRadius: radiusMD,
	theme.SizeNameInputBorder:     1,
	theme.SizeNameInlineIcon:      20,
	theme.SizeNameScrollBarSmall:  3,
	sizeDisplay:                   34,
	sizeDialog:                    20,
	sizeSmall:                     14,
	sizeLabel:                     13,
	sizeSecret:                    16,
	sizeSecretLarge:               22,
}

// Theme is the one Sandi theme, Vault (dark), built from the design tokens (research R19).
// Bold is Plex Sans SemiBold (600); bold monospace is Plex Mono Medium (500), the secret weight.
type Theme struct{}

func (Theme) Color(n fyne.ThemeColorName, _ fyne.ThemeVariant) color.Color {
	if c, ok := colors[n]; ok {
		return c
	}
	return theme.DefaultTheme().Color(n, theme.VariantDark)
}

func (Theme) Font(s fyne.TextStyle) fyne.Resource {
	switch {
	case s.Monospace && s.Bold:
		return fontMonoMedium
	case s.Monospace:
		return fontMono
	case s.Bold && s.Italic:
		return fontSemiBoldItalic
	case s.Bold:
		return fontSemiBold
	case s.Italic:
		return fontItalic
	}
	return fontRegular
}

func (Theme) Icon(n fyne.ThemeIconName) fyne.Resource {
	return theme.DefaultTheme().Icon(n)
}

func (Theme) Size(n fyne.ThemeSizeName) float32 {
	if s, ok := sizes[n]; ok {
		return s
	}
	return theme.DefaultTheme().Size(n)
}

// The two icons the mock-ups draw: the lock and the search glass (20×20 view box).
var (
	iconLock   = fyne.NewStaticResource("lock.svg", []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="20" viewBox="0 0 20 20"><rect x="4" y="9" width="12" height="8" rx="2" fill="#ffffff"/><path d="M7 9V6.5a3 3 0 0 1 6 0V9" fill="none" stroke="#ffffff" stroke-width="2"/></svg>`))
	iconSearch = fyne.NewStaticResource("search.svg", []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="20" viewBox="0 0 20 20"><circle cx="8.5" cy="8.5" r="5.5" fill="none" stroke="#ffffff" stroke-width="2"/><path d="M13 13l4 4" fill="none" stroke="#ffffff" stroke-width="2" stroke-linecap="round"/></svg>`))
)

// The icons of the credential types and their actions, from the approved mock-up of spec 003 (24×24 view box).
var (
	iconKey      = fyne.NewStaticResource("key.svg", []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24"><circle fill="none" stroke="#ffffff" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" cx="16" cy="8" r="5.5"/><path fill="none" stroke="#ffffff" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" d="m12 12-9 9v-5l2-2h3v-3l3-3M17.5 6.5h.01"/></svg>`))
	iconLines    = fyne.NewStaticResource("lines.svg", []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24"><path fill="none" stroke="#ffffff" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" d="M4 5h16M4 10h12M4 15h16M4 20h9"/></svg>`))
	iconFile     = fyne.NewStaticResource("file.svg", []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24"><path fill="none" stroke="#ffffff" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" d="M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8zM14 2v6h6"/></svg>`))
	iconStack    = fyne.NewStaticResource("stack.svg", []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24"><rect fill="none" stroke="#ffffff" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" x="4" y="9" width="16" height="11" rx="2"/><path fill="none" stroke="#ffffff" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" d="M6 5.5h12M8 2.5h8"/></svg>`))
	iconFolder   = fyne.NewStaticResource("folder.svg", []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24"><path fill="none" stroke="#ffffff" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" d="M3 6a2 2 0 0 1 2-2h4l2 3h8a2 2 0 0 1 2 2v9a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2z"/></svg>`))
	iconAll      = fyne.NewStaticResource("all.svg", []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24"><path fill="none" stroke="#ffffff" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" d="M4 6h16M4 12h16M4 18h16"/></svg>`))
	iconNoFolder = fyne.NewStaticResource("no-folder.svg", []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24"><rect fill="none" stroke="#ffffff" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" x="4" y="4" width="16" height="16" rx="3" stroke-dasharray="3 4"/></svg>`))
	iconUp       = fyne.NewStaticResource("up.svg", []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24"><path fill="none" stroke="#ffffff" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" d="m6 15 6-6 6 6"/></svg>`))
	iconDown     = fyne.NewStaticResource("down.svg", []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24"><path fill="none" stroke="#ffffff" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" d="m6 9 6 6 6-6"/></svg>`))
	iconNext     = fyne.NewStaticResource("next.svg", []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24"><path fill="none" stroke="#ffffff" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" d="m9 6 6 6-6 6"/></svg>`))
	iconEye      = fyne.NewStaticResource("eye.svg", []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24"><path fill="none" stroke="#ffffff" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" d="M2 12s3.5-7 10-7 10 7 10 7-3.5 7-10 7S2 12 2 12Z"/><circle fill="none" stroke="#ffffff" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" cx="12" cy="12" r="3"/></svg>`))
	iconHide     = fyne.NewStaticResource("hide.svg", []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24"><path fill="none" stroke="#ffffff" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" d="M3 3l18 18M9 5.5a10 10 0 0 1 3-.5c6.5 0 10 7 10 7a21 21 0 0 1-3 4M6 7Q3 9 2 12s3.5 7 10 7q2 0 4-1M10 10a3 3 0 0 0 4 4"/></svg>`))
	iconWand     = fyne.NewStaticResource("wand.svg", []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24"><path fill="none" stroke="#ffffff" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" d="m3 18 12-12 3 3L6 21zM12 9l3 3M6 3v5M3.5 5.5h5M20 14v5M17.5 16.5h5M19 2v3M17.5 3.5h3"/></svg>`))
	iconCopy     = fyne.NewStaticResource("copy.svg", []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24"><rect fill="none" stroke="#ffffff" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" x="8" y="8" width="13" height="13" rx="3"/><path fill="none" stroke="#ffffff" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" d="M16 5a2 2 0 0 0-2-2H5a2 2 0 0 0-2 2v9a2 2 0 0 0 2 2"/></svg>`))
	iconUpload   = fyne.NewStaticResource("upload.svg", []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24"><path fill="none" stroke="#ffffff" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" d="M12 16V3m-5 5 5-5 5 5M4 15v4a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2v-4"/></svg>`))
	iconDownload = fyne.NewStaticResource("download.svg", []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24"><path fill="none" stroke="#ffffff" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" d="M12 3v13m-5-5 5 5 5-5M4 15v4a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2v-4"/></svg>`))
)
