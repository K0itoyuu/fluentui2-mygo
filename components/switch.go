package components

import "github.com/egoist/mygo/ui"

// ToggleSwitch creates a switch toggling *on, as Fluent's toggle switch:
// a 40 by 20 DIP track whose knob grows from 12 to 14 and 17 DIPs as the
// pointer reaches and presses it.
func ToggleSwitch(c *ui.Context, on *bool) ui.Element {
	return toggleSwitch(c, on, false)
}

// ToggleSwitchDisabled creates a switch that is disabled from its first
// frame, with Fluent's disabled fills.
func ToggleSwitchDisabled(c *ui.Context, on *bool, disabled bool) ui.Element {
	return toggleSwitch(c, on, disabled)
}

func toggleSwitch(c *ui.Context, on *bool, disabled bool) ui.Element {
	t := TokensOf(c)
	sw := ui.SwitchBase(c, on).Size(40, 20).Radius(10).FocusRing(false)
	paintSwitch(sw, sw, t, *on, disabled)
	return sw
}
func paintSwitch(sw, face ui.Element, t *Tokens, on, disabled bool) {
	if disabled {
		sw.Disabled(true).DimDisabled(false)
	}
	// The knob slides on PointToPointEasing and the track's fill and the
	// knob's size move on FastInvoke, all over QuickDuration, as
	// SwitcherDefaults animates them. The track's border and the knob's
	// color change at once: Switcher sets them without an
	// animateColorAsState (Switcher.kt:122-156).
	pos := sw.AnimateTo("toggle-pos", b2f(on), pointToPointAnim)
	fill, border, knob, w, h := switchFace(t, on, disabled, sw.Hovered(), sw.Pressed())
	fill = sw.AnimateColor("fill", fill, quickAnim)
	w = sw.AnimateTo("knob-w", w, quickAnim)
	h = sw.AnimateTo("knob-h", h, quickAnim)
	face.Draw(func(p *ui.Painter, r ui.Rect) {
		p.Fill(r, fill, 10)
		if border.A > 0 {
			p.Stroke(r, border, 10, 1)
		}
		x := r.X + 4 + pos*(26-w/2)
		p.Fill(ui.Rect{X: x, Y: r.Y + (r.H-h)/2, W: w, H: h}, knob, h/2)
	})
	fv := sw.FocusVisible()
	face.DrawOver(func(p *ui.Painter, r ui.Rect) {
		if fv {
			focusRing(p, t, r, 10)
		}
	})
}

// switchFace returns the track's fill and border, the knob's color and
// size, as SwitcherDefaults picks them for the state.
func switchFace(t *Tokens, on, disabled, hovered, pressed bool) (fill, border, knob ui.Color, w, h float32) {
	w, h = 12, 12
	if hovered && !disabled {
		w, h = 14, 14
	}
	if pressed && !disabled {
		w, h = 17, 14
	}
	if on {
		fill, knob = t.AccentFill.Default, t.OnAccent.Primary
		border = ui.Color{}
		switch {
		case disabled:
			// selectedSwitcherStyle.disabled strokes the track in its own fill
			// (Switcher.kt:248-254), which then shows twice over the page, as the
			// border over the background does.
			fill, border, knob = t.AccentFill.Disabled, t.AccentFill.Disabled, t.OnAccent.Disabled
		case pressed:
			fill = t.AccentFill.Tertiary
		case hovered:
			fill = t.AccentFill.Secondary
		}
		return fill, border, knob, w, h
	}
	fill, border, knob = t.ControlAlt.Secondary, t.Stroke.ControlStrong, t.Text.Secondary
	switch {
	case disabled:
		fill, border, knob = t.ControlAlt.Disabled, t.Stroke.ControlStrongDisabled, t.Text.Disabled
	case pressed:
		fill = t.ControlAlt.Quaternary
	case hovered:
		fill = t.ControlAlt.Tertiary
	}
	return fill, border, knob, w, h
}

// ToggleSwitchWithLabel creates a switch with its label after it, 12 DIPs
// apart, as Fluent's Switcher.
func ToggleSwitchWithLabel(c *ui.Context, on *bool, label string) ui.Element {
	return Switcher(c, on, label, false, false)
}

// ToggleSwitchLabelBefore creates a switch with its label before it.
func ToggleSwitchLabelBefore(c *ui.Context, on *bool, label string) ui.Element {
	return Switcher(c, on, label, true, false)
}

// Switcher makes the track and label one keyboard and pointer target.
func Switcher(c *ui.Context, on *bool, label string, before, disabled bool) ui.Element {
	t := TokensOf(c)
	row := ui.SwitchBase(c, on).Label(label).FocusRing(false).Gap(12).AlignItems(ui.Center).Height(20).AlignSelf(ui.Start)
	row.Children(func() {
		text := func() {
			if label != "" {
				e := Body(ui.Text(c, label)).SingleLine().Translate(0, -1).AccessHidden(true)
				if disabled {
					e.TextColor(t.Text.Disabled)
				}
			}
		}
		if before {
			text()
		}
		paintSwitch(row, ui.Box(c).Size(40, 20).Shrink(0), t, *on, disabled)
		if !before {
			text()
		}
	})
	return row
}

func b2f(b bool) float32 {
	if b {
		return 1
	}
	return 0
}
