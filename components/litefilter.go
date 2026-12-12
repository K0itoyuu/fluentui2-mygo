package components

import (
	"github.com/egoist/mygo/ui"
)

// The metrics of Fluent's lite filter, in MyGo's DIPs.
const (
	// LiteFilterHeight is the height of the filter's row.
	LiteFilterHeight float32 = 40
	// LiteFilterGap is the space between two chips.
	LiteFilterGap float32 = 4
	// LiteFilterEdge is the room a caret takes at a side of the row, which
	// Fluent clips the row by where a caret shows.
	LiteFilterEdge float32 = 44
	// LiteFilterCaret is the size of a caret button, and the inset it keeps
	// from its side of the row.
	LiteFilterCaret      float32 = 32
	LiteFilterCaretInset float32 = 2
)

// liteFilterFade is the fade of a caret as the row runs past or fits: Fluent
// wraps each caret in an AnimatedVisibility whose fadeIn and fadeOut run on
// tween(FluentDuration.ShortDuration) (LiteFilter.kt:79-80, 97-98), 187 ms
// (FluentDuration.kt:5). A tween without an easing eases FastOutSlowIn,
// CubicBezierEasing(0.4f, 0f, 0.2f, 1f), and a fade moves nothing on screen,
// so it goes on while the desktop asks for less motion.
var liteFilterFade = ui.Animation{
	Duration:  ShortDuration,
	Ease:      ui.CubicBezier(0.4, 0, 0.2, 1),
	NonMotion: true,
}

// liteFilterScroll is how a caret's click moves the row: Fluent's
// animateScrollBy (LiteFilter.kt:84, 102) with Compose's default spec, a
// spring at Spring.StiffnessMedium, 1500, without bounce, which rests within
// 0.01 DIP of where it goes.
var liteFilterScroll = preciseSpring

// LiteFilter creates Fluent's lite filter: a 40 DIP row of chips that
// scrolls across, with a 32 DIP caret button at either end while the row
// runs past it. A chip is a 32 DIP control 12 DIPs in from either side of
// its label, the chosen one filled and outlined as a standard button, the
// others showing the row through them, and all of them 4 DIPs apart.
//
// Fluent hands the row's ScrollState to the app: without one the filter
// shows its start and no caret, and with one it reads where the row is to
// decide which carets show and to clip the row 44 DIPs past them, as
// PaddingShape does. A caret fades in and out over 187 ms, and its click
// glides the row a third of its viewport, as Fluent's AnimatedVisibility and
// animateScrollBy do.
func LiteFilter(c *ui.Context, selected *string, labels []string, scroll *ui.ScrollState) ui.Element {
	t := TokensOf(c)
	box := ui.Box(c).MinHeight(LiteFilterHeight)
	back, on := false, false
	if scroll != nil {
		// A caret shows where the row runs past that side.
		back, on = scroll.X > 0, scroll.X < scroll.MaxX
	}
	// The box carries each caret's fade, so that a caret keeps fading after
	// the side it belongs to has stopped showing it.
	var backFade, onFade float32
	if scroll != nil {
		backFade = box.AnimateTo("caretBack", liteFilterShown(back), liteFilterFade)
		onFade = box.AnimateTo("caretOn", liteFilterShown(on), liteFilterFade)
	}
	box.Children(func() {
		row := ui.ScrollHorizontal(c).Height(LiteFilterHeight).Gap(LiteFilterGap).
			AlignItems(ui.Center).Clip()
		if scroll != nil {
			row.TrackScroll(scroll)
		}
		var left, right float32
		if back {
			left = LiteFilterEdge
		}
		if on {
			right = LiteFilterEdge
		}
		row.ClipInset(0, right, 0, left, 0)
		// Fluent moves the row by its viewport over three, as its carets
		// animateScrollBy(viewportSize / 3f); the row's width is that
		// viewport. A press before the row is laid out moves nothing.
		step := func() float32 {
			if w := row.Bounds().W; w > 0 {
				return w / 3
			}
			return 0
		}
		row.Children(func() {
			for i, label := range labels {
				idx, name := i, label
				chip := ui.ButtonBase(c).Height(ControlHeight).PaddingX(ControlPaddingX).
					Radius(ControlRadius).DimDisabled(false)
				if name == *selected {
					chip.Background(states(chip, t.Control.Default, t.Control.Secondary, t.Control.Tertiary)).
						Border(1, t.Stroke.Control)
				} else {
					chip.Background(states(chip, t.Subtle.Transparent, t.Subtle.Secondary, t.Subtle.Tertiary))
				}
				chip.Children(func() { Body(ui.Text(c, name)).SingleLine() })
				chip.OnClick(func() { *selected = labels[idx] })
			}
		})
		// The carets ride over the row's ends, 2 DIPs in from the box, and
		// a click glides the row a third of its room, as animateScrollBy
		// does.
		if scroll != nil && (back || backFade > 0) {
			liteFilterCaret(c, t, caretLeftSVG, func() {
				scroll.ScrollTo(max(0, scroll.X-step()), 0, liteFilterScroll)
			}).Attach(ui.AnchorLeft, ui.AnchorLeft).Left(LiteFilterCaretInset).
				Opacity(backFade)
		}
		if scroll != nil && (on || onFade > 0) {
			liteFilterCaret(c, t, caretRightSVG, func() {
				scroll.ScrollTo(min(scroll.MaxX, scroll.X+step()), 0, liteFilterScroll)
			}).Attach(ui.AnchorRight, ui.AnchorRight).Right(LiteFilterCaretInset).
				Opacity(onFade)
		}
	})
	return box
}

// liteFilterShown is how opaque a caret is when its side shows or stops
// showing: AnimatedVisibility draws the whole caret at nothing and at one.
func liteFilterShown(shown bool) float32 {
	if shown {
		return 1
	}
	return 0
}

// liteFilterCaret creates one of a lite filter's carets: a subtle icon only
// button, 32 DIPs square and 4 rounded, holding an 8 DIP glyph, which moves
// the row a third of its room on a click.
func liteFilterCaret(c *ui.Context, t *Tokens, glyph *ui.SVG, onClick func()) ui.Element {
	caret := ui.ButtonBase(c).Size(LiteFilterCaret, LiteFilterCaret).
		Radius(ControlRadius).DimDisabled(false).Label("Scroll")
	caret.Background(states(caret, t.Subtle.Transparent, t.Subtle.Secondary, t.Subtle.Tertiary))
	caret.OnClick(onClick)
	caret.Children(func() {
		ui.Icon(c, glyph).FontSize(8).TextColor(t.Text.Secondary)
	})
	return caret
}

var (
	// caretLeftSVG and caretRightSVG are the solid carets Fluent shows at a
	// lite filter's ends.
	caretLeftSVG  = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8" viewBox="0 0 8 8"><path d="M5.5 1.2L2 4L5.5 6.8Z" fill="currentColor"/></svg>`))
	caretRightSVG = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8" viewBox="0 0 8 8"><path d="M2.5 1.2L6 4L2.5 6.8Z" fill="currentColor"/></svg>`))
)
