package components

import (
	"math"

	"github.com/egoist/mygo/ui"
)

// The metrics of Fluent's progress bars and rings, in MyGo's DIPs.
const (
	// ProgressBarHeight is how tall a progress bar is, holding a 1 DIP rail
	// through the middle of a 3 DIP track.
	ProgressBarHeight float32 = 3
	// ProgressBarMinWidth is the least a progress bar is long.
	ProgressBarMinWidth float32 = 130
	// progressTrackWidth is how thick the track is, its round caps
	// reaching half that past each end.
	progressTrackWidth float32 = 3
	// The two segments the indeterminate bar slides across, which Fluent
	// calls LongWidth and ShortWidth.
	progressLongWidth  float32 = 100
	progressShortWidth float32 = 50
	// ProgressRingLarge, ProgressRingMedium and ProgressRingSmall are the
	// sizes Fluent's ProgressRingSize offers.
	ProgressRingLarge  float32 = 64
	ProgressRingMedium float32 = 32
	ProgressRingSmall  float32 = 16
)

// progressBarEase is the curve the indeterminate bar slides on.
var progressBarEase = ui.CubicBezier(0.5, 0, 0.5, 1)

// ProgressBar creates a Fluent progress bar filled to value, from 0 to 1; a
// negative value slides two segments across it, for activity of unknown
// length. The bar is 3 DIPs tall and at least 130 long, a 1 DIP rail of the
// strong control fill through the middle of a round capped track that
// starts at the bar's own start.
func ProgressBar(c *ui.Context, value float64) ui.Element {
	return ProgressBarNamed(c, value, "")
}

// ProgressBarNamed creates a progress bar named for assistive technology, as
// "Uploading". A bar shows only a line, so a screen reader has nothing to read
// without a name.
func ProgressBarNamed(c *ui.Context, value float64, name string) ui.Element {
	return ProgressBarWithOptions(c, value, ProgressOptions{Name: name})
}

// ProgressOptions sets the accessible name and paint of either indicator.
// Size and StrokeWidth apply to rings. Zero uses Fluent's default proportions.
type ProgressOptions struct {
	Name              string
	Color             *ui.Color
	Size, StrokeWidth float32
}

func ProgressBarWithOptions(c *ui.Context, value float64, o ProgressOptions) ui.Element {
	name := o.Name
	t := TokensOf(c)
	accent := t.AccentFill.Default
	if o.Color != nil {
		accent = *o.Color
	}
	bar := ui.Box(c).Height(ProgressBarHeight).MinWidth(ProgressBarMinWidth)
	if name != "" {
		bar.Label(name)
	}
	phase := float32(0)
	if value < 0 {
		// The segments cross the bar in the VeryLong duration three times
		// over, on Fluent's symmetric curve.
		phase = bar.Loop("indeterminate", 3*VeryLongDuration, progressBarEase)
	}
	bar.Draw(func(p *ui.Painter, r ui.Rect) {
		// The track fills the bar's height: ProgressBarHeight is the one place
		// that sets it, so a taller bar draws a taller track.
		const half = progressTrackWidth / 2
		trackH := r.H
		if value < 0 {
			// Without a rail, a 100 DIP segment and a 50 DIP one follow each
			// other across the bar, a bar's width apart, clipped to it.
			// ProgressBar.kt:128-132: the long segment starts at
			// p*totalWidth - preWidth and the short one at
			// p*totalWidth - ShortWidth, so the two hand over to each other
			// without the bar ever emptying.
			span := 2*r.W + progressLongWidth + progressShortWidth
			lead := phase*span - (progressShortWidth + r.W + progressLongWidth)
			trail := phase*span - progressShortWidth
			p.Clip(r, half, func() {
				p.Fill(ui.Rect{X: r.X + lead, Y: r.Y, W: progressLongWidth + half, H: trackH}, accent, half)
				p.Fill(ui.Rect{X: r.X + trail, Y: r.Y, W: progressShortWidth + half, H: trackH}, accent, half)
			})
			return
		}
		// The rail is one DIP through the middle of the three.
		p.Fill(ui.Rect{X: r.X, Y: r.Y + trackH/2 - 0.5, W: r.W, H: 1}, t.ControlStrong.Default, 0.5)
		v := float32(min(1, max(0, value)))
		if v <= 0 {
			return
		}
		// The track runs from the bar's start to where the round capped
		// line from half across to value*(width-half) ends.
		p.Fill(ui.Rect{X: r.X, Y: r.Y, W: v*(r.W-half) + half, H: trackH}, accent, half)
	})
	return bar
}

// ProgressRing creates a Fluent progress ring filled to value, from 0 to 1;
// a negative value spins an arc that grows and shrinks, for activity of
// unknown length. Its stroke is 3/32 of its 32 DIP size.
func ProgressRing(c *ui.Context, value float64) ui.Element {
	return ProgressRingOf(c, value, ProgressRingMedium)
}

// ProgressRingNamed creates a progress ring named for assistive technology, as
// a bar is named.
func ProgressRingNamed(c *ui.Context, value float64, name string) ui.Element {
	return ProgressRingOf(c, value, ProgressRingMedium).Label(name)
}

// ProgressRingOf creates a progress ring of size DIPs across, which Fluent
// lets be any of ProgressRingLarge, ProgressRingMedium and
// ProgressRingSmall, its stroke 3/32 of it.
func ProgressRingOf(c *ui.Context, value float64, size float32) ui.Element {
	return ProgressRingWithOptions(c, value, ProgressOptions{Size: size})
}
func ProgressRingWithOptions(c *ui.Context, value float64, o ProgressOptions) ui.Element {
	size := o.Size
	if size <= 0 {
		size = ProgressRingMedium
	}
	accent := TokensOf(c).AccentFill.Default
	if o.Color != nil {
		accent = *o.Color
	}
	ring := ui.Box(c).Size(size, size)
	if o.Name != "" {
		ring.Label(o.Name)
	}
	width := size * 3 / 32
	if o.StrokeWidth > 0 {
		width = min(size, o.StrokeWidth)
	}
	var start, sweep float32
	if value < 0 {
		// Keep the arc growing and shrinking in sync over three turns.
		length := ring.Loop("length", 3*ringTurnDuration, ui.Linear)
		turn := length * 3
		if length > 0.5 {
			length = 1 - length
		}
		// length is the fraction of Fluent's half period, over which the arc
		// grows to 180 degrees: the doubling back to a whole period is what
		// makes it shrink again.
		sweep = 360 * length
		start = 360*turn - sweep
	} else {
		sweep = 360 * float32(min(1, max(0, value)))
	}
	ring.Draw(func(p *ui.Painter, r ui.Rect) {
		if sweep <= 0 {
			return
		}
		// The arc's box is the ring's, so its stroke straddles the edge by
		// half its width, as Fluent's drawArc lays it out, starting at the
		// top rather than at three o'clock.
		const deg = 3.1415927 / 180
		cx, cy := r.X+r.W/2, r.Y+r.H/2
		p.StrokePath(arcPath(cx, cy, r.W/2, (start-90)*deg, sweep*deg), width, accent)
	})
	return ring
}

// ProgressDots creates a three-dot loader, which this library adds: Fluent's
// set has a bar and a ring but no such control. The dots pulse one after
// another over VeryLongDuration, each at its own third of the beat, so the
// row reads as a wave rather than as three dots at rest.
func ProgressDots(c *ui.Context) ui.Element {
	t := TokensOf(c)
	row := ui.Row(c).Gap(4)
	phase := row.Loop("dot", VeryLongDuration, ui.Linear)
	row.Children(func() {
		for i := 0; i < 3; i++ {
			dot := ui.Box(c).Size(4, 4).Radius(2)
			beat := float32(math.Mod(float64(phase*3-float32(i)/3+1), 1))
			// The dot is brightest at the start of its beat and fades to a
			// third of the way in, so the three make one wave.
			fade := float32(1 - 0.67*math.Min(1, float64(beat*2)))
			col := t.AccentFill.Default
			dot.Background(ui.Color{R: col.R, G: col.G, B: col.B, A: uint8(float32(col.A) * fade)})
		}
	})
	return row
}

// arcPath returns the arc of a circle, from start, sweeping sweep radians.
func arcPath(cx, cy, rad, start, sweep float32) *ui.Path {
	var p ui.Path
	const steps = 40
	for i := 0; i <= steps; i++ {
		a := start + sweep*float32(i)/steps
		x, y := cx+rad*cosf(a), cy+rad*sinf(a)
		if i == 0 {
			p.MoveTo(x, y)
		} else {
			p.LineTo(x, y)
		}
	}
	p.Cap(ui.RoundCap)
	return &p
}
