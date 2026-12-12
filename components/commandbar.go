package components

import "github.com/egoist/mygo/ui"

// Command is one command of a Fluent command bar. A separator has an empty
// Label and no Icon.
//
// An icon only command shows no text, which leaves assistive technology with
// nothing to read: Name says what it does, and is what a screen reader speaks
// where Label is empty.
type Command struct {
	Label    string
	Icon     *ui.SVG
	Action   func()
	Toggle   *bool
	Disabled bool
	// Name names a command that shows only an icon, as "Save" does for a
	// floppy disk.
	Name string
}

// The metrics of CommandBarDefaults, in MyGo's DIPs.
const (
	// CommandBarHeight is the height of a standard command bar.
	CommandBarHeight float32 = 48
	// CommandBarLargeHeight is the height of a large command bar, which
	// stacks an icon over its label.
	CommandBarLargeHeight float32 = 64
	// CommandBarButtonHeight is the least height of a command bar button.
	CommandBarButtonHeight float32 = 36
	// CommandBarLargeButtonHeight is the least height of a large button.
	CommandBarLargeButtonHeight float32 = 52
	// CommandBarButtonWidth is the least width of a labelled button.
	CommandBarButtonWidth float32 = 64
	// CommandBarIconButtonWidth is the least width of an icon button.
	CommandBarIconButtonWidth float32 = 36
)

// CommandBar creates Fluent's command bar: a 48 DIP row of subtle buttons
// with 8 DIPs of horizontal padding, on the page rather than in a card, so
// it stays transparent until it is expanded. onOpen, when not nil, is the
// command of the overflow button at its end.
func CommandBar(c *ui.Context, commands []Command, onOpen func()) ui.Element {
	// A command bar is a row the width of what holds it, 8 DIPs in from
	// either end.
	row := ui.Row(c).Height(CommandBarHeight).FillWidth().PaddingX(8).AlignItems(ui.Center)
	row.Children(func() {
		for _, cmd := range commands {
			CommandBarButton(c, cmd, false)
		}
		if onOpen != nil {
			ui.Spacer(c)
			more := ButtonContent(c, "", Subtle, func() {
				ui.Text(c, "\u2026").FontSize(16)
			})
			more.Width(CommandBarIconButtonWidth).Height(CommandBarButtonHeight).
				Label("More commands").Tooltip("More commands")
			more.OnClick(onOpen)
		}
	})
	return row
}

// LargeCommandBar creates Fluent's large command bar: 64 DIPs tall rather
// than 48, its buttons at least 52 tall, so an icon and its label stack with
// room between them. It takes the acrylic fill while expanded, as its color
// is the acrylic one then and the transparent one otherwise.
func LargeCommandBar(c *ui.Context, expanded bool, commands []Command, onOpen func()) ui.Element {
	t := TokensOf(c)
	row := ui.Row(c).Height(CommandBarLargeHeight).FillWidth().PaddingX(8).AlignItems(ui.Center)
	// The bar's own fill is the acrylic while it is expanded and the same
	// acrylic at no alpha while it is not, and animateColorAsState moves it
	// between them over QuickDuration, 83 ms, on FastInvokeEasing
	// (CommandBar.kt:61-66, :151-154, FluentDuration.kt:4, FluentEasing.kt:12).
	fill := t.Background.Acrylic
	if !expanded {
		fill.A = 0
	}
	row.Background(row.AnimateColor("fill", fill, quickAnim))
	row.Children(func() {
		for _, cmd := range commands {
			CommandBarButton(c, cmd, true)
		}
		if onOpen != nil {
			ui.Spacer(c)
			more := ButtonContent(c, "", Subtle, func() {
				ui.Text(c, "\u2026").FontSize(16)
			})
			more.MinWidth(CommandBarIconButtonWidth).MinHeight(CommandBarLargeButtonHeight).
				Label("More commands").Tooltip("More commands")
			more.OnClick(onOpen)
		}
	})
	return row
}

type CommandBarOptions struct {
	Large     bool
	Expanded  *bool
	Secondary func()
	Spacing   float32
}

// CommandBarWithOptions places secondary actions below the primary commands.
func CommandBarWithOptions(c *ui.Context, commands []Command, o CommandBarOptions) ui.Element {
	host := ui.Column(c).FillWidth().Radius(ControlRadius)
	if o.Expanded == nil {
		o.Expanded = ui.Local(host, "expanded", func() bool { return false })
	}
	var toggle func()
	if o.Secondary != nil {
		toggle = func() { *o.Expanded = !*o.Expanded }
	}
	bg := TokensOf(c).Background.Acrylic
	if !*o.Expanded {
		bg.A = 0
	}
	host.Background(host.AnimateColor("surface", bg, quickAnim))
	host.Children(func() {
		var row ui.Element
		if o.Large {
			row = LargeCommandBar(c, false, commands, toggle)
		} else {
			row = CommandBar(c, commands, toggle)
		}
		row.Gap(o.Spacing)
		if o.Secondary != nil {
			commandBarFlyoutArea(c, host, *o.Expanded, o.Secondary)
		}
	})
	return host
}

// CommandBarSeparator reserves eight DIPs above and below the rule.
func CommandBarSeparator(c *ui.Context, large bool) ui.Element {
	height := CommandBarHeight
	if large {
		height = CommandBarLargeHeight
	}
	return ui.Box(c).Width(1).Height(height-16).Margin(0, 2, 0, 1).Background(TokensOf(c).Stroke.Divider)
}

// CommandBarButton supports text, icon-only and persistent toggle commands.
func CommandBarButton(c *ui.Context, cmd Command, large bool) ui.Element {
	if cmd.Icon == nil && cmd.Label == "" {
		return CommandBarSeparator(c, large)
	}
	height := CommandBarButtonHeight
	if large {
		height = CommandBarLargeButtonHeight
	}
	var b ui.Element
	switch {
	case cmd.Toggle != nil:
		name := cmd.Label
		if name == "" {
			name = cmd.Name
		}
		b = toggleButton(c, cmd.Toggle, "", func() {
			ui.Column(c).Gap(4).AlignItems(ui.Center).Children(func() {
				if cmd.Icon != nil {
					ui.Icon(c, cmd.Icon).FontSize(16)
				}
				if cmd.Icon == nil || large && cmd.Label != "" {
					Body(ui.Text(c, cmd.Label)).SingleLine()
				}
			})
		}, cmd.Disabled).Label(name).Tooltip(name).Height(height)
		if cmd.Icon != nil && (!large || cmd.Label == "") {
			b.PaddingX(0).Width(CommandBarIconButtonWidth)
		} else {
			b.MinWidth(CommandBarButtonWidth)
		}
	case cmd.Label == "":
		b = IconButtonOf(c, cmd.Icon, cmd.Name, Subtle).Width(CommandBarIconButtonWidth).Height(height)
	default:
		b = commandBarButton(c, cmd)
		if large {
			b.MinHeight(height)
		}
	}
	if cmd.Action != nil {
		b.OnClick(cmd.Action)
	}
	return b.Disabled(cmd.Disabled)
}

// commandBarButton draws a labelled command: 64 DIPs wide at least, the
// icon over its label 4 DIPs apart, as CommandBarButton stacks them.
func commandBarButton(c *ui.Context, cmd Command) ui.Element {
	t := TokensOf(c)
	// CommandBarButton asks for 52 DIPs at least, CommandBarDefaults'
	// large button height, which the 48 DIP bar holds it to: a labelled
	// command fills its bar from edge to edge, not the 36 DIPs of an icon
	// button (CommandBarButtonHeight).
	b := ui.ButtonBase(c).MinWidth(CommandBarButtonWidth).
		MinHeight(CommandBarHeight).PaddingX(8).Radius(ControlRadius).
		Justify(ui.Center).AlignItems(ui.Center).DimDisabled(false)
	b.Background(states(b, t.Subtle.Transparent, t.Subtle.Secondary, t.Subtle.Tertiary)).
		TextColor(contentStates(b, t.Text.Primary, t.Text.Primary, t.Text.Secondary))
	b.Children(func() {
		ui.Column(c).Gap(4).Justify(ui.Center).AlignItems(ui.Center).Children(func() {
			if cmd.Icon != nil {
				ui.Icon(c, cmd.Icon).FontSize(16)
			}
			Body(ui.Text(c, cmd.Label)).SingleLine()
		})
	})
	return b
}

// commandBarMoreSVG is the glyph of a command bar flyout's overflow button:
// Fluent's More, FontIconPrimitive.More (FontIcon.kt:172), a font glyph of
// three dots whose fallback is Icons.Filled.MoreHorizontal. This package has
// no copy of that font, so the three dots are drawn here instead, at the 16
// DIPs of FontIconSize.Standard (FontIcon.kt:403) and 1.5 DIPs in radius, 14
// DIPs across their ink: an approximation of the glyph, not its exact
// outline.
var commandBarMoreSVG = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" viewBox="0 0 16 16"><path d="M4 8a1.5 1.5 0 1 1-3 0 1.5 1.5 0 0 1 3 0zM9.5 8a1.5 1.5 0 1 1-3 0 1.5 1.5 0 0 1 3 0zM15 8a1.5 1.5 0 1 1-3 0 1.5 1.5 0 0 1 3 0z" fill="currentColor"/></svg>`))

// A command bar flyout's secondary area comes and goes as Fluent shows and
// hides it: AnimatedVisibility(visible = expanded, enter =
// expandIn(expandSpec()), exit = shrinkOut(expandSpec()))
// (CommandBarFlyout.kt:167-171), expandSpec a tween over
// FluentDuration.ShortDuration, 187 ms, on FluentEasing.FastInvokeEasing
// (:192-193, FluentDuration.kt:5, FluentEasing.kt:12). Compose's expandIn
// grows the content from initialScale = 0 about expandFrom = Alignment.Center,
// clipped to its box, and shrinkOut takes it back the same way.
var commandBarAreaAnim = ui.Animation{Duration: ShortDuration, Ease: quickEase}

// CommandBarFlyoutOptions are the parts of a command bar flyout that are not
// its commands.
type CommandBarFlyoutOptions struct {
	// Expanded shows the secondary area under the commands' row. The
	// flyout's overflow button toggles it.
	Expanded *bool
	// Secondary builds that area. Fluent shows the overflow button whenever
	// there is one, whether or not a command overflowed
	// (CommandBarFlyout.kt:154).
	Secondary func()
}

// CommandBarFlyout shows commands in a Fluent flyout beside anchor: a 48 DIP
// row, 8 DIPs in from either end, of 64 by 36 DIP commands, each an icon with
// its label beneath. The flyout's panel pads its content none at all
// (CommandBarFlyout.kt:132), the row taking the 8 DIPs itself (155).
func CommandBarFlyout(c *ui.Context, anchor ui.Element, open *bool, commands []Command, o ...CommandBarFlyoutOptions) ui.Element {
	return commandBarFlyout(c, anchor, open, commands, false, o...)
}

// LargeCommandBarFlyout is CommandBarFlyout at Fluent's large metrics, as
// LargeCommandBarFlyout is BasicCommandBarFlyout with isLarge set: a 64 DIP
// row whose commands are at least 52 DIPs tall (CommandBarFlyout.kt:85-110,
// CommandBar.kt:363, 349).
func LargeCommandBarFlyout(c *ui.Context, anchor ui.Element, open *bool, commands []Command, o ...CommandBarFlyoutOptions) ui.Element {
	return commandBarFlyout(c, anchor, open, commands, true, o...)
}

// commandBarFlyout builds the panel CommandBarFlyout and LargeCommandBarFlyout
// share, differing only in large.
func commandBarFlyout(c *ui.Context, anchor ui.Element, open *bool, commands []Command, large bool, o ...CommandBarFlyoutOptions) ui.Element {
	opts := CommandBarFlyoutOptions{}
	if len(o) > 0 {
		opts = o[0]
	}
	expanded := opts.Expanded != nil && *opts.Expanded
	// The row is CommandBarStandardHeight, 48 DIPs, or CommandBarLargeHeight,
	// 64 (CommandBarFlyout.kt:157-163, CommandBar.kt:358, 363).
	rowHeight := CommandBarHeight
	if large {
		rowHeight = CommandBarLargeHeight
	}
	t := TokensOf(c)
	return ui.PopoverBase(c, anchor, open, func(panel ui.Element) {
		// Fluent's flyout of a command bar takes PaddingValues(), no content
		// padding at all (CommandBarFlyout.kt:132), under the flyout's own
		// acrylic, corner, stroke and shadow (Flyout.kt:317-330). Its stroke
		// is drawn on the inside of the panel's edge
		// (BackgroundSizing.InnerBorderEdge, 319-330), so the row is the
		// whole 188 by 48 box and the stroke covers its outermost DIP. A
		// MyGo Border would take that DIP out of the box instead and leave
		// the panel 2 DIPs larger, so the stroke is painted over the row
		// here, as p.Stroke draws inside the rect it is given.
		// A command bar's flyout goes as every flyout does, with Fluent's
		// fadeOut over 187 ms (enter.go, Flyout.kt:287, :533-534). Only the
		// position animates of a change: a Transition asked for none of the
		// four animates them all, and this panel's height must follow its
		// content at once, the height the expanded area takes animating
		// instead (commandBarFlyoutArea).
		overlayPanel(panel, t, commandBarTransition).Margin(flyoutGap, 0, 0, 0)
		panel.Children(func() {
			col := ui.Column(c)
			col.Children(func() {
				// The 8 DIPs of horizontal padding are the row's, not the
				// panel's (CommandBarFlyout.kt:155), and its commands stand
				// 4 DIPs apart (52).
				row := ui.Row(c).Height(rowHeight).Gap(4).PaddingX(8).AlignItems(ui.Center)
				row.Children(func() {
					for _, cmd := range commands {
						if cmd.Label == "" || cmd.Toggle != nil {
							CommandBarButton(c, cmd, large)
							continue
						}
						b := commandBarFlyoutCommand(c, cmd, large).Disabled(cmd.Disabled)
						if cmd.Action != nil {
							b.OnClick(cmd.Action)
						}
					}
					if opts.Secondary != nil {
						commandBarMoreButton(c, large, func() {
							if opts.Expanded != nil {
								*opts.Expanded = !*opts.Expanded
							}
						})
					}
				})
				// Expanded, Fluent rules the row off with a separator 1 DIP
				// in from either end, then shows the secondary area 3 DIPs off
				// its foot (CommandBarFlyout.kt:173-185), in an
				// AnimatedVisibility that expandIn brings in and shrinkOut
				// takes away over 187 ms on FastInvoke (:167-171, :192-193).
				commandBarFlyoutArea(c, col, expanded, opts.Secondary)
			})
		})
	})
}

// commandBarFlyoutArea builds the area a command bar flyout expands to show,
// under its row: the separator 1 DIP in from either end and the secondary
// content 3 DIPs off its foot (CommandBarFlyout.kt:174-178), in a box that
// grows from nothing as host's expand goes to 1 and shrinks back to nothing
// as it goes to 0, over Fluent's 187 ms on FastInvoke (CommandBarFlyout.kt:
// :167-171, :192-193, FluentDuration.kt:5, FluentEasing.kt:12). It is Compose's
// expandIn and shrinkOut there: the content clipped to the box, as much of its
// size as the expand has come (initialScale = 0), and about its own middle
// (expandFrom = Alignment.Center), and as opaque as it has come
// (fadeIn(spec, initialAlpha = 0f)), the separator and the content alike. The
// box's own height is what a panel's follows, which is how Fluent's flyout
// grows under its row as the area appears. None of it shows while the flyout
// is collapsed and the shrink is over.
func commandBarFlyoutArea(c *ui.Context, host ui.Element, expanded bool, secondary func()) {
	target := float32(0)
	if expanded {
		target = 1
	}
	// The expand is read in every frame, so that it keeps moving between the
	// frames that build: an element's AnimateTo starts at the first target it
	// is given, and only a call each frame advances it.
	p := host.AnimateTo("expand", target, commandBarAreaAnim)
	if secondary == nil || (!expanded && p == 0) {
		return
	}
	// The content keeps its own layout in a box that is the part of it
	// showing, clipped: the area's height is the whole of it times p, and the
	// content is held so that its middle stays at the box's middle, as
	// expandVertically from Alignment.Center holds it.
	var area, inner ui.Element
	area = ui.Column(c).Shrink(0)
	area.Children(func() {
		// expandIn is a scale and a fade together, both over the one 187 ms
		// on FastInvoke that expandSpec gives (CommandBarFlyout.kt:168-172,
		// :192-193): fadeIn(spec, initialAlpha = 0f) takes the content and
		// its separator alike from nothing to opaque, so the whole block
		// fades as it grows, on the very p that grows it, and fades back
		// out as it goes.
		inner = ui.Column(c).Shrink(0).Opacity(p)
		inner.Children(func() {
			ui.Column(c).PaddingX(1).Children(func() {
				MenuFlyoutSeparator(c)
			})
			ui.Column(c).PaddingBottom(3).Children(func() {
				secondary()
			})
		})
		// The content's own box, the scale it shows at left out
		// (LayoutBounds, where Bounds is that box transformed): the height
		// the area takes when it is out.
		if h := inner.LayoutBounds().H; p < 1 && h > 0 {
			// Scaled about its middle, then moved up by the half of it the
			// box has yet to take: the scale is what scaleIn makes of the
			// content as it appears, and the move keeps its middle where the
			// box's is.
			inner.Scale(p, p).Translate(0, -(1-p)*h/2)
		}
	})
	if h := inner.LayoutBounds().H; p < 1 {
		area.ClipY().Height(p * h)
	}
}

// commandBarFlyoutCommand draws one command of a command bar flyout: 64 DIPs
// wide at least (CommandBar.kt:345) and 36 DIPs tall (353), or 52 in the large
// flyout (349), its icon over its label, as CommandBarButton stacks them 4
// DIPs apart (250). An 18 DIP icon and a 16 DIP caption are 34 DIPs, so the
// two DIPs left of the 36 hold them apart inside Fluent's height rather than
// growing the button to 38.
func commandBarFlyoutCommand(c *ui.Context, cmd Command, large bool) ui.Element {
	t := TokensOf(c)
	height := CommandBarButtonHeight
	if large {
		height = CommandBarLargeButtonHeight
	}
	b := ui.ButtonBase(c).Width(CommandBarButtonWidth).Height(height).
		Radius(ControlRadius).Justify(ui.Center).AlignItems(ui.Center).DimDisabled(false)
	b.Background(states(b, t.Subtle.Transparent, t.Subtle.Secondary, t.Subtle.Tertiary))
	b.TextColor(contentStates(b, t.Text.Primary, t.Text.Primary, t.Text.Secondary))
	b.Children(func() {
		ui.Column(c).Gap(2).Justify(ui.Center).AlignItems(ui.Center).Children(func() {
			if cmd.Icon != nil {
				ui.Icon(c, cmd.Icon).FontSize(18)
			}
			Caption(ui.Text(c, cmd.Label)).SingleLine()
		})
	})
	return b
}

// commandBarMoreButton draws a command bar flyout's overflow button: 36 DIPs
// wide and 36 tall, or 52 in the large flyout, in a box filling the row's
// height and holding it to the row's start (CommandBar.kt:267-281, 341, 353,
// 349). It is the subtle button of an icon alone.
func commandBarMoreButton(c *ui.Context, large bool, onClick func()) ui.Element {
	t := TokensOf(c)
	height := CommandBarButtonHeight
	if large {
		height = CommandBarLargeButtonHeight
	}
	box := ui.Box(c).FillHeight().Justify(ui.Center).AlignItems(ui.Start)
	box.Children(func() {
		b := ui.ButtonBase(c).Width(CommandBarIconButtonWidth).Height(height).
			Radius(ControlRadius).Justify(ui.Center).AlignItems(ui.Center).DimDisabled(false)
		b.Background(states(b, t.Subtle.Transparent, t.Subtle.Secondary, t.Subtle.Tertiary))
		b.TextColor(contentStates(b, t.Text.Primary, t.Text.Primary, t.Text.Secondary))
		b.Children(func() {
			ui.Icon(c, commandBarMoreSVG).FontSize(16)
		})
		b.Label("More commands").Tooltip("More commands")
		b.OnClick(onClick)
	})
	return box
}
