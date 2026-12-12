package components

import (
	"github.com/egoist/mygo/ui"
	"time"
)

// Fluent's text field, as TextFieldDefaults draws it: a box 32 DIPs high and
// at least 64 wide (TextField.kt:784-785) with 4 DIP corners
// (Geometry.kt:110), filled with the control fill over a 1 DIP stroke
// (TextField.kt:647-658), its text 12 DIPs in (TextField.kt:590) in the
// primary text token, its caret in the same token and its selection in the
// accent at 40% (FluentTheme.kt:52-55). A 1 DIP line in the strong stroke
// runs along its foot, 2 DIPs of accent while it has the focus, and a
// disabled field keeps its rest fill, turns its text to the disabled token
// and drops the line (TextField.kt:362-394, 760-781). A focused field that
// holds text shows a clear button at its end, which empties it
// (TextField.kt:603-620).

// textFieldBorder is the 1 DIP stroke Fluent draws on the field's own edge.
// MyGo's Border draws inside the box where Fluent's border takes no room
// from the content, so what Fluent insets from the box's edge lands that
// much further in here: the paddings below give it back.
const textFieldBorder float32 = 1

// textAreaLines caps how many lines a text area grows to before it scrolls.
// Fluent's field takes any number of lines (TextField.kt:106, 186), so the
// cap sits far past what a field holds: MyGo needs a finite one to measure
// the area, and the text wraps at the field's width up to it
// (TextField.kt:590).
const textAreaLines = 1 << 12

// The buttons of a text box, the one an app attaches and the one that
// clears it, are 28 DIPs wide, 24 high and hold a 12 DIP icon, Fluent's
// smallest (TextBoxButton.kt:59, FontIcon.kt:404).
const (
	textBoxButtonWidth  float32 = 28
	textBoxButtonHeight float32 = 24
	textBoxButtonIcon   float32 = 12
)

// TextBox creates a Fluent text box editing *value. It shows a clear
// button at its end while it has the focus and holds text, which empties
// it (TextField.kt:603-620).
func TextBox(c *ui.Context, value *string) ui.Element {
	return textBoxWith(c, value, "", false)
}

// TextBoxWith creates a text box showing placeholder while it is empty.
func TextBoxWith(c *ui.Context, value *string, placeholder string) ui.Element {
	return textBoxWith(c, value, placeholder, false)
}

// TextBoxDisabled creates a text box that is disabled from its first
// frame, with Fluent's disabled fill: the rest one, with the disabled text
// and no bottom line.
func TextBoxDisabled(c *ui.Context, value *string, disabled bool) ui.Element {
	return textBoxWith(c, value, "", disabled)
}

func textBoxWith(c *ui.Context, value *string, placeholder string, disabled bool) ui.Element {
	return TextField(c, value, TextFieldOptions{Placeholder: placeholder, Disabled: disabled})
}

// TextFieldOptions decorates an input. Secure fields always use one line.
type TextFieldOptions struct {
	Header, Placeholder                              string
	Disabled, ReadOnly, Secure, Multiline, HideClear bool
	MinLines, MaxLines                               int
	Leading, Trailing                                func()
	OnSubmit                                         func()
}

func TextField(c *ui.Context, value *string, o TextFieldOptions) ui.Element {
	if o.Header != "" {
		col := ui.Column(c).Gap(4)
		col.Children(func() {
			Body(ui.Text(c, o.Header))
			o.Header = ""
			if TextField(c, value, o).Changed() {
				col.SetChanged()
			}
		})
		return col
	}
	box := ui.Row(c).MinWidth(64).Radius(ControlRadius).Clip().Shrink(0)
	return fieldInput(c, box, value, o)
}

func fieldInput(c *ui.Context, box ui.Element, value *string, o TextFieldOptions) ui.Element {
	disabled, placeholder := o.Disabled, o.Placeholder
	t := TokensOf(c)
	// The field is the row the text and the clear button share, as Fluent's
	// decoration box lays them out (TextField.kt:577-620): the text grows
	// and the button sits at the end while it shows.
	// Shrink(0) keeps the field its own height where the box around it is
	// shorter, as ButtonBase's row does.
	multi := o.Multiline && !o.Secure
	if !multi {
		box.Height(ControlHeight)
	}
	textFieldFace(box, t, disabled)
	box.Children(func() {
		if o.Leading != nil {
			ui.Row(c).PaddingLeft(8).AlignItems(ui.Center).Children(o.Leading)
		}
		var in ui.Element
		if multi {
			lo, hi := max(1, o.MinLines), o.MaxLines
			if hi <= 0 {
				hi = textAreaLines
			}
			in = ui.TextAreaBase(c.Key("input"), value).Lines(lo, max(lo, hi)).MinHeight(ControlHeight - 2*textFieldBorder).PaddingY(4 - textFieldBorder)
		} else {
			in = ui.TextInputBase(c.Key("input"), value)
			if o.Secure {
				in.Password()
			}
		}
		in.Grow(1).FocusRing(false).ReadOnly(o.ReadOnly)
		if o.OnSubmit != nil {
			in.OnSubmit(o.OnSubmit)
		}
		if disabled {
			in.Disabled(true).DimDisabled(false)
		}
		in.PaddingX(ControlPaddingX - textFieldBorder)
		textFieldInk(in, t, disabled)
		if placeholder != "" {
			in.Placeholder(placeholder).PlaceholderColor(textFieldPlaceholder(t, disabled))
		}
		// The field answers as one element: a caller reading the box's
		// Changed reads the input's, as TextBox returned the input before
		// the clear button shared its row (colorpicker.go:480-482).
		if in.Changed() {
			box.SetChanged()
		}
		// Fluent shows the clear button while the field has the focus and
		// holds text, and reserves its 28 DIPs and the 4 clear of the end
		// only then (TextField.kt:603-610).
		if !o.HideClear && !o.ReadOnly {
			textFieldClearButton(box, c, value, disabled)
		}
		if o.Trailing != nil {
			ui.Row(c.Key("trailing")).AlignItems(ui.Center).PaddingRight(3).Disabled(disabled).Children(o.Trailing)
		}
	})
	return box
}

// textFieldClearButton appends the clear button to a field's row while the
// field has the focus and holds text, and keeps its 28 DIPs and the 4 clear
// of the field's end only then (TextField.kt:603-610). The row is the
// field's box, so the button is its last child.
func textFieldClearButton(box ui.Element, c *ui.Context, value *string, disabled bool) {
	if disabled || *value == "" || !box.FocusWithin() {
		return
	}
	textBoxClear(c, box, value)
	box.PaddingRight(4 - textFieldBorder)
}

// textBoxClear creates the clear button of a text box: a 28 by 24 DIP
// TextBoxButton in the subtle scheme (TextBoxButton.kt:41-82, 59) holding
// the Dismiss cross at 12 DIPs (TextBoxButton.kt:236-246, FontIcon.kt:166,
// 404), which empties the field when it is clicked (TextField.kt:611-616).
func textBoxClear(c *ui.Context, box ui.Element, value *string) ui.Element {
	btn := ButtonContent(c, "", Subtle, func() {
		ui.Icon(c, textBoxClearSVG).FontSize(textBoxButtonIcon)
	})
	btn.PaddingX(0).Width(textBoxButtonWidth).Height(textBoxButtonHeight).Label("Clear")
	// Fluent's clear button is not focusable (TextBoxButton.kt:48, 65), so
	// pressing it leaves the caret in the field: KeepFocus holds it there.
	btn.KeepFocus()
	if btn.Clicked() {
		*value = ""
		box.SetChanged()
	}
	return btn
}

// textBoxClearSVG is the cross of the field's clear button: Fluent's Dismiss
// glyph at 12 DIPs (FontIcon.kt:166, 404), a regular-weight eight DIPs of
// ink with a one DIP stroke, as InfoBar's cross draws the same glyph at 16
// (infoBarDismissSVG).
var textBoxClearSVG = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="12" viewBox="0 0 12 12"><path d="M2.5 2.5L9.5 9.5M9.5 2.5L2.5 9.5" stroke="currentColor" stroke-width="1" stroke-linecap="round"/></svg>`))

// PasswordBox creates a text box that masks what the user types, as a
// bullet per character: Fluent's secure field hides every one of them but
// the last typed (TextField.kt:289-341, 792). It has no reveal button; the
// one ButtonDefaults names (TextBoxButton.kt:255-264) is not part of the
// field, but the clear button is: the secure field is clearable by default
// (TextField.kt:299-305, 334, 603-620).
func PasswordBox(c *ui.Context, value *string) ui.Element {
	return passwordBox(c, value, false)
}

// PasswordBoxDisabled creates a password box that is disabled from its
// first frame.
func PasswordBoxDisabled(c *ui.Context, value *string, disabled bool) ui.Element {
	return passwordBox(c, value, disabled)
}

func passwordBox(c *ui.Context, value *string, disabled bool) ui.Element {
	t := TokensOf(c)
	// The secure field is the text box's own decoration box (TextField.kt:299-341,
	// 577-620): the masked input grows over the field and the clear button
	// sits at its end while the field has the focus and holds text.
	box := ui.Row(c).Height(ControlHeight).MinWidth(64).Radius(ControlRadius).Clip().Shrink(0)
	textFieldFace(box, t, disabled)
	box.Children(func() {
		in := ui.TextInputBase(c, value).Grow(1).FocusRing(false).Password()
		if disabled {
			in.Disabled(true).DimDisabled(false)
		}
		in.PaddingX(ControlPaddingX - textFieldBorder)
		textFieldInk(in, t, disabled)
		if in.Changed() {
			box.SetChanged()
		}
		textFieldClearButton(box, c, value, disabled)
	})
	return box
}

// TextArea creates a Fluent text area editing *value, at least 64 DIPs
// wide and 32 tall, as Fluent's multiline field: the same box as the text
// box and the same 32 DIP least height (TextField.kt:785), its text wrapped
// at its width and as many lines tall as it holds, since Fluent's field
// takes any number of them (TextField.kt:106), 12 DIPs in and 4 down
// (TextField.kt:578-582, 590). It is clearable as the text box is: the
// button sits at the row's end, centred in the field (TextField.kt:603-620).
func TextArea(c *ui.Context, value *string) ui.Element {
	return textArea(c, value, false)
}

// TextAreaDisabled creates a text area that is disabled from its first
// frame.
func TextAreaDisabled(c *ui.Context, value *string, disabled bool) ui.Element {
	return textArea(c, value, disabled)
}

func textArea(c *ui.Context, value *string, disabled bool) ui.Element {
	t := TokensOf(c)
	// A multiline field is the same decoration box as the text box's
	// (TextField.kt:577-620): the area keeps its 64 DIP least width and 32
	// least height, its text grows over as many lines as it holds, and the
	// clear button sits at the row's end, centred in the field.
	box := ui.Row(c).MinWidth(64).Radius(ControlRadius).Clip().Shrink(0)
	textFieldFace(box, t, disabled)
	box.Children(func() {
		in := ui.TextAreaBase(c, value).Grow(1).FocusRing(false)
		if disabled {
			in.Disabled(true).DimDisabled(false)
		}
		// The row's border keeps a DIP of the area's least height on either
		// side, as it does of its padding.
		in.MinHeight(ControlHeight-2*textFieldBorder).Lines(1, textAreaLines).
			Padding(4-textFieldBorder, ControlPaddingX-textFieldBorder)
		textFieldInk(in, t, disabled)
		if in.Changed() {
			box.SetChanged()
		}
		textFieldClearButton(box, c, value, disabled)
	})
	return box
}

// textFieldInk colors what a text field holds, as Fluent's TextFieldColor
// does: the text in the primary token, the disabled token when disabled, the
// caret in the primary one in either state (cursorBrush is the default's
// copy, which the focused and disabled schemes do not override), and the
// selection in the accent at 40% (FluentTheme.kt:52-55).
func textFieldInk(in ui.Element, t *Tokens, disabled bool) {
	content := t.Text.Primary
	if disabled {
		content = t.Text.Disabled
	}
	in.CaretColor(t.Text.Primary).
		SelectionColor(t.Shades.Base.Alpha(0.4)).
		TextColor(content)
}

// textFieldPlaceholder returns the color of an empty field's placeholder:
// the secondary text token, the disabled one when the field is disabled
// (TextField.kt:366, 383-387).
func textFieldPlaceholder(t *Tokens, disabled bool) ui.Color {
	if disabled {
		return t.Text.Disabled
	}
	return t.Text.Secondary
}

// textFieldFace paints Fluent's field: the control fill, the secondary one
// while hovered, the active input fill while focused or pressed, a 1 DIP
// border in the control stroke, and the bottom line in the strong stroke at
// 1 DIP, in the accent at 2 DIPs while focused (TextField.kt:371-387,
// 760-781).
func textFieldFace(in ui.Element, t *Tokens, disabled bool) {
	bg, line, h := textFieldFill(in, t, disabled)
	in.Background(bg).Border(textFieldBorder, t.Stroke.Control)
	in.DrawOver(func(p *ui.Painter, r ui.Rect) {
		if h > 0 {
			p.Fill(ui.Rect{X: r.X, Y: r.Y + r.H - h, W: r.W, H: h}, line, 1)
		}
	})
}

// textFieldFill returns the fill, the bottom line color and its height of a
// field in the state e shows, as TextFieldDefaults.defaultTextFieldColors
// picks them: the focus first, then the press, then the hover, and a
// disabled field at rest (TextField.kt:116, 362-394).
func textFieldFill(e ui.Element, t *Tokens, disabled bool) (bg, line ui.Color, h float32) {
	bg, line, h = t.Control.Default, t.Stroke.ControlStrong, 1
	switch {
	case disabled:
		// The disabled scheme copies the default and drops the bottom line
		// alone, so the fill stays the rest one (TextField.kt:383-387).
		line, h = ui.Color{}, 0
	case e.FocusWithin() || e.Focused():
		bg, line, h = t.Control.InputActive, t.AccentFill.Default, 2
	case e.Pressed():
		// pressed = default.copy(fillColor = control.inputActive)
		// (TextField.kt:379-382).
		bg = t.Control.InputActive
	case e.Hovered():
		bg = t.Control.Secondary
	}
	return bg, line, h
}

// TextBoxButton creates a text box with a button at its end, as search or
// a submit beside a query. Fluent puts the button in the field's trailing
// row, 4 DIPs in from the end, and nothing divides the two: the box's fill,
// stroke and bottom line run under the button, and its four corners keep the
// control radius (TextField.kt:603-620, TextBoxButton.kt:41-79). The button
// is subtle, so it shows no face and no border until the pointer rests on it.
func TextBoxButton(c *ui.Context, value *string, label string, icon *ui.SVG) (box, button ui.Element) {
	t := TokensOf(c)
	box = ui.Row(c).Height(ControlHeight).MinWidth(64).Radius(ControlRadius).Clip()
	textFieldFace(box, t, false)
	box.Children(func() {
		in := ui.TextInputBase(c, value).Grow(1).FocusRing(false)
		in.PaddingX(ControlPaddingX - textFieldBorder)
		textFieldInk(in, t, false)
		// Fluent puts the clear button first in the field's trailing row
		// and keeps its 4 DIPs from the app's own button (TextField.kt:607-617).
		if in.Changed() {
			box.SetChanged()
		}
		if *value != "" && box.FocusWithin() {
			textBoxClear(c, box, value).MarginEnd(4)
		}
		button = ButtonContent(c.Key("action"), "", Subtle, func() {
			if icon != nil {
				ui.Icon(c, icon).FontSize(textBoxButtonIcon)
			} else {
				Caption(ui.Text(c, label)).SingleLine()
			}
		})
		button.KeepFocus().PaddingX(0).Width(textBoxButtonWidth).Height(textBoxButtonHeight).Label(label)
	})
	// The button keeps 4 DIPs clear of the field's end (TextField.kt:609).
	box.PaddingRight(4 - textFieldBorder)
	return box, button
}

// ToggleTextButton is a compact toggle for a field's trailing slot.
func ToggleTextButton(c *ui.Context, on *bool, label string, icon *ui.SVG) ui.Element {
	b := ui.ToggleBase(c, on).KeepFocus().Label(label)
	v := Subtle
	if *on {
		v = Accent
	}
	buttonBox(b, buttonLooks(TokensOf(c), v), false, ControlRadius, 0)
	return fieldAction(c, b, label, icon)
}

// RepeatTextBoxButton repeats while held, preserving the input's focus.
func RepeatTextBoxButton(c *ui.Context, label string, icon *ui.SVG, action func(), delay, interval time.Duration) ui.Element {
	b := ui.ButtonBase(c).KeepFocus().Label(label)
	buttonBox(b, buttonLooks(TokensOf(c), Subtle), false, ControlRadius, 0)
	if delay <= 0 {
		delay = RepeatDelay
	}
	if interval <= 0 {
		interval = RepeatInterval
	}
	repeatButtonPress(c, b, action, delay, interval)
	return fieldAction(c, b, label, icon)
}
func fieldAction(c *ui.Context, b ui.Element, label string, icon *ui.SVG) ui.Element {
	b.Size(textBoxButtonWidth, textBoxButtonHeight).Children(func() {
		if icon != nil {
			ui.Icon(c, icon).FontSize(textBoxButtonIcon)
		} else {
			Caption(ui.Text(c, label)).SingleLine()
		}
	})
	return b
}
