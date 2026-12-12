package components

import "github.com/egoist/mygo/ui"

// The metrics of Fluent's menu bar, in MyGo's DIPs.
const (
	// MenuBarHeight is the height of a menu bar's row, and
	// MenuBarItemSpacing the room between its items.
	MenuBarHeight      float32 = 48
	MenuBarItemSpacing float32 = 8
)

// MenuBarEntry is one menu of a menu bar.
type MenuBarEntry struct {
	Label string
	Items []MenuItem
}

// MenuBar creates Fluent's menu bar: a 48 DIP row of menu buttons 8 DIPs
// apart, each opening its menu at its own foot. A button is a subtle button,
// 32 DIPs tall, that shows the row through it at rest, fills in the
// secondary subtle fill while the pointer rests on it, and in the tertiary
// one while it is pressed or its menu is open.
//
// open holds one flag per entry, which the bar sets as menus open and close;
// keep it with the app's state. While one menu is open, the pointer moving
// onto another item opens that item's menu in its place, as Fluent hands the
// open menu to the item the pointer rests on (MenuBar.kt:586-592).
func MenuBar(c *ui.Context, open []bool, entries []MenuBarEntry) ui.Element {
	return menuBar(c, open, entries, nil)
}

// MenuBarOverflow keeps what an overflow menu bar has learned about its own
// layout: how many of its entries fit the room it has, and how wide each one
// was drawn. Keep it with the app's state, one per bar, as TopNavOverflow is
// kept for a top navigation.
//
// The bar measures as it lays its items out, which a build cannot do, so the
// fold trails the layout by a frame: the first frame draws every entry, and
// the count it learns there is what the next frame folds by.
type MenuBarOverflow struct {
	// Fit is how many entries the bar showed as it last laid them out.
	Fit int
	// Widths are how wide each item was drawn, which the bar records as it
	// lays them out and folds by on the frame after.
	Widths []float32
	// MoreWidth is how wide the more item was drawn, the room the fold keeps
	// for it when an entry does not fit.
	MoreWidth float32
	// MoreOpen is whether the menu of the entries that did not fit is open,
	// which the app keeps so that it lasts from one frame to the next.
	MoreOpen bool
	// laid records that the bar has folded by measured widths at least once,
	// rather than still showing every entry because it has not been laid
	// out yet.
	laid bool
}

// OverflowMenuBar creates Fluent's menu bar that folds the entries its room
// cannot hold into one more item: the entries that fit are the same 32 DIP
// subtle buttons 8 DIPs apart as MenuBar's, and the rest open from a button
// at the bar's end carrying Fluent's More icon (MenuBar.kt:235-285). How many
// fit comes of the width each item was drawn (Bounds().W), not of a count.
//
// over keeps how many entries fit, which one frame learns and the next shows,
// and whether the menu of the rest is open; pass the same MenuBarOverflow
// from frame to frame. A nil over keeps no state and draws every entry, since
// how many fit is known only after a frame has laid them out.
//
// Its menus are MenuBar's, one at a time: open holds one flag per entry,
// which the bar sets as menus open and close, and the pointer moving onto
// another item hands the open menu to that item. An entry that did not fit
// has no button of its own, so its menu opens under the more item.
func OverflowMenuBar(c *ui.Context, open []bool, entries []MenuBarEntry, over *MenuBarOverflow) ui.Element {
	return menuBar(c, open, entries, over)
}

// menuBar builds both bars: over nil draws every entry, and over otherwise
// folds what does not fit the room it has.
func menuBar(c *ui.Context, open []bool, entries []MenuBarEntry, over *MenuBarOverflow) ui.Element {
	t := TokensOf(c)
	shown := len(entries)
	if over != nil {
		if len(over.Widths) > len(entries) {
			over.Widths = over.Widths[:len(entries)]
		} else if len(over.Widths) < len(entries) {
			over.Widths = append(over.Widths, make([]float32, len(entries)-len(over.Widths))...)
		}
		if over.laid && over.Fit < shown {
			shown = max(0, over.Fit)
		}
	}
	// A menu bar is a row the width of what holds it, its items 8 DIPs apart
	// at its start.
	row := ui.Row(c).Height(MenuBarHeight).FillWidth().Gap(MenuBarItemSpacing).AlignItems(ui.Center)
	// How many fit comes of the room the row had last frame and the width
	// each item took: Fluent's OverflowRow measures as it lays out, which a
	// build cannot do, so the count trails the layout by a frame.
	if over != nil {
		if room := row.Bounds().W; room > 0 {
			shown = menuBarFit(room, over.Widths, over.MoreWidth, MenuBarItemSpacing)
			over.Fit, over.laid = shown, true
		}
	}
	// The item whose menu is open, when exactly one is: the pointer moving
	// onto another hands the menu to that one, and to none of them when it
	// leaves the bar.
	active := -1
	for j := range open {
		if !open[j] {
			continue
		}
		if active >= 0 {
			active = -1
			break
		}
		active = j
	}
	items := make([]ui.Element, shown)
	hovered := -1
	var more ui.Element
	row.Children(func() {
		for i, entry := range entries {
			n := i
			if n >= shown {
				break
			}
			// An item keeps its identity by its place in the row, so that the
			// more item that takes the place of the last one is a new element
			// rather than that one, which would carry its width.
			b := menuBarItem(c.Key(n), t, n < len(open) && open[n], entry.Label, nil)
			items[n] = b
			if active >= 0 && n != active && b.Hovered() {
				hovered = n
			}
			if b.Clicked() {
				wasOpen := n < len(open) && open[n]
				// One menu is open at a time: opening another closes it.
				for j := range open {
					open[j] = false
				}
				if n < len(open) {
					open[n] = !wasOpen
				}
			}
			if over != nil {
				// The width each item took is what the next frame folds by.
				over.Widths[n] = b.Bounds().W
			}
		}
		// What did not fit, folded into one item at the end whose menu holds
		// them, as Fluent's OverflowRow shows.
		if over != nil && shown < len(entries) {
			more = menuBarMore(c, t, open, entries, shown, over)
		}
	})
	if hovered >= 0 {
		// The pointer takes the open menu from the item that had it, as
		// registerMenuBarItem hands currentItem to the item it hovers
		// (MenuBar.kt:586-592).
		for j := range open {
			open[j] = false
		}
		if hovered < len(open) {
			open[hovered] = true
		}
		if over != nil {
			// The overflow menu closes with the menu the pointer left.
			over.MoreOpen = false
		}
	}
	// A shown item's menu shows below it while its flag is set.
	for n := 0; n < shown && n < len(entries); n++ {
		if n < len(open) && open[n] {
			menuBarMenu(c, items[n], &open[n], entries[n].Items)
		}
	}
	// An entry that did not fit has no item of its own: its menu opens from
	// the more item that stands for it.
	if over != nil {
		for n := shown; n < len(entries); n++ {
			if n < len(open) && open[n] {
				menuBarMenu(c, more, &open[n], entries[n].Items)
			}
		}
	}
	return row
}

// menuBarFit returns how many of widths fit room, the widths of the items a
// bar draws gap apart, keeping room for a more item more wide when they do
// not all fit: Fluent's OverflowRow folds the ones past the count into that
// item, which then needs its own room (MenuBar.kt:245-249).
func menuBarFit(room float32, widths []float32, more, gap float32) int {
	fitted, total := 0, float32(0)
	for i, w := range widths {
		next := total + w
		if i > 0 {
			next += gap
		}
		if next > room {
			break
		}
		if i+1 < len(widths) && next+gap+more > room {
			break
		}
		fitted, total = i+1, next
	}
	return fitted
}

// menuBarItem builds one item of a menu bar: a subtle button 32 DIPs tall,
// padded 12 DIPs across, showing either its label or an icon. It shows the
// row through it at rest, the tertiary subtle fill while the chosen flag is
// set, the secondary one while the pointer rests on it, and the tertiary
// one, in the secondary ink, while it is pressed (MenuBar.kt:342-400).
func menuBarItem(c *ui.Context, t *Tokens, chosen bool, label string, icon *ui.SVG) ui.Element {
	// An item keeps its width when the row runs out of room, as a Compose
	// button does, rather than shrinking as the rest of a row may.
	b := ui.ButtonBase(c).Height(ControlHeight).PaddingX(ControlPaddingX).
		Shrink(0).Radius(ControlRadius).DimDisabled(false).FocusRing(false).AlignItems(ui.Center)
	// A chosen item, whose menu is open, keeps the tertiary fill until the
	// menu closes, and the pointer moves it to the secondary one.
	rest := t.Subtle.Transparent
	if chosen {
		rest = t.Subtle.Tertiary
	}
	fill := rest
	fg := t.Text.Primary
	switch {
	case b.IsDisabled():
		fill, fg = t.Subtle.Disabled, t.Text.Disabled
	case b.Pressed():
		fill, fg = t.Subtle.Tertiary, t.Text.Secondary
	case b.Hovered():
		fill = t.Subtle.Secondary
	}
	b.Background(b.AnimateColor("fill", fill, quickAnim)).
		TextColor(b.AnimateColor("content", fg, quickAnim))
	b.Children(func() {
		if icon != nil {
			ui.Icon(c, icon).FontSize(16)
			return
		}
		Body(ui.Text(c, label)).SingleLine()
	})
	// Fluent rings a focused item in two DIPs, over the fill. What the ring
	// asks of the item is read as the item builds: a copy of it painted as it
	// leaves (ui's ghost) is refused the element of the pass that built it
	// (mygo ui/frame.go:117-126).
	fv := b.FocusVisible()
	b.DrawOver(func(p *ui.Painter, r ui.Rect) {
		if fv {
			focusRing(p, t, r, ControlRadius)
		}
	})
	return b
}

// menuBarMore builds the item an overflow menu bar folds the entries that do
// not fit into: a subtle button showing Fluent's More icon
// (MenuBar.kt:276-284), which opens those entries in a menu below it, placed
// at the bar's end as OverflowRow's overflowAction is. A press on it closes
// any folded entry's menu and opens or shuts its own.
func menuBarMore(c *ui.Context, t *Tokens, open []bool, entries []MenuBarEntry, first int, over *MenuBarOverflow) ui.Element {
	chosen := over.MoreOpen
	for n := first; n < len(open) && !chosen; n++ {
		chosen = open[n]
	}
	b := menuBarItem(c.Key("more"), t, chosen, "", moreSVG)
	b.Label("More")
	if b.Bounds().W > 0 {
		over.MoreWidth = b.Bounds().W
	}
	if b.Clicked() {
		for n := range open {
			open[n] = false
		}
		over.MoreOpen = !over.MoreOpen
	}
	// The folded entries are the rows of the more menu: choosing one opens
	// that entry's own menu, the item of the bar standing for all of them.
	rows := make([]MenuItem, 0, len(entries)-first)
	for i := first; i < len(entries); i++ {
		n := i
		rows = append(rows, MenuItem{Label: entries[i].Label, Action: func() {
			for j := range open {
				open[j] = false
			}
			if n < len(open) {
				open[n] = true
			}
			over.MoreOpen = false
		}})
	}
	menuBarMenu(c, b, &over.MoreOpen, rows)
	return b
}

// menuBarMenuWidth is the narrowest a menu bar's menu gets: ListItem's
// defaultMinSize(minWidth = 108.dp) (ListItem.kt:156), since a menu column
// takes its widest row (MenuFlyout.kt:172).
const menuBarMenuWidth float32 = 108

// menuBarMenu shows items in a menu at anchor's foot while *open is true.
//
// MenuBar.kt pins the menu to the item it belongs to with
// paddingToAnchor = PaddingValues() (MenuBar.kt:109), so the panel takes the
// item's own foot with none of the 8 DIPs flyoutDefaultPadding keeps for a
// page-level flyout (Flyout.kt:528). MenuFlyout keeps those DIPs for every
// caller, so the bar builds the same panel without them: 3 DIPs above and
// below its rows and none across (MenuFlyout.kt:162), the 8 DIP overlay
// corner (Geometry.kt:109), and a 1 DIP stroke of the faint
// stroke.surface.flyout painted over the panel's edge (Flyout.kt:324), as
// Compose's Layer strokes its own edge (Flyout.kt:319-330).
//
// The rows scroll inside the panel, as MenuFlyout wraps them in a scroll
// container (MenuFlyout.kt:167-175): a menu taller than the window it opens
// in is no taller than the room the window has (MyGo keeps an attached panel
// inside it, layout.go's attachTo), and the rows that do not fit scroll.
func menuBarMenu(c *ui.Context, anchor ui.Element, open *bool, items []MenuItem) ui.Element {
	t := TokensOf(c)
	return ui.PopoverBase(c, anchor, open, func(panel ui.Element) {
		overlayPanel(panel, t, flyoutEnter).MinWidth(menuBarMenuWidth).PaddingY(3)
		panel.Children(func() {
			// The column shrinks inside the panel, which the window's room
			// bounds, so the rows past that room scroll rather than paint
			// past the window's edge.
			ui.Scroll(c).Shrink(1).Children(func() { menuList(c, items, open) })
		})
	})
}
