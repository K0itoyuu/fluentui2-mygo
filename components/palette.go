// Package components implements Microsoft's Fluent Design System (Fluent 2)
// on top of MyGo's native user interface toolkit.
//
// The package mirrors the components of compose-fluent-ui: a theme of
// Fluent's colors, metrics and type, and widgets built on MyGo's bases
// (ButtonBase, CheckboxBase, TextInputBase and so on) that draw the look
// of Fluent 2 themselves.
package components

import "github.com/egoist/mygo/ui"

// argb builds a color from the 0xAARRGGBB constant Fluent's tokens use.
func argb(v uint32) ui.Color {
	return ui.Color{R: uint8(v >> 16), G: uint8(v >> 8), B: uint8(v), A: uint8(v >> 24)}
}

// Shades are the variations of the accent color Fluent derives from its
// base, as the Windows personalization settings do.
type Shades struct {
	Base, Light1, Light2, Light3 ui.Color
	Dark1, Dark2, Dark3          ui.Color
}

// DefaultShades is Fluent's default accent, Windows blue #0078D4.
var DefaultShades = Shades{
	Base:   ui.Hex("#0078D4"),
	Light1: ui.Hex("#0093F9"),
	Light2: ui.Hex("#60CCFE"),
	Light3: ui.Hex("#98ECFE"),
	Dark1:  ui.Hex("#005EB7"),
	Dark2:  ui.Hex("#003D92"),
	Dark3:  ui.Hex("#001968"),
}

// TextColors colors text, with the emphasis Fluent gives each level.
type TextColors struct {
	Primary, Secondary, Tertiary, Disabled ui.Color
}

// TextOnAccent colors text on accent fills.
type TextOnAccent struct {
	Primary, Secondary, Disabled, SelectedText ui.Color
}

// Controls are the fills of controls: a button, a text box and their kind.
type Controls struct {
	Default, Secondary, Tertiary, Quaternary, Disabled, Transparent, InputActive ui.Color
}

// AltControls are the fills of alternate controls, as an app bar's.
type AltControls struct {
	Transparent, Secondary, Tertiary, Quaternary, Disabled ui.Color
}

// StrongControls color strong strokes and inactive check boxes.
type StrongControls struct {
	Default, Disabled ui.Color
}

// SubtleFills fill subtle buttons and list items on hover and press.
type SubtleFills struct {
	Transparent, Secondary, Tertiary, Disabled ui.Color
}

// AccentFills fill accent buttons, checked controls, sliders and progress.
type AccentFills struct {
	Default, Secondary, Tertiary, Disabled, SelectedTextBackground ui.Color
}

// ImageControls are the opaque and translucent fills for controls over images.
type ImageControls struct {
	Default, Secondary, Tertiary, Disabled ui.Color
}

// Backgrounds are the surfaces of a Fluent app: cards, layers and solids.
type Backgrounds struct {
	Card, CardSecondary, CardTertiary                    ui.Color
	Smoke                                                ui.Color
	Layer, LayerAlt                                      ui.Color
	LayerMica, LayerMicaSecondary                        ui.Color
	LayerMicaTertiary, LayerMicaTransparent              ui.Color
	Acrylic, AcrylicFallback, LayerOnAcrylic             ui.Color
	Solid, SolidSecondary, SolidTertiary                 ui.Color
	SolidAlt, SolidQuaternary, SolidQuinary, SolidSenary ui.Color
	Mica, MicaFallback, MicaAlt, MicaAltFallback         ui.Color
	AcrylicBase, AcrylicBaseFallback                     ui.Color
	AccentAcrylic, AccentAcrylicBase                     ui.Color
}

// Strokes outline controls, surfaces, cards and dividers, and draw the
// two rings of the focus indicator.
type Strokes struct {
	Control, ControlSecondary            ui.Color
	ControlStrong, ControlStrongDisabled ui.Color
	// OnAccent, OnAccentSecondary and OnAccentTertiary draw the strokes of
	// controls over an accent fill, the tertiary being the faintest of them:
	// a grid item's border while the pointer rests on it.
	OnAccent, OnAccentSecondary, OnAccentTertiary ui.Color
	// Surface outlines a dialog, the one panel Fluent strokes with it;
	// SurfaceFlyout outlines a flyout, a menu, a tooltip and a drop-down's
	// list, which the fainter of the two shades out of the page.
	Surface, SurfaceFlyout, Card, Divider      ui.Color
	FocusOuter, FocusInner                     ui.Color
	OnAccentDisabled, StrongOnImage, CardSolid ui.Color
}

// SystemColors are the status colors of info bars, badges and glyphs.
type SystemColors struct {
	Attention, Success, Caution, Critical, Neutral                                    ui.Color
	AttentionBackground, SuccessBackground                                            ui.Color
	CautionBackground, CriticalBackground                                             ui.Color
	SolidAttentionBackground, NeutralBackground, SolidNeutral, SolidNeutralBackground ui.Color
}

// Tokens is one appearance's palette: every color the widgets use.
type Tokens struct {
	Dark           bool
	Shades         Shades
	Text           TextColors
	AccentText     TextColors
	OnAccent       TextOnAccent
	Control        Controls
	ControlAlt     AltControls
	ControlSolid   ui.Color
	ControlStrong  StrongControls
	ControlOnImage ImageControls
	Subtle         SubtleFills
	AccentFill     AccentFills
	Background     Backgrounds
	Stroke         Strokes
	System         SystemColors
	// Inverse and InverseText fill tooltips, which stand out from what
	// they are over.
	Inverse, InverseText ui.Color
}

// Accent returns the fill of accent controls in this appearance.
func (t *Tokens) Accent() ui.Color { return t.AccentFill.Default }

// ContentColorFor selects the foreground for Fluent's accent and status fills.
func (t *Tokens) ContentColorFor(fill ui.Color) ui.Color {
	s, status := t.Shades, t.System
	switch fill {
	case s.Base, s.Dark1, s.Dark2, s.Dark3, s.Light1, s.Light2, s.Light3,
		status.Caution, status.Attention, status.Success, status.Critical, status.SolidNeutral:
		return t.OnAccent.Primary
	}
	return t.Text.Primary
}

var lightTokens = buildTokens(false, DefaultShades)

var darkTokens = buildTokens(true, DefaultShades)

// TokensFor returns the palette of an appearance.
func TokensFor(dark bool) *Tokens {
	if dark {
		return darkTokens
	}
	return lightTokens
}

// TokensOf returns the palette the theme of c shows.
func TokensOf(c *ui.Context) *Tokens { return themeTokens(c.Theme()) }

func buildTokens(dark bool, shades Shades) *Tokens {
	t := &Tokens{Dark: dark, Shades: shades}
	s := t.Shades
	if dark {
		t.Text = TextColors{ui.Hex("#FFFFFF"), argb(0xC8FFFFFF), argb(0x8BFFFFFF), argb(0x5DFFFFFF)}
		t.AccentText = TextColors{s.Light3, s.Light3, s.Light2, argb(0x5DFFFFFF)}
		t.OnAccent = TextOnAccent{argb(0xFF000000), argb(0x80000000), argb(0x87FFFFFF), argb(0xFFFFFFFF)}
		t.ControlOnImage = ImageControls{argb(0xB31C1C1C), argb(0xFF1A1A1A), argb(0xFF131313), argb(0xFF1E1E1E)}
		t.Control = Controls{argb(0x0FFFFFFF), argb(0x15FFFFFF), argb(0x08FFFFFF), argb(0x0FFFFFFF), argb(0x0BFFFFFF), argb(0x00FFFFFF), argb(0xB31E1E1E)}
		t.ControlAlt = AltControls{argb(0x00FFFFFF), argb(0x19000000), argb(0x0BFFFFFF), argb(0x12FFFFFF), argb(0x00FFFFFF)}
		t.ControlSolid = argb(0xFF454545)
		t.ControlStrong = StrongControls{argb(0x8BFFFFFF), argb(0x3FFFFFFF)}
		t.Subtle = SubtleFills{argb(0x00FFFFFF), argb(0x0FFFFFFF), argb(0x0BFFFFFF), argb(0x00FFFFFF)}
		t.AccentFill = AccentFills{s.Light2, s.Light2.Alpha(0.9), s.Light2.Alpha(0.8), argb(0x28FFFFFF), s.Base}
		t.Background = Backgrounds{
			Card: argb(0x0DFFFFFF), CardSecondary: argb(0x08FFFFFF), CardTertiary: argb(0x12FFFFFF),
			Smoke: argb(0x4D000000), Layer: argb(0x4C3A3A3A), LayerAlt: argb(0x0EFFFFFF),
			LayerMica: argb(0x733A3A3A), LayerMicaSecondary: argb(0x0FFFFFFF), LayerMicaTertiary: argb(0xFF2C2C2C),
			Acrylic: argb(0xFF2C2C2C), AcrylicFallback: argb(0xFF2C2C2C), LayerOnAcrylic: argb(0x09FFFFFF),
			Solid: ui.Hex("#202020"), SolidSecondary: ui.Hex("#1C1C1C"), SolidTertiary: ui.Hex("#282828"),
			SolidAlt: ui.Hex("#0A0A0A"), SolidQuaternary: ui.Hex("#2C2C2C"), SolidQuinary: ui.Hex("#333333"), SolidSenary: ui.Hex("#373737"),
			Mica: ui.Hex("#202020"), MicaFallback: ui.Hex("#202020"), MicaAlt: argb(0x000A0A0A), MicaAltFallback: ui.Hex("#0A0A0A"),
			AcrylicBase: ui.Hex("#202020"), AcrylicBaseFallback: ui.Hex("#1C1C1C"), AccentAcrylic: s.Dark1, AccentAcrylicBase: s.Dark2,
		}
		t.Stroke = Strokes{
			Control: argb(0x12FFFFFF), ControlSecondary: argb(0x18FFFFFF),
			ControlStrong: argb(0x9AFFFFFF), ControlStrongDisabled: argb(0x28FFFFFF),
			OnAccent: argb(0x14FFFFFF), OnAccentSecondary: argb(0x23000000), OnAccentTertiary: argb(0x37000000),
			Surface: argb(0x66757575), SurfaceFlyout: argb(0x33000000),
			Card: argb(0x19000000), Divider: argb(0x15FFFFFF),
			OnAccentDisabled: argb(0x33000000), StrongOnImage: argb(0x6B000000), CardSolid: ui.Hex("#1C1C1C"),
			FocusOuter: ui.Hex("#FFFFFF"), FocusInner: argb(0xB3000000),
		}
		t.Inverse, t.InverseText = ui.Hex("#F3F3F3"), ui.Hex("#1B1B1B")
		t.System = SystemColors{
			Attention: argb(0xFF60CDFF), Success: argb(0xFF6CCB5F), Caution: argb(0xFFFCE100), Critical: argb(0xFFFF99A4), Neutral: argb(0x8BFFFFFF),
			AttentionBackground: argb(0x08FFFFFF), SuccessBackground: argb(0xFF393D1B), CautionBackground: argb(0xFF433519), CriticalBackground: argb(0xFF442726),
			SolidAttentionBackground: ui.Hex("#2E2E2E"), NeutralBackground: argb(0x08FFFFFF), SolidNeutral: ui.Hex("#9D9D9D"), SolidNeutralBackground: ui.Hex("#2E2E2E"),
		}
		return t
	}
	t.Text = TextColors{argb(0xE4000000), argb(0x9B000000), argb(0x72000000), argb(0x5C000000)}
	t.AccentText = TextColors{s.Dark2, s.Dark3, s.Dark1, argb(0x5C000000)}
	t.OnAccent = TextOnAccent{argb(0xFFFFFFFF), argb(0xB3FFFFFF), argb(0xFFFFFFFF), argb(0xFFFFFFFF)}
	t.ControlOnImage = ImageControls{argb(0xC9FFFFFF), argb(0xFFF3F3F3), argb(0xFFEBEBEB), argb(0x00FFFFFF)}
	t.Control = Controls{argb(0xB3FFFFFF), argb(0x80F9F9F9), argb(0x4DF9F9F9), argb(0xC2F3F3F3), argb(0x4DF9F9F9), argb(0x00FFFFFF), argb(0xFFFFFFFF)}
	t.ControlAlt = AltControls{argb(0x00FFFFFF), argb(0x06000000), argb(0x0F000000), argb(0x18000000), argb(0x00FFFFFF)}
	t.ControlSolid = argb(0xFFFFFFFF)
	t.ControlStrong = StrongControls{argb(0x72000000), argb(0x51000000)}
	t.Subtle = SubtleFills{argb(0x00000000), argb(0x09000000), argb(0x06000000), argb(0x00000000)}
	t.AccentFill = AccentFills{s.Dark1, s.Dark1.Alpha(0.9), s.Dark1.Alpha(0.8), argb(0x37000000), s.Base}
	t.Background = Backgrounds{
		Card: argb(0xB3FFFFFF), CardSecondary: argb(0x80F6F6F6), CardTertiary: argb(0xFFFFFFFF),
		Smoke: argb(0x4D000000), Layer: argb(0x80FFFFFF), LayerAlt: argb(0xFFFFFFFF),
		LayerMica: argb(0xB3FFFFFF), LayerMicaSecondary: argb(0x0A000000), LayerMicaTertiary: argb(0xFFF9F9F9),
		Acrylic: argb(0xFFFCFCFC), AcrylicFallback: argb(0xFFF9F9F9), LayerOnAcrylic: argb(0x40FFFFFF),
		Solid: ui.Hex("#F3F3F3"), SolidSecondary: ui.Hex("#EEEEEE"), SolidTertiary: ui.Hex("#F9F9F9"),
		SolidAlt: ui.Hex("#DADADA"), SolidQuaternary: ui.Hex("#FFFFFF"), SolidQuinary: ui.Hex("#FDFDFD"), SolidSenary: ui.Hex("#FFFFFF"),
		Mica: ui.Hex("#F3F3F3"), MicaFallback: ui.Hex("#F3F3F3"), MicaAlt: ui.Hex("#DADADA"), MicaAltFallback: ui.Hex("#DADADA"),
		AcrylicBase: ui.Hex("#F3F3F3"), AcrylicBaseFallback: ui.Hex("#EEEEEE"), AccentAcrylic: s.Light3, AccentAcrylicBase: s.Light3,
	}
	t.Stroke = Strokes{
		Control: argb(0x0F000000), ControlSecondary: argb(0x29000000),
		ControlStrong: argb(0x9C000000), ControlStrongDisabled: argb(0x37000000),
		OnAccent: argb(0x14FFFFFF), OnAccentSecondary: argb(0x66000000), OnAccentTertiary: argb(0x37000000),
		Surface: argb(0x66757575), SurfaceFlyout: argb(0x0F000000),
		Card: argb(0x0F000000), Divider: argb(0x14000000),
		OnAccentDisabled: argb(0x0F000000), StrongOnImage: argb(0x59FFFFFF), CardSolid: ui.Hex("#EBEBEB"),
		FocusOuter: argb(0xE4000000), FocusInner: argb(0xB3FFFFFF),
	}
	t.Inverse, t.InverseText = ui.Hex("#2C2C2C"), ui.Hex("#FFFFFF")
	t.System = SystemColors{
		Attention: argb(0xFF0070CB), Success: argb(0xFF0F7B0F), Caution: argb(0xFF9D5D00), Critical: argb(0xFFC42B1C), Neutral: argb(0x72000000),
		AttentionBackground: argb(0x80F6F6F6), SuccessBackground: argb(0xFFDFF6DD), CautionBackground: argb(0xFFFFF4CE), CriticalBackground: argb(0xFFFDE7E9),
		SolidAttentionBackground: ui.Hex("#F7F7F7"), NeutralBackground: argb(0x06000000), SolidNeutral: ui.Hex("#8A8A8A"), SolidNeutralBackground: ui.Hex("#F3F3F3"),
	}
	return t
}
