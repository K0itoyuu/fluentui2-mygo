package components

import "github.com/egoist/mygo/ui"

// The metrics of Fluent's scroll bars, in MyGo's DIPs.
const (
	// ScrollbarThickness is how wide a scroll bar's thumb is at rest, and
	// ScrollbarThicknessHighlight how wide it grows while the pointer rests
	// on it or it is dragged.
	ScrollbarThickness          float32 = 2
	ScrollbarThicknessHighlight float32 = 6
	// ScrollbarMinLength is the shortest a thumb shrinks to.
	ScrollbarMinLength float32 = 16
)

// ScrollbarStyleOf returns Fluent's scroll bars: a 2 DIP thumb rounded to a
// circle, in the strong control fill, which grows to 6 DIPs while the pointer
// rests on it and does not change color as it does, and shrinks to no less
// than 16 DIPs.
//
// MyGo widens a thumb by 2 DIPs while it is dragged, where the style leaves
// room, so the bar keeps a track 4 DIPs wide: the 2 DIP thumb at rest and the
// room it takes to grow into. Fluent grows it on hover as well as on a drag,
// and after 500 ms; MyGo draws the bar without asking the pointer, so the
// growth shows while dragged alone.
func ScrollbarStyleOf(t *Tokens) ui.ScrollbarStyle {
	if t == nil {
		// A style for a caller that has no tokens to hand, as one painting a
		// bar before the theme exists: the light palette's.
		t = TokensFor(false)
	}
	return ui.ScrollbarStyle{
		// The track holds the thumb and the 2 DIPs MyGo widens it into, so
		// that the thumb does not shrink while it grows: Fluent's own
		// highlight, 6 DIPs, comes of drawing the bar over the view's edge.
		TrackWidth: ScrollbarThickness + 2,
		ThumbWidth: ScrollbarThickness,
		Radius:     ScrollbarThickness / 2,
		MinLength:  ScrollbarMinLength,
		// The track takes the acrylic fill, which ScrollbarDefaults.colors
		// gives it, rather than showing the view through: 0x00FFFFFF in the
		// light palette is the layer showing through that acrylic, and it
		// stays transparent only for a caller that wants a bare bar.
		Track:  t.Background.Acrylic,
		Thumb:  t.ControlStrong.Default,
		Hover:  t.ControlStrong.Default,
		Active: t.ControlStrong.Default,
	}
}

// WithScrollbars returns th with Fluent's scroll bars.
func WithScrollbars(th *ui.Theme) *ui.Theme {
	th.ScrollbarStyle = ScrollbarStyleOf(themeTokens(th))
	return th
}

// ScrollbarContainer binds content to state and uses the current theme's
// native scrollbar. Pass nil to let MyGo keep the scroll position locally.
func ScrollbarContainer(c *ui.Context, state *ui.ScrollState, vertical bool, content func()) ui.Element {
	var view ui.Element
	if vertical {
		view = ui.Scroll(c)
	} else {
		view = ui.ScrollHorizontal(c)
	}
	view.TrackScroll(state).ScrollbarAxes(!vertical, vertical).Children(content)
	return view
}

// ScrollbarIndicator is a repeatable step button for a tracked scroll view.
func ScrollbarIndicator(c *ui.Context, state *ui.ScrollState, vertical, forward bool) ui.Element {
	offset, limit := &state.X, state.MaxX
	if vertical {
		offset, limit = &state.Y, state.MaxY
	}
	direction := float32(-1)
	angle := float32(-90)
	label := "Scroll backward"
	if forward {
		direction, angle, label = 1, 90, "Scroll forward"
	}
	if vertical {
		angle += 90
	}
	disabled := forward && *offset >= limit || !forward && *offset <= 0
	b := ui.ButtonBase(c).Size(16, 16).Label(label).Disabled(disabled).KeepFocus()
	t := TokensOf(c)
	b.TextColor(states(b, t.ControlStrong.Default, t.Text.Secondary, t.Text.Primary))
	b.Children(func() { ui.Icon(c, caretUpSVG).FontSize(8).Rotate(angle) })
	if !disabled {
		repeatButtonPress(c, b, func() { *offset = clampf(*offset+direction*16, 0, limit) }, RepeatDelay, RepeatInterval)
	}
	return b
}

// Scrollbar draws a separate draggable thumb for a TrackScroll view. Disable
// the view's built-in bar with ScrollbarAxes(false,false) when using this.
func Scrollbar(c *ui.Context, state *ui.ScrollState, vertical, reverse bool) ui.Element {
	t := TokensOf(c)
	track := ui.Box(c).Background(t.Background.Acrylic).Shrink(0)
	viewport := state.Bounds(c)
	offset, limit, extent, length := &state.X, state.MaxX, viewport.W, track.Bounds().W
	if vertical {
		track.Width(12).FillHeight()
		offset, limit, extent, length = &state.Y, state.MaxY, viewport.H, track.Bounds().H
	} else {
		track.Height(12).FillWidth()
	}
	if length <= 0 {
		length = extent
	}
	if limit <= 0 || length <= 0 {
		return track.Disabled(true)
	}
	thumb := min(length, max(ScrollbarMinLength, length*extent/(extent+limit)))
	travel := length - thumb
	position := func() float32 {
		v := clampf(*offset/limit, 0, 1)
		if reverse {
			v = 1 - v
		}
		return v * travel
	}
	x, y, _ := track.PointerPosition()
	if vertical {
		x = y
	}
	dx, dy, down := track.Dragged()
	if vertical {
		dx = dy
	}
	grab := ui.Local(track, "thumb", func() bool { return false })
	if down && travel > 0 {
		dir := float32(1)
		if reverse {
			dir = -1
		}
		if !*grab {
			*grab = true
			start := position()
			if x < start {
				*offset -= dir * extent
			} else if x > start+thumb {
				*offset += dir * extent
			}
		} else {
			*offset += dir * dx * limit / travel
		}
		*offset = clampf(*offset, 0, limit)
	} else {
		*grab = false
	}
	width := ScrollbarThickness
	if down || track.Hovered() {
		width = ScrollbarThicknessHighlight
	}
	width = track.AnimateTo("width", width, quickAnim)
	start := position()
	track.Draw(func(p *ui.Painter, r ui.Rect) {
		if vertical {
			r.X += (r.W - width) / 2
			r.Y += start
			r.W, r.H = width, thumb
		} else {
			r.Y += (r.H - width) / 2
			r.X += start
			r.W, r.H = thumb, width
		}
		p.Fill(r, t.ControlStrong.Default, width/2)
	})
	return track
}
