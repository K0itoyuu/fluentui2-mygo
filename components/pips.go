package components

import (
	"github.com/egoist/mygo/ui"
)

// The metrics of Fluent's pips, in MyGo's DIPs.
const (
	// PipsPagerHeight is the height of the pager's row, which Fluent calls
	// PipsPagerContainerHeight (PipsPager.kt:513). It is the size of a page
	// button too (PipsPager.kt:473, :509).
	PipsPagerHeight float32 = 20
	// PipsItemWidth is the room one pip takes, which Fluent calls
	// PipsItemWidth: the dot is centered in it (PipsPager.kt:514).
	PipsItemWidth float32 = 12
	// pipSize is the dot's diameter, which grows by pipSelected for the
	// chosen page and by one more while the pointer is over it.
	pipSize     float32 = 4
	pipSelected float32 = 2
	// pipsVisible is Fluent's visibleCount, the pages a pager shows pips for
	// at once (PipsPager.kt:80, :173): it is that many 12 DIP slots wide, and
	// the window follows the chosen page.
	pipsVisible = 5
	// pipsPagePressedScale is how far a page button's caret shrinks while
	// the button is pressed, as Fluent scales it to 7/8 over ShortDuration
	// (PipsPager.kt:487-494).
	pipsPagePressedScale float32 = 7.0 / 8.0
)

// pipsScrollAnim slides the window as Fluent's scroll does: 500 ms on
// FastInvoke, the curve a flip view's pages turn on.
var pipsScrollAnim = longAnim

// PageButtonVisibility is when a pips pager shows the page buttons at its
// ends, as Fluent's PageButtonVisibleStrategy (PipsPager.kt:442-457): always,
// while the pointer is over the pager, or never.
type PageButtonVisibility int

const (
	// PageButtonsNever shows no page buttons, which is Fluent's default
	// strategy for both pagers (PipsPager.kt:82, :126, :175, :216) and what
	// PipsPager and PipsPagerDisabled keep.
	PageButtonsNever PageButtonVisibility = iota
	// PageButtonsAlways shows both page buttons (PipsPager.kt:446-448).
	PageButtonsAlways
	// PageButtonsOnHover shows them while the pointer is over the pager,
	// which is Fluent's VisibleOnHovered (PipsPager.kt:449-453): the row and
	// the buttons share one interaction source (PipsPager.kt:292-300,
	// :323-327), so resting on either shows them.
	PageButtonsOnHover
)

// PipsPager creates the row of pips Fluent shows for a set of pages,
// choosing the page clicked into *selected. A pip is a dot 4 DIPs across in
// a 12 DIP slot, 5 while hovered and 3 while pressed, and 2 across wider
// while it is the chosen page, as PipsPagerDefaults sizes them; the chosen
// pip differs only in size. The row is five slots wide, Fluent's
// visibleCount of five, and slides to keep the chosen pip centred. It shows
// no page buttons, Fluent's default strategy (PipsPager.kt:82).
func PipsPager(c *ui.Context, pages int, selected *int) ui.Element {
	return pipsPager(c, pages, selected, true, PageButtonsNever)
}

// PipsPagerDisabled creates a pips pager that takes no clicks, as Fluent's
// enabled = false: the dots take the strong control color's disabled one.
// Like PipsPager it shows no page buttons (PipsPager.kt:82).
func PipsPagerDisabled(c *ui.Context, pages int, selected *int) ui.Element {
	return pipsPager(c, pages, selected, false, PageButtonsNever)
}

// PipsPagerButtons creates a pips pager with Fluent's page buttons: a 20 by
// 20 DIP box at either end of the row (PipsPager.kt:292-331), holding the 8
// DIP caret of FontIconSolid8 that turns the page it leads to. show says
// when they are drawn, as Fluent's PageButtonVisibleStrategy does
// (PipsPager.kt:442-457). A button at an end of the pages is disabled and
// takes the strong control color's disabled one, as Fluent disables it
// (PipsPager.kt:298, :325); a hidden one keeps its 20 DIPs of room, an empty
// box as Fluent lays it out (PipsPager.kt:509), so the row keeps its width.
// The caret shrinks to seven eighths while a button is pressed
// (PipsPager.kt:487-494).
func PipsPagerButtons(c *ui.Context, pages int, selected *int, show PageButtonVisibility) ui.Element {
	return pipsPager(c, pages, selected, true, show)
}

func pipsPager(c *ui.Context, pages int, selected *int, enabled bool, show PageButtonVisibility) ui.Element {
	return PipsPagerWithOptions(c, pages, selected, PagerOptions{Disabled: !enabled, Buttons: show})
}

// PagerOptions controls the sliding window of page indicators. Zero shows five pips.
type PagerOptions struct {
	Vertical, Disabled bool
	VisibleCount       int
	Buttons            PageButtonVisibility
}

func VerticalPipsPager(c *ui.Context, pages int, selected *int) ui.Element {
	return PipsPagerWithOptions(c, pages, selected, PagerOptions{Vertical: true})
}

func pagerAxis(c *ui.Context, vertical bool) ui.Element {
	if vertical {
		return ui.Column(c)
	}
	return ui.Row(c)
}
func pagerSize(e ui.Element, vertical bool, length, width float32) ui.Element {
	if vertical {
		return e.Size(width, length)
	}
	return e.Size(length, width)
}

func PipsPagerWithOptions(c *ui.Context, pages int, selected *int, o PagerOptions) ui.Element {
	enabled, show := !o.Disabled, o.Buttons
	limit := o.VisibleCount
	if limit <= 0 {
		limit = pipsVisible
	}
	pages = max(0, pages)
	t := TokensOf(c)
	visible := min(pages, limit)
	// That window slides to keep the chosen pip centered, stopping at the
	// ends (PipsPager.kt:245, :332-344). A slot is 12 DIPs wide and the
	// viewport holds whole slots, so the window's resting place always
	// shows whole pips: it starts this many pages before the chosen one,
	// clamped to the ends, and slides there from where it last rested.
	start := 0
	if pages > visible {
		start = *selected - visible/2
		if start > pages-visible {
			start = pages - visible
		}
		if start < 0 {
			start = 0
		}
	}
	// Without page buttons the pager is the window alone, as it has always
	// been. With them it is Fluent's row: a 20 DIP button either side of
	// the window, all as high as the row (PipsPager.kt:292-331).
	if show == PageButtonsNever {
		return pipsWindow(c, t, pages, visible, start, selected, enabled, o.Vertical)
	}
	row := pagerSize(pagerAxis(c, o.Vertical), o.Vertical, PipsItemWidth*float32(visible)+2*PipsPagerHeight, PipsPagerHeight)
	before := *selected
	if !enabled {
		// The row is what is disabled, so it is the row that must keep its
		// opacity: the pips and buttons say they are unavailable in their
		// own colors.
		row.Disabled(true).DimDisabled(false)
	}
	row.Children(func() {
		// A button turns to the page beside the chosen one, and is disabled
		// at the end of the pages, as Fluent disables it: enabled &&
		// selectedIndex > 0 for the left one and < count - 1 for the right
		// (PipsPager.kt:298, :325).
		pipsPageButton(c, t, row, show, o.Vertical, false, enabled && *selected > 0, func() {
			pipsChoose(selected, *selected-1, pages)
		})
		pipsWindow(c, t, pages, visible, start, selected, enabled, o.Vertical)
		pipsPageButton(c, t, row, show, o.Vertical, true, enabled && *selected < pages-1, func() {
			pipsChoose(selected, *selected+1, pages)
		})
	})
	if before != *selected {
		row.SetChanged()
	}
	return row
}

// pipsChoose sets *selected to page, kept between the first and the last, so
// that a button pressed as the pager loses pages cannot choose past them.
func pipsChoose(selected *int, page, pages int) {
	if pages <= 0 {
		return
	}
	if page > pages-1 {
		page = pages - 1
	}
	if page < 0 {
		page = 0
	}
	*selected = page
}

// pipsPageButton draws one of Fluent's page buttons: a 20 by 20 DIP box
// centring the 8 DIP caret FontIconSolid8 draws (PipsPager.kt:467-509,
// FontIcon.kt:227-232), which shrinks to seven eighths over 187 ms on
// FastInvoke while the button is pressed (PipsPager.kt:487-494). While the
// strategy hides it, it is the empty box Fluent lays out there instead
// (PipsPager.kt:509): it keeps the 20 DIPs, so the row does not change width
// as the buttons come and go, but it takes no click and draws nothing.
//
// row is the pager's own row: Fluent shares one interaction source between
// the row and its buttons (PipsPager.kt:292-300, :323-327), so a strategy of
// VisibleOnHovered shows them while the pointer is over any of it.
func pipsPageButton(c *ui.Context, t *Tokens, row ui.Element, show PageButtonVisibility, vertical, right, enabled bool, onClick func()) {
	shown := show == PageButtonsAlways || (show == PageButtonsOnHover && row.Hovered())
	if !shown {
		ui.Box(c).Size(PipsPagerHeight, PipsPagerHeight)
		return
	}

	// The buttons turn to the page beside the chosen one, as Fluent names
	// them (PipsPager.kt:296-300, :323-327).
	name := "Previous page"
	if right {
		name = "Next page"
	}
	btn := ui.ButtonBase(c).Size(PipsPagerHeight, PipsPagerHeight).
		DimDisabled(false).Label(name)
	// The caret takes the strong control color, the secondary text color
	// while its button is hovered or pressed, and the strong control
	// color's disabled one at the ends of the pages, as Fluent colors a
	// page button with the pager's pips scheme (PipsPager.kt:83-100,
	// PipsPagerDefaults.pipsColors).
	fg := t.ControlStrong.Default
	switch {
	case !enabled || btn.IsDisabled():
		fg = t.ControlStrong.Disabled
		btn.Disabled(true)
	case btn.Pressed(), btn.Hovered():
		fg = t.Text.Secondary
	}
	btn.TextColor(fg)
	if btn.Clicked() {
		onClick()
	}
	btn.Children(func() {
		// Fluent's carets are CaretLeft, U+EDD9 (FontIcon.kt:157), and
		// CaretRight, U+EDDA (:159), which FontIconSolid8 draws at 8 DIPs
		// (:227-232). MyGo draws Fluent's solid carets as an 8 DIP solid
		// SVG, as calendarPageButton draws FontIconSolid8's
		// (CalendarView.kt:392-397), turned a quarter to point each way.
		icon := ui.Icon(c, caretUpSVG).FontSize(8).Rotate(-90)
		if right {
			icon.Rotate(90)
		}
		if vertical {
			if right {
				icon.Rotate(180)
			} else {
				icon.Rotate(0)
			}
		}
		// The caret shrinks to seven eighths while the button is pressed and
		// grows back, as Fluent's animateFloatAsState scales it over
		// ShortDuration on FastInvoke (PipsPager.kt:487-494). Its target is
		// read every frame, at rest too, because an animation starts at the
		// first target it is given (AnimateTo): read only while pressed, the
		// caret's first pressed frame would take seven eighths as where it
		// starts and jump there with no curve.
		target := float32(1)
		if btn.Pressed() {
			target = pipsPagePressedScale
		}
		s := icon.AnimateTo("pips-page-press", target, pressScaleAnim)
		icon.Scale(s, s)
	})
}

// pipsWindow draws Fluent's window of pips: a row as high as
// PipsPagerContainerHeight and as wide as its visible slots, the strip of
// pips sliding under it to keep the chosen pip centred
// (PipsPager.kt:245-290, :332-344).
func pipsWindow(c *ui.Context, t *Tokens, pages, visible, start int, selected *int, enabled, vertical bool) ui.Element {
	row := pagerSize(pagerAxis(c, vertical), vertical, PipsItemWidth*float32(visible), PipsPagerHeight).Clip()
	if !enabled {
		// The row is what is disabled, so it is the row that must keep its
		// opacity: the dots say they are unavailable in their own color.
		row.Disabled(true).DimDisabled(false)
	}
	// Where the window rests, in DIPs: the chosen pip's 12 DIP slot sits
	// 24 DIPs into the 60 DIP viewport, so the window scrolls 24 DIPs back
	// from that slot's start (PipsPager.kt:342-344). A pager's first frame
	// is already there, as animateFloatAsState starts at its target: a
	// value animated under a new key starts where it is going, not at 0.
	scroll := row.AnimateTo("pips-scroll", float32(start)*PipsItemWidth, pipsScrollAnim)
	// A pager that lost pages mid-slide would otherwise show a slot past
	// its end: keep the strip between the first and the last window, as a
	// list clamps its scroll to its content.
	maxScroll := float32(pages-visible) * PipsItemWidth
	if maxScroll < 0 {
		maxScroll = 0
	}
	scroll = min(max(scroll, 0), maxScroll)
	// The pips slide as one strip under the viewport: the first slot it
	// shows starts where scroll is, and the strip is taken the rest of the
	// way into it. The slot past the five shows only while the strip is
	// between two places, so a pager at rest still holds five pips.
	first := int(scroll / PipsItemWidth)
	frac := scroll - float32(first)*PipsItemWidth
	last := first + visible - 1
	if frac > 0 {
		last++
	}
	if last > pages-1 {
		last = pages - 1
	}
	row.Children(func() {
		strip := pagerSize(pagerAxis(c, vertical), vertical, PipsItemWidth*float32(last-first+1), PipsPagerHeight)
		if vertical {
			strip.Translate(0, -frac)
		} else {
			strip.Translate(-frac, 0)
		}
		strip.Children(func() {
			for i := first; i <= last; i++ {
				idx := i
				sel := idx == *selected
				// The chosen pip is named for what it is, as Fluent's pager says
				// which page is shown, and assistive technology reads it as the
				// chosen one of the set.
				name := "Page"
				if sel {
					name = "Chosen page"
				}
				// The cell is keyed by the page it shows, so that its state
				// follows the pip as the window slides it from slot to slot:
				// without that the chosen pip would grow from 4 to 6 only
				// once the slide had put it in place.
				cell := pagerSize(ui.ButtonBase(c.Key(idx)), vertical, PipsItemWidth, PipsPagerHeight).
					DimDisabled(false).Label(name)
				if sel {
					cell.AccessSelected(true)
				}
				// The dot is 4 DIPs across, 5 while hovered, 3 while pressed,
				// and 2 more while it is the chosen page: Pips animates that
				// size, which it grows and shrinks over the quick duration.
				d := pipSize
				switch {
				case cell.IsDisabled():
				case cell.Pressed():
					d = 3
				case cell.Hovered():
					d = 5
				}
				if sel {
					d += pipSelected
				}
				d = cell.AnimateTo("pip", d, quickAnim)
				// A pip is the strong control fill, the secondary text color
				// while hovered or pressed and the strong fill's disabled one
				// while disabled.
				fill := t.ControlStrong.Default
				switch {
				case cell.IsDisabled():
					fill = t.ControlStrong.Disabled
				case cell.Pressed(), cell.Hovered():
					fill = t.Text.Secondary
				}
				cell.Children(func() {
					ui.Box(c).Size(d, d).Radius(d / 2).Background(fill)
				})
				if cell.Clicked() && !sel {
					*selected = idx
					row.SetChanged()
				}
			}
		})
	})
	return row
}
