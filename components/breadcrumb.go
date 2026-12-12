package components

import "github.com/egoist/mygo/ui"

// The metrics of Fluent's breadcrumb bar, in MyGo's DIPs.
const (
	// BreadcrumbChevron is the size of the chevron between two items.
	BreadcrumbChevron float32 = 12
	// BreadcrumbChevronGap is the room the chevron keeps on either side.
	BreadcrumbChevronGap float32 = 4
	// breadcrumbChevronRoom is what a chevron takes across the bar: its 12
	// DIP Small glyph (BreadcrumbBar.kt:301) and 4 DIPs either side
	// (BreadcrumbBar.kt:430-433).
	breadcrumbChevronRoom = BreadcrumbChevron + 2*BreadcrumbChevronGap
	// breadcrumbOverflowRoom is what the overflow tag takes: the 12 DIP
	// More glyph the tag shows (BreadcrumbBar.kt:225-229) and the chevron
	// that follows it, which OverflowTag leaves visible by default
	// (BreadcrumbBar.kt:212-233).
	breadcrumbOverflowRoom = BreadcrumbChevron + breadcrumbChevronRoom
)

// BreadcrumbItem is one segment of a breadcrumb bar: its label and whether it
// is disabled or inactive, as BreadcrumbBarItem takes them
// (BreadcrumbBar.kt:282-314).
type BreadcrumbItem struct {
	// Label is the text the segment shows.
	Label string
	// Disabled makes the segment take no click and wear text.disabled, as
	// BreadcrumbBarItem's disabled state does (BreadcrumbBar.kt:398-422).
	Disabled bool
	// Inactive shows the segment in its inactive scheme, as
	// BreadcrumbBarItem's inactive flag does (BreadcrumbBar.kt:284-289).
	Inactive bool
}

// BreadcrumbBar creates a bar of the path to a page, choosing the index of
// the item clicked into *chosen, as Fluent's breadcrumb bar. An item is its
// own label in the body style, in the primary text color, which the pointer
// moves to the secondary one and a press to the tertiary: Fluent fills
// nothing behind it. A 12 DIP chevron follows each item but the last, 4
// DIPs either side of it, in the secondary text color.
//
// The chevron is the item's sibling, as BasicBreadcrumbBarItem puts it
// outside the clickable box: clicking it chooses nothing. The last item is
// the current page and takes no click, and the bar shows every item however
// narrow it is: BreadcrumbBarOf carries the states and the room an overflow
// needs.
func BreadcrumbBar(c *ui.Context, items []string, chosen *int) ui.Element {
	segments := make([]BreadcrumbItem, len(items))
	for i, it := range items {
		segments[i] = BreadcrumbItem{Label: it}
	}
	return breadcrumbBar(c, segments, chosen, nil)
}

// BreadcrumbBarOf creates a breadcrumb bar of segments of their own states,
// as BreadcrumbBarItem's enabled and inactive flags give them. A disabled
// segment takes no click and wears text.disabled, and its chevron does too;
// an inactive one shows the inactive scheme but still answers the pointer.
//
// overflowOpen keeps whether the menu of the segments that did not fit is
// open. When it is not nil and the bar's last frame was too narrow for every
// segment, the leading ones fold into a More tag that opens them in a flyout,
// as Fluent's OverflowRow does with OverflowPosition.Start. A nil
// overflowOpen shows every segment, since there would be nowhere for the menu
// to stay open between frames; the first frame, whose width is not known yet,
// also shows them all.
func BreadcrumbBarOf(c *ui.Context, items []BreadcrumbItem, chosen *int, overflowOpen *bool) ui.Element {
	return breadcrumbBar(c, items, chosen, overflowOpen)
}

func breadcrumbBar(c *ui.Context, items []BreadcrumbItem, chosen *int, overflowOpen *bool) ui.Element {
	return renderBreadcrumb(c, items, chosen, overflowOpen, false)
}

// LargeBreadcrumbBar uses title typography, including when measuring overflow.
func LargeBreadcrumbBar(c *ui.Context, items []BreadcrumbItem, chosen *int, overflowOpen *bool) ui.Element {
	return renderBreadcrumb(c, items, chosen, overflowOpen, true)
}
func renderBreadcrumb(c *ui.Context, items []BreadcrumbItem, chosen *int, overflowOpen *bool, large bool) ui.Element {
	t := TokensOf(c)
	row := ui.Row(c).AlignItems(ui.Center)
	// How much the bar may show comes of the room it had last frame, as
	// Fluent's OverflowRow measures as it lays out and a build cannot: an
	// unknown width, on the first frame, shows every segment.
	first := 0
	if overflowOpen != nil {
		first = breadcrumbFold(row, items, row.Bounds().W, large)
	}
	row.Children(func() {
		if first > 0 {
			breadcrumbOverflowTag(c, t, items[:first], chosen, overflowOpen)
		}
		for i := first; i < len(items); i++ {
			breadcrumbSegment(c, t, items, i, chosen, large)
		}
	})
	return row
}

// breadcrumbSegment creates one segment of the bar: a clickable box around its
// label and, for every segment but the last, the chevron beside it, which is
// its sibling and so chooses nothing (BreadcrumbBar.kt:400-437).
func breadcrumbSegment(c *ui.Context, t *Tokens, items []BreadcrumbItem, i int, chosen *int, large bool) {
	it := items[i]
	last := i == len(items)-1
	item := ui.Row(c).AlignItems(ui.Center)
	item.Children(func() {
		link := ui.ButtonBase(c).DimDisabled(false)
		link.Disabled(it.Disabled)
		// An active segment takes breadcrumbItemColors' three colors
		// (BreadcrumbBar.kt:91-96); an inactive one the inactive scheme's
		// (BreadcrumbBar.kt:164-175), and a disabled one text.disabled
		// whatever the pointer does.
		var fg ui.Color
		switch {
		case it.Disabled:
			fg = link.AnimateColor("content", states(link,
				t.Text.Disabled, t.Text.Disabled, t.Text.Disabled), quickAnim)
		case it.Inactive:
			fg = link.AnimateColor("content", states(link,
				t.Text.Secondary, t.Text.Primary, t.Text.Tertiary), quickAnim)
		default:
			fg = link.AnimateColor("content", states(link,
				t.Text.Primary, t.Text.Secondary, t.Text.Tertiary), quickAnim)
		}
		link.TextColor(fg)
		link.Children(func() {
			text := ui.Text(c, it.Label).SingleLine()
			if large {
				Title(text)
			} else {
				Body(text)
			}
		})
		// A disabled segment takes no click, and neither does the last,
		// which is the page the bar leads to. An inactive one still does:
		// BreadcrumbBarItem changes only its color scheme.
		if !last && !it.Disabled && chosen != nil {
			idx := i
			link.OnClick(func() { *chosen = idx })
		}
		if !last {
			// The chevron keeps overflowTagColors' default, text.secondary
			// (BreadcrumbBar.kt:186-195), and takes its disabled color when
			// its segment is disabled (BreadcrumbBar.kt:419-423).
			chevron := ui.Icon(c, chevronRightSVG).FontSize(BreadcrumbChevron).
				TextColor(t.Text.Secondary).PaddingX(BreadcrumbChevronGap)
			if it.Disabled {
				chevron.TextColor(t.Text.Disabled)
			}
		}
	})
}

type breadcrumbMeasure struct {
	label string
	large bool
	width float32
}

// breadcrumbFold returns how many leading segments fold into the overflow tag
// in room. It follows OverflowRow's measureItemsEllipseStart: every segment
// that does not fit folds from the start, with room kept for the tag, and
// nothing folds when they all fit (OverflowRow.kt:359-400). Room that is not
// known yet, which is zero before the first frame, folds nothing.
func breadcrumbFold(row ui.Element, items []BreadcrumbItem, room float32, large bool) int {
	if room <= 0 || len(items) == 0 {
		return 0
	}
	cache := ui.Local(row, "measure", func() []breadcrumbMeasure { return nil })
	if len(*cache) != len(items) {
		*cache = make([]breadcrumbMeasure, len(items))
	}
	font := ui.Font{Size: BodySize, LineHeight: BodyLineHeight / BodySize}
	if large {
		font = ui.Font{Size: TitleSize, Weight: 600, LineHeight: TitleLineHeight / TitleSize}
	}
	rest := float32(0)
	for i, it := range items {
		m := &(*cache)[i]
		if m.label != it.Label || m.large != large {
			m.label, m.large = it.Label, large
			m.width, _ = ui.ShapeText(it.Label, font, 0).Size()
		}
		rest += m.width
		// Every segment but the last carries the chevron that follows it.
		if i < len(items)-1 {
			rest += breadcrumbChevronRoom
		}
	}
	if rest <= room {
		return 0
	}
	first := 0
	// Fold from the start until what is left and the tag fit; when even
	// that will not, the tag stands alone, as OverflowRow keeps it.
	for first < len(items) && rest+breadcrumbOverflowRoom > room {
		rest -= (*cache)[first].width + breadcrumbChevronRoom
		first++
	}
	return first
}

// breadcrumbOverflowTag creates the tag that folds the leading hidden
// segments, as BreadcrumbBarDefaults.OverflowTag does: the More glyph in
// overflowTagColors' default and a chevron after it
// (BreadcrumbBar.kt:212-233, 186-195). A press on it opens the hidden
// segments in a menu below it, as OverflowFlyoutContainer does.
func breadcrumbOverflowTag(c *ui.Context, t *Tokens, hidden []BreadcrumbItem, chosen *int, open *bool) {
	tag := ui.Row(c).AlignItems(ui.Center)
	tag.Children(func() {
		more := ui.ButtonBase(c).AlignItems(ui.Center).DimDisabled(false).Label("More")
		// The glyph takes the same animated color as the button it fills.
		fg := more.AnimateColor("content",
			states(more, t.Text.Secondary, t.Text.Primary, t.Text.Tertiary), quickAnim)
		more.TextColor(fg)
		more.Children(func() {
			ui.Icon(c, moreSVG).FontSize(BreadcrumbChevron).TextColor(fg)
		})
		// The anchor toggles the menu: MenuFlyout draws the panel, and the
		// tag that opens it owns the flag.
		if more.Clicked() {
			*open = !*open
		}
		ui.Icon(c, chevronRightSVG).FontSize(BreadcrumbChevron).
			TextColor(t.Text.Secondary).PaddingX(BreadcrumbChevronGap)
	})
	if !*open {
		return
	}
	entries := make([]MenuItem, len(hidden))
	width := float32(0)
	for i, it := range hidden {
		idx := i
		entry := MenuItem{Label: it.Label, Disabled: it.Disabled}
		// Choosing a folded segment leads to it and closes the menu; a
		// disabled one stays inert, as OverflowBreadcrumbBarItem's own
		// enabled flag does.
		if !it.Disabled {
			entry.Action = func() {
				if chosen != nil {
					*chosen = idx
				}
				*open = false
			}
		}
		entries[i] = entry
		if w := breadcrumbTextWidth(it.Label); w > width {
			width = w
		}
	}
	// MenuFlyout names its least width: the widest row, whose label keeps 12
	// DIPs from either edge (MenuList pads its rows by 12).
	MenuFlyout(c, tag, open, width+2*ControlPaddingX, entries)
}

// breadcrumbTextWidth is how wide a segment's label is drawn, in the body
// style a breadcrumb item takes (BreadcrumbBar.kt:299-301).
func breadcrumbTextWidth(label string) float32 {
	font := ui.Font{Size: BodySize, LineHeight: BodyLineHeight / BodySize}
	w, _ := ui.ShapeText(label, font, 0).Size()
	return w
}
