package components

import "github.com/egoist/mygo/ui"

// The metrics of Fluent's side navigation, which SideNavItem lays out: a 40
// DIP row holding a 36 DIP fill inset 4 by 2, an icon 12 DIPs in and 16
// square, the labels 16 from it and 12 from the end, and a 3 by 16 DIP
// indicator at the fill's start. A level of nesting insets a row by a
// further 28 DIPs, the header's expand button is 32 DIPs square, and the
// rail is 48 wide or 320 expanded.
const (
	sideNavCollapsedWidth float32 = 48
	sideNavRowHeight      float32 = 40
	sideNavFillHeight     float32 = 36
	sideNavFillInsetX     float32 = 4
	sideNavFillInsetY     float32 = 2
	sideNavNestIndent     float32 = 28 // a level of nesting (SideNav.kt:360)
	sideNavIconStart      float32 = 12
	sideNavIconSize       float32 = 16
	sideNavLabelStart     float32 = 16
	sideNavLabelEnd       float32 = 12
	sideNavHeaderButton   float32 = 32
	sideNavBarWidth       float32 = 3
	sideNavBarHeight      float32 = 16
	// A suggestion field's box is 48 DIPs tall, with the field 16 DIPs in
	// from either side and 4 from the box's top (SideNav.kt:159-166).
	sideNavAutoSuggestHeight float32 = 48
	sideNavAutoSuggestInsetX float32 = 16
	sideNavAutoSuggestTop    float32 = 4
	// sideNavSearchLabel is what the collapsed rail's search row says
	// (SideNav.kt:181).
	sideNavSearchLabel = "Click to search"
)

// sideNavWidthAnim is the rail's width moving between its collapsed 48 DIPs
// and its expanded 320: FluentDuration.ShortDuration, 187 ms, on
// FluentEasing.FastInvokeEasing, CubicBezierEasing(0, 0, 0, 1)
// (SideNav.kt:133-139, FluentDuration.kt:5, FluentEasing.kt:12), quickEase
// (style.go:34).
var sideNavWidthAnim = ui.Animation{
	Duration: ShortDuration,
	Ease:     quickEase,
}

// Bring nested icons back to the rail before its shrinking edge reaches them.
func navItemAnim(collapsing bool) ui.Animation {
	if collapsing {
		return quickAnim
	}
	return sideNavWidthAnim
}

// SideNavOptions describe a side navigation rail, which is 48 DIPs wide while
// collapsed and 320 while expanded.
type SideNavOptions struct {
	Footer   func()
	Title    string
	Items    []NavItem
	Selected *int
	Header   *ui.SVG
	// Expanded shows the items' labels beside their icons; collapsed, the
	// labels go and each item's own label is its tooltip.
	Expanded bool
	// ExpandedWidth is how wide the rail is while expanded, 320 when zero.
	ExpandedWidth float32
	// OnToggle, when not nil, is the command of the button at the rail's
	// foot that expands it or collapses it, as Fluent's menu button.
	OnToggle func()
	// AutoSuggest, when not nil, is the field the rail keeps above its items:
	// a 48 DIP box 16 DIPs in from either side and 4 from its top while the
	// rail is expanded, and a row reading AutoSuggestLabel while it is
	// collapsed (SideNav.kt:159-182).
	AutoSuggest func()
	// AutoSuggestLabel is what the collapsed rail's search row says, "Click
	// to search" when empty (SideNav.kt:181).
	AutoSuggestLabel string
	Content          func()
}

// SideNav creates Fluent's side navigation: a rail of destinations beside the
// page, 48 DIPs wide while collapsed and 320 expanded, its rows 40 DIPs tall
// with a 36 DIP fill 4 DIPs in and 2 from the top. The chosen one is filled
// and marked with an accent bar at its start.
func SideNav(c *ui.Context, o SideNavOptions) ui.Element {
	t := TokensOf(c)
	width := o.ExpandedWidth
	if width <= 0 {
		width = NavigationPaneWidth
	}
	fullWidth := width
	if !o.Expanded {
		width = sideNavCollapsedWidth
	}
	// The rail sizes itself to its width and the page takes the rest. The row
	// is not told to grow: a growing row built inside a growing row collapses
	// the width it hands its children, which leaves the rail unpainted.
	row := ui.Row(c).Fill().AlignItems(ui.Stretch)
	row.Children(func() {
		rail := ui.Column(c).FillHeight().
			Background(t.Background.Layer)
		// The rail's width goes from 48 DIPs to 320 and back over
		// FluentDuration.ShortDuration on FluentEasing.FastInvokeEasing, as
		// SideNav's animateDpAsState does with its target's width
		// (SideNav.kt:133-139, FluentDuration.kt:5, FluentEasing.kt:12).
		// AnimateTo's value is the width this frame lays out: it is the
		// target on the frame the rail is first built, and the width the
		// rail had on the frame a change lands on, so the target is named
		// on every frame rather than only the one that changes it.
		current := rail.AnimateTo("width", width, sideNavWidthAnim)
		items := rail.AnimateTo("items", b2f(o.Expanded), navItemAnim(!o.Expanded))
		rail.Width(current).Clip().Shrink(0)
		progress := clampf((current-sideNavCollapsedWidth)/max(1, fullWidth-sideNavCollapsedWidth), 0, 1)
		// The bar's own travel: a place in the list that leaves the chosen
		// row for the one now chosen over the same 667 ms, which is how a
		// row learns the choice is moving up the rail
		// (NavigationView.kt:1543-1560, :1627-1641). It is named on every
		// frame for the same reason the width is.
		barIndex := float32(-1)
		if o.Selected != nil {
			barIndex = float32(*o.Selected)
		}
		barFrom := rail.AnimateTo("indicator-pos", barIndex, sideNavIndicatorAnim)
		rail.Children(func() {
			// The rail keeps 4 DIPs above its content, as SideNav's column
			// begins with a spacer (SideNav.kt:143).
			ui.Box(c).Height(4)
			if o.Header != nil {
				// Use the same 24 DIP icon center as the destination rows.
				head := ui.Row(c).Height(sideNavRowHeight).PaddingLeft((sideNavCollapsedWidth - sideNavHeaderButton) / 2).AlignItems(ui.Center)
				head.Children(func() {
					b := ui.Box(c).Size(sideNavHeaderButton, sideNavHeaderButton).Shrink(0).
						Radius(ControlRadius).Justify(ui.Center).AlignItems(ui.Center)
					b.Children(func() {
						ui.Icon(c, o.Header).FontSize(sideNavIconSize)
					})
					if o.Title != "" && progress > 0 {
						BodyStrong(ui.Text(c, o.Title)).PaddingLeft(8).SingleLine().Opacity(progress)
					}
				})
			} else if o.Title != "" && progress > 0 {
				TopNavHeader(c, o.Title).Height(progress * TopNavItemHeight).Opacity(progress).Clip()
			}
			if o.AutoSuggest != nil {
				searchHeight := sideNavRowHeight + (sideNavAutoSuggestHeight-sideNavRowHeight)*progress
				ui.Box(c).Height(searchHeight).Clip().Children(func() {
					if progress > 0 {
						// The field takes what its box leaves: the rail's width
						// less 16 DIPs a side, and 44 of its 48 DIPs
						// (SideNav.kt:159-166).
						slot := ui.Box(c).Width(fullWidth).Height(sideNavAutoSuggestHeight).Opacity(progress).IgnoreInput(!o.Expanded).
							PaddingX(sideNavAutoSuggestInsetX).PaddingTop(sideNavAutoSuggestTop)
						slot.Children(func() {
							o.AutoSuggest()
						})
					}
					if progress < 1 {
						// Collapsed, the rail shows a row that says what it would
						// open, with the search glyph (SideNav.kt:167-182).
						// Fluent expands the rail and then focuses the field; this
						// row only expands it, since the field is the caller's.
						label := o.AutoSuggestLabel
						if label == "" {
							label = sideNavSearchLabel
						}
						ui.Box(c.Key("search")).Absolute().Width(sideNavCollapsedWidth).Height(sideNavRowHeight).Opacity(1 - progress).IgnoreInput(o.Expanded).Children(func() {
							sideNavRow(c, t, NavItem{Icon: searchSVG, Label: label}, false, 0, false, func() {
								if o.OnToggle != nil {
									o.OnToggle()
								}
							})
						})
					}
				})
			}
			for i, it := range o.Items {
				n, it := i, it
				sel := o.Selected != nil && *o.Selected == n
				// A choice moving up the rail turns the bar round: it grows
				// out of the foot of the row it leaves and dies into the
				// head of the one it enters, where one moving down uses the
				// head and then the foot (NavigationView.kt:1627-1638).
				up := barFrom > barIndex+0.01
				sideNavRow(c.Key(i), t, it, sel, items, up, func() {
					if o.Selected != nil {
						*o.Selected = n
					}
				})
			}
			ui.Spacer(c)
			if o.Footer != nil {
				o.Footer()
			}
			if o.OnToggle != nil {
				// A footer is ruled off by NavigationItemSeparator and stands
				// 4 DIPs above the rail's foot, as SideNav's footer does
				// (SideNav.kt:199-204).
				NavigationItemSeparator(c, false)
				sideNavRow(c, t, NavItem{Icon: openPaneSVG, Label: "Menu"}, false,
					progress, false, o.OnToggle)
				ui.Box(c).Height(4)
			}
		})
		page := ui.Column(c).Grow(1).FillHeight().Padding(24)
		page.Children(func() {
			if o.Content != nil {
				o.Content()
			}
		})
	})
	return row
}

// sideNavRow draws one row of the rail: a 40 DIP box holding a 36 DIP fill
// that takes the subtle fills NavigationDefaults names for each state, with
// the item's 16 DIP icon 12 DIPs in and, while the rail is expanded, its
// label 16 after that and 12 from the row's end.
func sideNavRow(c *ui.Context, t *Tokens, it NavItem, sel bool, progress float32, up bool, action func()) {
	slot := ui.Box(c).Height(sideNavRowHeight).PaddingX(sideNavFillInsetX).PaddingY(sideNavFillInsetY)
	// The bar's color follows the row, so it is read inside the row's own
	// build and painted after the fill.
	bar := t.AccentFill.Default
	slot.Children(func() {
		// Nested icons return to the center of the compact rail.
		b := ui.ButtonBase(c).Disabled(it.Disabled).Height(sideNavFillHeight).Radius(ControlRadius).
			PaddingLeft(sideNavIconStart + progress*sideNavNestIndent*float32(it.Level)).
			Justify(ui.Start).AlignItems(ui.Center).DimDisabled(false)
		// The row's box fills the rail in both states and starts its content
		// after that padding, as SideNav's clickable box starts its own
		// (CenterStart, SideNav.kt:378-383): 4 DIPs of fill inset and 12 of
		// padding put a 16 DIP icon at 16 of the 48 DIP rail, centred.
		b.FillWidth()
		// NavigationDefaults.defaultSideItemColors and its selected one name
		// a fill and a content color for each state: a chosen row rests on
		// subtleFill.secondary and takes the tertiary one under the pointer,
		// a press keeping its fill and dimming its ink, while an unchosen row
		// rests on nothing, hovers on secondary and presses on tertiary
		// (NavigationView.kt:1093-1170).
		rest, hover, pressed := t.Subtle.Transparent, t.Subtle.Secondary, t.Subtle.Tertiary
		if sel {
			rest, hover, pressed = t.Subtle.Secondary, t.Subtle.Tertiary, t.Subtle.Secondary
		}
		b.Background(states(b, rest, hover, pressed))
		// The icon and the label take the row's content color, which the
		// Layer hands on as ListItem's does; the row's own icon is content,
		// not the trailing color (NavigationView.kt:1123-1125).
		b.TextColor(contentStates(b, t.Text.Primary, t.Text.Primary, t.Text.Secondary))
		b.Children(func() {
			if it.Icon != nil {
				box := ui.Box(c).Size(sideNavIconSize, sideNavIconSize).Shrink(0).
					Justify(ui.Center).AlignItems(ui.Center)
				box.Children(func() {
					ui.Icon(c, it.Icon).FontSize(sideNavIconSize)
				})
			}
			// Collapsed, the row shows its icon alone: the label is not
			// built at all, so assistive technology reads it from the row's
			// name rather than from a line that is there but unseen.
			if progress > 0 && it.Label != "" {
				Body(ui.Text(c, it.Label)).Grow(1).SingleLine().Opacity(progress).
					PaddingLeft(sideNavLabelStart).PaddingRight(sideNavLabelEnd)
				if len(it.Children) > 0 && it.Expanded != nil {
					angle := b.AnimateTo("chevron", 90*b2f(*it.Expanded), sideNavWidthAnim)
					ui.Icon(c, chevronRightSVG).FontSize(12).Rotate(angle).Opacity(progress)
					ui.Box(c).Width(14)
				}
			}
		})
		// Collapsed, a row shows its icon alone, so its label is what a
		// screen reader has, and what the pointer's tooltip says.
		b.Label(it.Label)
		if len(it.Children) > 0 && it.Expanded != nil {
			b.Expanded(*it.Expanded && progress > 0)
		}
		if progress == 0 {
			b.Tooltip(it.Label)
		}
		if len(it.Menu) > 0 {
			navMenu(c, b, it.Menu, FlyoutRight)
		} else {
			b.OnClick(action)
		}
		bar = t.AccentFill.Default
		switch {
		case b.Pressed():
			bar = t.AccentFill.Tertiary
		case b.Hovered():
			bar = t.AccentFill.Secondary
		}
	})
	// A chosen row marks its start with a 3 by 16 DIP bar, rounded at both
	// ends and 4 DIPs in, as NavigationDefaults.VerticalIndicator draws it
	// (NavigationView.kt:1275-1290, SideNav.kt:470-477). The choice moves it:
	// over FluentDuration.VeryLongDuration on PointToPointEasing it grows out
	// to the fill's half height and settles back to its 16 DIPs, and the
	// choice leaving it runs the other way and then vanishes
	// (NavigationView.kt:1543-1545, :1583-1600, :1627-1638).
	grown := float32(0)
	if sel {
		grown = 1
	}
	fraction := slot.AnimateTo("indicator-grow", grown, sideNavIndicatorAnim)
	if height, top := sideNavBarExtent(fraction, sel, up); height > 0 {
		color := slot.AnimateColor("indicator", bar, quickAnim)
		slot.DrawOver(func(p *ui.Painter, r ui.Rect) {
			p.Fill(ui.Rect{
				X: r.X + sideNavFillInsetX,
				Y: r.Y + (r.H-sideNavFillHeight)/2 + top,
				W: sideNavBarWidth,
				H: height,
			}, color, sideNavBarWidth/2)
		})
	}
}

// sideNavIndicatorAnim is the bar's move: FluentDuration.VeryLongDuration,
// 667 ms, on FluentEasing.PointToPointEasing, the cubic Bézier through
// (0.55, 0.55) and (0, 1) (FluentDuration.kt:8, FluentEasing.kt:40).
var sideNavIndicatorAnim = ui.Animation{
	Duration: VeryLongDuration,
	Ease:     ui.CubicBezier(0.55, 0.55, 0, 1),
}

// sideNavBarExtent returns the height of the bar and how far its top stands
// below the fill's top, from the fraction of its move, whether the row is
// chosen, and whether the choice is moving up the pane. Fluent measures the
// bar against the fill's 36 DIPs: the stick is 16 DIPs tall, 10 down the
// fill, and the move stretches it to extendSize, the fill's height less that
// 10, 26 DIPs, from the edge the choice leaves by (NavigationView.kt:
// 1569-1600).
func sideNavBarExtent(fraction float32, sel, up bool) (height, top float32) {
	const (
		stick   = sideNavBarHeight                                // 16 DIPs
		extend  = sideNavFillHeight - (sideNavFillHeight-stick)/2 // 26 DIPs
		padding = (sideNavFillHeight - stick) / 2                 // 10 DIPs
	)
	if sel {
		// Choosing it: no height through the first half of the move, then out
		// to extend from the fill's top, then back to the stick against the
		// fill's middle (NavigationView.kt:1583-1600, :1627-1635). A choice
		// moving up turns that round: the bar grows out of the fill's foot
		// and settles back to the stick against the middle
		// (NavigationView.kt:1629-1638).
		switch {
		case fraction > 0.75:
			height = extend + (stick-extend)*(fraction-0.75)*4
			if up {
				top = padding
			} else {
				top = extend - height
			}
		case fraction > 0.5:
			height = extend * (fraction - 0.5) * 4
			if up {
				top = sideNavFillHeight - height
			}
		}
		return height, top
	}
	// The choice leaving it: from the stick out to extend, and then from the
	// fill's foot up to nothing (NavigationView.kt:1583-1594, :1627-1633).
	// Moving up, it stretches out of the fill's head instead and dies into
	// it (:1629-1633).
	gone := 1 - fraction
	switch {
	case gone <= 0.25:
		height = stick + (extend-stick)*gone*4
		if up {
			top = extend - height
		} else {
			top = padding
		}
	case gone <= 0.5:
		height = extend * (1 - (gone-0.25)*4)
		if up {
			top = 0
		} else {
			top = sideNavFillHeight - height
		}
	}
	return height, top
}

// openPaneSVG is the glyph of the menu button that expands the rail.
var openPaneSVG = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" viewBox="0 0 16 16"><path d="M2 3.5h12M2 8h12M2 12.5h12" fill="none" stroke="currentColor" stroke-width="1.3" stroke-linecap="round"/></svg>`))
