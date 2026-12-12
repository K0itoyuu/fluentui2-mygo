package components

import "github.com/egoist/mygo/ui"

// Checkbox creates a check box toggling *checked, with a label. With a
// label it is at least 120 DIPs wide, as Fluent draws it.
func Checkbox(c *ui.Context, checked *bool, label string) ui.Element {
	return checkboxRow(c, checked, label, false, nil)
}

// CheckboxDisabled creates a check box that is disabled from its first
// frame, with Fluent's disabled fills.
func CheckboxDisabled(c *ui.Context, checked *bool, label string, disabled bool) ui.Element {
	return checkboxRow(c, checked, label, disabled, nil)
}

// CheckboxContent creates a check box whose label row holds fn's content
// after the box and before the label.
func CheckboxContent(c *ui.Context, checked *bool, label string, fn func()) ui.Element {
	return checkboxRow(c, checked, label, false, fn)
}

func checkboxRow(c *ui.Context, checked *bool, label string, disabled bool, fn func()) ui.Element {
	t := TokensOf(c)
	on := *checked
	row := ui.CheckboxBase(c, checked)
	if disabled {
		row.Disabled(true).DimDisabled(false)
	}
	row.Gap(8).FocusRing(false)
	if label != "" {
		row.MinWidth(120)
	}
	row.Children(func() {
		box := ui.Box(c).Size(20, 20).Radius(4).Shrink(0)
		fill, border, content := checkboxColors(t, on, disabled, row.Hovered(), row.Pressed())
		// A check box's fill moves on FadeInFadeOutEasing, the linear one,
		// as animateColorAsState paints it (CheckBox.kt:74-76).
		fill = box.AnimateColor("fill", fill, fadeAnim)
		if on {
			// backgroundSizing = OuterBorderEdge (CheckBox.kt:83): the fill
			// runs under the border to the box's outer edge, which MyGo paints
			// as a background with the border composited over it.
			box.Background(fill)
			if border.A > 0 {
				box.Border(1, border)
			}
		} else {
			// backgroundSizing = InnerBorderEdge: the fill stops at the 1 DIP
			// border's inner edge, so the border shows the page rather than the
			// fill. MyGo's Border takes its width from the box, which leaves an
			// 18 DIP fill inside, rounding by 4-1 as BackgroundPaddingShape
			// scales the corner (Layer.kt:199-225).
			if border.A > 0 {
				box.Border(1, border)
			}
			box.Children(func() {
				ui.Box(c).Size(18, 18).Radius(3).Background(fill)
			})
		}
		// The tick shows and hides as AnimatedVisibility does: it expands
		// from the box's start edge on the way in, and fades out over
		// QuickDuration on the way out (CheckBox.kt:86-92).
		shown := float32(0)
		if on {
			shown = 1
		}
		mark := box.AnimateTo("mark", shown, checkMarkAnim(on))
		fv := row.FocusVisible()
		box.DrawOver(func(p *ui.Painter, r ui.Rect) {
			switch {
			case on:
				// expandHorizontally (CheckBox.kt:86-92) widens the content
				// from the start edge. The 14 DIP fallback vector remains
				// centred in the full 20 DIP box while the clip grows.
				slot, glyph := checkTick(r, checkSlotWidth*mark)
				p.Clip(slot, 0, func() {
					strokeCheck(p, glyph, content)
				})
			case mark > 0:
				// fadeOut (CheckBox.kt:90-91) keeps the tick's slot and
				// takes its alpha down.
				_, glyph := checkTick(r, checkSlotWidth)
				strokeCheck(p, glyph, content.Alpha(mark))
			}
			if fv {
				focusRing(p, t, r, 4)
			}
		})
		if fn != nil {
			fn()
		}
		if label != "" {
			Body(ui.Text(c, label)).SingleLine().Translate(0, -1)
		}
	})
	return row
}

// checkGlyphSize is how large a check box's tick is drawn: FontIcon gives
// its Accept glyph the Small preset, 12 DIPs, and the vector it falls back
// to when the icon font is missing takes two more than that. The fallback is
// then centred by the inner 20 DIP Box rather than left at the checkbox's
// start edge (CheckBox.kt:92-97, FontIcon.kt:191-215, :401-407).
const checkGlyphSize float32 = 14

// checkSlotWidth is the measured width of the Small FontIcon before the
// AnimatedVisibility size transform is applied (FontIcon.kt:206-215).
const checkSlotWidth float32 = 12

// checkTick returns the expanding clip and the fallback vector's square. The
// vector is centred in the whole 20 DIP checkbox, just as CheckBox.kt's inner
// Box(fillMaxSize(), Alignment.Center) does. The clip starts at the checkbox's
// start edge and grows to the whole box; keeping those two rectangles
// separate is important because the fallback vector is two DIPs larger than
// the 12 DIP FontIcon layout (FontIcon.kt:191-215).
func checkTick(r ui.Rect, width float32) (slot, glyph ui.Rect) {
	// AnimatedVisibility expands the 20 DIP content box, while width is
	// expressed in terms of the 12 DIP FontIcon's measured width.
	clipWidth := width
	if checkSlotWidth > 0 {
		clipWidth = width * r.W / checkSlotWidth
	}
	slot = ui.Rect{X: r.X, Y: r.Y, W: clipWidth, H: r.H}
	glyph = ui.Rect{
		X: r.X + (r.W-checkGlyphSize)/2,
		Y: r.Y + (r.H-checkGlyphSize)/2,
		W: checkGlyphSize, H: checkGlyphSize,
	}
	return slot, glyph
}

// checkMarkAnim is how a check box's tick shows and hides. Its enter is
// AnimatedVisibility's default spring, stiffness 400 and no bounce, which
// expands the tick's width (CheckBox.kt:88-89); its exit is the linear
// fade the component gives fadeOut, over FluentDuration's 83 ms
// (CheckBox.kt:90-91, FluentDuration.kt:4, FluentEasing.kt:47). Only the
// exit has a Fluent duration: expandHorizontally names no spec of its own.
func checkMarkAnim(show bool) ui.Animation {
	if show {
		// Compose's spring(stiffness = 400f, dampingRatio = 1f): MyGo
		// takes the damping coefficient 2*sqrt(k*m)*ratio instead.
		return softSpring
	}
	return fadeAnim
}

// checkboxColors returns a check box's fill, border and check mark color,
// as CheckBoxDefaults picks them for its state.
func checkboxColors(t *Tokens, checked, disabled, hovered, pressed bool) (fill, border, content ui.Color) {
	if checked {
		fill, content = t.AccentFill.Default, t.OnAccent.Primary
		border = ui.Color{}
		switch {
		case disabled:
			fill, border, content = t.AccentFill.Disabled, t.AccentFill.Disabled, t.OnAccent.Disabled
		case pressed:
			fill, content = t.AccentFill.Tertiary, t.OnAccent.Secondary
		case hovered:
			fill = t.AccentFill.Secondary
		}
		return fill, border, content
	}
	fill, border, content = t.ControlAlt.Secondary, t.Stroke.ControlStrong, t.OnAccent.Primary
	switch {
	case disabled:
		fill, border, content = t.ControlAlt.Disabled, t.Stroke.ControlStrongDisabled, t.Text.Disabled
	case pressed:
		fill = t.ControlAlt.Quaternary
	case hovered:
		fill = t.ControlAlt.Tertiary
	}
	return fill, border, content
}

// CheckboxState creates a check box that can be mixed, with a label.
func CheckboxState(c *ui.Context, state *ui.CheckState, label string) ui.Element {
	return CheckboxStateDisabled(c, state, label, false)
}

func CheckboxStateDisabled(c *ui.Context, state *ui.CheckState, label string, disabled bool) ui.Element {
	t := TokensOf(c)
	row := ui.CheckboxStateBase(c, state).Gap(8).FocusRing(false).Disabled(disabled).DimDisabled(false)
	if label != "" {
		row.MinWidth(120)
	}
	on := *state != ui.CheckOff
	mixed := *state == ui.CheckMixed
	row.Children(func() {
		box := ui.Box(c).Size(20, 20).Radius(4).Shrink(0)
		fill, border, content := checkboxColors(t, on, disabled, row.Hovered(), row.Pressed())
		fill = box.AnimateColor("fill", fill, fadeAnim)
		if on {
			box.Background(fill)
			if border.A > 0 {
				box.Border(1, border)
			}
		} else {
			if border.A > 0 {
				box.Border(1, border)
			}
			box.Children(func() {
				ui.Box(c).Size(18, 18).Radius(3).Background(fill)
			})
		}
		fv := row.FocusVisible()
		box.DrawOver(func(p *ui.Painter, r ui.Rect) {
			if mixed {
				p.StrokePath(dashMark(r), 1.5, content)
			} else if on {
				_, glyph := checkTick(r, checkSlotWidth)
				strokeCheck(p, glyph, content)
			}
			if fv {
				focusRing(p, t, r, 4)
			}
		})
		if label != "" {
			text := Body(ui.Text(c, label)).SingleLine().Translate(0, -1)
			if disabled {
				text.TextColor(t.Text.Disabled)
			}
		}
	})
	return row
}

// CheckboxGroup groups check boxes, as a form's choice of options.
func CheckboxGroup(c *ui.Context, label string, fn func()) ui.Element {
	col := ui.Column(c).Gap(8)
	if label != "" {
		col.Children(func() { BodyStrong(ui.Text(c, label)) })
	}
	col.Children(fn)
	return col
}
