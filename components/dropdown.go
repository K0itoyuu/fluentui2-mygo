package components

import (
	"math"
	"slices"
	"strings"

	"github.com/egoist/mygo/ui"
)

// comboRowHeight is the height of a combo box's menu row, which
// ComboBoxItem sets at 36 DIPs (ComboBox.kt:203).
const comboRowHeight float32 = 36

// comboRowPaddingX is the 12 DIPs a row's label keeps from its start, which
// ComboBoxItem pads its text by (ComboBox.kt:223).
const comboRowPaddingX float32 = 12

// comboMenuChrome is the room Fluent's menu panel keeps around its rows on
// either side: the 4 DIPs of padding FlyoutContentLayout lays inside the
// menu's Layer (Dropdown.kt:158-159). The Layer's 1 DIP stroke takes no room
// of its own, drawn inside the box's edge (BackgroundSizing.InnerBorderEdge,
// Dropdown.kt:153-155), so the panel's box adds nothing for it.
const comboMenuChrome float32 = 2 * 4

// comboMenuPad is the padding a menu's panel asks for on either side: the 4
// DIPs Fluent's Layer pads less the 1 DIP MyGo's Border takes out of the
// box, so that the rows keep their 4 DIPs from the panel's edge and the
// panel's box is the size of the Layer's.
const comboMenuPad float32 = 4 - 1

// menuGap is the 4 DIPs DropdownMenuPositionProvider keeps between a trigger
// and the menu it hangs (Dropdown.kt:108, 119).
const menuGap float32 = 4

// comboMenuWidth is the width of the menu Fluent hangs under a combo box's
// trigger: the trigger's width plus 4 DIPs, which the source gives the
// panel's Column (ComboBox.kt:113-114), plus the panel's own room
// (comboMenuChrome). MyGo's Bounds reports the last frame, so a trigger it
// did not lay out yet, which it reports as 0 wide, takes the 128 DIP
// default width the source's drop down button keeps (ComboBox.kt:94).
func comboMenuWidth(triggerW float32) float32 {
	if triggerW <= 0 {
		triggerW = 128
	}
	return triggerW + 4 + comboMenuChrome
}

func comboPanel(panel, trigger ui.Element, t *Tokens, width float32) {
	overlaySurface(panel, t, ControlRadius).Border(1, t.Stroke.SurfaceFlyout).
		AttachTo(trigger, ui.AnchorBottom, ui.AnchorTop).Margin(menuGap, 0, 0, 0).
		Padding(comboMenuPad).MinWidth(width).Transition(dropMenuTransition)
}

// A chosen row marks its start with the 3 DIP accent bar Fluent's
// ComboBoxItem draws there, 16 DIPs tall resting and 12 while pressed
// (ComboBox.kt:191-226).
const (
	comboBarWidth   float32 = 3
	comboBarHeight  float32 = 16
	comboBarPressed float32 = 12
)

// comboBarAnim is how a chosen row's bar moves between its 16 DIPs at rest and
// its 12 while pressed: ComboBox.kt:216-217's animateDpAsState names no
// animationSpec, so it takes Compose's dpDefaultSpring, a spring of
// Spring.StiffnessMedium 1500 and Spring.DampingRatioNoBouncy 1. MyGo takes
// the damping coefficient 2*sqrt(k*m) that a spring of mass 1 needs instead,
// as checkMarkAnim does (checkbox.go).
var comboBarAnim = ui.Animation{Spring: ui.SpringOptions{Stiffness: 960, Damping: 2 * math.Sqrt(960)}}

// dropMenuTransition brings a drop-down's menu in and takes it away as
// Fluent's AnimatedVisibility does (Dropdown.kt:136-141): its enter is
// expandVertically over tween(ShortDuration, FastInvokeEasing) (:138-140),
// which grows the panel's box from no height to its own over FluentDuration's
// 187 ms (FluentDuration.kt:5) on CubicBezierEasing(0, 0, 0, 1)
// (FluentEasing.kt:12), its top where the layout put it and its content
// clipped to the box, as Compose's expandVertically grows one down from
// Alignment.Top. Its exit is fadeOut over the same 187 ms on
// FastDismissEasing (:141), an opacity alone, as flyoutEnter takes a flyout
// away (enter.go).
var dropMenuTransition = ui.ElementTransition{
	Duration: enterDuration,
	Ease:     quickEase,
	Enter:    &ui.Motion{Opacity: 1, Collapse: true},
	Exit:     &ui.Motion{Opacity: 0},
}

// comboTrigger paints e as the drop down button Fluent hangs a ComboBox on
// (ComboBox.kt:93-110), which is Button's own box: a 1 DIP borders.control
// ring, a vertical gradient over the page, with the fill inside it
// (BackgroundSizing.InnerBorderEdge, Button.kt:777), the fill and the ink
// moving over QuickDuration as animateColorAsState moves them
// (Button.kt:762-771). padLeft and padRight are the room the content keeps
// from either edge; it returns the content color it moves to, for what the
// element draws over itself.
//
// MyGo's border takes its DIP out of the content where Compose's border
// takes none, so the paddings ask for that DIP back.
func comboTrigger(e ui.Element, t *Tokens, padLeft, padRight float32) ui.Color {
	bg, fg, ring := buttonLooks(t, Standard).state(e, false)
	e.Radius(ControlRadius)
	content := e.AnimateColor("content", fg, quickAnim)
	e.TextColor(content)
	fill := e.AnimateColor("fill", bg, quickAnim)
	e.Border(1, ui.Color{R: 255, G: 255, B: 255, A: 255}).BorderLinearGradient(ring.gradient())
	e.Draw(func(p *ui.Painter, r ui.Rect) {
		p.Fill(ui.Rect{X: r.X + 1, Y: r.Y + 1, W: r.W - 2, H: r.H - 2}, fill, ControlRadius-1)
	})
	const ringWidth float32 = 1
	e.PaddingLeft(padLeft - ringWidth).PaddingRight(padRight - ringWidth)
	return content
}

// comboRow paints one row of a drop-down's menu as Fluent's ComboBoxItem
// does (ComboBox.kt:191-226): a 36 DIP Layer whose fill is the subtle
// transparent, taking the secondary fill under the pointer and the tertiary
// while pressed, and the secondary at rest when chosen, moving to the
// tertiary under the pointer and back to the secondary while pressed. A
// chosen row also draws its 3 DIP accent bar at its start.
func comboRow(item ui.Element, t *Tokens, chosen bool) {
	rest, hover, pressed := t.Subtle.Transparent, t.Subtle.Secondary, t.Subtle.Tertiary
	if chosen {
		// selectedItemColors (ComboBox.kt:150-168).
		rest, hover, pressed = t.Subtle.Secondary, t.Subtle.Tertiary, t.Subtle.Secondary
	}
	bg := rest
	switch {
	case item.Pressed():
		bg = pressed
	case item.Hovered():
		bg = hover
	case !chosen && item.Highlighted():
		// The source's ComboBoxItem has no state of its own for the row the
		// arrows rest on, so it takes the pointer's fill; a chosen row is
		// already filled and keeps its own.
		bg = hover
	}
	item.Background(item.AnimateColor("fill", bg, quickAnim))
	if !chosen {
		return
	}
	// One animation of the bar's height, as animateDpAsState runs it
	// (ComboBox.kt:216-217, 250-252); the fill above moves under a key of
	// its own.
	h := item.AnimateTo("indicator", comboBarHeight, comboBarAnim)
	if item.Pressed() {
		h = item.AnimateTo("indicator", comboBarPressed, comboBarAnim)
	}
	item.Draw(func(p *ui.Painter, r ui.Rect) {
		// At the row's own start, as ComboBoxItem draws it (ComboBox.kt:218-222).
		p.Fill(ui.Rect{X: r.X, Y: r.Y + (r.H-h)/2, W: comboBarWidth, H: h}, t.AccentFill.Default, 1.5)
	})
}

// Dropdown creates a drop-down choosing one of a list of strings into
// *selected, as Fluent's dropdown button.
func Dropdown(c *ui.Context, selected *string, options []string) ui.Element {
	return DropdownOf(c, selected, options, func(s string) string { return s })
}

// DropdownOf creates a drop-down of values of any comparable type, showing
// each by format.
//
// Its trigger is the drop down button Fluent's ComboBox is: 32 DIPs of the
// control fill inside a 1 DIP ring, its label 12 DIPs in and its chevron at
// the far end (ComboBox.kt:93-110, Button.kt:738-740).
func DropdownOf[T comparable](c *ui.Context, selected *T, options []T, format func(T) string) ui.Element {
	t := TokensOf(c)
	sel := ui.SelectBase(c, selected)
	trigger := sel.Trigger.Height(ControlHeight).Gap(ControlGap).Justify(ui.Start)
	// The label grows to fill what the chevron leaves, which puts the
	// chevron at the trigger's far end as the source's SpaceBetween does.
	comboTrigger(trigger, t, ControlPaddingX, ControlPaddingX)
	trigger.Children(func() {
		Body(ui.Text(c, format(*selected))).SingleLine().Grow(1)
		ui.Icon(c, chevronDownSVG).FontSize(12)
	})
	// Fluent's menu is as wide as its widest row's content alone, which
	// its Column takes from IntrinsicSize.Max (Dropdown.kt:163-167); the
	// trigger's width the framework keeps as the panel's minimum is the one
	// thing that would widen it, so it is cleared. Its box is that content
	// and the Layer's 4 DIP padding on either side (Dropdown.kt:158-159),
	// the 1 DIP stroke drawn inside it (Dropdown.kt:153-155), centred on the
	// trigger's middle and hung 4 DIPs below it, as
	// DropdownMenuPositionProvider places it (Dropdown.kt:104-105, 109-117).
	sel.Popup(func(panel ui.Element) {
		// A drop-down's menu comes in as Fluent brings it in: expandVertically
		// over 187 ms, FluentDuration.ShortDuration (FluentDuration.kt:5), on
		// FastInvokeEasing, CubicBezierEasing(0, 0, 0, 1)
		// (FluentEasing.kt:12), as Dropdown.kt:138-140 names them for its
		// AnimatedVisibility. Fluent grows that panel's own height from
		// nothing (expandVertically, clipped), its top on the trigger's foot.
		// AttachTo flips the popup above its trigger when it fits better there.
		comboPanel(panel, trigger, t, 0)
		for i, opt := range options {
			item := sel.Item(opt).Height(comboRowHeight).PaddingX(comboRowPaddingX).Radius(ControlRadius)
			// The source's Column keeps its rows 4 DIPs apart (Dropdown.kt:167),
			// so their 36 DIPs sit 40 apart.
			if i < len(options)-1 {
				item.Margin(0, 0, 4, 0)
			}
			comboRow(item, t, opt == *selected)
			item.Children(func() { Body(ui.Text(c, format(opt))).SingleLine() })
		}
	})
	return trigger
}

// ComboBox creates a combo box choosing a string among options, whose
// text filters them as the user types.
//
// Its trigger wears the drop down button Fluent's ComboBox takes
// (ComboBox.kt:93-110): the control fill inside the 1 DIP ring, the text 12
// DIPs in and the chevron 12 DIPs from the far end. Fluent's box is not a
// text field, so it draws no bottom line under the text.
func ComboBox(c *ui.Context, selected *string, options []string) ui.Element {
	return ComboBoxWithOptions(c, selected, options, ComboBoxOptions{})
}

// ComboBoxOptions defaults to editable text with prefix-first filtering.
type ComboBoxOptions struct {
	Header, Placeholder  string
	SelectOnly, Disabled bool
}

func ComboBoxWithOptions(c *ui.Context, selected *string, options []string, o ComboBoxOptions) ui.Element {
	if o.Header != "" {
		col := ui.Column(c).Gap(4)
		col.Children(func() {
			Body(ui.Text(c, o.Header))
			o.Header = ""
			if ComboBoxWithOptions(c, selected, options, o).Changed() {
				col.SetChanged()
			}
		})
		return col
	}
	if o.SelectOnly {
		return DropdownOf(c, selected, options, func(s string) string {
			if s == "" {
				return o.Placeholder
			}
			return s
		}).Disabled(o.Disabled)
	}
	t := TokensOf(c)
	cb := ui.ComboboxBase(c, selected)
	in := cb.Input.Height(ControlHeight).Radius(ControlRadius).FocusRing(false)
	in.Disabled(o.Disabled).Placeholder(o.Placeholder).PlaceholderColor(textFieldPlaceholder(t, o.Disabled))
	// The text keeps a 12 DIP inset and the chevron's 12 DIPs beyond it,
	// as the button's 12 DIP padding and its icon leave (Button.kt:738).
	content := comboTrigger(in, t, ControlPaddingX, ControlPaddingX+12)
	in.DrawOver(func(p *ui.Painter, r ui.Rect) {
		// The chevron's 12 DIP box ends 12 DIPs from the trigger's edge: r
		// is inside the ring's DIP, hence the extra one.
		chevronDown(p, ui.Rect{X: r.X + r.W - 23, Y: r.Y + (r.H-12)/2, W: 12, H: 12}, content, 1.2)
	})
	// The menu keeps 4 DIPs more than the trigger it hangs under
	// (ComboBox.kt:113-114): the width the last frame measured, and a new
	// trigger's default 128 (ComboBox.kt:94) until a frame has measured it.
	// That width is the menu's own box, the Layer's 4 DIP padding and the
	// stroke inside it included (Dropdown.kt:153-159), so MyGo's Border is
	// paid for out of the padding (comboMenuPad). The provider centres it on
	// the trigger's middle and hangs it 4 DIPs below (Dropdown.kt:104-105,
	// 109-117).
	menuW := comboMenuWidth(in.Bounds().W)
	cb.Popup(func(panel ui.Element) {
		if cb.Filtering() && *selected != "" {
			filter := ui.Local(panel, "filter", func() comboFilter { return comboFilter{} })
			options = filter.match(options, *selected)
		}
		// A combo box's menu is a DropdownMenu of its own (ComboBox.kt:113-117),
		// so it comes in and goes as the drop down's does: 187 ms on
		// FastInvoke growing it from no height (Dropdown.kt:138-140,
		// FluentDuration.kt:5, FluentEasing.kt:12), and the same 187 ms of
		// FastDismiss taking it away in a fade (Dropdown.kt:141).
		// ComboBox.kt:117 offsets the menu by minus the trigger's height and
		// 6 more, so Fluent opens it above the trigger; MyGo hangs it below
		// (README's drop-down menu note), and grows it down from its own top
		// wherever the framework does put a panel above its anchor.
		comboPanel(panel, in, t, menuW)
		for i, opt := range options {
			item := cb.Item(opt).Height(comboRowHeight).PaddingX(comboRowPaddingX).Radius(ControlRadius)
			// Rows 4 DIPs apart, Dropdown.kt:167.
			if i < len(options)-1 {
				item.Margin(0, 0, 4, 0)
			}
			comboRow(item, t, opt == *selected)
			item.Children(func() { Body(ui.Text(c, opt)) })
		}
	})
	// A combobox reports the option chosen, rather than writing the field's
	// text it was handed: the choice is the app's to take.
	if chosen, ok := cb.Chosen(); ok {
		if *selected != chosen {
			*selected = chosen
			in.SetChanged()
		}
	}
	return cb.Input
}

type comboFilter struct {
	query                          string
	options, lower, matches, other []string
}

func (f *comboFilter) match(options []string, query string) []string {
	// The caller can edit a slice in place, so compare against a snapshot.
	if !slices.Equal(options, f.options) {
		*f = comboFilter{options: slices.Clone(options), lower: make([]string, len(options))}
		for i, opt := range options {
			f.lower[i] = strings.ToLower(opt)
		}
	} else if f.query == query {
		return f.matches
	}
	f.query = query
	q := strings.ToLower(query)
	f.matches, f.other = f.matches[:0], f.other[:0]
	for i, opt := range f.lower {
		switch strings.Index(opt, q) {
		case -1:
			continue
		case 0:
			f.matches = append(f.matches, options[i])
		default:
			f.other = append(f.other, options[i])
		}
	}
	f.matches = append(f.matches, f.other...)
	return f.matches
}

// AutoSuggestBox creates a text field suggesting suggestions as the user
// types, as Fluent's auto suggest box: a 32 DIP field of Fluent's look, its
// text 12 DIPs in from the field's edge, and the suggestions in a flyout
// below it.
//
// Fluent shows a field's focus in its bottom line, which turns 2 DIPs of
// accent, and rings nothing around it (TextField.kt:590, 371-387, 760-781),
// so the box draws no focus ring of its own.
func AutoSuggestBox(c *ui.Context, value *string, suggestions []string) ui.Element {
	t := TokensOf(c)
	// The field is the row Fluent's decoration box lays out
	// (TextField.kt:577-620): the text grows and the clear button sits at
	// the end while the field has the focus and holds text.
	box := ui.Row(c).Height(ControlHeight).MinWidth(64).Radius(ControlRadius).Clip().Shrink(0)
	textFieldFace(box, t, false)
	box.Children(func() {
		in := ui.Autocomplete(c, value, suggestions).Grow(1).FocusRing(false)
		// The framework's autocomplete paints a field of its own; the row
		// above is Fluent's, so its is cleared, as splitbutton.go clears a
		// button's face.
		in.Background(ui.Color{}).Border(0, ui.Color{})
		// The 1 DIP stroke takes one of the field's 12 DIPs, as it does in
		// every TextField of the library (textbox.go, TextField.kt:590, 655).
		in.PaddingX(ControlPaddingX - textFieldBorder)
		if in.Changed() {
			box.SetChanged()
		}
		textFieldClearButton(box, c, value, false)
	})
	return box
}

// SearchBox creates a Fluent search box with a search glyph.
func SearchBox(c *ui.Context, query *string) ui.Element {
	t := TokensOf(c)
	box := ui.Row(c).Height(ControlHeight).Radius(ControlRadius).
		Background(t.Control.Default).Border(1, t.Stroke.Control).PaddingX(11).Gap(8)
	box.Children(func() {
		ui.Icon(c, searchSVG).FontSize(14).TextColor(t.Text.Secondary)
		in := ui.TextInputBase(c, query).Grow(1).TextColor(t.Text.Primary).FocusRing(false)
		if in.Changed() {
			box.SetChanged()
		}
		textFieldClearButton(box, c, query, false)
	})
	return box
}

var searchSVG = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" viewBox="0 0 16 16"><circle cx="6.8" cy="6.8" r="4.4" fill="none" stroke="currentColor" stroke-width="1.4"/><path d="M10.2 10.2L14 14" stroke="currentColor" stroke-width="1.4" stroke-linecap="round"/></svg>`))
