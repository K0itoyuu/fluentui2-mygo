package components

import (
	"math"
	"time"

	"github.com/egoist/mygo/ui"
)

// Fluent's control metrics, in MyGo's DIPs.
const (
	ControlHeight   float32 = 32
	ControlRadius   float32 = 4
	ControlPaddingX float32 = 12
	ControlGap      float32 = 8
	RowHeight       float32 = 40
)

// Motion runs about 25% longer than Compose's default timings.
const (
	QuickDuration    = 104 * time.Millisecond
	ShortDuration    = 234 * time.Millisecond
	MediumDuration   = 416 * time.Millisecond
	LongDuration     = 625 * time.Millisecond
	VeryLongDuration = 834 * time.Millisecond
	ringTurnDuration = 1200 * time.Millisecond
)

// The animations Fluent's components use, over QuickDuration: FastInvoke on
// CubicBezierEasing(0, 0, 0, 1) for a button's or a list item's fill,
// PointToPoint on (0.55, 0.55, 0, 1) for a switch's knob, and the linear
// FadeInFadeOut for a check box's fill.
var (
	quickEase        = ui.CubicBezier(0, 0, 0, 1)
	quickAnim        = ui.Animation{Duration: QuickDuration, Ease: quickEase}
	shortAnim        = ui.Animation{Duration: ShortDuration, Ease: quickEase}
	longAnim         = ui.Animation{Duration: LongDuration, Ease: quickEase}
	softSpring       = ui.Animation{Spring: ui.SpringOptions{Stiffness: 256, Damping: 32}}
	preciseSpring    = ui.Animation{Spring: ui.SpringOptions{Stiffness: 960, Damping: 2 * math.Sqrt(960), Precision: 0.01}}
	pointToPointAnim = ui.Animation{Duration: QuickDuration, Ease: ui.CubicBezier(0.55, 0.55, 0, 1)}
	// zoomAnim is the calendar's table change: 333 ms on FastInvoke, after
	// the 83 ms CalendarView waits before it starts.
	zoomAnim = ui.Animation{Duration: MediumDuration, Ease: quickEase, Delay: QuickDuration}

	fadeAnim = ui.Animation{Duration: QuickDuration, Ease: ui.Linear}
)

// states returns the fill of an element that is resting, hovered or
// pressed, moving to it over QuickDuration as the components'
// animateColorAsState does, so a hover or a press eases rather than jumps.
func states(e ui.Element, rest, hover, pressed ui.Color) ui.Color {
	return e.AnimateColor("fill", instantStates(e, rest, hover, pressed), quickAnim)
}

// contentStates moves an element's content color as its fill does, on a key
// of its own so that one does not retarget the other, as ListItem animates
// fillColor and contentColor apart.
func contentStates(e ui.Element, rest, hover, pressed ui.Color) ui.Color {
	return e.AnimateColor("content", instantStates(e, rest, hover, pressed), quickAnim)
}

// instantStates returns the same fill without the move, for the fills
// Fluent sets at once: those of a calendar cell, whose Item has no
// animateColorAsState.
func instantStates(e ui.Element, rest, hover, pressed ui.Color) ui.Color {
	switch {
	case e.IsDisabled():
		return rest
	case e.Pressed():
		return pressed
	case e.Hovered():
		return hover
	}
	return rest
}

// tooltipChip paints Fluent's tooltip ending at bottomY, centred on x: the
// acrylic panel inset 8 DIPs from either side, 6 from the top and 8 from the
// foot, around a caption line, as TooltipBoxDefaults.Tooltip pads and styles
// it. Fluent shows it in a popup of its own, 8 DIPs clear of what it names;
// this paints that popup where Fluent would place it, so it lands over
// whatever the control draws beside it and cannot be clamped to the window.
func tooltipChip(p *ui.Painter, t *Tokens, text string, x, bottomY float32) {
	layout := ui.ShapeText(text, ui.Font{Size: CaptionSize, LineHeight: CaptionLineHeight / CaptionSize}, 0)
	w, h := layout.Size()
	const insetX, insetTop, insetBottom = float32(8), float32(6), float32(8)
	box := ui.Rect{
		X: x - (w+2*insetX)/2, Y: bottomY - (insetTop + h + insetBottom),
		W: w + 2*insetX, H: insetTop + h + insetBottom,
	}
	p.Fill(box, t.Background.Acrylic, ControlRadius)
	p.Stroke(box, t.Stroke.SurfaceFlyout, ControlRadius, 1)
	p.TextLayout(layout, box.X+insetX, box.Y+insetTop, t.Text.Primary)
}

// tooltipGap is how far Fluent pops a tooltip clear of what it names:
// flyoutDefaultPadding, 8 DIPs.
const tooltipGap float32 = 8

// focusRing draws Fluent's focus ring around r: 2 DIPs, the outer DIP in the
// outer focus stroke and the inner DIP in the inner one, which reads on the
// page in either appearance. MyGo's own ring is one color 2 DIPs wide, which
// this draws over.
func focusRing(p *ui.Painter, t *Tokens, r ui.Rect, radius float32) {
	// One DIP clear of the box, as MyGo's ring keeps, then 2 DIPs of ring:
	// nothing of it covers the control's own edge.
	p.Stroke(ui.Rect{X: r.X - 3, Y: r.Y - 3, W: r.W + 6, H: r.H + 6}, t.Stroke.FocusOuter, radius+3, 1)
	p.Stroke(ui.Rect{X: r.X - 2, Y: r.Y - 2, W: r.W + 4, H: r.H + 4}, t.Stroke.FocusInner, radius+2, 1)
}

// checkField is the width of the field Fluent draws an icon in, 24 units,
// which Checkmark.kt's path is written over (icons/filled/Checkmark.kt:15-28).
const checkField float32 = 24

// checkStroke is how wide the check's own stroke is in that field: 2 of the
// 24 units, which its round ends and its round turn thicken the ink by.
const checkStroke float32 = 2

// checkGlyph is Fluent's Filled.Checkmark, the vector a FontIcon's Accept
// falls back to when the icon font is missing, drawn in the square r: its
// 24 unit field mapped onto r whole, the ink keeping the glyph's own margins
// rather than being centred in r. The stroke runs from the left arm's end at
// (4, 13.5) through the turn at (8.5, 18) to the right arm's end at (19.5, 7),
// which is what the filled path's outline comes to: two 2 unit bands whose
// ends are half discs of 1 unit (icons/filled/Checkmark.kt:17-25).
func checkGlyph(r ui.Rect) *ui.Path {
	var p ui.Path
	u := r.W / checkField
	at := func(x, y float32) (float32, float32) { return r.X + x*u, r.Y + y*u }
	x, y := at(4, 13.5)
	p.MoveTo(x, y)
	x, y = at(8.5, 18)
	p.LineTo(x, y)
	x, y = at(19.5, 7)
	p.LineTo(x, y)
	return &p
}

// strokeCheck paints the check in the square r at the weight the glyph gives
// it: 2 of its 24 units, its ends and turn round
// (icons/filled/Checkmark.kt:19-27).
func strokeCheck(p *ui.Painter, r ui.Rect, c ui.Color) {
	p.StrokePath(checkGlyph(r), checkStroke*r.W/checkField, c)
}

// dashMark is a check box's mixed mark.
func dashMark(r ui.Rect) *ui.Path {
	var p ui.Path
	return p.MoveTo(r.X+r.W*0.24, r.Y+r.H*0.5).LineTo(r.X+r.W*0.76, r.Y+r.H*0.5)
}

// chevronDown draws a chevron pointing down, in a square r.
func chevronDown(p *ui.Painter, r ui.Rect, c ui.Color, width float32) {
	var path ui.Path
	path.MoveTo(r.X+r.W*0.2, r.Y+r.H*0.38).LineTo(r.X+r.W*0.5, r.Y+r.H*0.66).LineTo(r.X+r.W*0.8, r.Y+r.H*0.38)
	p.StrokePath(&path, width, c)
}

// starPath is one star of a rating, as Fluent draws them.
func starPath(cx, cy, outer, inner float32) *ui.Path {
	var p ui.Path
	const n = 5
	for i := 0; i < n*2; i++ {
		r := inner
		if i%2 == 0 {
			r = outer
		}
		a := -1.5707963 + float32(i)*3.1415927/float32(n)
		x := cx + r*cosf(a)
		y := cy + r*sinf(a)
		if i == 0 {
			p.MoveTo(x, y)
		} else {
			p.LineTo(x, y)
		}
	}
	p.Close()
	return &p
}

func cosf(a float32) float32 { return float32(mathCos(float64(a))) }
func sinf(a float32) float32 { return float32(mathSin(float64(a))) }
