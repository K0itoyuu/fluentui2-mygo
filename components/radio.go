package components

import "github.com/egoist/mygo/ui"

// Radio creates a radio button that selects value into *selected, with a
// 20 DIP ring and the bullet Fluent shows when it is chosen.
func Radio[T comparable](c *ui.Context, selected *T, value T, label string) ui.Element {
	return radioRow(c, selected, value, label, false)
}

// RadioDisabled creates a radio button that is disabled from its first
// frame, with Fluent's disabled fills.
func RadioDisabled[T comparable](c *ui.Context, selected *T, value T, label string, disabled bool) ui.Element {
	return radioRow(c, selected, value, label, disabled)
}

func radioRow[T comparable](c *ui.Context, selected *T, value T, label string, disabled bool) ui.Element {
	t := TokensOf(c)
	on := *selected == value
	row := ui.RadioBase(c, selected, value)
	if disabled {
		row.Disabled(true).DimDisabled(false)
	}
	row.Gap(8).FocusRing(false)
	if label != "" {
		row.MinWidth(120)
	}
	row.Children(func() {
		ring := ui.Box(c).Size(20, 20).Radius(10).Shrink(0)
		fill, border := radioColors(t, on, disabled, row.Hovered(), row.Pressed())
		// A radio's fill moves on FastInvoke over QuickDuration, as
		// animateColorAsState paints it.
		fill = ring.AnimateColor("fill", fill, quickAnim)
		// backgroundSizing = InnerBorderEdge (RadioButton.kt:87): the fill
		// stops at the 1 DIP border's inner edge, over the page rather than
		// under the border. MyGo's border takes its width from the box, which
		// leaves an 18 DIP fill inside, rounded by 10-1.
		ring.Border(1, border)
		ring.Children(func() {
			ui.Box(c).Size(18, 18).Radius(9).Background(fill)
		})
		inner, dotColor, rim := radioDot(t, on, disabled, row.Hovered(), row.Pressed())
		// The bullet's diameter moves on FastInvoke, as animateDpAsState does
		// (RadioButton.kt:92-95).
		dot := ring.AnimateTo("dot-size", inner, quickAnim)
		fv := row.FocusVisible()
		ring.DrawOver(func(p *ui.Painter, r ui.Rect) {
			n := dot
			if on && n != 0 {
				// A chosen bullet draws 2 DIPs wider than its dotSize, for the
				// 1 DIP rim on either side (RadioButton.kt:98).
				n += 2
			}
			if n > 0 {
				box := ui.Rect{X: r.X + (r.W-n)/2, Y: r.Y + (r.H-n)/2, W: n, H: n}
				if rim.A > 0 {
					// InnerBorderEdge again: the brush of borders.circle runs
					// over the ring's accent fill, and the dot's own color fills
					// inside it (RadioButton.kt:100-105).
					core := ui.Rect{X: box.X + 1, Y: box.Y + 1, W: n - 2, H: n - 2}
					p.Fill(core, dotColor, (n-2)/2)
					p.Stroke(box, rim, n/2, 1)
				} else {
					p.Fill(box, dotColor, n/2)
				}
			}
			if fv {
				focusRing(p, t, r, 10)
			}
		})
		if label != "" {
			text := Body(ui.Text(c, label)).SingleLine().Translate(0, -1)
			if disabled {
				// defaultRadioButtonStyle.disabled colors the label text.disabled
				// (RadioButton.kt:198-202, 238-242), which the selected scheme keeps.
				text.TextColor(t.Text.Disabled)
			}
		}
	})
	return row
}

// radioColors returns the ring's fill and border, as RadioButtonDefaults
// picks them.
func radioColors(t *Tokens, selected, disabled, hovered, pressed bool) (fill, border ui.Color) {
	if selected {
		fill, border = t.AccentFill.Default, t.AccentFill.Default
		switch {
		case disabled:
			fill, border = t.AccentFill.Disabled, t.AccentFill.Disabled
		case pressed:
			fill = t.AccentFill.Tertiary
		case hovered:
			fill = t.AccentFill.Secondary
		}
		return fill, border
	}
	fill, border = t.ControlAlt.Secondary, t.Stroke.ControlStrong
	switch {
	case disabled:
		fill, border = t.ControlAlt.Disabled, t.Stroke.ControlStrongDisabled
	case pressed:
		fill, border = t.ControlAlt.Quaternary, t.Stroke.ControlStrongDisabled
	case hovered:
		fill = t.ControlAlt.Tertiary
	}
	return fill, border
}

// radioDot returns the bullet's dotSize, color and rim, as
// RadioButtonDefaults picks them: 8 DIPs when chosen, 10 hovered and 6
// pressed, before the 2 DIP the rim adds, and 10 DIPs alone while an
// unchosen radio is pressed (RadioButton.kt:182-242).
func radioDot(t *Tokens, selected, disabled, hovered, pressed bool) (size float32, color, rim ui.Color) {
	if !selected {
		if pressed && !disabled {
			return 10, t.OnAccent.Primary, ui.Color{}
		}
		// dotSize 0.dp, in the style's dotColor text.onAccent.primary: the
		// bullet keeps that color as animateDpAsState shrinks it to
		// nothing, so a chosen radio's bullet fades out rather than
		// vanishing at once (RadioButton.kt:182-189, 92-95).
		return 0, t.OnAccent.Primary, ui.Color{}
	}
	// borders.circle is a vertical gradient of stroke.control, a brush MyGo
	// strokes solid: stroke.control is the gradient's middle shade
	// (Colors.kt:1035-1039, 1056-1060).
	rim = t.Stroke.Control
	if disabled {
		return 8, t.OnAccent.Disabled, rim
	}
	switch {
	case pressed:
		return 6, t.OnAccent.Secondary, rim
	case hovered:
		return 10, t.OnAccent.Primary, rim
	}
	return 8, t.OnAccent.Primary, rim
}

// RadioGroup groups radio buttons, as a form's choice of one option.
func RadioGroup(c *ui.Context, label string, fn func()) ui.Element {
	col := ui.Column(c).Gap(8)
	if label != "" {
		col.Children(func() { BodyStrong(ui.Text(c, label)) })
	}
	col.Children(func() { ui.RadioGroup(c, fn).Gap(8).Label(label) })
	return col
}
