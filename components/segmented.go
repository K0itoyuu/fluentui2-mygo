package components

import "github.com/egoist/mygo/ui"

// The metrics of Fluent's segmented control and selector bar, in MyGo's DIPs.
const (
	// SegmentedControlHeight is the height of a segmented control's
	// segments, which Fluent takes from buttonMinHeight.
	SegmentedControlHeight float32 = 32
	// SelectorBarHeight is the height of a selector bar's items.
	SelectorBarHeight float32 = 40
	// SelectorBarItemMinWidth is the least a selector bar's item is wide,
	// which Fluent leaves 40 for an item that shows only an icon.
	SelectorBarItemMinWidth float32 = 49
	// itemIndicatorWidth is how wide the accent line under a chosen segment
	// or selector item is, and itemIndicatorHeight how tall, which
	// HorizontalIndicator draws.
	itemIndicatorWidth  float32 = 16
	itemIndicatorHeight float32 = 3
)

// ChoiceItem can display an icon alone or beside a label.
type ChoiceItem struct {
	Label, Name string
	Icon        *ui.SVG
	Disabled    bool
	Content     func()
}

func choices(labels []string) []ChoiceItem {
	items := make([]ChoiceItem, len(labels))
	for i, label := range labels {
		items[i].Label = label
	}
	return items
}
func (item ChoiceItem) content(c *ui.Context, e ui.Element) {
	if item.Name != "" {
		e.Label(item.Name)
	}
	e.Gap(8).AlignItems(ui.Center).Children(func() {
		if item.Content != nil {
			item.Content()
			return
		}
		if item.Icon != nil {
			ui.Icon(c, item.Icon).FontSize(16)
		}
		if item.Label != "" {
			Body(ui.Text(c, item.Label)).SingleLine()
		}
	})
}

// SegmentedControl creates a control of segments of which *selected is
// chosen, as a view switcher. Fluent lays the control out as a 32 DIP row
// inside a 1 DIP border of its own, filled in the secondary alternate
// control color, which the chosen segment covers where it sits: a segment
// draws its border outside its box.
func SegmentedControl(c *ui.Context, selected *int, labels ...string) ui.Element {
	return SegmentedControlOf(c, selected, choices(labels))
}
func SegmentedControlOf(c *ui.Context, selected *int, labels []ChoiceItem) ui.Element {
	t := TokensOf(c)
	seg := ui.SegmentedBase(c, selected, len(labels))
	// The control draws its own border over the segments' outer edge rather
	// than taking room for one, as Compose's Layer does: 32 DIPs in all, the
	// segments' boxes and the ring on the same edge.
	// The control is as wide as its segments: as wide as what is in it, as
	// Compose lays out a Column's children.
	track := seg.Track.Height(SegmentedControlHeight).Radius(ControlRadius).
		AlignSelf(ui.Start).Background(t.ControlAlt.Secondary)
	track.Draw(func(p *ui.Painter, r ui.Rect) {
		// The control's edge is Fluent's borders.control: a vertical gradient
		// from the control stroke at 90.58% of its height to the stronger
		// secondary at the foot in light, and the other way round in dark
		// (Colors.kt:1025-1060). The chosen segment's edge repeats it.
		ring := controlRing(t)
		p.StrokePathGradient(ringPath(r, ControlRadius), 1, ring.gradient())
	})
	track.Children(func() {
		for i, label := range labels {
			s := seg.Segment(i).Disabled(label.Disabled).Height(SegmentedControlHeight).PaddingX(ControlPaddingX)
			// A segment that is not chosen shows the control through it: its
			// fill and border are inset 3 DIPs vertically and 1 horizontally,
			// rounded 2, so only its hover and press fills show.
			left, right := float32(1), float32(1)
			if len(labels) > 1 {
				if i == 0 {
					left = 3
				}
				if i == len(labels)-1 {
					right = 3
				}
			}
			checked := i == *selected
			// A chosen segment wears ButtonDefaults.buttonColors and the rest
			// subtleButtonColors (SegmentedControl.kt:98-102): control.default,
			// control.secondary under the pointer, control.tertiary pressed and
			// control.disabled while disabled, its content primary, then
			// secondary and disabled as a button's is (Button.kt:803-822,
			// 886-902).
			fill, fg := t.Subtle.Transparent, t.Text.Primary
			ring := noRing()
			if checked {
				fill, ring = t.Control.Default, controlRing(t)
				switch {
				case s.IsDisabled():
					fill, fg, ring = t.Control.Disabled, t.Text.Disabled, solidRing(t.Stroke.Control)
				case s.Pressed():
					fill, fg, ring = t.Control.Tertiary, t.Text.Secondary, solidRing(t.Stroke.Control)
				case s.Hovered():
					fill = t.Control.Secondary
				}
			} else {
				switch {
				case s.IsDisabled():
					fg = t.Text.Disabled
				case s.Pressed():
					fill, fg = t.Subtle.Tertiary, t.Text.Secondary
				case s.Hovered():
					fill = t.Subtle.Secondary
				}
			}
			s.TextColor(s.AnimateColor("content", fg, quickAnim))
			// The chosen segment is the standard button's fill and border,
			// its border on its own edge — which is the control's — and the
			// accent line 1 DIP above its foot.
			box := s.AnimateColor("fill", fill, quickAnim)
			line := s.AnimateColor("indicator", t.AccentFill.Default, quickAnim)
			w := s.AnimateWith("indicatorWidth", segmentedIndicator(checked), QuickDuration, quickEase)
			s.Draw(func(p *ui.Painter, r ui.Rect) {
				if checked {
					out := r
					p.Fill(out, box, ControlRadius)
					if ring.visible() {
						if ring.two {
							p.StrokePathGradient(ringPath(out, ControlRadius), 1, ring.gradient())
						} else {
							p.Stroke(out, ring.from, ControlRadius, 1)
						}
					}
				} else if fill.A > 0 {
					inset := ui.Rect{X: r.X + left, Y: r.Y + 3, W: r.W - left - right, H: r.H - 6}
					p.Fill(inset, box, 2)
				}
				if w > 0 {
					p.Fill(ui.Rect{
						X: r.X + (r.W-w)/2, Y: r.Y + r.H - 1 - itemIndicatorHeight,
						W: w, H: itemIndicatorHeight,
					}, line, itemIndicatorHeight/2)
				}
			})
			label.content(c, s)
		}
	})
	return track
}

// segmentedIndicator is how wide the accent line under a segment is, which
// HorizontalIndicator grows and shrinks over the quick duration.
func segmentedIndicator(checked bool) float32 {
	if checked {
		return itemIndicatorWidth
	}
	return 0
}

// SelectorBar creates a bar of items of which *selected is chosen, as
// Fluent's selector bar: items 40 DIPs tall and at least 49 wide, side by
// side, showing the bar through them, with the accent line under the chosen
// one and the text color moving as the pointer rests on another.
func SelectorBar(c *ui.Context, selected *int, labels ...string) ui.Element {
	return SelectorBarOf(c, selected, choices(labels))
}
func SelectorBarOf(c *ui.Context, selected *int, labels []ChoiceItem) ui.Element {
	t := TokensOf(c)
	tabs := ui.TabsBase(c, selected, len(labels))
	row := tabs.List.Height(SelectorBarHeight).AlignSelf(ui.Start).AlignItems(ui.Center)
	row.Children(func() {
		for i, label := range labels {
			tab := tabs.Tab(i).Disabled(label.Disabled).Height(SelectorBarHeight).MinWidth(SelectorBarItemMinWidth).
				PaddingX(ControlPaddingX).Justify(ui.Center).AlignItems(ui.Center)
			if label.Label == "" && label.Icon != nil {
				tab.MinWidth(40)
			}
			checked := i == *selected
			fg := t.Text.Primary
			switch {
			case tab.IsDisabled():
				fg = t.Text.Disabled
			case tab.Pressed():
				fg = t.Text.Tertiary
			case tab.Hovered():
				fg = t.Text.Secondary
			}
			tab.TextColor(tab.AnimateColor("content", fg, quickAnim))
			line := t.AccentFill.Default
			if tab.IsDisabled() {
				line = t.AccentFill.Disabled
			}
			col := tab.AnimateColor("indicator", line, quickAnim)
			w := tab.AnimateWith("indicatorWidth", segmentedIndicator(checked), QuickDuration, quickEase)
			tab.Draw(func(p *ui.Painter, r ui.Rect) {
				if w > 0 {
					p.Fill(ui.Rect{
						X: r.X + (r.W-w)/2, Y: r.Y + r.H - itemIndicatorHeight,
						W: w, H: itemIndicatorHeight,
					}, col, itemIndicatorHeight/2)
				}
			})
			label.content(c, tab)
		}
	})
	return row
}
