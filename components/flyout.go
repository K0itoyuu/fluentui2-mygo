package components

import "github.com/egoist/mygo/ui"

// flyoutGap is how far Fluent clears a flyout from what it belongs to:
// flyoutDefaultPadding, 8 DIPs, which FlyoutPositionProvider pads a popup by
// on the side it faces its anchor (FlyoutPositionProvider.kt:26,
// Flyout.kt:528).
const flyoutGap float32 = 8

// FlyoutOptions place and pad a flyout.
type FlyoutOptions struct {
	Placement FlyoutPlacement
	Width     float32
	Padding   [2]float32 // across and down; 12 and 12 by default
	Radius    float32
}

// FlyoutPlacement is the preferred side. MyGo flips panels at window edges.
type FlyoutPlacement int

const (
	FlyoutBelow FlyoutPlacement = iota
	FlyoutAbove
	FlyoutLeft
	FlyoutRight
)

func overlaySurface(panel ui.Element, t *Tokens, radius float32) ui.Element {
	return panel.Radius(radius).Background(t.Background.Acrylic).
		Shadow(0, 8, 16, 0, argb(0x33000000))
}

// Menus and unpadded overlays draw the stroke inside their content box.
func overlayPanel(panel ui.Element, t *Tokens, transition ui.ElementTransition) ui.Element {
	return overlaySurface(panel, t, 8).Transition(transition).DrawOver(func(p *ui.Painter, r ui.Rect) {
		p.Stroke(r, t.Stroke.SurfaceFlyout, 8, 1)
	})
}

func placeFlyout(panel, anchor ui.Element, side FlyoutPlacement) {
	switch side {
	case FlyoutAbove:
		panel.AttachTo(anchor, ui.AnchorTopLeft, ui.AnchorBottomLeft).Margin(0, 0, flyoutGap, 0)
	case FlyoutLeft:
		panel.AttachTo(anchor, ui.AnchorLeft, ui.AnchorRight).Margin(0, flyoutGap, 0, 0)
	case FlyoutRight:
		panel.AttachTo(anchor, ui.AnchorRight, ui.AnchorLeft).Margin(0, 0, 0, flyoutGap)
	default:
		panel.Margin(flyoutGap, 0, 0, 0)
	}
}

// Flyout shows fn's content in a Fluent panel beside anchor while *open is
// true, with Fluent's shadow, corner and border.
func Flyout(c *ui.Context, anchor ui.Element, open *bool, o FlyoutOptions, fn func()) ui.Element {
	t := TokensOf(c)
	// Fluent pads a flyout 12 DIPs on every side (Flyout.kt:281) from the
	// panel's own edge, where Compose's border draws over that edge and
	// MyGo's takes its DIP out of the box: the 11 here lands the content 12
	// in, and the panel as wide as Fluent's.
	px, py := float32(11), float32(11)
	if o.Padding[0] > 0 {
		px = o.Padding[0]
	}
	if o.Padding[1] > 0 {
		py = o.Padding[1]
	}
	radius := o.Radius
	if radius <= 0 {
		radius = 8
	}
	return ui.PopoverBase(c, anchor, open, func(panel ui.Element) {
		overlaySurface(panel, t, radius).Padding(py, px).Border(1, t.Stroke.SurfaceFlyout)
		placeFlyout(panel, anchor, o.Placement)
		if o.Width > 0 {
			panel.Width(o.Width)
		}
		panel.Transition(flyoutTransition(o.Placement))
		panel.Children(fn)
	})
}

// tooltipFade brings a tooltip's panel in and takes it away as
// TooltipBoxDefaults.Tooltip asks: AcrylicPopupContent fades it in over
// FluentDuration.ShortDuration, 187 ms (TooltipBox.kt:302-304,
// FluentDuration.kt:5), on FluentEasing.FastInvokeEasing,
// CubicBezierEasing(0, 0, 0, 1) (TooltipBox.kt:305, FluentEasing.kt:12), and
// fades it out over FluentDuration.QuickDuration, 83 ms (TooltipBox.kt:308-310,
// FluentDuration.kt:4), on FastDismissEasing, which is that same curve
// (TooltipBox.kt:311, FluentEasing.kt:26). Neither fade moves the panel: the
// tooltip is placed by AttachTo, so the Motion is the opacity alone.
var tooltipFade = ui.ElementTransition{
	Duration:     ShortDuration,
	Ease:         quickEase,
	Enter:        &ui.Motion{Opacity: 0},
	ExitDuration: QuickDuration,
	ExitEase:     quickEase,
	Exit:         &ui.Motion{Opacity: 0},
}

// Tooltip shows tip beside anchor while the pointer rests on it or the
// keyboard focus is on it.
func Tooltip(c *ui.Context, anchor ui.Element, tip string) ui.Element {
	return TooltipBox(c, anchor, func() { Caption(ui.Text(c, tip)).TextColor(TokensOf(c).Text.Primary).SingleLine() })
}

// TooltipBox displays custom content on hover or keyboard focus.
func TooltipBox(c *ui.Context, anchor ui.Element, content func()) ui.Element {
	t := TokensOf(c)
	// Fluent's tooltip is acrylic, not the inverse fill of a system tooltip:
	// its text is the theme's own, 8 DIPs in from either side, 6 from the
	// top and 8 from the foot, in the caption style.
	return ui.TooltipBase(c, anchor, func(box ui.Element) {
		// TooltipBoxDefaults.Tooltip keeps PaddingValues(start = 8, end = 8,
		// top = 6, bottom = 8) inside its Layer (TooltipBox.kt:313-320), so
		// the caption sits 8 in from either side, 6 from the top and 8 from
		// the foot of the panel's own edge: the stroke is drawn over that
		// edge rather than taking a DIP of it (Flyout.kt:319-330).
		box.Padding(6, 8, 8, 8).Radius(ControlRadius).
			Background(t.Background.Acrylic).Transition(tooltipFade)
		box.DrawOver(func(p *ui.Painter, r ui.Rect) {
			p.Stroke(r, t.Stroke.SurfaceFlyout, ControlRadius, 1)
		})
		box.Children(content)
	})
}
