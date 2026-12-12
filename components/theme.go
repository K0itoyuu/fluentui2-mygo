package components

import (
	"math"
	"runtime"
	"sync"
	"weak"

	"github.com/egoist/mygo/ui"
)

// AccentShades derives opaque shades. Keep white text legible on Dark1
// and black text on Light2, including for very bright or very dark seeds.
func AccentShades(base ui.Color) Shades {
	base.A = 255
	if base == DefaultShades.Base {
		return DefaultShades
	}
	black, white := ui.Hex("#000000"), ui.Hex("#FFFFFF")
	dark := base.MixOklab(black, 0.14)
	for accentLuminance(dark) > 0.18 {
		dark = dark.MixOklab(black, 0.05)
	}
	light := base.MixOklab(white, 0.48)
	for accentLuminance(light) < 0.28 {
		light = light.MixOklab(white, 0.05)
	}
	return Shades{Base: base, Dark1: dark, Dark2: dark.MixOklab(black, 0.22), Dark3: dark.MixOklab(black, 0.44), Light1: base.MixOklab(light, 0.48), Light2: light, Light3: light.MixOklab(white, 0.46)}
}

func accentLuminance(c ui.Color) float64 {
	linear := func(v uint8) float64 {
		x := float64(v) / 255
		if x <= 0.04045 {
			return x / 12.92
		}
		return math.Pow((x+0.055)/1.055, 2.4)
	}
	return 0.2126*linear(c.R) + 0.7152*linear(c.G) + 0.0722*linear(c.B)
}

// MyGo scopes themes by pointer. Do not keep discarded window themes alive.
var customThemes sync.Map // weak.Pointer[ui.Theme] -> *Tokens

func themeTokens(th *ui.Theme) *Tokens {
	if t, ok := customThemes.Load(weak.Make(th)); ok {
		return t.(*Tokens)
	}
	return TokensFor(th.Dark)
}

// ThemeWithAccent creates a theme for SetTheme or ui.Themed. Reuse it until
// the accent or appearance changes.
func ThemeWithAccent(dark bool, accent ui.Color) *ui.Theme {
	return ThemeFromTokens(*buildTokens(dark, AccentShades(accent)))
}

// ThemeFromTokens takes a snapshot so local overrides never modify the defaults.
func ThemeFromTokens(tokens Tokens) *ui.Theme {
	th := makeTheme(&tokens)
	key := weak.Make(th)
	customThemes.Store(key, &tokens)
	runtime.AddCleanup(th, func(k weak.Pointer[ui.Theme]) { customThemes.Delete(k) }, key)
	return th
}

// Theme returns MyGo's theme in Fluent's colors and metrics. Build a
// window's views inside Themed, or set it with c.SetTheme (Context.SetTheme).
func Theme(dark bool) *ui.Theme {
	return makeTheme(TokensFor(dark))
}

func makeTheme(t *Tokens) *ui.Theme {
	base := t.Background.Solid
	if t.Dark {
		th := ui.DarkTheme()
		th.Background = base
		th.Surface = t.Background.SolidTertiary
		th.SurfaceHover = ui.Hex("#323232")
		th.SurfacePressed = ui.Hex("#3A3A3A")
		th.Border = ui.Hex("#3D3D3D")
		th.Text = t.Text.Primary
		th.TextMuted = t.Text.Secondary
		th.Accent = t.AccentFill.Default
		th.AccentHover = t.Shades.Light1
		th.AccentPressed = t.Shades.Light2
		th.AccentText = t.OnAccent.Primary
		th.InactiveAccent = t.System.Neutral
		th.Danger = t.System.Critical
		th.Warning = t.System.Caution
		th.Success = t.System.Success
		th.Selection = t.AccentFill.Default.Alpha(0.4)
		th.Focus = ui.Hex("#FFFFFF")
		th.Inverse = ui.Hex("#F3F3F3")
		th.InverseText = ui.Hex("#1B1B1B")
		th.Scrollbar = argb(0x73FFFFFF)
		th.ScrollbarStyle = ScrollbarStyleOf(t)
		th.Radius = ControlRadius
		th.Spacing = 4
		th.FontSize = 14
		th.Font = "Segoe UI Variable Text"
		th.FocusRingWidth = 2
		th.FocusRingOffset = 1
		return th
	}
	th := ui.LightTheme()
	th.Background = base
	th.Surface = ui.Hex("#FFFFFF")
	th.SurfaceHover = ui.Hex("#F5F5F5")
	th.SurfacePressed = ui.Hex("#EDEDED")
	th.Border = ui.Hex("#E5E5E5")
	th.Text = t.Text.Primary
	th.TextMuted = t.Text.Secondary
	th.Accent = t.AccentFill.Default
	th.AccentHover = t.Shades.Dark2
	th.AccentPressed = t.Shades.Dark3
	th.AccentText = t.OnAccent.Primary
	th.InactiveAccent = t.System.Neutral
	th.Danger = t.System.Critical
	th.Warning = t.System.Caution
	th.Success = t.System.Success
	th.Selection = t.AccentFill.Default.Alpha(0.25)
	th.Focus = ui.Hex("#1B1B1B")
	th.Inverse = ui.Hex("#2C2C2C")
	th.InverseText = ui.Hex("#FFFFFF")
	th.Scrollbar = argb(0x73000000)
	th.ScrollbarStyle = ScrollbarStyleOf(t)
	th.Radius = ControlRadius
	th.Spacing = 4
	th.FontSize = 14
	th.Font = "Segoe UI Variable Text"
	th.FocusRingWidth = 2
	th.FocusRingOffset = 1
	return th
}

// The type scale of Fluent 2, in MyGo's DIPs: each style's font size and
// the height of its lines, as Typography.kt measures them.
const (
	CaptionSize    float32 = 12
	BodySize       float32 = 14
	BodyLargeSize  float32 = 18
	SubtitleSize   float32 = 20
	TitleSize      float32 = 28
	TitleLargeSize float32 = 40
	DisplaySize    float32 = 68
)

// The heights of the lines of Fluent's type scale, which its styles set
// beside the font sizes rather than leaving to the font.
const (
	CaptionLineHeight    float32 = 16
	BodyLineHeight       float32 = 20
	BodyLargeLineHeight  float32 = 24
	SubtitleLineHeight   float32 = 28
	TitleLineHeight      float32 = 36
	TitleLargeLineHeight float32 = 52
	DisplayLineHeight    float32 = 92
)

// typeStyle applies a size, a line height and a weight, as a TextStyle
// carries them: the line height is the style's own, not a multiple of its
// size, which is why it is set rather than derived.
func typeStyle(e ui.Element, size, lineHeight float32, weight int) ui.Element {
	e = e.FontSize(size).FixedLineHeight(lineHeight)
	if weight != 0 {
		e = e.FontWeight(weight)
	}
	return e
}

// Caption styles text as Fluent's caption: 12 DIPs over 16.
func Caption(e ui.Element) ui.Element {
	return typeStyle(e, CaptionSize, CaptionLineHeight, 0)
}

// Body styles text as Fluent's body: 14 DIPs over 20.
func Body(e ui.Element) ui.Element {
	return typeStyle(e, BodySize, BodyLineHeight, 0)
}

// BodyStrong styles text as Fluent's body strong: 14 DIPs over 20, semibold.
func BodyStrong(e ui.Element) ui.Element {
	return typeStyle(e, BodySize, BodyLineHeight, 600)
}

// BodyLarge styles text as Fluent's body large: 18 DIPs over 24.
func BodyLarge(e ui.Element) ui.Element {
	return typeStyle(e, BodyLargeSize, BodyLargeLineHeight, 0)
}

// Subtitle styles text as Fluent's subtitle: 20 DIPs over 28, semibold.
func Subtitle(e ui.Element) ui.Element {
	return typeStyle(e, SubtitleSize, SubtitleLineHeight, 600)
}

// Title styles text as Fluent's title: 28 DIPs over 36, semibold.
func Title(e ui.Element) ui.Element {
	return typeStyle(e, TitleSize, TitleLineHeight, 600)
}

// TitleLarge styles text as Fluent's large title: 40 DIPs over 52,
// semibold.
func TitleLarge(e ui.Element) ui.Element {
	return typeStyle(e, TitleLargeSize, TitleLargeLineHeight, 600)
}

// Display styles text as Fluent's display: 68 DIPs over 92, semibold.
func Display(e ui.Element) ui.Element {
	return typeStyle(e, DisplaySize, DisplayLineHeight, 600)
}
