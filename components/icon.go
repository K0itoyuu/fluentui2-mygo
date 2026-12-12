package components

import (
	"math"
	"sync"

	"github.com/K0itoyuu/fluentui2-mygo/icons"

	"github.com/egoist/mygo/ui"
)

// Icon shows an SVG glyph in the color of the text, as Fluent's symbol
// icons do: 16 DIPs square, the size Fluent draws an icon at when nothing
// sizes it (Icons.kt:62, Icon.kt:104). Call FontSize to size it otherwise.
func Icon(c *ui.Context, svg *ui.SVG) ui.Element {
	return ui.Icon(c, svg).FontSize(16)
}

// fontIconFont is the family FontIcon's glyphs come from, Segoe Fluent
// Icons, which Windows 11 ships.
const fontIconFont = "Segoe Fluent Icons"

var hasIconFont = sync.OnceValue(func() bool {
	for _, family := range ui.FontFamilies() {
		if family.Name == fontIconFont {
			return true
		}
	}
	return false
})

// FontIconSolid8 uses the compact 8 DIP size of calendar and pager glyphs.
func FontIconSolid8(c *ui.Context, glyph string) ui.Element { return FontIcon(c, glyph, 8) }

// FontIcon shows a glyph of Segoe Fluent Icons, as Fluent's font icons do: a
// line exactly size DIPs tall, which FontIcon standard and small set to 16
// and 12 (FontIcon.kt:78, FontIcon.kt:401-404), with the glyph centred in it,
// as Compose draws it.
func FontIcon(c *ui.Context, glyph string, size float32) ui.Element {
	if !hasIconFont() {
		var svg *ui.SVG
		switch glyph {
		case backIconGlyph:
			svg = icons.Regular.ArrowLeft()
		case navigationIconGlyph:
			svg = icons.Regular.Navigation()
		case settingsIconGlyph:
			svg = icons.Regular.Settings()
		case "\uedd9":
			svg = icons.Filled.CaretLeft()
		case "\uedda":
			svg = icons.Filled.CaretRight()
		case "\ueddb":
			svg = icons.Filled.CaretUp()
		case "\ueddc":
			svg = icons.Filled.CaretDown()
		}
		if svg != nil {
			return ui.Icon(c, svg).FontSize(size)
		}
	}
	e := ui.Text(c, glyph).Font(fontIconFont).FontSize(size).Height(size)
	if lift := fontIconLift(size); lift > 0 {
		e = e.PaddingTop(-lift)
	}
	return e
}

// fontIconLift returns how far the line FontIcon draws its glyph on hangs
// below the size DIPs of the glyph's box, halved and rounded up to a whole
// DIP: 3 at 16 DIPs.
//
// MyGo lays a line's glyphs out from the top of the line, with the baseline
// an ascent below it, and makes the line as tall as the font's ascent and
// descent together (internal/text/layout.go:1834-1836). Segoe Fluent Icons
// reaches exactly its size above the baseline and nothing below it, so its
// line is the size and the glyph fills the box, which is what Compose shows
// for FontIcon.kt:78's height. A font that falls back for the missing family
// reaches further below: Segoe UI, what Windows 10 draws where Segoe Fluent
// Icons is absent, has an ascent of 1.079 em and a descent of 0.251, making
// its 16 DIP line 21.3 DIPs tall, and the glyph then hangs so low that the
// line ends a DIP below the box and takes the glyph's last row with it. Lifting
// the line by half of that excess puts the glyph's middle at the box's middle,
// and rounding the lift up to a whole DIP keeps the snapped baseline from
// putting the last row back outside.
func fontIconLift(size float32) float32 {
	if size <= 0 {
		return 0
	}
	m := ui.Font{Family: fontIconFont, Size: size}.Metrics()
	over := m.Ascent + m.Descent - size
	if over <= 0 {
		return 0
	}
	return float32(math.Ceil(float64(over / 2)))
}

// The glyphs of the font icons Fluent animates on a press, from its Segoe
// Fluent Icons glyph set: ChromeBack, its back arrow (FontIcon.kt:165),
// GlobalNavigation, the hamburger that opens a navigation pane
// (FontIcon.kt:171), and Settings, its cog (FontIcon.kt:177).
const (
	backIconGlyph       = "\uE830"
	navigationIconGlyph = "\uE700"
	settingsIconGlyph   = "\uE713"
)

// The width on x Fluent's back and navigation icons shrink to while pressed
// (FontIcon.kt:267, FontIcon.kt:306).
const (
	backIconPressScale       float32 = 0.9
	navigationIconPressScale float32 = 0.6
)

// backIconPressShift is how far a pressed back icon moves right as it
// shrinks: 6 DIPs, scaled by the tenth the press takes off, 0.6 DIPs at the
// end (FontIcon.kt:279).
const backIconPressShift float32 = 6

// Where a settings icon stands on its turn: leaning back while pressed, and
// all the way round at 360 once let go, which draws the same as 0, where it
// rests (FontIcon.kt:365-369).
const (
	settingsIconPressTurn   float32 = -30
	settingsIconReleaseTurn float32 = 360
)

// iconPressScaleAnim is the tween Fluent scales a pressed font icon over:
// ShortDuration, 187 ms (FluentDuration.kt:5), on FastInvokeEasing,
// CubicBezierEasing(0, 0, 0, 1) (FluentEasing.kt:12), as FontIcon.kt:268-271
// and FontIcon.kt:307-310 ask for it.
var iconPressScaleAnim = shortAnim

// iconPressTurnAnim is the turn a settings icon makes once let go, over
// LongDuration on FastInvokeEasing (FontIcon.kt:359-361).
var iconPressTurnAnim = longAnim

// BackIcon shows Fluent's back arrow, a font icon as FontIcon draws one: 16
// DIPs at its standard size and 12 at its small (FontIcon.kt:401-404). While
// pressed it shrinks toward its right edge, as FontIconDefaults.BackIcon
// animates it (FontIcon.kt:259-287): ChromeBack (FontIcon.kt:165, U+E830)
// scaled to nine tenths of its width (FontIcon.kt:267) over 187 ms on
// FastInvoke (FontIcon.kt:268-271), and moved right by (1 - scaleX) * 6 DIPs
// (FontIcon.kt:279), which leaves the arrow's point almost where it was: a
// shrink about its middle would take 0.8 DIPs off the right edge, and the
// move gives back 0.6. Only the ink moves: Compose's graphicsLayer changes no
// layout, and neither does a MyGo transform, so the icon keeps its box.
func BackIcon(c *ui.Context, size float32) ui.Element {
	e := FontIcon(c, backIconGlyph, size)
	s := iconPressScale(e, backIconPressScale)
	e.Scale(s, 1)
	// graphicsLayer scales the layer about its middle and then moves it by
	// translationX, so the move is not scaled: the glyph goes right by 0.6
	// DIPs as it reaches nine tenths, as FontIcon.kt:278-279 writes it.
	e.Translate((1-s)*backIconPressShift, 0)
	return e
}

// NavigationIcon shows Fluent's navigation hamburger, the glyph a navigation
// pane opens from. While pressed it shrinks to six tenths of its width, as
// FontIconDefaults.NavigationIcon animates it (FontIcon.kt:298-320):
// GlobalNavigation (FontIcon.kt:171, U+E700) scaled on x over 187 ms on
// FastInvoke (FontIcon.kt:305-310), with no move, so it closes on its middle
// rather than its side.
func NavigationIcon(c *ui.Context, size float32) ui.Element {
	e := FontIcon(c, navigationIconGlyph, size)
	s := iconPressScale(e, navigationIconPressScale)
	e.Scale(s, 1)
	return e
}

// iconPressScale is how far a font icon scales on x this frame: 1 at rest,
// and pressed's own while the pointer holds the icon, which it moves to over
// ShortDuration on FastInvoke (FontIcon.kt:266-271). The target is read every
// frame, at rest too, because an animation starts at the first target it is
// given (AnimateTo): read only while pressed, the icon's first pressed frame
// would take the small scale as where it starts and jump there with no curve.
func iconPressScale(e ui.Element, pressed float32) float32 {
	target := float32(1)
	if e.Pressed() {
		target = pressed
	}
	return e.AnimateTo("icon-press-scale", target, iconPressScaleAnim)
}

// settingTurn is where a settings icon's turn stands from one frame to the
// next, as Fluent keeps it in the press interaction its transition follows
// (FontIcon.kt:341-351).
type settingTurn struct {
	// press is where the press was, one of the settingRest, settingPressed
	// and settingReleased below, which Fluent holds as null, a
	// PressInteraction.Press and its Release or Cancel.
	press int
	// started says the turn has been put at its resting 0, so that a press
	// already down as the icon first draws starts from there, where Fluent's
	// transition from null stands (FontIcon.kt:365-366).
	started bool
}

// The states a settings icon's press goes through, in the order Fluent's
// interaction source reports them.
const (
	settingRest = iota
	settingPressed
	settingReleased
)

// SettingIcon shows Fluent's settings cog, which leans back 30 degrees while
// pressed and, let go, turns all the way round to 360, where it stands at
// rest, as FontIconDefaults.SettingIcon turns it (FontIcon.kt:335-387):
// Settings (FontIcon.kt:177, U+E713) rotated to -30 over 187 ms on FastInvoke
// while pressed (FontIcon.kt:355-356, :368), then from there to 360 over
// 500 ms on FastInvoke once let go (FontIcon.kt:359-360, :369). Fluent snaps
// its turn to 0 as that ends (FontIcon.kt:372-378), which draws the same as
// the 360 it stood at; a press that starts during the turn snaps back to -30
// and starts afresh, as the else branch of Fluent's spec snaps every other
// transition it takes (FontIcon.kt:362).
func SettingIcon(c *ui.Context, size float32) ui.Element {
	e := FontIcon(c, settingsIconGlyph, size)
	st := ui.Local(e, "setting-turn", func() settingTurn { return settingTurn{} })
	down := e.Pressed()
	if !st.started {
		// Fluent's transition starts on null, whose rotation is 0
		// (FontIcon.kt:351, FontIcon.kt:365-366).
		e.Jump("setting-turn", 0)
		st.started = true
	}
	var turn float32
	switch {
	case down:
		if st.press == settingReleased {
			// A press during the turn snaps to the lean, as Fluent's else
			// branch does (FontIcon.kt:362).
			turn = e.Jump("setting-turn", settingsIconPressTurn)
		} else {
			// null to a press: tween(ShortDuration) (FontIcon.kt:355-356).
			turn = e.AnimateTo("setting-turn", settingsIconPressTurn, iconPressScaleAnim)
		}
		st.press = settingPressed
	case st.press == settingPressed:
		// A press let go: tween(LongDuration) from where the lean left it
		// (FontIcon.kt:359-360).
		st.press = settingReleased
		turn = e.AnimateTo("setting-turn", settingsIconReleaseTurn, iconPressTurnAnim)
	case st.press == settingReleased:
		turn = e.AnimateTo("setting-turn", settingsIconReleaseTurn, iconPressTurnAnim)
		if e.Settled("setting-turn") {
			// The turn ended: Fluent sets its press to null, and the
			// transition from a release to null snaps to 0
			// (FontIcon.kt:372-378, :362).
			st.press = settingRest
			turn = e.Jump("setting-turn", 0)
		}
	default:
		turn = e.AnimateTo("setting-turn", 0, iconPressScaleAnim)
	}
	e.Rotate(turn)
	return e
}
