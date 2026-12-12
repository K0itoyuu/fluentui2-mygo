package components

import "github.com/egoist/mygo/ui"

// NavigationPaneWidth is the width of Fluent's expanded side navigation.
const NavigationPaneWidth float32 = 320

// navigationHeaderButtonWidth is the width of NavigationDefaults'
// ExpandedButton as a navigation view lays it out: a button of 48 by 40 DIPs
// whose own 4 by 2 DIPs of padding leave it the 40 by 36 DIP fill at (4, 2)
// that shows the subtle fill and takes the pointer (NavigationView.kt:1388-1389).
const navigationHeaderButtonWidth float32 = 48

// NavItem is one destination of a navigation view.
type NavItem struct {
	// In a left NavigationView, groups disclose their children. Selected
	// indexes the leaves in depth-first order, including hidden leaves.
	Children []NavItem
	Expanded *bool
	Disabled bool
	Menu     []MenuItem
	Label    string
	Icon     *ui.SVG
	// Level insets the row's contents by 28 DIPs for each step of nesting,
	// as LocalNavigationLevel pads a SideNavItem (SideNav.kt:360). Its zero
	// value is the row's place at the start of its fill.
	Level int
}

// NavigationDisplayMode chooses the placement and initial size of the pane.
type NavigationDisplayMode int

const (
	NavigationLeft NavigationDisplayMode = iota
	NavigationLeftCompact
	NavigationLeftCollapsed
	NavigationTop
)

type NavigationViewOptions struct {
	DisplayMode NavigationDisplayMode
	Overflow    *TopNavOverflow
	AutoSuggest func()
	PaneTitle   string
	Header      string
	Items       []NavItem
	Selected    *int
	Footer      func()
	Content     func()
	// Collapsed folds the pane to the 48 DIPs of Fluent's left compact
	// navigation, where it shows the header's expand button and its
	// destinations' icons alone (NavigationView.kt:563-620, :907-928).
	// With nil, NavigationLeft stays expanded. Compact and collapsed modes
	// manage their own state and start folded.
	Collapsed *bool
}

// NavigationView creates Fluent's navigation view: a 320 DIP pane of
// destinations on the left, each a 40 DIP row holding a 36 DIP fill inset 4
// by 2, and the page of the chosen one on the right. A pane given a Collapsed
// state folds to the 48 DIPs of the left compact layout and back over
// FluentDuration.ShortDuration (NavigationView.kt:563-620, SideNav.kt:133-139).
func NavigationView(c *ui.Context, o NavigationViewOptions) ui.Element {
	t := TokensOf(c)
	if o.DisplayMode == NavigationTop {
		col := ui.Column(c).Fill()
		if o.Overflow == nil {
			o.Overflow = ui.Local(col, "overflow", func() TopNavOverflow { return TopNavOverflow{} })
		}
		col.Children(func() {
			if o.PaneTitle != "" || o.AutoSuggest != nil || o.Footer != nil {
				ui.Row(c).AlignItems(ui.Center).Children(func() {
					if o.PaneTitle != "" {
						TopNavHeader(c, o.PaneTitle)
					}
					ui.Spacer(c)
					if o.AutoSuggest != nil {
						o.AutoSuggest()
					}
					if o.Footer != nil {
						o.Footer()
					}
				})
			}
			topNav(c, o.Selected, o.Items, o.Overflow)
			navigationContent(c, t, o, false)
		})
		return col
	}
	row := ui.Row(c).Fill().AlignItems(ui.Stretch)
	if o.Collapsed == nil && o.DisplayMode != NavigationLeft {
		o.Collapsed = ui.Local(row, "collapsed", func() bool { return true })
	}
	collapsed := o.Collapsed != nil && *o.Collapsed
	overlay := o.DisplayMode == NavigationLeftCollapsed
	width := NavigationPaneWidth
	if collapsed {
		width = sideNavCollapsedWidth
		if overlay {
			width = 0
		}
	}
	// Keep the animation on the host, which survives a fully hidden drawer.
	visibleWidth := row.AnimateTo("width", width, sideNavWidthAnim)
	itemProgress := row.AnimateTo("items", b2f(!collapsed || overlay), navItemAnim(collapsed))
	// barIndex is the place in the list the pane's bar stands at, and -1
	// while nothing is chosen.
	barIndex := float32(-1)
	if o.Selected != nil {
		barIndex = float32(*o.Selected)
	}
	row.Children(func() {
		if overlay {
			navigationContent(c, t, o, true)
			if visibleWidth <= 0 && collapsed {
				return
			}
			if !collapsed {
				ui.ButtonBase(c.Key("dismiss")).Absolute().Fill().Label("Close navigation").FocusRing(false).OnClick(func() { *o.Collapsed = true })
			}
		}
		pane := ui.Column(c.Key("pane")).FillHeight().Background(t.Background.Layer).Clip()
		// The pane's width goes from its 320 DIPs to the collapsed rail's 48
		// and back over FluentDuration.ShortDuration on FastInvokeEasing, as
		// SideNav's animateDpAsState takes it (SideNav.kt:133-139,
		// FluentDuration.kt:5, FluentEasing.kt:12), and LeftCompactLayout
		// leaves its content the 48 DIPs the folded rail takes
		// (NavigationView.kt:605). The target is named on every frame: an
		// animated value is its target on the frame it is first built and
		// keeps the width it has on the frame a change lands on, so it must
		// be named each build rather than only the one that changes it.
		pane.Width(visibleWidth).Shrink(0)
		if overlay {
			pane.Absolute().Left(0).Top(0).Background(t.Background.AcrylicFallback).IgnoreInput(collapsed).AccessHidden(collapsed)
		}
		folded := !overlay && collapsed
		labelAlpha := float32(1)
		if !overlay {
			labelAlpha = clampf((visibleWidth-sideNavCollapsedWidth)/(NavigationPaneWidth-sideNavCollapsedWidth), 0, 1)
		}
		// The bar's own travel: a place in the list that leaves the item
		// chosen before for the one chosen now over the same 667 ms, which
		// is how a row learns which way the choice is moving
		// (NavigationView.kt:1543-1560, :1627-1641). It is named on every
		// frame for the same reason the width is.
		barFrom := pane.AnimateTo("indicator-pos", barIndex, sideNavIndicatorAnim)
		pane.Children(func() {
			// The pane is a SideNav, whose column begins with 4 DIPs of
			// spacer above the header row (SideNav.kt:143).
			ui.Box(c).Height(4)
			// SideNavHeaderArea's left mode keeps its 40 DIP row whether or
			// not the pane has a title. The row's first child is
			// NavigationDefaults.ExpandedButton, a button of 48 by 40 DIPs, and
			// the bodyStrong title follows it from 48 DIPs in, vertically
			// centred, with a 16 DIP spacer at its end (NavigationView.kt:
			// 1374-1393, SideNav.kt:599-611, :580).
			head := ui.Row(c).Height(sideNavRowHeight).FillWidth().AlignItems(ui.Center)
			head.Children(func() {
				// NavigationDefaults.ExpandedButton is an icon-only Button in
				// subtleButtonColors whose icon is FontIconDefaults'
				// NavigationIcon (NavigationView.kt:1325-1351), the
				// GlobalNavigation glyph: three rules (FontIcon.kt:298-319).
				// Its command is the pane's own: NavigationView's default
				// expandedButton sets NavigationState.expanded to its opposite
				// (NavigationView.kt:197-199), which is *o.Collapsed here. A nil
				// Collapsed is a pane with no state to turn, so the button keeps
				// no command.
				//
				// ExpandedButton is .size(48.dp, 40.dp).padding(horizontal =
				// 4.dp, vertical = 2.dp) (NavigationView.kt:1388-1389): its
				// fill and its pointer are the 40 by 36 DIPs at (4, 2) inside
				// the 48 by 40, as an item row's 40 DIP row holds a 36 DIP fill
				// inset 4 by 2 (SideNav.kt:354-358). MyGo's padding insets a
				// box's children rather than the box's own fill, so the outer
				// box is the button's 48 by 40 and the button inside it fills
				// the 40 by 36 the padding leaves.
				slot := ui.Box(c).Size(navigationHeaderButtonWidth, sideNavRowHeight).Shrink(0).
					PaddingX(sideNavFillInsetX).PaddingY(sideNavFillInsetY)
				slot.Children(func() {
					b := ui.ButtonBase(c).Fill().Radius(ControlRadius).
						Justify(ui.Center).AlignItems(ui.Center)
					b.Background(states(b, t.Subtle.Transparent, t.Subtle.Secondary, t.Subtle.Tertiary))
					b.TextColor(contentStates(b, t.Text.Primary, t.Text.Primary, t.Text.Secondary))
					b.Children(func() {
						ui.Icon(c, openPaneSVG).FontSize(sideNavIconSize)
					})
					if o.Collapsed != nil {
						b.Label("Toggle navigation").Tooltip("Toggle navigation")
						b.OnClick(func() { *o.Collapsed = !*o.Collapsed })
					}
				})
				if o.PaneTitle != "" {
					// Collapsed, the pane shows its button alone: the title and
					// the 16 DIPs of spacer after it go, as the folded 48 DIPs
					// leave no room for a bodyStrong line beside the button
					// (NavigationView.kt:605).
					if labelAlpha > 0 {
						BodyStrong(ui.Text(c, o.PaneTitle)).SingleLine().Opacity(labelAlpha)
						ui.Box(c).Width(sideNavLabelStart)
					}
				}
			})
			if !folded && o.AutoSuggest != nil {
				o.AutoSuggest()
			}
			up := barFrom > barIndex+0.01
			if hasNavGroups(o.Items) {
				buf := ui.Local(pane, "groups", func() []navGroupRange { return nil })
				*buf, _ = indexNavGroups((*buf)[:0], o.Items, 0)
				ui.Scroll(c).Grow(1).MinHeight(0).Children(func() {
					navTree(c, t, o, o.Items, *buf, 0, 0, itemProgress, up)
				})
			} else {
				navTree(c, t, o, o.Items, nil, 0, 0, itemProgress, up)
				ui.Spacer(c)
			}
			if o.Footer != nil {
				// Footer items take SideNav's footer's rule and its 4 DIP
				// pad at the foot (SideNav.kt:199-204): NavigationView hands
				// its footer items to SideNav's footer slot.
				NavigationItemSeparator(c, false)
				o.Footer()
				ui.Box(c).Height(4)
			}
		})
		if !overlay {
			navigationContent(c, t, o, false)
		}
	})
	return row
}

func hasNavGroups(items []NavItem) bool {
	for _, item := range items {
		if len(item.Children) > 0 {
			return true
		}
	}
	return false
}

// Each preorder entry lets a folded group skip both its leaves and nested groups.
type navGroupRange struct{ end, groups int }

func indexNavGroups(index []navGroupRange, items []NavItem, leaf int) ([]navGroupRange, int) {
	for _, item := range items {
		if len(item.Children) == 0 {
			leaf++
		} else {
			pos := len(index)
			index = append(index, navGroupRange{})
			index, leaf = indexNavGroups(index, item.Children, leaf)
			index[pos] = navGroupRange{end: leaf, groups: len(index) - pos}
		}
	}
	return index, leaf
}

func navTree(c *ui.Context, t *Tokens, o NavigationViewOptions, items []NavItem, index []navGroupRange, depth, first int, alpha float32, up bool) {
	for i, item := range items {
		start := first
		item.Level += depth
		if len(item.Children) == 0 {
			first++
			sideNavRow(c.Key(i), t, item, o.Selected != nil && *o.Selected == start, alpha, up, func() {
				if o.Selected != nil {
					*o.Selected = start
				}
				if o.DisplayMode == NavigationLeftCollapsed {
					*o.Collapsed = true
				}
			})
			continue
		}
		span := index[0]
		children := index[1:span.groups]
		index = index[span.groups:]
		first = span.end
		current := o.Selected != nil && *o.Selected >= start && *o.Selected < first
		group := ui.Column(c.Key(i)).Shrink(0)
		if item.Expanded == nil {
			item.Expanded = ui.Local(group, "expanded", func() bool { return current })
		}
		folding := o.DisplayMode != NavigationLeftCollapsed && o.Collapsed != nil && *o.Collapsed
		open := *item.Expanded && !folding
		p := group.AnimateTo("children", b2f(open), navItemAnim(folding))
		group.Children(func() {
			sideNavRow(c, t, item, current && !open, alpha, up, func() {
				if o.Collapsed != nil && *o.Collapsed {
					*o.Collapsed = false
					*item.Expanded = true
				} else {
					*item.Expanded = !*item.Expanded
				}
			})
			if p <= 0 && !open {
				return
			}
			clip := ui.Column(c).Clip().IgnoreInput(!open).AccessHidden(!open).Opacity(p)
			clip.Children(func() {
				inner := ui.Column(c).Shrink(0)
				inner.Children(func() { navTree(c, t, o, item.Children, children, depth+1, start, alpha, up) })
				if p < 1 {
					clip.Height(p * inner.Bounds().H)
				}
			})
		})
	}
}

func navMenu(c *ui.Context, b ui.Element, items []MenuItem, side FlyoutPlacement) {
	open := ui.Local(b, "menu", func() bool { return false })
	if b.Clicked() {
		*open = !*open
	}
	MenuFlyoutAt(c, b, open, 180, side, items)
}
func navigationContent(c *ui.Context, t *Tokens, o NavigationViewOptions, showToggle bool) {
	page := ui.Column(c).Grow(1).Padding(24).Gap(16).
		Background(t.Background.LayerAlt).Radius(8, 0, 0, 0).Border(1, t.Stroke.Card)
	if o.DisplayMode != NavigationTop {
		page.FillHeight()
	}
	page.Children(func() {
		if showToggle {
			IconButtonOf(c, openPaneSVG, "Open navigation", Subtle).AlignSelf(ui.Start).OnClick(func() { *o.Collapsed = false })
		}
		if o.Header != "" {
			Title(ui.Text(c, o.Header))
		}
		if o.Content != nil {
			o.Content()
		}
	})
}
