package components

import "github.com/egoist/mygo/ui"

// TabViewHeight is the height of a tab of Fluent's tab view.
const TabViewHeight float32 = 32

// tabScrollButtonWidth and tabScrollButtonHeight are the room one of the
// row's carets takes, and tabScrollGap the space it keeps from the band of
// tabs it moves.
//
// TabView.kt's TabScrollActionButton is TabButtonSize, 32 by 24 DIPs
// (TabView.kt:937), a minWidth of 32 and a minHeight of 24 under
// heightIn(TabViewHeight) (733) and the icon-only Button's 32 DIP minimum
// (Button.kt:716, buttonMinHeight at 1038): a 32 DIP square in the row.
const (
	tabScrollButtonWidth  float32 = 32
	tabScrollButtonHeight float32 = 32
	tabScrollGap          float32 = 4
	// tabCornerTop rounds a tab's head, Fluent's overlay corner, where the
	// control corner rounds the chosen tab's foot.
	tabCornerTop float32 = 8
	// tabCloseSize is the square TabViewDefaults.TabCloseButton takes, and
	// tabCloseInset the start padding it keeps off its tab's text.
	tabCloseSize  float32 = 32
	tabCloseInset float32 = 4
)

// TabViewItem is one tab of a tab view.
type TabViewItem struct {
	Title    string
	Trailing func()
	Disabled bool
	Icon     *ui.SVG
	Content  func()
	OnClose  func()
}

// TabView creates Fluent's tab view: a 32 DIP row of tabs over a 1 DIP
// card rule, the chosen one filled in the solid tertiary background and
// bold, and the content of the chosen tab below them.
func TabView(c *ui.Context, selected *int, items []TabViewItem) ui.Element {
	return tabView(c, selected, items, nil)
}

// TabViewScrolling creates a tab view whose row of tabs scrolls sideways
// while scroll says how far, with the carets Fluent shows at the row's ends
// when the tabs run past it: each moves a third of the row's width, as
// TabView's animateScrollBy moves by viewportSize.width / 3.
func TabViewScrolling(c *ui.Context, selected *int, items []TabViewItem, scroll *ui.ScrollState) ui.Element {
	return tabView(c, selected, items, scroll)
}

func tabView(c *ui.Context, selected *int, items []TabViewItem, scroll *ui.ScrollState) ui.Element {
	return TabViewWithOptions(c, selected, items, TabViewOptions{Scroll: scroll})
}

type TabViewOptions struct {
	Scroll         *ui.ScrollState
	Header, Footer func()
	RowOnly        bool
}

func TabViewWithOptions(c *ui.Context, selected *int, items []TabViewItem, o TabViewOptions) ui.Element {
	scroll := o.Scroll
	t := TokensOf(c)
	col := ui.Column(c)
	if len(items) == 0 {
		// No tabs, no row and no body: a body under nothing would show a
		// framed box for content that no tab can reach.
		return col
	}
	idx := *selected
	if idx < 0 || idx >= len(items) {
		idx = 0
	}
	col.Children(func() {
		// TabRow reserves an 8 DIP box at either end for its header and footer
		// slots and the row inside keeps 4 DIPs of content padding, so the first
		// tab starts 12 DIPs into the row (TabView.kt:124, 157-159, 176).
		head := ui.Row(c).Height(TabViewHeight).PaddingX(8).AlignItems(ui.End)
		// TabRow draws a 1 DIP card rule along the row's bottom edge, broken
		// under the chosen tab: drawTabRowBorder stops at its start and
		// starts again 2 * cornerRadius past its end, the room its rounded
		// foot needs. The chosen tab's box comes of the frame before.
		var chosenX, chosenW float32
		head.Draw(func(p *ui.Painter, r ui.Rect) {
			seg := func(x0, x1 float32) {
				if x1 <= x0 {
					return
				}
				p.Fill(ui.Rect{X: x0, Y: r.Y + r.H - 1, W: x1 - x0, H: 1}, t.Stroke.Card, 0)
			}
			if chosenW <= 0 {
				seg(r.X, r.X+r.W)
				return
			}
			seg(r.X, chosenX)
			seg(chosenX+chosenW+2*ControlRadius, r.X+r.W)
		})
		// TabView wraps its LazyRow in two carets, each under an
		// AnimatedVisibility(displayScrollController) that shows it while the
		// tabs run past the row (TabView.kt:164, 184). They sit beside the
		// band, so each is built inside the row it belongs to, in order, and
		// built every frame: the box is what carries its share of the row in
		// and out again.
		scrolls := scroll != nil && scroll.MaxX > 0
		head.Children(func() {
			if o.Header != nil {
				o.Header()
			}
			if scroll != nil {
				// The tabs move a third of the row at a time. X is set rather
				// than glided: a glide is kept by the container it was asked
				// of, and the band is a new element on the next frame, so a
				// glide would restart from where it stands each time.
				back := scroll
				tabScrollCaret(c, t, chevronLeftSVG, true, scrolls && scroll.X > 0, func() {
					back.X = max(0, back.X-back.MaxX/3)
				})
			}
			// The tabs keep 4 DIPs of content padding at either end of the
			// row (TabView.kt:176), inside the band where it scrolls with them.
			padded := func() {
				pad := ui.Row(c).PaddingX(tabScrollGap).AlignItems(ui.End)
				pad.Children(func() { tabViewTabs(c, t, idx, items, selected, &chosenX, &chosenW) })
			}
			if scroll == nil {
				tabs := ui.Row(c).Grow(1).AlignItems(ui.End)
				tabs.Children(padded)
			} else {
				// The band takes the row's width and scrolls its tabs across
				// it. It is not told to align its content to the row's foot,
				// which would size it to what it holds rather than to the
				// room it has, and leave it with nowhere to scroll.
				band := ui.ScrollHorizontal(c).TrackScroll(scroll).Height(TabViewHeight).Grow(1)
				band.ScrollbarAxes(false, false)
				band.Children(func() {
					tabs := ui.Row(c).AlignItems(ui.End)
					tabs.Children(padded)
				})
			}
			if scroll != nil {
				fwd := scroll
				tabScrollCaret(c, t, chevronRightSVG, false, scrolls && scroll.X < scroll.MaxX, func() {
					fwd.X = min(fwd.MaxX, fwd.X+fwd.MaxX/3)
				})
			}
			if o.Footer != nil {
				o.Footer()
			}
		})
		if o.RowOnly {
			return
		}
		body := ui.Box(c.Key(idx)).Grow(1).Padding(16).Radius(0, 8, 8, 8).
			Background(t.Background.LayerAlt).Border(1, t.Stroke.Card)
		body.Children(func() {
			if items[idx].Content != nil {
				items[idx].Content()
			}
		})
	})
	return col
}

// tabViewTabs builds the row's tabs, as TabRow lays them out: 8 DIPs before
// a tab's content and 4 after, an icon 8 from its title, and the chosen tab
// filled and bold.
func tabViewTabs(c *ui.Context, t *Tokens, idx int, items []TabViewItem, selected *int, chosenX, chosenW *float32) {
	for i, it := range items {
		n, it := i, it
		sel := n == idx
		tab := ui.ButtonBase(c).Disabled(it.Disabled).Height(TabViewHeight).
			PaddingLeft(8).PaddingRight(4).Gap(8).AlignItems(ui.Center).
			FocusRing(false)
		if sel {
			// TabViewSelectedShape rounds the chosen tab's foot to the
			// control corner, under an overlay corner at its head.
			tab.Radius(tabCornerTop, tabCornerTop, ControlRadius, ControlRadius)
		} else {
			// An unchosen tab fills in RoundedCornerShape(topStart,
			// topEnd): its foot stays square.
			tab.Radius(tabCornerTop, tabCornerTop, 0, 0)
		}
		fill, fg := ui.Color{}, t.Text.Secondary
		switch {
		case sel:
			// TabViewDefaults.selectedItemColors fills the chosen tab with
			// background.solid.tertiary, not the layer's raised fill.
			fill, fg = t.Background.SolidTertiary, t.Text.Primary
		case tab.Pressed():
			// defaultItemColors presses an unselected tab into the layer's
			// default fill, the room between its head and its foot.
			fill, fg = t.Background.LayerMica, t.Text.Tertiary
		case tab.Hovered():
			fill, fg = t.Background.LayerMicaSecondary, t.Text.Secondary
		}
		// The fill and the text move over QuickDuration, as a tab's colors do
		// in TabView.
		tab.Background(tab.AnimateColor("fill", fill, quickAnim)).
			TextColor(tab.AnimateColor("content", fg, quickAnim))
		if sel {
			tab.Border(1, t.Stroke.Card)
		}
		tab.Children(func() {
			if it.Icon != nil {
				ui.Icon(c, it.Icon).FontSize(16)
			}
			txt := Body(ui.Text(c, it.Title)).SingleLine()
			if sel {
				BodyStrong(txt)
			}
			if it.Trailing != nil {
				it.Trailing()
			}
			if it.OnClose != nil {
				// TabViewDefaults.TabCloseButton is a subtle icon button, 32
				// DIPs a side with a 16 DIP close glyph, under 4 DIPs of its
				// own start padding. Its content keeps the button's own
				// primary color rather than its tab's.
				x := ui.ButtonBase(c).Size(tabCloseSize, tabCloseSize).
					Margin(0, 0, 0, tabCloseInset).Radius(ControlRadius).
					Justify(ui.Center).AlignItems(ui.Center)
				x.Background(states(x, t.Subtle.Transparent, t.Subtle.Secondary, t.Subtle.Tertiary))
				x.TextColor(contentStates(x, t.Text.Primary, t.Text.Primary, t.Text.Secondary))
				x.Children(func() { ui.Icon(c, dismissSVG).FontSize(16) })
				x.Label("Close").OnClick(it.OnClose)
			}
		})
		if sel {
			// The rule's break is placed by the box the chosen tab took.
			*chosenX, *chosenW = tab.Bounds().X, tab.Bounds().W
		}
		// An unselected tab ends in a 1 by 16 DIP rule, which a hovered one
		// hides as Fluent does.
		divider := !sel && !tab.Hovered() && !tab.Pressed()
		fv := tab.FocusVisible()
		tab.DrawOver(func(p *ui.Painter, r ui.Rect) {
			if divider {
				p.Fill(ui.Rect{X: float32(int(r.X+r.W)) - 1, Y: r.Y + (r.H-16)/2, W: 1, H: 16}, t.Stroke.Divider, 0)
			}
			if fv {
				focusRing(p, t, r, 8)
			}
		})
		if !sel {
			tab.OnClick(func() { *selected = n })
		}
	}
}

// tabCaretAnim is how a scroll caret shows and hides. TabView names no enter
// or exit where it wraps each caret in AnimatedVisibility (TabView.kt:164,
// 184), so both are Compose's defaults: fadeIn() + expandIn() arriving and
// shrinkOut() + fadeOut() leaving, each a spring of stiffness 400 and damping
// ratio 1, Spring.StiffnessMediumLow and Spring.DampingRatioNoBouncy (Compose
// 默认，非本仓行号). A spring is critical at dampingRatio 1, and MyGo takes
// the damping coefficient rather than the ratio: 2*sqrt(k*m)*1 = 40 at
// stiffness 400, as a check box's tick does (checkbox.go:105).
var tabCaretAnim = softSpring

// tabScrollCaret draws one of the carets a scrolling tab row shows at its
// ends — a 32 DIP square, its chevron 12 DIPs, kept 4 DIPs from the band it
// moves (TabView.kt:937, 170, 190) — and carries the row's own share of it in
// and out as the row gains and loses the room to scroll that way.
//
// A caret takes no room at all while its side cannot scroll: the square and
// its 4 DIPs are the 36 the band beside it takes instead, so a row that fits
// paints exactly the row it did before the carets could arrive. Compose keeps
// the content composed while the caret shows or its transition runs, so the
// label and the press appear with the frame the side becomes scrollable and
// go with the frames it stops being.
func tabScrollCaret(c *ui.Context, t *Tokens, glyph *ui.SVG, left, show bool, action func()) {
	b := ui.ButtonBase(c).Size(tabScrollButtonWidth, tabScrollButtonHeight).
		Radius(ControlRadius).Justify(ui.Center).AlignItems(ui.Center).
		DimDisabled(false)
	// The value the frame sets is where the caret stands between the two
	// states the row's scroll gives it: 1 for the 36 DIPs of a caret the row
	// can scroll toward, 0 for none. The element is built either way, so a
	// caret that arrives has the 0 to start from: AnimatedVisibility's enter
	// begins where the last frame left it, and only the first frame of a view
	// that already overflows starts it whole, as a transition first composed
	// at its target does.
	to := float32(0)
	if show {
		to = 1
	}
	r := b.AnimateTo("tabcaret", to, tabCaretAnim)
	// AnimatedVisibility sizes the whole content — the 32 DIP square and the
	// 4 DIPs it keeps from the band (TabView.kt:170, 190) — and the padding
	// inside it holds its 4 DIPs until the content is narrower than them.
	span := (tabScrollButtonWidth + tabScrollGap) * r
	gap := min(tabScrollGap, span)
	if left {
		b.Margin(0, gap, 0, 0)
	} else {
		b.Margin(0, 0, 0, gap)
	}
	if r < 1 {
		// expandIn clips the square to the width it grows to, and fadeIn
		// fades it with the same spring: at 0 the caret paints nothing.
		b.Width(max(0, span-gap)).Clip().Opacity(r)
	}
	if show || r > 0 {
		b.Children(func() { ui.Icon(c, glyph).FontSize(12) })
		b.Label("Scroll the tabs").OnClick(action)
	} else {
		// A caret the row does not show takes no pointer, no focus and no
		// reading, though its box stays for the next frame's value.
		b.IgnoreInput(true)
	}
	b.Background(states(b, ui.Color{}, t.Subtle.Secondary, t.Subtle.Tertiary))
	b.TextColor(t.Text.Secondary)
}
