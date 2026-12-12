package components

import "github.com/egoist/mygo/ui"

// ListItemSelection names how a row of a Fluent list marks the row the user
// chose, as ListItemSelectionType does.
type ListItemSelection int

const (
	// ListItemSelectBar is Fluent's standard row: a 3 by 16 DIP bar at the
	// row's start says it is chosen.
	ListItemSelectBar ListItemSelection = iota
	// ListItemSelectCheck marks the row with a 12 DIP check in a slot at its
	// start, as a list that lets any number of rows be chosen does.
	ListItemSelectCheck
	// ListItemSelectRadio marks the row with a 4 DIP dot in that slot, as a
	// list that lets one row be chosen does.
	ListItemSelectRadio
)

// listItemChoiceSlot is the room a check or radio mark takes at a row's
// start: 12 DIPs of mark 2 DIPs in from either side (ListItem.kt:182-188).
const listItemChoiceSlot float32 = 16

// ListItemOptions describe a row of a Fluent list.
type ListItemOptions struct {
	Title     string
	Subtitle  string
	Icon      *ui.SVG
	Trailing  func()
	Selected  bool
	Disabled  bool
	OnClick   func()
	Selection ListItemSelection
}

// ListItem creates a 40 DIP row of a Fluent list: a 36 DIP fill inset 5 by
// 2, holding a 16 DIP glyph, a title, a subtitle and a trailing caption,
// which moves as the pointer rests on it.
func ListItem(c *ui.Context, o ListItemOptions) ui.Element {
	t := TokensOf(c)
	// ListItem lays its Layer 5 DIPs in horizontally and 2 vertically, so
	// the fill is 36 high inside the row's 40.
	slot := ui.Box(c).MinWidth(108).PaddingX(5).PaddingY(2)
	slot.Children(func() {
		row := ui.Row(c).Height(RowHeight - 4).Radius(ControlRadius).PaddingX(12).Gap(12).
			AlignItems(ui.Center).DimDisabled(false)
		row.Disabled(o.Disabled)
		// ListItemDefaults.defaultListItemColors and its selected one name a
		// fill and a content colour for each state: a selected row rests on
		// the secondary subtle fill and takes the tertiary one under the
		// pointer, keeping its fill while pressed and dimming its content
		// there instead, as selectedListItemColors has it.
		fill, fg := t.Subtle.Transparent, t.Text.Primary
		if o.Selected {
			fill = t.Subtle.Secondary
		}
		switch {
		case row.IsDisabled():
			fg = t.Text.Disabled
			if !o.Selected {
				fill = t.Subtle.Disabled
			}
		case row.Pressed():
			fg = t.Text.Secondary
			if !o.Selected {
				fill = t.Subtle.Tertiary
			}
		case row.Hovered():
			if o.Selected {
				fill = t.Subtle.Tertiary
			} else {
				fill = t.Subtle.Secondary
			}
		}
		rowFill := row.AnimateColor("fill", fill, quickAnim)
		rowFg := row.AnimateColor("content", fg, quickAnim)
		row.Background(rowFill).TextColor(rowFg)
		// ListItemDefaults.Indicator marks a chosen row with a 3 by 16 DIP
		// bar at its start, growing over ShortDuration on FastInvoke and
		// shrinking over QuickDuration on SoftDismiss.
		mark := ui.Animation{Duration: QuickDuration, Ease: ui.CubicBezier(1, 0, 1, 1)}
		shown := float32(0)
		if o.Selected && o.Selection == ListItemSelectBar {
			mark = ui.Animation{Duration: ShortDuration, Ease: quickEase}
			shown = 16
		}
		h := row.AnimateTo("indicator", shown, mark)
		bar := t.AccentFill.Default
		if row.IsDisabled() {
			bar = t.AccentFill.Disabled
		}
		// ListItem paints no outline: both of its schemes leave borderBrush
		// Transparent (ListItem.kt:380, :417), so the bar is the only paint
		// over the fill.
		if h > 0 {
			row.Draw(func(p *ui.Painter, r ui.Rect) {
				p.Fill(ui.Rect{X: r.X, Y: r.Y + (r.H-h)/2, W: 3, H: h}, bar, 1.5)
			})
		}
		row.Children(func() {
			// A row that marks its choice with a check or a dot keeps the
			// slot they sit in whether or not it is chosen, so that its
			// words stand still as the mark comes and goes (ListItem.kt:182).
			if o.Selection != ListItemSelectBar {
				choice := ui.Box(c).Width(listItemChoiceSlot).Height(12).PaddingX(2).
					Justify(ui.Center).AlignItems(ui.Center)
				if o.Selected {
					choice.Children(func() {
						switch o.Selection {
						case ListItemSelectCheck:
							// ListItemDefaults.CheckIcon is Fluent's Accept
							// glyph at the Small preset, 12 DIPs, whose vector
							// fallback takes six more than the slot it is laid
							// out in: the 18 DIP tick overflows those 12 by
							// three on either side (ListItem.kt:291-298,
							// FontIcon.kt:223-240, :401-407).
							const checkGlyph float32 = 18
							ui.Box(c).Size(12, 12).Draw(func(p *ui.Painter, r ui.Rect) {
								side := (r.W - checkGlyph) / 2
								strokeCheck(p, ui.Rect{
									X: r.X + side, Y: r.Y + (r.H-checkGlyph)/2,
									W: checkGlyph, H: checkGlyph,
								}, rowFg)
							})
						case ListItemSelectRadio:
							// ListItemDefaults.RadioIcon is a 12 DIP box with
							// a 4 DIP dot in its middle, in that same colour.
							ui.Box(c).Size(4, 4).Radius(2).Background(rowFg)
						}
					})
				}
			}
			if o.Icon != nil {
				// ListItem gives its icon the row's own content colour.
				ui.Icon(c, o.Icon).FontSize(16)
			}
			col := ui.Column(c).Gap(1).Grow(1).Justify(ui.Center)
			col.Children(func() {
				Body(ui.Text(c, o.Title)).SingleLine()
				if o.Subtitle != "" {
					Caption(ui.Text(c, o.Subtitle)).TextColor(t.Text.Secondary).SingleLine()
				}
			})
			if o.Trailing != nil {
				o.Trailing()
			}
		})
		if o.OnClick != nil {
			row.OnClick(o.OnClick)
		}
	})
	return slot
}

// ListHeader heads a group of Fluent list items: a row as tall as an item,
// its caption 16 DIPs in from either end and in the secondary text color,
// as ListHeader lays it out.
func ListHeader(c *ui.Context, title string) ui.Element {
	t := TokensOf(c)
	head := ui.Box(c).Height(RowHeight).PaddingX(16).Justify(ui.Center).AlignItems(ui.Start)
	head.Children(func() {
		Caption(ui.Text(c, title)).TextColor(t.Text.Secondary).SingleLine()
	})
	return head
}

// ListItemSeparator rules the items of a Fluent list apart: a 1 DIP line
// with 1 DIP above it and 2 below, which ListItemSeparator lays out as
// padding on the line rather than on the row.
func ListItemSeparator(c *ui.Context) ui.Element {
	t := TokensOf(c)
	line := ui.Box(c).Height(1).FillWidth().Background(t.Stroke.Divider)
	line.Margin(1, 0, 2, 0)
	return line
}

// MenuFlyoutSeparator rules the items of a Fluent menu apart, which
// MenuFlyoutSeparator draws as a list's own separator.
func MenuFlyoutSeparator(c *ui.Context) ui.Element {
	return ListItemSeparator(c)
}

// ExpanderItemSeparator rules the items of a Fluent expander apart: a 1 DIP
// line across it with no margin of its own.
func ExpanderItemSeparator(c *ui.Context) ui.Element {
	return ui.Box(c).Height(1).FillWidth().Background(TokensOf(c).Stroke.Divider)
}

// NavigationItemSeparator rules the items of Fluent's navigation apart: a
// 1 DIP line across it with 3 DIPs above and 4 below, or, vertical, a 1 by 24
// DIP line centred in an 8 by 32 DIP slot.
func NavigationItemSeparator(c *ui.Context, vertical bool) ui.Element {
	t := TokensOf(c)
	if vertical {
		slot := ui.Box(c).Size(8, 32).Justify(ui.Center).AlignItems(ui.Center)
		slot.Children(func() {
			ui.Box(c).Size(1, 24).Background(t.Stroke.Divider)
		})
		return slot
	}
	line := ui.Box(c).Height(1).FillWidth().Background(t.Stroke.Divider)
	line.Margin(3, 0, 4, 0)
	return line
}

// Card creates a Fluent card: a surface with a rounded corner, a thin
// border and a soft shadow, holding fn's content.
func Card(c *ui.Context, padding float32, fn func()) ui.Element {
	t := TokensOf(c)
	card := ui.Column(c).Padding(padding).Gap(8).Radius(8).
		Background(t.Background.CardTertiary).
		Shadow(0, 2, 4, 0, argb(0x14000000))
	// The card's stroke is drawn over its own edge, as Compose layers do
	// (BackgroundSizing.InnerBorderEdge, Flyout.kt:319-330), so that the
	// content keeps Fluent's padding from the edge rather than one more.
	card.DrawOver(func(p *ui.Painter, r ui.Rect) {
		p.Stroke(r, t.Stroke.Card, 8, 1)
	})
	card.Children(fn)
	return card
}
