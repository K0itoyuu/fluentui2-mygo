package components

import (
	"math"
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"
)

// The metrics of Fluent's slider, in MyGo's DIPs.
const (
	// sliderRailHeight is how thick the rail the thumb rides is: 4 DIPs,
	// centred in the 32 DIP control, as Rail lays its Layer out.
	sliderRailHeight float32 = 4
	// sliderThumbSize is the diameter of the thumb's ring, its 20 DIP
	// inner thumb and its 1 DIP border inside.
	sliderThumbSize float32 = 22
	// sliderBulletRest, sliderBulletHover and sliderBulletPressed are the
	// diameters of the accent bullet at the thumb's centre: it grows as
	// the pointer rests on it and shrinks as it is held, over
	// QuickDuration as InnerThumbSize animates.
	sliderBulletRest    float32 = 12
	sliderBulletHover   float32 = 14
	sliderBulletPressed float32 = 10
	// sliderTickWidth and sliderTickHeight are the size of a step's tick
	// mark, 1 by 4 DIPs, drawn from sliderTickTopY above the rail and
	// from sliderTickY below it.
	sliderTickWidth  float32 = 1
	sliderTickHeight float32 = 4
	sliderTickTopY   float32 = 6
	sliderTickY      float32 = 22
)

// Slider creates a slider setting *value between lo and hi. A slider shows no
// text, so name it with SliderNamed or Element.Label, which assistive
// technology reads as it does a native range.
func Slider(c *ui.Context, value *float64, lo, hi float64) ui.Element {
	return SliderStep(c, value, lo, hi, 0)
}

// SliderNamed creates a slider named for assistive technology, as a volume
// slider is "Volume".
func SliderNamed(c *ui.Context, value *float64, lo, hi float64, name string) ui.Element {
	return SliderStep(c, value, lo, hi, 0).Label(name)
}

// SliderDisabled creates a slider that is disabled from its first frame,
// with Fluent's disabled fills.
func SliderDisabled(c *ui.Context, value *float64, lo, hi float64, disabled bool) ui.Element {
	return sliderStep(c, value, lo, hi, 0, disabled)
}

// SliderStep creates a slider setting *value to lo or a multiple of step
// from it, up to hi, within its range.
func SliderStep(c *ui.Context, value *float64, lo, hi, step float64) ui.Element {
	return sliderStep(c, value, lo, hi, step, false)
}

// SliderStepDisabled creates a stepped slider that is disabled from its
// first frame.
func SliderStepDisabled(c *ui.Context, value *float64, lo, hi, step float64, disabled bool) ui.Element {
	return sliderStep(c, value, lo, hi, step, disabled)
}

// sliderValueText writes a slider's value as its tooltip shows it, as
// SliderDefaults.Tooltip reads Float.toString: 50 for a whole number reads
// "50.0", and 0.5 reads "0.5".
func sliderValueText(v float64) string {
	s := strconv.FormatFloat(v, 'f', -1, 32)
	if !strings.ContainsAny(s, ".eE") {
		s += ".0"
	}
	return s
}

// thumbCenter is where Fluent centres a 22 DIP thumb in a track of width w
// at fraction f: (w-20)*f + 10, so the thumb bleeds a DIP past each end, as
// calcThumbOffset places it.
func thumbCenter(f, w float32) float32 {
	if w < 22 {
		return w / 2
	}
	return 10 + clampf(f, 0, 1)*(w-20)
}

// trackWidth is how long the accent track is at fraction f: a thumb's radius
// plus f of the distance between the thumb's radii, as Track lays its Spacer
// out, so that a track reaching either end stops a radius short of it.
func trackWidth(f, w float32) float32 {
	return clampf(11+clampf(f, 0, 1)*(w-22), 0, w)
}

// sliderTickCount returns how many tick marks a slider stepping by step from
// lo to hi shows: one at each step, both ends included, and none for a
// continuous slider or a step too fine to tell apart, as StepSlider's marks.
func sliderTickCount(lo, hi, step float64) int {
	if step <= 0 || hi <= lo {
		return 0
	}
	n := int(math.Floor((hi-lo)/step+1e-9)) + 1
	if n > 61 {
		return 0
	}
	return n
}

// sliderStep draws Fluent's slider: a 4 DIP rail in the strong control
// stroke, the chosen part in the accent, and a 22 DIP thumb whose 12 DIP
// bullet grows to 14 hovered and shrinks to 10 pressed.
func sliderStep(c *ui.Context, value *float64, lo, hi, step float64, disabled bool) ui.Element {
	return SliderWithOptions(c, value, lo, hi, SliderOptions{Step: step, Disabled: disabled})
}

// SliderOptions separates tick spacing from snapping. Draw replaces the default
// rail, track and thumb. Its fraction is normalized to [0,1].
type SliderOptions struct {
	Step                                       float64
	Disabled, HideTicks, FreeDrag, HideTooltip bool
	Tooltip                                    func(float64) string
	OnFinished                                 func(float64)
	Draw                                       func(*ui.Painter, ui.Rect, float32)
}

func SliderWithOptions(c *ui.Context, value *float64, lo, hi float64, o SliderOptions) ui.Element {
	step, disabled := o.Step, o.Disabled
	t := TokensOf(c)
	s := ui.SliderBase(c, value, lo, hi).Height(ControlHeight).PaddingX(sliderThumbSize / 2).FocusRing(false)
	if disabled {
		s.Disabled(true).DimDisabled(false)
	}
	if step > 0 && !o.FreeDrag {
		s.Step(step)
	}
	frac := float32(0)
	if hi > lo {
		frac = float32((*value - lo) / (hi - lo))
		frac = max(0, min(1, frac))
	}
	// The bullet eases between its three sizes, as SliderDefaults.Thumb's
	// animateDpAsState does.
	// Pressed is read as the slider is built, not as it paints: an exit
	// paints a copy of it, which would ask an element of a pass that ended
	// (enter.go).
	pressed := s.Pressed()
	if o.OnFinished != nil {
		active := ui.Local(s, "editing", func() bool { return false })
		if disabled || s.PressCanceled() {
			*active = false
		} else if pressed {
			*active = true
		} else if *active || s.Changed() {
			*active = false
			o.OnFinished(*value)
		}
	}
	bulletSize := sliderBulletRest
	switch {
	case disabled:
	case pressed:
		bulletSize = sliderBulletPressed
	case s.Hovered():
		bulletSize = sliderBulletHover
	}
	bulletSize = s.AnimateWith("bullet", bulletSize, QuickDuration, quickEase)
	// The tooltip the thumb opens fades, as TooltipBoxDefaults.Tooltip's
	// AcrylicPopupContent does (TooltipBox.kt:299-313): in over
	// FluentDuration.ShortDuration, 187 ms, on FastInvokeEasing
	// (TooltipBox.kt:302-305, FluentDuration.kt:5, FluentEasing.kt:12), and
	// out over FluentDuration.QuickDuration, 83 ms, on FastDismissEasing,
	// which is that same curve (TooltipBox.kt:308-311, FluentDuration.kt:4,
	// FluentEasing.kt:26). The fade's value is asked for on every frame, so
	// it rests at none until the thumb is first held, and each direction
	// takes over from where the last left the opacity. A fade moves nothing,
	// so reduced motion still runs it.
	tipTo := float32(0)
	if pressed && !disabled {
		tipTo = 1
	}
	tipFade := ui.Animation{Duration: ShortDuration, Ease: quickEase, NonMotion: true}
	if tipTo == 0 {
		tipFade = ui.Animation{Duration: QuickDuration, Ease: quickEase, NonMotion: true}
	}
	tipAlpha := s.AnimateTo("tip-fade", tipTo, tipFade)
	ticks := sliderTickCount(lo, hi, step)
	if o.HideTicks {
		ticks = 0
	}
	tip := ""
	if tipAlpha > 0 && !o.HideTooltip {
		if o.Tooltip != nil {
			tip = o.Tooltip(*value)
		} else {
			tip = sliderValueText(*value)
		}
	}
	s.Draw(func(p *ui.Painter, r ui.Rect) {
		cy := r.Y + r.H/2
		x := r.X + thumbCenter(frac, r.W)
		if o.Draw != nil {
			o.Draw(p, r, frac)
		} else {
			rail, track := t.ControlStrong.Default, t.AccentFill.Default
			ring, border, bullet := t.ControlSolid, t.Stroke.Control, t.AccentFill.Default
			if disabled {
				track, bullet = t.AccentFill.Disabled, t.AccentFill.Disabled
			}
			if pressed && !disabled {
				bullet = t.AccentFill.Tertiary
			}
			// The rail is 4 DIPs of controlStrong, its 1 DIP border drawn
			// inside it: stroke.controlStrong in dark, and controlStrong
			// itself in light, where the two are the same. Layer fills inside
			// its border and never over it, so the ring and the inside are
			// painted apart: painting one over the other would show the
			// translucent token twice and darken it.
			railRect := ui.Rect{X: r.X, Y: cy - sliderRailHeight/2, W: r.W, H: sliderRailHeight}
			edge := rail
			if t.Dark {
				edge = t.Stroke.ControlStrong
			}
			if r.W > 2 {
				p.Fill(ui.Rect{X: r.X + 1, Y: railRect.Y + 1, W: r.W - 2, H: sliderRailHeight - 2}, rail, (sliderRailHeight-2)/2)
				p.Stroke(railRect, edge, sliderRailHeight/2, 1)
			} else {
				p.Fill(railRect, edge, sliderRailHeight/2)
			}
			// A step's tick is 1 by 4 DIPs at the thumb's centre for it,
			// above the rail and below it.
			for i := 0; i < ticks; i++ {
				x := r.X + thumbCenter(float32(float64(i)*step/(hi-lo)), r.W) - sliderTickWidth/2
				p.Fill(ui.Rect{X: x, Y: r.Y + sliderTickTopY, W: sliderTickWidth, H: sliderTickHeight}, rail, 0)
				p.Fill(ui.Rect{X: x, Y: r.Y + sliderTickY, W: sliderTickWidth, H: sliderTickHeight}, rail, 0)
			}

			p.Fill(ui.Rect{X: r.X, Y: cy - sliderRailHeight/2, W: trackWidth(frac, r.W), H: sliderRailHeight}, track, sliderRailHeight/2)
			// The thumb: the controlSolid ring, its border, and the bullet.
			thumb := ui.Rect{X: x - sliderThumbSize/2, Y: cy - sliderThumbSize/2, W: sliderThumbSize, H: sliderThumbSize}
			p.Fill(thumb, ring, sliderThumbSize/2)
			p.Stroke(thumb, border, sliderThumbSize/2, 1)
			p.Fill(ui.Rect{X: x - bulletSize/2, Y: cy - bulletSize/2, W: bulletSize, H: bulletSize}, bullet, bulletSize/2)
			// The value rides over the thumb while it is dragged, as the tooltip
			// SliderDefaults.Thumb opens then, 8 DIPs over the thumb's 22, and
			// fades in and out with it: t is a copy of the tokens whose acrylic
			// fill, flyout stroke and primary text all carry the fade, so the
			// chip goes whole rather than its fill alone. Once it is out there is
			// no chip to draw, as there was none before it opened.
		}
		if tip != "" {
			chip := *t
			t := &chip
			t.Background.Acrylic = t.Background.Acrylic.Alpha(tipAlpha)
			t.Stroke.SurfaceFlyout = t.Stroke.SurfaceFlyout.Alpha(tipAlpha)
			t.Text.Primary = t.Text.Primary.Alpha(tipAlpha)
			tooltipChip(p, t, tip, x, cy-sliderThumbSize/2-tooltipGap)
		}
	})
	fv := s.FocusVisible()
	s.DrawOver(func(p *ui.Painter, r ui.Rect) {
		if fv {
			cy := r.Y + r.H/2
			x := r.X + thumbCenter(frac, r.W)
			focusRing(p, t, ui.Rect{X: x - 11, Y: cy - 11, W: 22, H: 22}, 11)
		}
	})
	return s
}
