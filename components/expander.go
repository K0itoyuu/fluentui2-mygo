package components

import "github.com/egoist/mygo/ui"

// The metrics of Fluent's expander, in MyGo's DIPs.
const (
	// ExpanderHeaderHeight is the height of an expander's header, which
	// Fluent calls ExpanderHeaderHeight: 62, under a 1 DIP top pad.
	ExpanderHeaderHeight float32 = 62
	// ExpanderIconWidth is the room an expander's header keeps at its start
	// for an icon, whether or not it has one.
	ExpanderIconWidth float32 = 48
	// expanderChevron is the size of the button holding the chevron, and
	// expanderChevronEnd the room after it, as SubtleButton's icon only
	// size and the helper's end padding give them.
	expanderChevron    float32 = 32
	expanderChevronEnd float32 = 8
)

// ExpanderOptions describes the content around an expander's disclosure
// header. Icon and Trailing are built in the header's context. A nil Icon
// deliberately uses Fluent's compact 16 DIP leading slot; the default
// constructors pass an empty function instead, which reserves the standard
// 48 DIP icon slot. Disabled uses Fluent's disabled text and prevents the
// header from changing the bound value.
type ExpanderOptions struct {
	Header   string
	Caption  string
	Open     *bool
	Icon     func()
	Trailing func()
	Content  func()
	Disabled bool
}

// ExpanderWithOptions is the options form of Expander. It mirrors Compose's
// ExpanderItemContent slots while keeping the original string-based Expander
// constructor available for small uses.
func ExpanderWithOptions(c *ui.Context, o ExpanderOptions) ui.Element {
	return expanderWithParts(c, o.Header, o.Caption, o.Open, o.Content,
		o.Icon, o.Trailing, o.Disabled)
}

// Expander creates a collapsible section of Fluent's expander: a 62 DIP
// header of the card's fill under a 1 DIP pad, a 1 DIP card stroke under it,
// and the content below once it is opened, under a 1 DIP pad. The chevron
// button at the header's end turns as it opens.
func Expander(c *ui.Context, header string, open *bool, content func()) ui.Element {
	return expanderWithParts(c, header, "", open, content, func() {}, nil, false)
}

// ExpanderWithCaption creates an expander whose header carries a caption
// under its heading, as Fluent's ExpanderItemContent lays them out.
func ExpanderWithCaption(c *ui.Context, header, caption string, open *bool, content func()) ui.Element {
	return expanderWithParts(c, header, caption, open, content, func() {}, nil, false)
}

func expander(c *ui.Context, header, caption string, open *bool, content func()) ui.Element {
	return expanderWithParts(c, header, caption, open, content, func() {}, nil, false)
}

func expanderWithParts(c *ui.Context, header, caption string, open *bool, content func(), icon, trailing func(), disabled bool) ui.Element {
	t := TokensOf(c)
	// The expander is one rounded box holding the header and the content,
	// clipped to its corner as Fluent's Layer clips what it contains.
	box := ui.Column(c).Radius(ControlRadius).Clip()
	box.Children(func() {
		col := ui.CollapsibleBase(c, open)
		if disabled {
			col.Trigger.Disabled(true).DimDisabled(false)
		}
		// The header is 62 DIPs of the card's fill under a 1 DIP pad, which
		// shows what is behind it.
		col.Trigger.Height(ExpanderHeaderHeight+1).Padding(1, 0, 0, 0)
		col.Trigger.Children(func() {
			head := ui.Row(c).Height(ExpanderHeaderHeight).Grow(1).
				Background(t.Background.Card).AlignItems(ui.Center)
			if disabled {
				head.TextColor(t.Text.Disabled)
			}
			head.Children(func() {
				// The header keeps 48 DIPs at its start for an icon, and
				// insets the heading 13 DIPs from its top and foot.
				if icon != nil {
					slot := ui.Box(c).Width(ExpanderIconWidth).MinHeight(16).
						Justify(ui.Center).AlignItems(ui.Center)
					slot.Children(icon)
				} else {
					// Compose uses a 16 DIP spacer when icon == null.
					ui.Box(c).Width(16).MinHeight(16)
				}
				txt := ui.Column(c).PaddingY(13).MinWidth(0).Shrink(1).ClipX()
				txt.Children(func() {
					Body(ui.Text(c, header)).SingleLine()
					if caption != "" {
						captionColor := t.Text.Secondary
						if disabled {
							captionColor = t.Text.Disabled
						}
						Caption(ui.Text(c, caption)).TextColor(captionColor).SingleLine()
					}
				})
				// A spacer takes the room the header leaves, before the
				// chevron's button, which sits 8 DIPs from the end.
				ui.Box(c).Grow(1).Height(1)
				end := ui.Row(c).Shrink(0).PaddingRight(expanderChevronEnd).Gap(4).AlignItems(ui.Center)
				end.Children(func() {
					if trailing != nil {
						trailing()
					}
					// The chevron is a subtle icon only button: 32 DIPs
					// square, 4 rounded, filled as the header around it is
					// hovered. Fluent hands it the header's interaction
					// source, so the header answers for the button's states;
					// drawing it rather than making it a button of its own
					// keeps one click from opening the expander twice.
					btn := ui.Box(c).Size(expanderChevron, expanderChevron).Radius(ControlRadius).
						Justify(ui.Center).AlignItems(ui.Center)
					btn.Background(btn.AnimateColor("fill", expanderChevronFill(col.Trigger, t), quickAnim))
					// ChevronDown turns to point up as the expander opens,
					// over the duration its progress moves on.
					btn.Children(func() {
						ui.Icon(c, chevronDownSVG).FontSize(16).
							TextColor(btn.AnimateColor("ink", expanderChevronInk(col.Trigger, t), quickAnim)).
							Rotate(180 * col.Progress())
					})
				})
			})
		})
		// The card stroke under the header shows whether it is open.
		ui.Box(c).Height(1).FillWidth().Background(t.Stroke.Card)
		expanderPanel(c, col.Trigger, open, content)
	})
	return box
}

// expanderPanel builds the panel an expander opens, over Fluent's own
// durations rather than the 200 ms one CollapsibleBase owns: AnimatedVisibility
// grows it over MediumDuration on FastInvoke and shrinks it over
// QuickDuration on SoftDismiss, as the expander's enter and exit do. It draws
// nothing while the expander is shut and settled.
func expanderPanel(c *ui.Context, trigger ui.Element, open *bool, content func()) {
	// The curve depends on where the panel is going, so a panel opening as
	// another closes takes its own.
	a := ui.Animation{Duration: MediumDuration, Ease: quickEase}
	if !*open {
		a = ui.Animation{Duration: QuickDuration, Ease: ui.CubicBezier(1, 0, 1, 1)}
	}
	p := trigger.AnimateTo("panel", b2f(*open), a)
	if !*open && p == 0 {
		return
	}
	clip := ui.Column(c).Shrink(0)
	var inner ui.Element
	clip.Children(func() {
		inner = ui.Column(c).Shrink(0)
		inner.Children(func() {
			pad := ui.Column(c).Padding(0, 0, 1, 0)
			if content != nil {
				pad.Children(content)
			}
		})
	})
	if p < 1 {
		// The height the content had last frame, which grows as it opens:
		// the panel is clipped to the part of it that is showing.
		clip.ClipY().Height(p * inner.Bounds().H)
	}
}

// expanderChevronFill returns the fill of the box around an expander's
// chevron: the subtle fill as the pointer rests on the header, its tertiary
// one while the header is pressed, and none otherwise, as SubtleButton's
// hovered and pressed fills give them.
func expanderChevronFill(head ui.Element, t *Tokens) ui.Color {
	if head.IsDisabled() {
		return t.Subtle.Transparent
	}
	if head.Pressed() {
		return t.Subtle.Tertiary
	}
	if head.Hovered() {
		return t.Subtle.Secondary
	}
	return t.Subtle.Transparent
}

// expanderChevronInk returns the colour of the chevron itself, which
// subtleButtonColors keeps at the primary text colour until the header is
// pressed and names the secondary one.
func expanderChevronInk(head ui.Element, t *Tokens) ui.Color {
	if head.IsDisabled() {
		return t.Text.Disabled
	}
	if head.Pressed() {
		return t.Text.Secondary
	}
	return t.Text.Primary
}

// CardExpanderItem creates the clickable card Fluent puts in an expander's
// list: a heading with its caption under it, an optional icon before them and
// trailing content after, in the card's fill under a 1 DIP card stroke, with
// 4 DIP corners. It takes the secondary control fill under the gradient of
// borders.control while the pointer rests on it, and the tertiary one under
// stroke.control.default while pressed.
func CardExpanderItem(c *ui.Context, heading, caption string, action func()) ui.Element {
	return CardExpanderItemWithOptions(c, CardExpanderItemOptions{
		Heading: heading,
		Caption: caption,
		Icon:    func() {},
		OnClick: action,
	})
}

// CardExpanderItemOptions describes the slots of a card item in an expander
// list. It is the Go counterpart of Compose's CardExpanderItem overload that
// accepts icon, caption, trailing and dropdown content.
type CardExpanderItemOptions struct {
	Heading  string
	Caption  string
	Icon     func()
	Trailing func()
	Dropdown func()
	OnClick  func()
	Disabled bool
}

// CardExpanderItemWithOptions creates a configurable card item. A nil Icon
// uses Compose's 16 DIP compact spacer; a non-nil Icon reserves the standard
// 48 DIP leading slot, even when the function is empty.
func CardExpanderItemWithOptions(c *ui.Context, o CardExpanderItemOptions) ui.Element {
	t := TokensOf(c)
	card := ui.ButtonBase(c).Radius(ControlRadius).MinHeight(ExpanderHeaderHeight).
		DimDisabled(false).AlignItems(ui.Center)
	if o.Disabled {
		card.Disabled(true).DimDisabled(false)
	}
	fill, border, fg, capFg := t.Background.Card, t.Stroke.Card, t.Text.Primary, t.Text.Secondary
	if o.Disabled {
		fg, capFg = t.Text.Disabled, t.Text.Disabled
	}
	switch {
	case card.IsDisabled():
		// CardExpanderItem's disabled scheme keeps the card surface and
		// stroke while moving its heading and caption to text.disabled.
	case card.Pressed():
		fill, border, fg = t.Control.Tertiary, t.Stroke.Control, t.Text.Secondary
		capFg = t.Text.Tertiary
	case card.Hovered():
		fill, border = t.Control.Secondary, t.Stroke.Control
	}
	card.Background(card.AnimateColor("fill", fill, quickAnim)).
		TextColor(card.AnimateColor("content", fg, quickAnim))
	// Card's Layer paints its stroke inside the card's edge without
	// insetting what it holds, as BackgroundSizing.InnerBorderEdge keeps
	// it, so the stroke is painted rather than made a border of the box.
	edge := card.AnimateColor("border", border, quickAnim)
	// The stroke is a brush, not a colour: stroke.card.default at rest and
	// stroke.control.default pressed, which are SolidColor, but borders.control
	// while hovered (Expander.kt:311-314): the vertical gradient standard
	// buttons ring with, from stroke.control.default 90.58% down to its
	// secondary at the foot (Colors.kt:1048-1051, button.go's controlRing).
	// Compose does not animate a brush — Card reads borderBrush from the
	// state (Card.kt:92) while only its fill and content fade (Card.kt:72-80)
	// — so a one DIP stroke cannot be blended from a colour into a gradient:
	// the gradient takes the stroke once the hover has settled over
	// QuickDuration, and the solid colour shows on the way there.
	to := float32(0)
	if card.Hovered() && !card.Pressed() {
		to = 1
	}
	ring := card.AnimateTo("strokeRing", to, quickAnim)
	card.DrawOver(func(p *ui.Painter, r ui.Rect) {
		if ring > 0.999 {
			p.StrokePathGradient(ringPath(r, ControlRadius), 1, controlRing(t).gradient())
			return
		}
		p.Stroke(r, edge, ControlRadius, 1)
	})
	expanderItemContent(c, card, o, capFg)
	if o.OnClick != nil {
		card.OnClick(o.OnClick)
	}
	return card
}

// ExpanderItem shares the card's slots without the surrounding card stroke.
func ExpanderItem(c *ui.Context, o CardExpanderItemOptions) ui.Element {
	var row ui.Element
	if o.OnClick != nil {
		row = ui.ButtonBase(c).OnClick(o.OnClick).Justify(ui.Start)
	} else {
		row = ui.Row(c)
	}
	t := TokensOf(c)
	row.MinHeight(ExpanderHeaderHeight).AlignItems(ui.Center).Disabled(o.Disabled).Background(t.Background.CardSecondary)
	expanderItemContent(c, row, o, t.Text.Secondary)
	return row
}
func expanderItemContent(c *ui.Context, card ui.Element, o CardExpanderItemOptions, capFg ui.Color) {
	card.Children(func() {
		// ExpanderItemContent keeps the same 48 DIPs at its start for an
		// icon, then insets heading and caption 13 DIPs from top and foot.
		if o.Icon != nil {
			slot := ui.Box(c).Width(ExpanderIconWidth).MinHeight(16).
				Justify(ui.Center).AlignItems(ui.Center)
			slot.Children(o.Icon)
		} else {
			ui.Box(c).Width(16).MinHeight(16)
		}
		col := ui.Column(c).PaddingY(13).Grow(1).Shrink(1).MinWidth(0).ClipX()
		col.Children(func() {
			Body(ui.Text(c, o.Heading)).SingleLine()
			if o.Caption != "" {
				Caption(ui.Text(c, o.Caption)).SingleLine().
					TextColor(capFg)
			}
		})
		end := ui.Row(c).Shrink(0).AlignItems(ui.Center).PaddingRight(expanderChevronEnd)
		end.Children(func() {
			if o.Trailing != nil {
				o.Trailing()
			}
			if o.Dropdown != nil {
				// ExpanderItemContent gives the dropdown a four DIP leading
				// gap and a 32 DIP minimum slot.
				slot := ui.Row(c).MinWidth(expanderChevron).
					PaddingLeft(4).AlignItems(ui.Center)
				slot.Children(o.Dropdown)
			} else {
				// The no-dropdown overload still reserves the trailing eight
				// DIP spacer from ExpanderItemContent.
				ui.Box(c).Width(8).Height(1)
			}
		})
	})
}

// ExpanderCard creates an expander inside a card: an 8 DIP rounded surface of
// the card's fill and its stroke, holding Expander. Fluent has no such
// control — its CardExpanderItem is the clickable row above — so this is a
// convenience this library adds, for an expander a page wants to set apart.
func ExpanderCard(c *ui.Context, header string, open *bool, content func()) ui.Element {
	return expanderCard(c, ExpanderOptions{Header: header, Open: open, Content: content, Icon: func() {}})
}

// ExpanderCardWithOptions wraps the options-based expander in the additional
// card surface used by this library.
func ExpanderCardWithOptions(c *ui.Context, o ExpanderOptions) ui.Element {
	return expanderCard(c, o)
}

func expanderCard(c *ui.Context, o ExpanderOptions) ui.Element {
	t := TokensOf(c)
	card := ui.Column(c).Radius(8).Background(t.Background.Card)
	// The stroke is painted over the card's own edge, as the card above
	// paints it and as Fluent's layers keep BackgroundSizing.InnerBorderEdge
	// (Flyout.kt:319-330): a Border would take its DIP out of the box and
	// inset the expander it holds.
	card.DrawOver(func(p *ui.Painter, r ui.Rect) {
		p.Stroke(r, t.Stroke.Card, 8, 1)
	})
	card.Children(func() {
		ExpanderWithOptions(c, o)
	})
	return card
}

// chevronRightSVG is the chevron a closed section shows, turned a quarter
// as it opens.
var chevronRightSVG = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="12" viewBox="0 0 12 12"><path d="M4.5 2.5L8 6L4.5 9.5" fill="none" stroke="currentColor" stroke-width="1.3" stroke-linecap="round" stroke-linejoin="round"/></svg>`))
