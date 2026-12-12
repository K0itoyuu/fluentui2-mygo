package components

import "github.com/egoist/mygo/ui"

// The metrics of Fluent's grid view items, in MyGo's DIPs.
const (
	// GridItemSpacing is the room a grid item keeps around what it holds,
	// which Fluent calls GridViewItemDefaults.spacing.
	GridItemSpacing float32 = 4
	// GridItemBorder is how thick a chosen item's accent border is, and
	// GridItemInner the fill's inset inside it.
	GridItemBorder float32 = 2
	GridItemInner  float32 = 3
	// gridCheckInset is how far a grid item's check box sits from its top
	// and end, as GridViewItem pads it 4 DIPs from either.
	gridCheckInset float32 = 4
)

// GridItem is one cell of a grid view.
type GridItem struct {
	Title    string
	Subtitle string
	Image    *ui.Bitmap
	Icon     *ui.SVG
	Action   func()
}

// GridView creates a grid of cards, as Fluent's grid view. columns of 0
// shows four.
func GridView(c *ui.Context, items []GridItem, columns int) ui.Element {
	if columns <= 0 {
		columns = 4
	}
	// Fluent's items sit 4 DIPs apart, as GridViewItemDefaults.spacing.
	g := ui.Grid(c).Columns(columns).Gap(GridItemSpacing)
	g.Children(func() {
		for _, item := range items {
			item := item
			GridViewItem(c, item)
		}
	})
	return g
}

// VirtualGridView builds visible rows and a small scroll buffer. Give the
// returned list a bounded height. State is optional and indexes rows, not cells.
func VirtualGridView(c *ui.Context, state *ui.ListState, count, columns int, item func(int) GridItem) ui.Element {
	if columns <= 0 {
		columns = 4
	}
	rows := 0
	if count > 0 {
		rows = 1 + (count-1)/columns
	}
	return ui.List(c.Key(columns), state, rows, func(row int) {
		first := row * columns
		ui.Grid(c).Columns(columns).Gap(GridItemSpacing).FillWidth().PaddingBottom(GridItemSpacing).Children(func() {
			for i := first; i < first+min(columns, count-first); i++ {
				GridViewItem(c.Key(i), item(i))
			}
		})
	})
}

// GridViewItem creates one cell of a grid view, as Fluent's GridViewItem: a
// 4 DIP corner rounded box that shows what is behind it at rest, filled in
// the secondary subtle fill with a 1 DIP stroke while the pointer rests on
// it, and in the tertiary one while it is pressed.
func GridViewItem(c *ui.Context, item GridItem) ui.Element {
	return gridViewItem(c, item, -1, nil)
}

// MultiSelectGridViewItem creates a grid item that can be chosen, of which
// *selected is the state: it takes a 2 DIP accent border, the fill inset 3
// DIPs inside it, and a check box 4 DIPs in from its top and end.
func MultiSelectGridViewItem(c *ui.Context, item GridItem, selected *bool) ui.Element {
	return gridViewItem(c, item, -1, selected)
}

// GridViewItemOf creates a grid item of a width, as a grid lays its cells
// out: width of 0 lets it take the room it is given.
func GridViewItemOf(c *ui.Context, item GridItem, width float32) ui.Element {
	return gridViewItem(c, item, width, nil)
}

func gridViewItem(c *ui.Context, item GridItem, width float32, selected *bool) ui.Element {
	t := TokensOf(c)
	chosen := selected != nil && *selected
	// The item is a button without a look, so that the keyboard reaches it
	// and Enter or Space chooses it, as a grid of Fluent's does; a Box takes
	// no focus and answers no key.
	cell := ui.ButtonBase(c).Radius(ControlRadius).Clip().DimDisabled(false)
	if width > 0 {
		cell.Width(width)
	}
	// A grid item takes no look of its own at rest: the fill and the stroke
	// come with the pointer, and a chosen one is outlined in the accent.
	fill := t.Subtle.Transparent
	stroke := ui.Color{}
	thick := GridItemBorder
	inset := float32(0)
	switch {
	case chosen:
		stroke = t.AccentFill.Default
		fill = t.Subtle.Secondary
		inset = GridItemInner
		if cell.Hovered() {
			stroke, fill = t.AccentFill.Secondary, t.Subtle.Secondary
		}
		if cell.Pressed() {
			stroke, fill = t.AccentFill.Tertiary, t.Subtle.Tertiary
		}
	case cell.IsDisabled():
		// A disabled item shows nothing behind it, as Fluent's own does.
	case cell.Pressed():
		fill, stroke, thick = t.Subtle.Tertiary, ui.Color{}, 1
	case cell.Hovered():
		fill, stroke, thick = t.Subtle.Secondary, t.Stroke.OnAccentTertiary, 1
	}
	fill = cell.AnimateColor("fill", fill, quickAnim)
	stroke = cell.AnimateColor("stroke", stroke, quickAnim)
	cell.Draw(func(p *ui.Painter, r ui.Rect) {
		if fill.A > 0 {
			inner := ui.Rect{X: r.X + inset, Y: r.Y + inset, W: r.W - 2*inset, H: r.H - 2*inset}
			p.Fill(inner, fill, ControlRadius-inset)
		}
		if stroke.A > 0 {
			p.Stroke(r, stroke, ControlRadius, thick)
		}
	})
	cell.Children(func() {
		content := ui.Column(c).Padding(GridItemSpacing).Gap(GridItemSpacing).Grow(1)
		content.Children(func() {
			box := ui.Box(c).Grow(1).MinHeight(96).Radius(ControlRadius).
				Background(t.Subtle.Secondary).Justify(ui.Center).AlignItems(ui.Center).Clip()
			box.Children(func() {
				if item.Image != nil {
					ui.Image(c, item.Image).Fit(ui.Cover).FillWidth().FillHeight()
				} else if item.Icon != nil {
					ui.Icon(c, item.Icon).FontSize(28).TextColor(t.Text.Secondary)
				}
			})
			BodyStrong(ui.Text(c, item.Title)).SingleLine()
			if item.Subtitle != "" {
				Caption(ui.Text(c, item.Subtitle)).TextColor(t.Text.Secondary).SingleLine()
			}
		})
		// GridViewItem lays a check box over what the item holds, 4 DIPs in
		// from its top and end (GridViewItem.kt:79-88), so that a chosen
		// item shows its tick over the image rather than beside the words.
		// It is absolute, out of the column's flow, so the image keeps the
		// room the padding leaves it.
		if selected != nil {
			Checkbox(c, selected, "").Absolute().Top(gridCheckInset).Right(gridCheckInset)
		}
	})
	if selected != nil {
		cell.OnClick(func() { *selected = !*selected })
	} else if item.Action != nil {
		cell.OnClick(item.Action)
	}
	return cell
}
