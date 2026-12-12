package components

import "github.com/egoist/mygo/ui"

// MenuItem is one item of a menu: a label, an icon, a shortcut, and what
// choosing it does. A separator has a label of "-".
type MenuItem struct {
	Children []MenuItem
	KeepOpen bool
	Label    string
	Icon     *ui.SVG
	Shortcut string
	Disabled bool
	Checked  *bool
	Action   func()
}

// MenuList builds the items of a menu into the element c builds, with
// Fluent's look: 40 DIP list items whose fill is inset 5 by 2, so the
// highlight is 36 DIPs high, the check mark or icon at their start, and
// the shortcut at their end.
func MenuList(c *ui.Context, items []MenuItem) {
	menuList(c, items, nil)
}
func menuList(c *ui.Context, items []MenuItem, open *bool) {
	renderMenu(c, items, func() {
		if open != nil {
			*open = false
		}
	})
}
func renderMenu(c *ui.Context, items []MenuItem, dismiss func()) {
	t := TokensOf(c)
	col := ui.Column(c)
	col.Children(func() {
		for _, it := range items {
			it := it
			if it.Label == "-" {
				// ListItemSeparator: a 1 DIP rule, 1 DIP above and 2 below.
				ui.Box(c).Height(1).Margin(1, 0, 2, 0).Background(t.Stroke.Divider)
				continue
			}
			// ListItem: a 40 DIP slot holding a 36 DIP fill, as Fluent
			// insets the fill by 5 DIPs across and 2 down.
			slot := ui.Box(c).Height(RowHeight).PaddingX(5).PaddingY(2)
			slot.Children(func() {
				row := ui.ButtonBase(c).FillHeight().Radius(ControlRadius).
					PaddingX(12).Gap(12).AlignItems(ui.Center).DimDisabled(false)
				row.Disabled(it.Disabled)
				// One call to states, since it animates under a key of its
				// own: a second would retarget the same key every frame.
				rest, hover, pressed := t.Subtle.Transparent, t.Subtle.Secondary, t.Subtle.Tertiary
				if it.Checked != nil && *it.Checked {
					// A chosen item rests on subtleFill.secondary and takes
					// the tertiary fill under the pointer, its press dimming
					// the ink alone, as selectedListItemColors does
					// (ListItem.kt:412-424).
					rest, hover, pressed = t.Subtle.Secondary, t.Subtle.Tertiary, t.Subtle.Secondary
				}
				bg := states(row, rest, hover, pressed)
				fg := contentStates(row, t.Text.Primary, t.Text.Primary, t.Text.Secondary)
				if it.Disabled {
					bg, fg = t.Subtle.Disabled, t.Text.Disabled
				}
				row.Background(bg).TextColor(fg)
				// A chosen item marks its edge with the 3 by 16 DIP bar of
				// ListItemDefaults.Indicator, as MenuFlyoutItem's standard
				// selection draws it, rather than shifting its text.
				if it.Checked != nil && *it.Checked {
					row.DrawOver(func(p *ui.Painter, r ui.Rect) {
						p.Fill(ui.Rect{X: r.X, Y: r.Y + (r.H-16)/2, W: 3, H: 16}, t.AccentFill.Default, 1.5)
					})
				}
				row.Children(func() {
					if it.Icon != nil && it.Checked == nil {
						ui.Icon(c, it.Icon).FontSize(16)
					}
					Body(ui.Text(c, it.Label)).Grow(1).SingleLine()
					if it.Shortcut != "" {
						Caption(ui.Text(c, it.Shortcut)).TextColor(t.Text.Secondary)
					}
					if len(it.Children) > 0 {
						ui.Icon(c, chevronRightSVG).FontSize(12)
					}
				})
				if len(it.Children) > 0 {
					expanded := ui.Local(row, "submenu", func() bool { return false })
					if row.Clicked() {
						*expanded = !*expanded
					}
					menuPanel(c, row, expanded, 160, FlyoutRight, func() { renderMenu(c, it.Children, func() { *expanded = false; dismiss() }) })
				} else {
					row.OnClick(func() {
						if !it.KeepOpen {
							dismiss()
						}
						if it.Action != nil {
							it.Action()
						}
					})
				}
			})
		}
	})
}

// MenuFlyout shows items in a menu below anchor while *open is true.
func MenuFlyout(c *ui.Context, anchor ui.Element, open *bool, width float32, items []MenuItem) ui.Element {
	return MenuFlyoutAt(c, anchor, open, width, FlyoutBelow, items)
}

func MenuFlyoutAt(c *ui.Context, anchor ui.Element, open *bool, width float32, side FlyoutPlacement, items []MenuItem) ui.Element {
	return menuPanel(c, anchor, open, width, side, func() { menuList(c, items, open) })
}
func menuPanel(c *ui.Context, anchor ui.Element, open *bool, width float32, side FlyoutPlacement, content func()) ui.Element {
	t := TokensOf(c)
	e := ui.PopoverBase(c, anchor, open, func(panel ui.Element) {
		// A menu keeps flyoutDefaultPadding, 8 DIPs, clear of its anchor
		// (Flyout.kt:528) and pads 3 DIPs above and below its rows, none
		// across (MenuFlyout.kt:162 gives PaddingValues(vertical = 3.dp)), in
		// the 8 DIP overlay radius (Geometry.kt:109), with a 1 DIP stroke of
		// the faint surface.flyout (Flyout.kt:324). Compose's Layer strokes
		// its own edge rather than taking room from the box
		// (BackgroundSizing.InnerBorderEdge, Flyout.kt:319-330), and a MyGo
		// Border would take a DIP of the rows' 5 and of that 3, so the stroke
		// is painted over the panel instead.
		overlayPanel(panel, t, flyoutTransition(side)).MinWidth(width).PaddingY(3)
		placeFlyout(panel, anchor, side)
		panel.Children(content)
	})
	return e
}

// DropdownButton creates a button showing label and a chevron that opens a
// menu of items, as Fluent's drop down button.
func DropdownButton(c *ui.Context, label string, open *bool, items []MenuItem) ui.Element {
	t := TokensOf(c)
	// Fluent hangs the drop down button on Button (Button.kt:400-424): a 32
	// DIP control fill with a 1 DIP ring, its content and its chevron a Row
	// 8 DIPs apart and centred, not the label stretched to push the chevron
	// to the far end (Button.kt:738-740).
	b := ui.ButtonBase(c).Height(ControlHeight).FocusRing(false)
	// buttonBox gives it Button's own look: a control scheme fills inside its
	// 1 DIP ring and brushes that ring with borders.control over the page
	// (Button.kt:777, 807), its fill and ink moving on keys of their own.
	buttonBox(b, buttonLooks(t, Standard), false, ControlRadius, ControlPaddingX)
	b.Children(func() {
		Body(ui.Text(c, label)).SingleLine()
		ui.Icon(c, chevronDownSVG).FontSize(12).Translate(0, dropArrowShift(b))
	})
	fv := b.FocusVisible()
	b.DrawOver(func(p *ui.Painter, r ui.Rect) {
		if fv {
			focusRing(p, t, r, ControlRadius)
		}
	})
	if b.Clicked() {
		*open = !*open
	}
	return MenuFlyout(c, b, open, 160, items)
}
