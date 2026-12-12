package components

import (
	"math"

	"github.com/egoist/mygo/ui"
)

// The metrics of Fluent's flip view, in MyGo's DIPs.
const (
	// FlipPageButtonWidth and FlipPageButtonHeight size a page button,
	// which Fluent lays on its side at the ends of the view: 16 by 38.
	FlipPageButtonWidth  float32 = 16
	FlipPageButtonHeight float32 = 38
	// flipPageButtonInset is how far a page button keeps from its end.
	flipPageButtonInset float32 = 1
	// FlipDragThreshold is how far a drag must go before letting go turns
	// the page, and FlipDragVelocity how fast it must be thrown to turn it
	// on a shorter drag.
	FlipDragThreshold float32 = 60
	FlipDragVelocity  float32 = 500
	// flipPagePressedScale is how far a page button's caret shrinks while
	// the button is pressed, as Fluent scales it to 7/8 over ShortDuration.
	flipPagePressedScale float32 = 7.0 / 8.0
)

// pressScaleAnim is the tween Fluent shrinks a pressed page button's caret
// over: FluentDuration.ShortDuration, 187 ms (FluentDuration.kt:5), on
// FluentEasing.FastInvokeEasing, CubicBezierEasing(0, 0, 0, 1)
// (FluentEasing.kt:12), as FlipView.kt:416-418 asks for it.
var pressScaleAnim = shortAnim

// FlipView creates Fluent's flip view over pages: the chosen one filling the
// view, with a 16 by 38 DIP page button 1 DIP in from either end while the
// pointer rests on the view, which shows one only while a page lies that
// way. The buttons take the acrylic fill and the strong control color,
// turning to the secondary text color while hovered, and their caret shrinks
// to seven eighths while one is pressed.
//
// A page can also be dragged across, as Fluent's pager allows: it follows
// the pointer while one drags, and letting go turns to the next or previous
// page when the drag passed FlipDragThreshold DIPs or was thrown at
// FlipDragVelocity, and brings the page back otherwise. A turn slides the
// pages across over 500 ms, the page it leaves in view beside the one it
// arrives at, as the pager scrolls one page to the next.
//
// The view keeps a row of pips below the page, which Fluent shows for the
// pages of a set. drag carries the distance a press has taken the page from
// one frame to the next, so keep it with the app; a nil drag keeps none, and
// then only the buttons and the pips turn pages.
func FlipView(c *ui.Context, selected *int, pages []func(), drag *FlipDrag) ui.Element {
	return FlipViewWithOptions(c, selected, pages, drag, FlipViewOptions{})
}

type FlipViewOptions struct {
	Vertical, Disabled, HidePager, HideButtons bool
	VisibleCount                               int
}

func VerticalFlipView(c *ui.Context, selected *int, pages []func(), drag *FlipDrag) ui.Element {
	return FlipViewWithOptions(c, selected, pages, drag, FlipViewOptions{Vertical: true})
}
func FlipViewWithOptions(c *ui.Context, selected *int, pages []func(), drag *FlipDrag, o FlipViewOptions) ui.Element {
	return flipView(c, selected, len(pages), drag, o, false, func(i int) {
		if pages[i] != nil {
			pages[i]()
		}
	})
}

// LazyFlipView builds only pages intersecting the viewport. Keep state that
// must survive leaving the viewport in the caller, keyed by page identity.
func LazyFlipView(c *ui.Context, selected *int, count int, drag *FlipDrag, o FlipViewOptions, page func(int)) ui.Element {
	return flipView(c, selected, max(count, 0), drag, o, true, page)
}

func flipView(c *ui.Context, selected *int, n int, drag *FlipDrag, o FlipViewOptions, lazy bool, build func(int)) ui.Element {
	vertical := o.Vertical
	if o.Disabled {
		if drag != nil {
			*drag = FlipDrag{}
		}
		drag = nil
	}
	t := TokensOf(c)
	before := *selected
	idx := before
	if idx < 0 || idx >= n {
		idx = 0
	}
	col := pagerAxis(c, !vertical).Gap(8).Fill().AlignItems(ui.Stretch).Disabled(o.Disabled).DimDisabled(false)
	col.Children(func() {
		view := ui.Box(c).Grow(1).Radius(8).Clip().DimDisabled(false).
			Cursor(ui.CursorGrab)
		back := idx > 0
		on := idx < n-1
		var moved float32
		if drag != nil {
			moved = flipDragStep(view, drag, vertical)
		}
		// The pages share the view's box, each taken as far from its place
		// as the slide stands: where that is, is an animated value, so a
		// turn carries the page it leaves out of view beside the one it
		// arrives at rather than cutting between them. A page is moved by a
		// percentage of its own width, which holds before the view has a box
		// to size it from.
		pos := view.AnimateTo("page", float32(idx), longAnim)
		if pos > float32(max(0, n-1)) {
			pos = view.Jump("page", float32(idx))
		}
		first, end := 0, n
		if lazy {
			extent := view.Bounds().W
			if vertical {
				extent = view.Bounds().H
			}
			visible := float64(pos)
			if extent > 0 {
				visible -= float64(moved / extent)
			}
			first = max(0, int(math.Floor(visible)))
			end = min(n, int(math.Ceil(visible))+1)
		}
		view.Children(func() {
			for i := first; i < end; i++ {
				i := i
				page := ui.Box(c.Key(i)).Absolute().Fill().Clip().IgnoreInput(i != idx).AccessHidden(i != idx)
				delta := 100 * (float32(i) - pos)
				if vertical {
					page.TranslatePercent(0, delta).Translate(0, moved)
				} else {
					page.TranslatePercent(delta, 0).Translate(moved, 0)
				}
				if build != nil {
					page.Children(func() { build(i) })
				}
			}
			if !o.HideButtons && !o.Disabled && view.Hovered() && (back || on) {
				// The buttons lie over the pages, at the ends of the view and
				// centred in its height, 1 DIP in.
				layer := pagerAxis(c, vertical).Absolute().Fill().Justify(ui.SpaceBetween).AlignItems(ui.Center)
				if vertical {
					layer.PaddingY(flipPageButtonInset)
				} else {
					layer.PaddingX(flipPageButtonInset)
				}
				layer.Children(func() {
					if back {
						flipPageButton(c, t, vertical, false, func() { *selected = idx - 1 })
					} else {
						ui.Box(c).Width(0)
					}
					if on {
						flipPageButton(c, t, vertical, true, func() { *selected = idx + 1 })
					} else {
						ui.Box(c).Width(0)
					}
				})
			}
		})
		if drag != nil && drag.Turned != 0 {
			// A drag that let go turns the page when it passed the threshold
			// or was thrown that way.
			if drag.Turned < 0 && on {
				*selected = idx + 1
			} else if drag.Turned > 0 && back {
				*selected = idx - 1
			}
			drag.Turned = 0
		}
		if !o.HidePager {
			pagerAxis(c, vertical).Justify(ui.Center).Children(func() {
				PipsPagerWithOptions(c, n, selected, PagerOptions{Vertical: vertical, Disabled: o.Disabled, VisibleCount: o.VisibleCount})
			})
		}
	})
	if before != *selected {
		col.SetChanged()
	}
	return col
}

// FlipDrag is how far a press has taken a flip view's page: the app keeps one
// beside the view it drags, so that the distance lasts from one frame to the
// next. Its fields are for FlipView to write.
type FlipDrag struct {
	// Offset is how far the page has been taken from its place, in DIPs.
	Offset float32
	// Turned is set on the frame a drag let go: -1 for the next page, 1 for
	// the previous, and 0 when it went back.
	Turned int8
}

// flipDragStep takes what the pointer moved this frame into d, and returns
// where the page shows.
func flipDragStep(view ui.Element, d *FlipDrag, vertical bool) float32 {
	if dx, dy, pressed := view.Dragged(); pressed {
		if vertical {
			dx = dy
		}
		d.Offset += dx
	}
	if vx, vy, ended := view.DragEnded(); ended {
		if vertical {
			vx = vy
		}
		// Letting go turns the page, or brings it back.
		switch {
		case d.Offset < -FlipDragThreshold || vx < -FlipDragVelocity:
			d.Turned = -1
		case d.Offset > FlipDragThreshold || vx > FlipDragVelocity:
			d.Turned = 1
		}
		d.Offset = 0
		return 0
	}
	if view.PressCanceled() {
		d.Offset = 0
		return 0
	}
	w := view.Bounds().W
	if vertical {
		w = view.Bounds().H
	}
	return float32(math.Max(-float64(w), math.Min(float64(w), float64(d.Offset))))
}

// flipPageButton creates one of a flip view's page buttons: 16 by 38 DIPs,
// 4 rounded, in the acrylic fill, holding an 8 DIP caret in the strong
// control color, which shrinks to seven eighths over 187 ms while the button
// is pressed.
func flipPageButton(c *ui.Context, t *Tokens, vertical, next bool, onClick func()) ui.Element {
	glyph := chevronLeftSVG
	if next {
		glyph = chevronRightSVG
	}
	btn := pagerSize(ui.ButtonBase(c), vertical, FlipPageButtonWidth, FlipPageButtonHeight).
		Radius(ControlRadius).DimDisabled(false).Label("Turn the page")
	btn.Background(t.Background.Acrylic)
	fg := t.ControlStrong.Default
	if btn.Hovered() {
		fg = t.Text.Secondary
	}
	btn.TextColor(fg)
	if btn.Clicked() {
		onClick()
	}
	// The caret shrinks to seven eighths while the button is pressed and
	// grows back, as Fluent's animateFloatAsState scales the icon over
	// ShortDuration on FastInvoke (FlipView.kt:416-418). Its target is read
	// every frame, at rest too, because an animation starts at the first
	// target it is given (AnimateTo): read only while pressed, the caret's
	// first pressed frame would take seven eighths as where it starts and
	// jump there with no curve.
	btn.Children(func() {
		icon := ui.Icon(c, glyph).FontSize(8)
		if vertical {
			icon.Rotate(90)
		}
		target := float32(1)
		if btn.Pressed() {
			target = flipPagePressedScale
		}
		s := icon.AnimateTo("page-press", target, pressScaleAnim)
		icon.Scale(s, s)
	})
	return btn
}

var chevronLeftSVG = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="12" viewBox="0 0 12 12"><path d="M7.5 2.5L4 6L7.5 9.5" fill="none" stroke="currentColor" stroke-width="1.3" stroke-linecap="round" stroke-linejoin="round"/></svg>`))
