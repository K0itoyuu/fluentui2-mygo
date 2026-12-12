package components

import "github.com/egoist/mygo/ui"

// ButtonVariant selects a look of Fluent's buttons.
type ButtonVariant int

const (
	// Standard is a button on the standard control fill.
	Standard ButtonVariant = iota
	// Accent is the button of the main action, in the accent color.
	Accent
	// Subtle shows no face until hovered, as in a command bar.
	Subtle
	// Transparent shows no face at all, for an icon on a surface.
	Transparent
	// Outline outlines a transparent button.
	Outline
	// Hyperlink shows accent text without a face, as a link.
	Hyperlink
)

// Button creates a standard Fluent button showing label.
func Button(c *ui.Context, label string) ui.Element { return ButtonOf(c, label, Standard) }

// AccentButton creates the accent button of the main action.
func AccentButton(c *ui.Context, label string) ui.Element { return ButtonOf(c, label, Accent) }

// SubtleButton creates a button without a face until hovered.
func SubtleButton(c *ui.Context, label string) ui.Element { return ButtonOf(c, label, Subtle) }

// TransparentButton creates a button with no face and no border.
func TransparentButton(c *ui.Context, label string) ui.Element {
	return ButtonOf(c, label, Transparent)
}

// OutlineButton creates a transparent button with a strong outline.
func OutlineButton(c *ui.Context, label string) ui.Element { return ButtonOf(c, label, Outline) }

// HyperlinkButton creates a button styled as a link, in the accent color.
func HyperlinkButton(c *ui.Context, label string) ui.Element { return ButtonOf(c, label, Hyperlink) }

// ButtonOf creates a button of the given variant.
func ButtonOf(c *ui.Context, label string, v ButtonVariant) ui.Element {
	return ButtonContent(c, label, v, nil)
}

// ButtonState creates a button of a variant that is disabled or not from
// its first frame: Fluent colors disabled controls with their disabled
// tokens, which needs the state before the button is styled.
func ButtonState(c *ui.Context, label string, v ButtonVariant, disabled bool) ui.Element {
	return buttonContent(c, label, v, disabled, nil)
}

// ButtonContent creates a button of the given variant whose content fn
// builds, as an icon before the label. Keep label empty for content only,
// and name the button with Label for assistive technology.
//
// The button is 32 DIPs high, with 12 DIPs of horizontal padding and an 8
// DIP gap, and a 1 DIP border, as ButtonDefaults draws it.
func ButtonContent(c *ui.Context, label string, v ButtonVariant, fn func()) ui.Element {
	return buttonContent(c, label, v, false, fn)
}

func buttonContent(c *ui.Context, label string, v ButtonVariant, disabled bool, fn func()) ui.Element {
	return buttonPadded(c, label, v, disabled, fn, ControlPaddingX)
}

// buttonPadded builds a button whose content keeps padX DIPs from its edge:
// 12 DIPs, the padding Button gives its Row (Button.kt:719-738), or none
// for an icon-only button, which takes no padding at all (Button.kt:716).
func buttonPadded(c *ui.Context, label string, v ButtonVariant, disabled bool, fn func(), padX float32) ui.Element {
	t := TokensOf(c)
	b := ui.ButtonBase(c)
	if disabled {
		b.Disabled(true).DimDisabled(false)
	}
	b.Height(ControlHeight).FocusRing(false)
	buttonBox(b, buttonLooks(t, v), disabled, ControlRadius, padX)
	b.Children(func() {
		if fn != nil {
			fn()
		}
		if label != "" {
			Body(ui.Text(c, label)).SingleLine()
		}
	})
	// Fluent rings a focused button in two DIPs, which MyGo's one colored
	// ring cannot, so the button draws its own.
	fv := b.FocusVisible()
	b.DrawOver(func(p *ui.Painter, r ui.Rect) {
		if fv {
			focusRing(p, t, r, ControlRadius)
		}
	})
	return b
}

// buttonRing is a button's edge, as its ButtonColor.borderBrush draws it:
// nothing for Color.Transparent, one color for SolidColor, or the vertical
// gradient Fluent's borders.control and borders.accentControl are
// (Colors.kt:1025-1060).
type buttonRing struct {
	from, to     ui.Color
	fromAt, toAt float32
	two          bool
}

// noRing is a brush of Color.Transparent: no edge at all.
func noRing() buttonRing { return buttonRing{} }

// solidRing is a SolidColor brush, one color from the top to the foot.
func solidRing(c ui.Color) buttonRing { return buttonRing{from: c, to: c, toAt: 1} }

// gradientRing is a Brush.verticalGradient: from where the button is topAt
// of the way down to to at bottomAt, and those colors beyond.
func gradientRing(from, to ui.Color, topAt, bottomAt float32) buttonRing {
	return buttonRing{from: from, to: to, fromAt: topAt, toAt: bottomAt, two: true}
}

// visible reports whether the ring paints anything: a gradient whose foot
// is transparent still paints at its top.
func (r buttonRing) visible() bool { return r.from.A > 0 || r.two && r.to.A > 0 }

// gradient is the ring as MyGo's linear gradient, down the button, which is
// how Compose spans a border's brush over a control's height.
func (r buttonRing) gradient() ui.LinearGradient {
	if !r.two {
		return ui.LinearGradient{From: r.from, To: r.from, Angle: 180}
	}
	return ui.LinearGradient{Angle: 180, Stops: []ui.GradientStop{
		{Color: r.from, At: r.fromAt},
		{Color: r.to, At: r.toAt},
	}}
}

// at returns the ring's color y DIPs down a box h DIPs tall, for the parts
// Fluent strokes with the ring's brush rather than around the whole box.
func (r buttonRing) at(y, h float32) ui.Color {
	if !r.two {
		return r.from
	}
	if h <= 0 {
		return r.from
	}
	k := y / h
	switch {
	case k <= r.fromAt:
		return r.from
	case k >= r.toAt:
		return r.to
	}
	return r.from.Mix(r.to, (k-r.fromAt)/(r.toAt-r.fromAt))
}

type buttonPalette struct {
	rest, hover, pressed, disabled           ui.Color
	content, pressedContent, disabledContent ui.Color
	restRing, hoverRing, pressedRing         buttonRing
	disabledRing                             buttonRing
	// outer is BackgroundSizing.OuterBorderEdge: the fill runs to the
	// button's edge and the ring lies over it. Fluent's accent scheme sets
	// it (Button.kt:777), and a control scheme draws the fill inside the
	// ring instead, so that the page shows through the translucent ring.
	outer bool
}

// state returns the fill, the content color and the ring of a button in the
// state e is in now, as collectVisualState tells them: pressed before
// hovered, and disabled over both.
func (p buttonPalette) state(e ui.Element, disabled bool) (bg, fg ui.Color, ring buttonRing) {
	switch {
	case disabled || e.IsDisabled():
		return p.disabled, p.disabledContent, p.disabledRing
	case e.Pressed():
		return p.pressed, p.pressedContent, p.pressedRing
	case e.Hovered():
		return p.hover, p.content, p.hoverRing
	}
	return p.rest, p.content, p.restRing
}

// controlRing returns the brush Fluent paints a control's border with: a
// vertical gradient from stroke.control.default at 90.58% of the height to
// its secondary at the foot in light, and from the secondary at its top to
// the default at 9.57% in dark (Colors.kt:1027-1030, 1051-1054).
func controlRing(t *Tokens) buttonRing {
	if t.Dark {
		return gradientRing(t.Stroke.ControlSecondary, t.Stroke.Control, 0, 0.0957)
	}
	return gradientRing(t.Stroke.Control, t.Stroke.ControlSecondary, 0.9058, 1)
}

// accentRing is borders.accentControl: the on-accent stroke at 90.67% of
// the height, to its secondary at the foot (Colors.kt:1031-1034,
// 1055-1058), which
// darkens the accent button's bottom edge.
func accentRing(t *Tokens) buttonRing {
	return gradientRing(t.Stroke.OnAccent, t.Stroke.OnAccentSecondary, 0.9067, 1)
}

// buttonLooks returns Fluent's fills for a variant, as ButtonDefaults
// picks them: control fills for a standard button, accent fills for an
// accent one, subtle fills for a subtle or hyperlink one.
func buttonLooks(t *Tokens, v ButtonVariant) buttonPalette {
	// A pressed button's brush is SolidColor(stroke.control.default), and a
	// disabled one keeps the pressed brush (Button.kt:812-822).
	pressedRing := solidRing(t.Stroke.Control)
	switch v {
	case Accent:
		// accentButtonColors: borders.accentControl resting and hovered,
		// stroke.control.onAccentDefault pressed, and Color.Transparent
		// disabled (Button.kt:843-867).
		return buttonPalette{
			rest: t.AccentFill.Default, hover: t.AccentFill.Secondary, pressed: t.AccentFill.Tertiary, disabled: t.AccentFill.Disabled,
			content: t.OnAccent.Primary, pressedContent: t.OnAccent.Secondary, disabledContent: t.OnAccent.Disabled,
			restRing: accentRing(t), hoverRing: accentRing(t), pressedRing: solidRing(t.Stroke.OnAccent),
			disabledRing: noRing(),
			outer:        true,
		}
	case Subtle:
		// subtleButtonColors draws no border in any state (Button.kt:886-906).
		return buttonPalette{
			rest: t.Subtle.Transparent, hover: t.Subtle.Secondary, pressed: t.Subtle.Tertiary, disabled: t.Subtle.Disabled,
			content: t.Text.Primary, pressedContent: t.Text.Secondary, disabledContent: t.Text.Disabled,
		}
	case Transparent:
		return buttonPalette{
			rest: t.ControlAlt.Transparent, hover: t.ControlAlt.Secondary, pressed: t.ControlAlt.Tertiary, disabled: t.ControlAlt.Disabled,
			content: t.Text.Primary, pressedContent: t.Text.Secondary, disabledContent: t.Text.Disabled,
		}
	case Outline:
		outline := solidRing(t.Stroke.ControlStrong)
		return buttonPalette{
			rest: t.ControlAlt.Transparent, hover: t.Subtle.Secondary, pressed: t.Subtle.Tertiary, disabled: t.Subtle.Disabled,
			content: t.Text.Primary, pressedContent: t.Text.Secondary, disabledContent: t.Text.Disabled,
			restRing: outline, hoverRing: outline, pressedRing: outline, disabledRing: outline,
		}
	case Hyperlink:
		// hyperlinkButtonColors: no border, the accent text for content
		// (Button.kt:925-945).
		return buttonPalette{
			rest: t.Subtle.Transparent, hover: t.Subtle.Secondary, pressed: t.Subtle.Tertiary, disabled: t.Subtle.Disabled,
			content: t.AccentText.Primary, pressedContent: t.AccentText.Secondary, disabledContent: t.AccentText.Disabled,
		}
	}
	return buttonPalette{
		rest: t.Control.Default, hover: t.Control.Secondary, pressed: t.Control.Tertiary, disabled: t.Control.Disabled,
		content: t.Text.Primary, pressedContent: t.Text.Secondary, disabledContent: t.Text.Disabled,
		restRing: controlRing(t), hoverRing: controlRing(t),
		pressedRing: pressedRing, disabledRing: pressedRing,
	}
}

// buttonBox paints e as a Fluent button in the state it is in now, as
// ButtonLayer draws it (Button.kt:750-780): the fill, the content color and
// the ring, with the fill inside the ring when the scheme is InnerBorderEdge.
// padX is the horizontal room its content keeps from the button's edge.
func buttonBox(e ui.Element, p buttonPalette, disabled bool, radius, padX float32) {
	bg, fg, ring := p.state(e, disabled)
	e.Radius(radius)
	// ButtonLayer moves the fill and the content over QuickDuration, on
	// FastInvokeEasing: the ring is not animated, as the source reads its
	// brush from the state.
	e.TextColor(e.AnimateColor("content", fg, quickAnim))
	fill := e.AnimateColor("fill", bg, quickAnim)
	inset := float32(0)
	if ring.visible() {
		// The ring is one DIP, inside the edge: buttonBorderStrokeWidth
		// (Button.kt:1039). MyGo's border takes that DIP out of the box's
		// content too, which Compose's draws without taking room.
		e.Border(1, ui.Color{R: 255, G: 255, B: 255, A: 255}).BorderLinearGradient(ring.gradient())
		inset = 1
	}
	switch {
	case !ring.visible() || p.outer:
		// OuterBorderEdge, and a control with no border at all: the fill
		// covers the whole box, and the ring, if any, lies over it.
		e.Background(fill)
	default:
		// InnerBorderEdge: the fill stops at the ring's inner edge and the
		// page shows under the ring, whose colors are translucent.
		e.Draw(func(pt *ui.Painter, r ui.Rect) {
			pt.Fill(ui.Rect{X: r.X + inset, Y: r.Y + inset, W: r.W - 2*inset, H: r.H - 2*inset}, fill, max(radius-inset, 0))
		})
	}
	e.PaddingX(max(padX-inset, 0)).Gap(ControlGap).Justify(ui.Center).AlignItems(ui.Center)
}

// IconButton creates a square button showing icon only, named by label.
func IconButton(c *ui.Context, icon *ui.SVG, label string) ui.Element {
	return IconButtonOf(c, icon, label, Subtle)
}

// IconButtonOf creates a 32 DIP square button of a variant showing icon
// only, as Fluent's icon-only buttons.
func IconButtonOf(c *ui.Context, icon *ui.SVG, label string, v ButtonVariant) ui.Element {
	b := buttonPadded(c, "", v, false, func() {
		if icon != nil {
			ui.Icon(c, icon).FontSize(16)
		}
	}, 0)
	b.Width(ControlHeight).Height(ControlHeight).Label(label).Tooltip(label)
	return b
}

// PillButton creates Fluent's pill button: a fully rounded button a choice
// stays on, which reads to assistive technology as a check box. Chosen, it
// takes the accent fill with the on-accent content and no border; unchosen,
// the quaternary control fill, a 1 DIP control stroke and the primary text,
// moving to the secondary control fill while the pointer rests on it.
func PillButton(c *ui.Context, on *bool, label string) ui.Element {
	return PillButtonContent(c, on, label, nil)
}

// PillButtonContent creates a pill button whose content fn builds.
func PillButtonContent(c *ui.Context, on *bool, label string, fn func()) ui.Element {
	return pillButton(c, on, label, fn, false)
}

// PillButtonState creates a pill button showing the state on, which takes no
// clicks, with the colors of Fluent's disabled pill.
func PillButtonState(c *ui.Context, on bool, label string) ui.Element {
	return pillButton(c, &on, label, nil, true)
}

func pillButton(c *ui.Context, on *bool, label string, fn func(), disabled bool) ui.Element {
	t := TokensOf(c)
	b := ui.ToggleBase(c, on).Height(ControlHeight).FocusRing(false).DimDisabled(false)
	if disabled {
		b.Disabled(true)
	}
	// The pill's radius is half its height, so both ends are round however
	// long its label makes it (Button.kt:690 asks for CircleShape).
	buttonBox(b, pillLooks(t, *on), disabled, ControlHeight/2, ControlPaddingX)
	b.Children(func() {
		if fn != nil {
			fn()
			return
		}
		Body(ui.Text(c, label)).SingleLine()
	})
	b.Label(label)
	fv := b.FocusVisible()
	b.DrawOver(func(p *ui.Painter, r ui.Rect) {
		if fv {
			focusRing(p, t, r, ControlHeight/2)
		}
	})
	return b
}

// pillLooks returns Fluent's pill colors: the accent scheme and no border
// when chosen, and the quaternary control fill under a solid control stroke
// when not (Button.kt:963-1016).
func pillLooks(t *Tokens, on bool) buttonPalette {
	if on {
		return buttonPalette{
			rest: t.AccentFill.Default, hover: t.AccentFill.Secondary, pressed: t.AccentFill.Tertiary, disabled: t.AccentFill.Disabled,
			content: t.OnAccent.Primary, pressedContent: t.OnAccent.Secondary, disabledContent: t.OnAccent.Disabled,
			disabledRing: noRing(),
			outer:        true,
		}
	}
	stroke := solidRing(t.Stroke.Control)
	return buttonPalette{
		rest: t.Control.Quaternary, hover: t.Control.Secondary, pressed: t.Control.Secondary,
		disabled:        t.Control.Disabled,
		content:         t.Text.Primary,
		pressedContent:  t.Text.Secondary,
		disabledContent: t.Text.Disabled,
		restRing:        stroke, hoverRing: stroke, pressedRing: stroke, disabledRing: stroke,
	}
}

// ToggleButton creates a button that stays pressed while *on is true, in
// Fluent's pill colors.
func ToggleButton(c *ui.Context, on *bool, label string) ui.Element {
	return ToggleButtonContent(c, on, label, nil)
}

// ToggleButtonState creates a toggle button that shows the state on names
// and takes no clicks, as Fluent's disabled toggle: `.Disabled(true)` on its
// own keeps the colors of the state it was built in, where Fluent takes the
// disabled fill and content of that state.
func ToggleButtonState(c *ui.Context, on bool, label string) ui.Element {
	return toggleButton(c, &on, label, nil, true)
}

// ToggleButtonContent creates a toggle button whose content fn builds.
func ToggleButtonContent(c *ui.Context, on *bool, label string, fn func()) ui.Element {
	return toggleButton(c, on, label, fn, false)
}

// toggleButton builds a toggle button, choosing the colors of a disabled one
// when disabled, since Fluent picks them from the state rather than dimming
// the enabled look.
func toggleButton(c *ui.Context, on *bool, label string, fn func(), disabled bool) ui.Element {
	t := TokensOf(c)
	b := ui.ToggleBase(c, on).Height(ControlHeight).FocusRing(false).DimDisabled(false)
	if disabled {
		b.Disabled(true)
	}
	// ToggleButton takes accentButtonColors while checked and buttonColors
	// while not, with accentButton = checked (Button.kt:611-630), so a
	// checked toggle fills to its edge and an unchecked one fills inside
	// its ring.
	p := buttonLooks(t, Standard)
	if *on {
		p = buttonLooks(t, Accent)
	}
	buttonBox(b, p, disabled, ControlRadius, ControlPaddingX)
	b.Children(func() {
		if fn != nil {
			fn()
		}
		if label != "" {
			Body(ui.Text(c, label)).SingleLine()
		}
	})
	fv := b.FocusVisible()
	b.DrawOver(func(p *ui.Painter, r ui.Rect) {
		if fv {
			focusRing(p, t, r, ControlRadius)
		}
	})
	return b
}

// SplitButton is a button joined to an arrow that opens a menu, as Save
// beside Save As…. All three elements expire at the end of this build pass.
// Bind a ui.Handle if a later callback needs to reference one of them.
type SplitButton struct {
	Group  ui.Element
	Button ui.Element
	Arrow  ui.Element
}

// NewSplitButton creates a split button showing label, in the standard
// fill. Give Arrow a menu with MenuFlyout, PopoverMenu or PopoverMenuButton.
func NewSplitButton(c *ui.Context, label string) SplitButton {
	return SplitButtonWithOptions(c, label, SplitButtonOptions{})
}

// NewToggleSplitButton creates a split button whose leading segment stays
// pressed while *on is true, as Fluent's toggle split button.
func NewToggleSplitButton(c *ui.Context, on *bool, label string) SplitButton {
	return SplitButtonWithOptions(c, label, SplitButtonOptions{Toggle: on})
}

// ToggleSplitButtonState creates a split button that shows the state on
// names and takes no clicks, in that state's disabled colors.
func ToggleSplitButtonState(c *ui.Context, on bool, label string) SplitButton {
	return SplitButtonWithOptions(c, label, SplitButtonOptions{Toggle: &on, Disabled: true})
}

type SplitButtonOptions struct {
	Toggle           *bool
	Disabled, Accent bool
	Content          func()
}

func SplitButtonWithOptions(c *ui.Context, label string, o SplitButtonOptions) SplitButton {
	toggle, on, disabled := o.Toggle != nil, o.Toggle, o.Disabled
	t := TokensOf(c)
	// A split button is 32 DIPs of a leading segment, a 1 DIP rule and 32
	// DIPs of the arrow that opens the menu, the segment taking the rest
	// (Button.kt:499-586).
	const arrowWidth, dividerWidth = 32, 1
	checked := o.Accent || toggle && *on
	p := buttonLooks(t, Standard)
	if checked {
		// ToggleSplitButton hands SplitButton accentButtonColors() while
		// checked, and accentButton = checked (Button.kt:611-630).
		p = buttonLooks(t, Accent)
	}
	// The outer Layer strokes its edge and the rule with the brush of the
	// default state, or of the disabled one, never of the hovered or the
	// pressed (Button.kt:508-511).
	ring, base, fg := p.restRing, p.rest, p.content
	if disabled {
		ring, base, fg = p.disabledRing, p.disabled, p.disabledContent
	}
	// The pressed content is the secondary of the fill it sits on: the text
	// secondary on a control fill, the on-accent one on an accent fill.
	pressedText := p.pressedContent
	// The group paints no fill of its own: each segment fills its whole box
	// with its state's color, and the group strokes its edge and the rule
	// over them, as a Layer with a transparent color and a border does.
	group := ui.Row(c).Height(ControlHeight).Radius(ControlRadius).
		Clip().DimDisabled(false)
	if disabled {
		group.Disabled(true)
	}
	var btn, arrow ui.Element
	group.Children(func() {
		if toggle {
			btn = ui.ToggleBase(c, on)
		} else {
			btn = ui.ButtonBase(c)
		}
		btn.Height(ControlHeight).PaddingX(ControlPaddingX).Gap(8).
			Justify(ui.Center).AlignItems(ui.Center).Grow(1).Shrink(1)
		btn.Children(func() {
			if o.Content != nil {
				o.Content()
			}
			if label != "" {
				Body(ui.Text(c, label)).SingleLine()
			}
		})

		// The arrow's box takes the rule's own DIP as padding, which its
		// fill covers, so the chevron centers 17 DIPs past the boundary as
		// the source's one DIP of start padding does (Button.kt:565-578).
		arrow = ui.ButtonBase(c).Label("More options").Width(arrowWidth + dividerWidth).
			Height(ControlHeight).Shrink(0).PaddingLeft(dividerWidth).
			Justify(ui.Center).AlignItems(ui.Center)
		arrow.Children(func() {
			ui.Icon(c, chevronDownSVG).FontSize(12).Translate(0, dropArrowShift(arrow))
		})
	})
	// The group strokes its edge and the rule between its segments over
	// their fills, as the source draws them after its content: the rule runs
	// from the first DIP to the height less twice it, and is centred on the
	// boundary, as a one DIP stroke on the source's path is
	// (Button.kt:517-529).
	group.DrawOver(func(pt *ui.Painter, r ui.Rect) {
		if !ring.visible() {
			return
		}
		if ring.two {
			pt.StrokePathGradient(ringPath(r, ControlRadius), 1, ring.gradient())
		} else {
			pt.Stroke(r, ring.from, ControlRadius, 1)
		}
		if rule := ring.at(r.H/2, r.H); rule.A > 0 {
			pt.Fill(ui.Rect{
				X: r.X + r.W - arrowWidth - dividerWidth - 0.5, Y: r.Y + 1,
				W: dividerWidth, H: r.H - 3,
			}, rule, 0)
		}
	})
	// The fill and the content move on keys of their own, as ButtonLayer
	// animates fillColor and contentColor apart: one key would retarget
	// both each frame and never settle.
	btn.Background(states(btn, base, p.hover, p.pressed)).
		TextColor(contentStates(btn, fg, fg, pressedText))
	arrow.Background(states(arrow, base, p.hover, p.pressed)).
		TextColor(contentStates(arrow, fg, fg, pressedText))
	return SplitButton{Group: group, Button: btn, Arrow: arrow}
}

// ringPath is r inset by half a DIP, rounded by radius less half a DIP: the
// middle of a one DIP ring on r, which a stroke that wide covers the outer
// DIP of, as StrokePathGradient draws the split button's edge.
func ringPath(r ui.Rect, radius float32) *ui.Path {
	const k = 0.5523 // the control points of a quarter circle, of its radius
	x0, y0 := r.X+0.5, r.Y+0.5
	x1, y1 := r.X+r.W-0.5, r.Y+r.H-0.5
	rad := max(radius-0.5, 0)
	var p ui.Path
	p.MoveTo(x0+rad, y0)
	p.LineTo(x1-rad, y0)
	p.CubeTo(x1-rad+rad*k, y0, x1, y0+rad-rad*k, x1, y0+rad)
	p.LineTo(x1, y1-rad)
	p.CubeTo(x1, y1-rad+rad*k, x1-rad+rad*k, y1, x1-rad, y1)
	p.LineTo(x0+rad, y1)
	p.CubeTo(x0+rad-rad*k, y1, x0, y1-rad+rad*k, x0, y1-rad)
	p.LineTo(x0, y0+rad)
	p.CubeTo(x0, y0+rad-rad*k, x0+rad-rad*k, y0, x0+rad, y0)
	p.Close()
	return &p
}

// dropArrowPressShift is where Fluent moves the chevron of a drop down
// button while it is pressed: 2 DIPs down, targetValue = if (isPressed) 2.dp
// else 0.dp (Button.kt:1026).
const dropArrowPressShift float32 = 2

// dropArrowPressAnim is the tween that move takes: FluentDuration.ShortDuration,
// 187 ms (FluentDuration.kt:5), on FluentEasing.FastInvokeEasing,
// CubicBezierEasing(0, 0, 0, 1) (FluentEasing.kt:12), as the animateDpAsState
// of AnimatedDropDownIcon asks for it (Button.kt:1023-1036).
var dropArrowPressAnim = ui.Animation{Duration: ShortDuration, Ease: quickEase}

// dropArrowShift is how far down a drop down button's chevron is drawn this
// frame: 2 DIPs while e is pressed and 0 at rest, over ShortDuration on
// FastInvoke (Button.kt:1026-1028). Only the ink moves, as Compose's
// graphicsLayer translates the glyph without touching layout (Button.kt:1028),
// and a MyGo transform leaves the element's box as it was. The target is read
// every frame, at rest too, because an animation starts at the first target
// AnimateTo is given: read only while pressed, a first press would jump the
// chevron 2 DIPs down with no curve.
func dropArrowShift(e ui.Element) float32 {
	target := float32(0)
	if e.Pressed() {
		target = dropArrowPressShift
	}
	return e.AnimateTo("drop-arrow-press", target, dropArrowPressAnim)
}

// The chevron of a dropdown, as Fluent draws it.
var chevronDownSVG = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" viewBox="0 0 16 16"><path d="M3.5 6L8 10.5L12.5 6" fill="none" stroke="currentColor" stroke-width="1.2" stroke-linecap="round" stroke-linejoin="round"/></svg>`))
