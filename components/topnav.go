package components

import (
	"github.com/egoist/mygo/ui"
)

// The metrics of Fluent's top navigation, in MyGo's DIPs.
const (
	// TopNavItemHeight is the height of a top navigation item, and of a
	// header beside it, which Fluent calls TopNavItemHeight.
	TopNavItemHeight float32 = 40
	// TopNavItemMinWidth is the least room an item takes, and
	// topNavIconItemMinWidth the least room one that shows only an icon
	// takes, which TopNav.kt's widthIn names 49 and 40.
	TopNavItemMinWidth     float32 = 49
	topNavIconItemMinWidth float32 = 40
	// TopNavBarHeight is the height of the row the items sit in.
	TopNavBarHeight float32 = 48
	// topNavItemInset is the room between an item's edge and its content.
	topNavItemInset float32 = 12
	// topNavIconGap is the space between an icon and the text after it.
	topNavIconGap float32 = 8
	// topNavChevronSize is the size of the chevron an item with a flyout
	// carries at its end, which TopNav.kt:245 names FontIconSize.Small, 12
	// (FontIcon.kt:404).
	topNavChevronSize float32 = 12
)

// topNavChevronTurn is how an item's chevron goes from pointing down to
// pointing up: TopNav.kt:236-242 turns it on animateFloatAsState with no
// animationSpec of its own, so Compose's default applies, a spring at
// Spring.StiffnessMedium, 1500, without bounce, which rests within 0.01 of
// where it goes. litefilter.go:36-44 reads that same default the same way.
var topNavChevronTurn = preciseSpring

// TopNav creates a horizontal bar of destinations, as Fluent's top
// navigation: a 48 DIP row, 4 DIPs in from either end of the bar, of items
// 40 DIPs tall and at least 49 wide whose content sits 12 DIPs in from
// their edges, an icon 8 DIPs before its text. An item fills nothing behind
// it in any state: the pointer moves its text from the primary color to the
// secondary one and a press to the tertiary, and the chosen item carries a
// 3 DIP accent bar centred on its foot.
//
// Items that do not fit the bar fold into one more at its end, as Fluent's
// OverflowRow does. A nil over keeps no state and shows every item, since
// how many fit is known only after a frame has laid them out; pass the same
// TopNavOverflow from frame to frame to have them fold.
//
// An item with a flyout carries a chevron after its label, which turns from
// pointing down to pointing up as the flyout opens. TopNav keeps no state, so
// it has no item flyouts: TopNavBar's TopNavOverflow carries their menus.
func TopNav(c *ui.Context, selected *int, items []NavItem) ui.Element {
	return topNav(c, selected, items, nil)
}

// TopNavOverflow keeps the state of a top navigation's bar: how many of its
// items it shows, and the flyout each item opens with whether it is open,
// which the app holds beside it so that the state lasts from one frame to the
// next.
type TopNavOverflow struct {
	// Fit is how many items the bar showed as it last laid them out.
	Fit int
	// Widths are how wide each item was drawn, which the bar records as it
	// lays them out and folds by on the frame after.
	Widths []float32
	// laid records that Fit is known, rather than still being the first
	// frame's guess.
	laid bool
	// MoreOpen is whether the menu of the items that did not fit is open,
	// which the app keeps so that it lasts from one frame to the next.
	MoreOpen bool
	// Menus is the flyout each item opens, by index, nil where an item opens
	// none: an item with one carries a chevron after its label, as
	// TopNavItem draws when it is given items (TopNav.kt:234-253).
	Menus [][]MenuItem
	// MenuOpen is whether each item's flyout is open, by index, which the
	// bar reads to turn that item's chevron and which a press outside the
	// panel sets back to false. Keep it as long as Menus.
	MenuOpen []bool
}

// topNavFit returns how many of items fit room, the widths of their drawn
// boxes, keeping room for one more when they do not all fit.
func topNavFit(room float32, widths []float32, least float32) int {
	total := float32(0)
	for i, w := range widths {
		if w < least {
			w = least
		}
		total += w
		if total > room {
			// What is left folds into one more, which needs its own room.
			return i
		}
	}
	return len(widths)
}

// TopNavBar creates a top navigation whose items fold into one more at the
// end when the bar runs out of room, as Fluent's OverflowRow does: *over
// keeps how many fit, which one frame learns and the next shows, and the
// items that do not fit open in a menu below that one. *over also keeps each
// item's own flyout: an item with one shows a chevron that turns as it opens.
func TopNavBar(c *ui.Context, selected *int, items []NavItem, over *TopNavOverflow) ui.Element {
	return topNav(c, selected, items, over)
}

func topNav(c *ui.Context, selected *int, items []NavItem, over *TopNavOverflow) ui.Element {
	t := TokensOf(c)
	shown := len(items)
	if over != nil && over.laid && over.Fit < shown {
		shown = max(0, over.Fit)
	}
	// Fluent's bar is a row the width of the window, its items packed at its
	// start: the overflow is what folds, not the bar.
	bar := ui.Row(c).Height(TopNavBarHeight).FillWidth().PaddingX(4).AlignItems(ui.Center)
	// How many fit comes of the room the bar had last frame and the width
	// each item took: Fluent's OverflowRow measures as it lays out, which a
	// build cannot do, so the count trails the layout by a frame.
	if over != nil {
		if len(over.Widths) != len(items) {
			over.Widths = make([]float32, len(items))
			shown = len(items)
		}
		if len(over.MenuOpen) < len(over.Menus) {
			over.MenuOpen = append(over.MenuOpen, make([]bool, len(over.Menus)-len(over.MenuOpen))...)
		}
		if room := bar.Bounds().W; room > 0 {
			shown = topNavFit(room-2*4, over.Widths, TopNavItemMinWidth)
			if shown < len(items) {
				shown = topNavFit(room-8-topNavIconItemMinWidth, over.Widths, TopNavItemMinWidth)
			} else {
				over.MoreOpen = false
			}
			over.Fit, over.laid = shown, true
		}
	}
	bar.Children(func() {
		for i, it := range items {
			n, item := i, it
			if n >= shown {
				break
			}
			sel := selected != nil && *selected == n
			b := ui.ButtonBase(c.Key(n)).Disabled(item.Disabled).Height(TopNavItemHeight).MinWidth(TopNavItemMinWidth).
				PaddingX(topNavItemInset).DimDisabled(false).FocusRing(false).AlignItems(ui.Center)
			fg := t.Text.Primary
			switch {
			case b.IsDisabled():
				fg = t.Text.Disabled
			case b.Pressed():
				fg = t.Text.Tertiary
			case b.Hovered():
				fg = t.Text.Secondary
			}
			b.TextColor(b.AnimateColor("content", fg, quickAnim))
			line := t.AccentFill.Default
			if b.IsDisabled() {
				line = t.AccentFill.Disabled
			}
			col := b.AnimateColor("indicator", line, quickAnim)
			// The bar grows over ShortDuration on FastInvoke and shrinks over
			// QuickDuration on SoftDismiss, as TopNavigationIndicatorScope's
			// updateTransition takes its spec from where the bar goes
			// (TopNav.kt:314-320): the spec follows the direction, so a bar
			// growing back as another shrinks takes the other curve. The
			// direction is where the target lies from the width the bar was
			// at last frame, which it keeps here rather than reading from
			// sel: choosing another item moves the bar without changing its
			// width.
			held := ui.Local(b, "indicatorWidthHeld", func() float32 { return 0 })
			goal := segmentedIndicator(sel)
			spec := ui.Animation{Duration: QuickDuration, Ease: ui.CubicBezier(1, 0, 1, 1)}
			if goal > *held {
				spec = ui.Animation{Duration: ShortDuration, Ease: quickEase}
			}
			w := b.AnimateTo("indicatorWidth", goal, spec)
			*held = w
			b.Draw(func(p *ui.Painter, r ui.Rect) {
				if w > 0 {
					p.Fill(ui.Rect{
						X: r.X + (r.W-w)/2, Y: r.Y + r.H - itemIndicatorHeight,
						W: w, H: itemIndicatorHeight,
					}, col, itemIndicatorHeight/2)
				}
			})
			// Fluent rings a focused item in its two DIPs.
			fv := b.FocusVisible()
			b.DrawOver(func(p *ui.Painter, r ui.Rect) {
				if fv {
					focusRing(p, t, r, ControlRadius)
				}
			})
			// An item with a flyout carries a chevron after its label:
			// TopNavItem gives the layout's trailing slot a chevron only
			// when it is given items (TopNav.kt:234-251). It is
			// FontIconSize.Small, 12 (FontIcon.kt:404), 8 DIPs past the
			// label as the layout's spacedBy leaves it
			// (HorizontalIndicatorContentLayout.kt:25), in the item's own
			// content color, which its Layer sets (TopNav.kt:197-199). Menus and
			// MenuOpen are read together: an item shows the chevron only
			// where the bar can also open its flyout.
			menu := item.Menu
			var expanded *bool
			if over != nil && n < len(over.Menus) && n < len(over.MenuOpen) {
				menu = over.Menus[n]
				expanded = &over.MenuOpen[n]
			}
			if menu != nil && expanded == nil {
				expanded = ui.Local(b, "menu", func() bool { return false })
			}
			b.Children(func() {
				parts := ui.Row(c).Gap(topNavIconGap).AlignItems(ui.Center)
				parts.Children(func() {
					if item.Icon != nil {
						ui.Icon(c, item.Icon).FontSize(16)
					}
					Body(ui.Text(c, item.Label)).SingleLine()
					if menu != nil {
						// The chevron points down while the flyout is shut
						// and up while it is open: 180 degrees, as
						// TopNav.kt:236-242 turns it. AnimateTo starts at its
						// first target, which is where the chevron rests, and
						// goes on from there as the flag changes. The glyph is
						// chevronDownSVG, the dropdown's (button.go:565), one
						// of the library's own drawings of Fluent's icons.
						turn := float32(0)
						if *expanded {
							turn = 180
						}
						ui.Icon(c, chevronDownSVG).FontSize(topNavChevronSize).
							Rotate(b.AnimateTo("chevron", turn, topNavChevronTurn))
					}
				})
			})
			if over != nil && n < len(over.Widths) {
				// The width each item took is what the next frame folds by.
				if w := b.Bounds().W; w > 0 {
					over.Widths[n] = w
				}
			}
			if menu != nil {
				if b.Clicked() {
					*expanded = !*expanded
				}
			} else if selected != nil {
				// A press on the item already chosen clears the choice:
				// TopNavItem's clickable hands its caller !selected
				// (TopNav.kt:204-209), so a second press asks for false,
				// which this bar keeps as -1, nothing chosen.
				b.OnClick(func() {
					if *selected == n {
						*selected = -1
					} else {
						*selected = n
					}
				})
			}
			// The item's flyout shows below it while its flag is set, as
			// MenuFlyout places it below the item (TopNav.kt:215-222). The
			// bar leaves the flag to the
			// app, as TopNavItem leaves flyoutVisible to its caller and asks
			// for a new value through onFlyoutVisibleChanged. MenuFlyout
			// takes a width where Fluent's flyoutSize leaves the menu to its
			// widest row (MenuFlyout.kt:172), so it takes the bar's 180, the
			// one the folded items' menu gets.
			if menu != nil {
				MenuFlyout(c, b, expanded, 180, menu)
			}
		}
		// What did not fit, folded into one item at the end whose menu holds
		// them, as Fluent's OverflowRow shows.
		if over != nil && shown < len(items) {
			topNavMore(c, t, items[shown:], selected, shown, over)
		}
	})
	return bar
}

// topNavMore creates the item a top navigation folds what does not fit
// into: an item holding a row of dots, which opens the folded items in a menu
// below it.
func topNavMore(c *ui.Context, t *Tokens, rest []NavItem, selected *int, first int, over *TopNavOverflow) {
	moreOpen := &over.MoreOpen
	more := ui.ButtonBase(c).Height(TopNavItemHeight).MinWidth(topNavIconItemMinWidth).
		PaddingX(topNavItemInset).DimDisabled(false).AlignItems(ui.Center).Label("More")
	more.TextColor(states(more, t.Text.Primary, t.Text.Secondary, t.Text.Tertiary))
	more.Children(func() {
		ui.Icon(c, moreSVG).FontSize(16)
	})
	// The anchor toggles the menu: MenuFlyout draws the panel, and the item
	// that opens it owns the flag.
	if more.Clicked() {
		*moreOpen = !*moreOpen
	}
	entries := make([]MenuItem, 0, len(rest))
	for i := range rest {
		n := first + i
		item := MenuItem{Label: rest[i].Label, Disabled: rest[i].Disabled, Children: rest[i].Menu}
		if n < len(over.Menus) {
			item.Children = over.Menus[n]
			over.MenuOpen[n] = false
		}
		// A chosen item shows its check, and choosing one chooses its page.
		if selected != nil {
			chosen := *selected == n
			item.Checked = &chosen
			idx := n
			item.Action = func() { *selected = idx }
		}
		entries = append(entries, item)
	}
	MenuFlyout(c, more, moreOpen, 180, entries)
}

var moreSVG = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" viewBox="0 0 16 16"><circle cx="3" cy="8" r="1.4" fill="currentColor"/><circle cx="8" cy="8" r="1.4" fill="currentColor"/><circle cx="13" cy="8" r="1.4" fill="currentColor"/></svg>`))

// TopNavHeader adds the header Fluent puts before a top navigation's items:
// a 40 DIP box whose content sits 12 DIPs in from its start, in the strong
// body style.
func TopNavHeader(c *ui.Context, label string) ui.Element {
	box := ui.Box(c).Height(TopNavItemHeight).PaddingX(topNavItemInset).
		Justify(ui.Center).AlignItems(ui.Start)
	box.Children(func() { BodyStrong(ui.Text(c, label)).SingleLine() })
	return box
}
