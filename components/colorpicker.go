package components

import (
	"math"
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"
)

// The metrics of Fluent's color picker, in MyGo's DIPs.
const (
	// ColorPickerWidth is the width of the picker's column of controls.
	ColorPickerWidth float32 = 312
	// ColorSpectrumSize is the width and height of the square spectrum.
	ColorSpectrumSize float32 = 256
	// ColorPreviewWidth is the width of the swatch beside the spectrum.
	ColorPreviewWidth float32 = 44
	// ColorFieldWidth is the width of a value box.
	ColorFieldWidth float32 = 120
	// ColorSliderGap is the space above the value slider, which Fluent
	// leaves for the spectrum's dot.
	ColorSliderGap float32 = 21
	// ColorPickerGap is the space between two rows of fields.
	ColorPickerGap float32 = 12
)

// hueStops is the spectrum's hue across its width, as
// Brush.horizontalGradient(Red, Yellow, Green, Cyan, Blue, Magenta, Red).
var hueStops = []ui.GradientStop{
	{Color: ui.Hex("#FF0000"), At: 0},
	{Color: ui.Hex("#FFFF00"), At: 1.0 / 6},
	{Color: ui.Hex("#00FF00"), At: 2.0 / 6},
	{Color: ui.Hex("#00FFFF"), At: 3.0 / 6},
	{Color: ui.Hex("#0000FF"), At: 4.0 / 6},
	{Color: ui.Hex("#FF00FF"), At: 5.0 / 6},
	{Color: ui.Hex("#FF0000"), At: 1},
}

// ColorWell creates a swatch of *color that opens Fluent's color picker.
func ColorWell(c *ui.Context, color *ui.Color) ui.Element {
	t := TokensOf(c)
	well := ui.ColorWell(c, color).Radius(4).Border(1, t.Stroke.Control)
	return well
}

// ColorPickerState is what a color picker is built with and keeps between
// frames: the boxes' format and the menu's being open, which it holds for the
// next frame, and the choices Alpha, More and Round, which a caller sets once
// as it would pass ColorPicker's own parameters.
type ColorPickerState struct {
	HSV        bool
	FormatOpen bool
	// Alpha adds Fluent's opacity rail under the value one, which
	// ColorPicker leaves out unless alphaEnabled says so.
	Alpha bool
	// More shows the More button that folds the boxes away, as
	// moreButtonVisible does.
	More bool
	// Open says the More button has been pressed, which shows the boxes
	// again; ColorPickerWith keeps it, since the button toggles it.
	Open bool
	// Round draws the round spectrum in place of the square one, still 256
	// DIPs on a side, as ColorSpectrum.Round does. It is an option the picker
	// is built with rather than state it keeps, and lives here beside Alpha
	// and More for the same reason: one value tells every frame what to draw.
	Round bool
}

// ColorPicker creates Fluent's color picker: a 256 DIP square spectrum, the
// swatch beside it, the value slider under them, and the hex, RGB and value
// boxes, all in the 312 DIP column ColorPicker draws. It paints no card of its
// own, as the Composable does not: the column is what a caller puts in one. Its
// format button stays shut; ColorPickerWith keeps the state that opens it.
func ColorPicker(c *ui.Context, color *ui.Color) ui.Element {
	return colorPicker(c, color, nil)
}

// ColorPickerWith creates Fluent's color picker whose format button opens a
// menu of RGB and HSV, switching the boxes under it, as DropDownButton and
// ColorTextField do. A nil state leaves the button shut, as ColorPicker.
func ColorPickerWith(c *ui.Context, color *ui.Color, st *ColorPickerState) ui.Element {
	return colorPicker(c, color, st)
}

func colorPicker(c *ui.Context, color *ui.Color, st *ColorPickerState) ui.Element {
	before := *color
	col := ui.Column(c).Width(ColorPickerWidth)

	t := TokensOf(c)
	format := "RGB"
	if st != nil && st.HSV {
		format = "HSV"
	}
	col.Children(func() {
		hue, saturation, value := ColorToHSV(*color)
		row := ui.Row(c)
		row.Children(func() {
			// The spectrum is the square one unless the state asks for the
			// round, as ColorSpectrum.Round does; both are 256 DIPs.
			if st != nil && st.Round {
				RoundColorSpectrum(c, color, ColorSpectrumSize)
			} else {
				squareSpectrum(c, color, hue, saturation, value, ColorSpectrumSize)
			}
			ui.Spacer(c)
			// The swatch is 44 DIPs wide and 256 tall, at the row's end,
			// over the checker when the picker asked for alpha, as its
			// Layer takes alphaBackground for alphaEnabled.
			colorSwatch(c, *color, st != nil && st.Alpha)
		})
		ui.Box(c).Height(ColorSliderGap)
		colorValueSlider(c, color, hue, saturation)
		if st != nil && st.Alpha {
			colorAlphaSlider(c, color)
		}
		ui.Box(c).Height(20)
		// The More button folds the boxes away: until it is pressed the
		// column ends after it, as ColorPicker returns from its column
		// while moreButtonVisible is set and expanded is not.
		if st != nil && st.More {
			// More points its chevron down and Less turns it up, the one
			// glyph rotated, as the expander's chevron turns.
			label := "More"
			turn := float32(0)
			if st.Open {
				label, turn = "Less", 180
			}
			// The button keeps the transparent fill of a subtle button
			// in every state: ColorPicker hands subtleButtonColors a
			// default of subtleFill.transparent and overrides only the
			// content colour, so a hover lightens the words rather than
			// washing them in a fill.
			more := ui.ButtonBase(c).Height(ControlHeight).Radius(ControlRadius).
				PaddingX(ControlPaddingX).Gap(4).AlignItems(ui.Center).DimDisabled(false)
			more.Background(t.Subtle.Transparent)
			more.TextColor(contentStates(more, t.Text.Primary, t.Text.Secondary, t.Text.Tertiary))
			more.Children(func() {
				Body(ui.Text(c, label))
				ui.Icon(c, chevronDownSVG).FontSize(12).Rotate(turn)
			})
			more.Label(label).AlignSelf(ui.End)
			if more.Clicked() {
				st.Open = !st.Open
			}
			if !st.Open {
				return
			}
		}
		fields := ui.Column(c).Gap(ColorPickerGap)
		fields.Children(func() {
			top := ui.Row(c).AlignItems(ui.Center)
			top.Children(func() {
				// The format button is a drop down button 120 wide, the
				// hex box at the row's end.
				dd := ui.ButtonBase(c).Width(ColorFieldWidth).Height(ControlHeight).
					PaddingX(11).Radius(ControlRadius).Gap(8).
					Justify(ui.Start).AlignItems(ui.Center).DimDisabled(false)
				dd.Background(states(dd, t.Control.Default, t.Control.Secondary, t.Control.Tertiary)).
					Border(1, t.Stroke.Control).TextColor(t.Text.Primary)
				dd.Children(func() {
					Body(ui.Text(c, format)).Grow(1).SingleLine()
					ui.Icon(c, chevronDownSVG).FontSize(12)
				})
				dd.Label("Color format")
				if st != nil {
					if dd.Clicked() {
						st.FormatOpen = !st.FormatOpen
					}
					// The menu opens below the button, 120 DIPs wide, the
					// format showing checked, as MenuFlyout draws it.
					rgb, hsvItem := !st.HSV, st.HSV
					MenuFlyout(c, dd, &st.FormatOpen, ColorFieldWidth, []MenuItem{
						{Label: "RGB", Checked: &rgb, Action: func() {
							st.HSV = false
							st.FormatOpen = false
						}},
						{Label: "HSV", Checked: &hsvItem, Action: func() {
							st.HSV = true
							st.FormatOpen = false
						}},
					})
				}
				ui.Spacer(c)
				HexColorTextField(c, color, st != nil && st.Alpha)
			})
			if st != nil && st.HSV {
				colorNumber(c, "Hue", int(hue), 0, 360, "", func(v int) {
					setHSV(color, float32(v), saturation, value)
				})
				colorNumber(c, "Saturation", int(saturation*100), 0, 100, "", func(v int) {
					setHSV(color, hue, float32(v)/100, value)
				})
				colorNumber(c, "Value", int(value*100), 0, 100, "", func(v int) {
					setHSV(color, hue, saturation, float32(v)/100)
				})
			} else {
				r, g, b := color.R, color.G, color.B
				colorNumber(c, "Red", int(r), 0, 255, "", func(v int) {
					color.R = uint8(v)
				})
				colorNumber(c, "Green", int(g), 0, 255, "", func(v int) {
					color.G = uint8(v)
				})
				colorNumber(c, "Blue", int(b), 0, 255, "", func(v int) {
					color.B = uint8(v)
				})
			}
			// The opacity box comes last, under the channels in either
			// format, and shows the colour's own alpha, as ColorPicker's
			// does with the suffix "%".
			if st != nil && st.Alpha {
				colorNumber(c, "Opacity", int(float32(color.A)/255*100), 0, 100, "%", func(v int) {
					color.A = uint8(math.Round(float64(v) * 255 / 100))
				})
			}
		})
	})
	if before != *color {
		col.SetChanged()
	}
	return col
}

func setHSV(color *ui.Color, h, s, v float32) {
	next := ColorFromHSV(h, s, v)
	next.A = color.A
	*color = next
}

// The squares of the transparency checker ColorPicker's alphaBackground draws
// under a colour that has alpha: alphaCell DIPs on a side, every other one in
// every other row, in Gray at a fifth of its strength, so that the squares
// stand a little clear of whatever is behind them without painting a board of
// their own.
const alphaCell float32 = 4

// colorLabelGap is how far the picker's label pops above the dot it names:
// LabelPopup places its panel 24 DIPs over the anchor's top, the anchor being
// the dot's own box (ColorPicker.kt:627-645).
const colorLabelGap float32 = 24

var alphaSquare = ui.Color{A: 51, R: 128, G: 128, B: 128}

// checkerBoard paints the transparency checker under r: every other square
// alphaCell DIPs wide in alphaSquare, the rest left clear, as alphaBackground
// draws its points with square caps 4 DIPs on a side.
func checkerBoard(p *ui.Painter, r ui.Rect, cell float32) {
	rows := int(math.Round(float64(r.H / cell)))
	cols := int(math.Round(float64(r.W / cell)))
	for row := 0; row < rows; row++ {
		for col := 0; col < cols; col++ {
			if (row+col)%2 == 0 {
				continue
			}
			p.Fill(ui.Rect{
				X: r.X + float32(col)*cell, Y: r.Y + float32(row)*cell,
				W: cell, H: cell,
			}, alphaSquare, 0)
		}
	}
}

// colorSwatch shows a colour in the 44 DIP wide, 256 tall box beside the
// spectrum, over the transparency checker when checker is set, so that a
// colour with alpha reads as the squares through it, as the picker's Layer
// does with alphaBackground.
func colorSwatch(c *ui.Context, color ui.Color, checker bool) ui.Element {
	t := TokensOf(c)
	box := ui.Box(c).Width(ColorPreviewWidth).Height(ColorSpectrumSize)
	if checker {
		box.Draw(func(p *ui.Painter, r ui.Rect) {
			p.Clip(r, ControlRadius, func() {
				checkerBoard(p, r, alphaCell)
				p.Fill(r, color, 0)
			})
		})
	} else {
		box.Radius(ControlRadius).Background(color)
	}
	// The swatch is a Layer of that colour, whose defaults are control's 4 DIP
	// corners under a 1 DIP stroke.card.default (ColorPicker.kt:120-130,
	// Layer.kt:94-101): the stroke lies on the swatch's own edge, the
	// background running under it to the outer edge.
	box.DrawOver(func(p *ui.Painter, r ui.Rect) {
		p.Stroke(r, t.Stroke.Card, ControlRadius, 1)
	})
	return box
}

// RoundColorSpectrum creates Fluent's round spectrum: a circle whose angle
// around its middle is the hue and whose distance from that middle is the
// saturation, at full value, as RoundColorSpectrum's getColorFromPosition
// reads a press. A press or drag inside the circle picks the colour under it;
// the 16 DIP dot marks the colour *color holds.
func RoundColorSpectrum(c *ui.Context, color *ui.Color, size float32) ui.Element {
	if size <= 0 {
		size = ColorSpectrumSize
	}
	t := TokensOf(c)
	ring := ui.Box(c).Size(size, size).Radius(size / 2)
	ring.Label("Round color spectrum")
	radius := size / 2
	if x, y, over := ring.PointerPosition(); over && ring.Pressed() {
		// The turn starts at the right and goes clockwise, as the sweep the
		// circle is painted with does: with the screen's y growing downwards,
		// atan2 of dy over dx measures that angle, and the saturation is how
		// far the press sits from the middle over the radius. RoundColorSpectrum's
		// own getColorFromPosition reads the angle with its arguments the other
		// way round, which puts hue 0 at the bottom while its sweep paints red
		// at the right and its dot marks it there; this takes the paint's
		// reading so that the dot a press leaves sits under the press.
		dx, dy := x-radius, y-radius
		dist := float32(math.Sqrt(float64(dx*dx + dy*dy)))
		angle := float32(math.Mod((math.Atan2(float64(dy), float64(dx))/(2*math.Pi)+1)*360, 360))
		if dist <= radius {
			before := *color
			setHSV(color, angle, min(1, dist/radius), 1)
			if before != *color {
				ring.SetChanged()
			}
		}
	}
	ring.Draw(func(p *ui.Painter, r ui.Rect) {
		// The circle is painted as a conic sweep of every hue around the
		// middle, then washed white from the middle out so that the centre
		// goes pale and the rim keeps its hue, which is what the distance
		// as saturation means. The sweep starts at the right, as Compose's
		// sweepGradient does, so red is at its right hand edge.
		cx, cy := r.X+r.W/2, r.Y+r.H/2
		p.FillConicGradient(r, ui.ConicGradient{Stops: hueStops, Angle: 90}, r.W/2)
		p.FillRadialGradient(r, ui.RadialGradient{
			Stops: []ui.GradientStop{
				{Color: ui.Hex("#FFFFFF"), At: 0},
				{Color: ui.Color{A: 0}, At: 1},
			},
			Radius: r.W / 2,
		}, r.W/2)
		hue, saturation, _ := ColorToHSV(*color)
		// The dot sits at the angle the hue names, out at the saturation, as
		// getPositionFromColor places it: the hue turns from the right.
		a := float64(hue) / 360 * 2 * math.Pi
		dotX := cx + float32(math.Cos(a))*saturation*radius
		dotY := cy + float32(math.Sin(a))*saturation*radius
		marker := ui.Hex("#FFFFFF")
		if colorLuminance(*color) > 0.5 {
			marker = ui.Hex("#000000")
		}
		// The circle clips the dot, as the Layer it is drawn in does, so that
		// a dot at the rim shows only the part of it inside.
		p.Clip(r, radius, func() {
			p.Stroke(ui.Rect{X: dotX - 8, Y: dotY - 8, W: 16, H: 16}, marker, 8, 2)
		})
		// The dot names the colour over it, as the square one's does.
		tooltipChip(p, t, ColorHex(*color), dotX, dotY-8-colorLabelGap)
	})
	return ring
}

// SquareColorSpectrum creates Fluent's square spectrum: the hue across its
// width, white down it, and the 16 DIP dot of *color ringed in black or white,
// as ColorSpectrum.Square draws it. A press or drag inside picks the hue of its
// column and the saturation of its row, at the colour's own value, so that
// picking from it keeps the value a slider set. A size of 0 is the picker's
// 256 DIPs.
func SquareColorSpectrum(c *ui.Context, color *ui.Color, size float32) ui.Element {
	if size <= 0 {
		size = ColorSpectrumSize
	}
	hue, saturation, value := ColorToHSV(*color)
	return squareSpectrum(c, color, hue, saturation, value, size)
}

// squareSpectrum draws Fluent's square spectrum: the hue across its width,
// white down it, and the 16 DIP dot of *color ringed in black or white.
func squareSpectrum(c *ui.Context, color *ui.Color, hue, saturation, value, size float32) ui.Element {
	t := TokensOf(c)
	spec := ui.Box(c).Size(size, size)
	spec.Label("Color spectrum")
	// A press or a drag across the square picks the hue of the pointer's
	// column and the saturation of its row, at the slider's value.
	if x, y, over := spec.PointerPosition(); over && spec.Pressed() {
		nh := clampf(x/size, 0, 1) * 360
		ns := 1 - clampf(y/size, 0, 1)
		before := *color
		setHSV(color, nh, ns, value)
		if before != *color {
			spec.SetChanged()
		}
		hue, saturation = nh, ns
	}
	spec.Draw(func(p *ui.Painter, r ui.Rect) {
		// The spectrum is a Layer too, so it takes control's 4 DIP corners
		// under the 1 DIP stroke.card.default (Layer.kt:94-101) that
		// ColorSpectrum.Square's canvas fills inside (ColorPicker.kt:823-827).
		box := ui.Rect{X: r.X, Y: r.Y, W: r.W, H: r.H}
		p.Clip(box, ControlRadius, func() {
			p.FillGradient(box, ui.LinearGradient{Angle: 90, Stops: hueStops}, 0)
			p.FillGradient(box, ui.LinearGradient{Angle: 180, From: ui.Color{}, To: ui.Hex("#FFFFFF")}, 0)
		})
		p.Stroke(box, t.Stroke.Card, ControlRadius, 1)
		// The dot is 16 DIPs across, ringed 2 DIPs thick, in the colour
		// that reads over the spectrum beneath it.
		ring := ui.Hex("#FFFFFF")
		if colorLuminance(*color) > 0.5 {
			ring = ui.Hex("#000000")
		}
		cx := r.X + hue/360*r.W
		cy := r.Y + (1-saturation)*r.H
		p.Stroke(ui.Rect{X: cx - 8, Y: cy - 8, W: 16, H: 16}, ring, 8, 2)
		// The dot names the colour in a label over it, which Fluent pops
		// from the first frame rather than only while a drag lasts.
		tooltipChip(p, t, ColorHex(*color), cx, cy-8-colorLabelGap)
	})
	return spec
}

// colorAlphaSlider draws Fluent's opacity rail: a 12 DIP rail of *color from
// nothing to solid over a checkered board, so that a colour's own alpha shows
// as the squares through it, with the 22 DIP thumb Fluent draws on sliders.
func colorAlphaSlider(c *ui.Context, color *ui.Color) {
	t := TokensOf(c)
	s := ui.Box(c).Width(ColorPickerWidth).Height(ControlHeight)
	s.Label("Opacity")
	if x, _, over := s.PointerPosition(); over && s.Pressed() {
		a := clampf((x-11)/(ColorPickerWidth-22), 0, 1)
		color.A = uint8(a * 255)
	}
	pressed, hovered := s.Pressed(), s.Hovered()
	s.Draw(func(p *ui.Painter, r ui.Rect) {
		cy := r.Y + r.H/2
		rail := ui.Rect{X: r.X, Y: cy - 6, W: r.W, H: 12}
		// The board under the rail is the transparency checker, so that a
		// half-transparent colour reads as half the squares showing
		// through it.
		p.Clip(rail, 6, func() {
			checkerBoard(p, rail, alphaCell)
		})
		// The rail itself runs from the colour at nothing to the colour as
		// it is, over that board.
		solid := *color
		solid.A = 255
		none := solid
		none.A = 0
		p.FillGradient(rail, ui.LinearGradient{Angle: 90, From: none, To: solid}, 6)
		// The thumb is the control solid, ringed in the control stroke, its
		// bullet in the text colour, as the value slider's is.
		a := float32(float64(color.A)) / 255
		x := r.X + thumbCenter(a, r.W)
		const rim = float32(22)
		thumb := ui.Rect{X: x - rim/2, Y: cy - rim/2, W: rim, H: rim}
		p.Fill(thumb, t.ControlSolid, rim/2)
		p.Stroke(thumb, t.Stroke.Control, rim/2, 1)
		d := float32(12)
		ink := t.Text.Primary
		switch {
		case pressed:
			d = 10
			// ColorPicker hands SliderDefaults.Thumb only the colour its
			// inner thumb rests in, so pressed it keeps the dragging colour
			// those defaults name, fillAccent.tertiary (Slider.kt:688-690,
			// 744-747), rather than the resting one.
			ink = t.AccentFill.Tertiary
		case hovered:
			d = 14
		}
		p.Fill(ui.Rect{X: x - d/2, Y: cy - d/2, W: d, H: d}, ink, d/2)
		// The rail names its own opacity over the thumb while it is dragged,
		// as its label does.
		if pressed {
			pct := strconv.Itoa(int(math.Round(float64(a) * 100)))
			tooltipChip(p, t, pct+"% Opacity", x, cy-11-tooltipGap)
		}
	})
}

// colorValueSlider draws the value slider: a 12 DIP rail from black to the
// hue at full value, and the 22 DIP thumb Fluent draws on sliders.
func colorValueSlider(c *ui.Context, color *ui.Color, hue, saturation float32) {
	t := TokensOf(c)
	s := ui.Box(c).Width(ColorPickerWidth).Height(ControlHeight)
	s.Label("Value")
	// A press maps the pointer to the value between the thumb's two ends, as
	// Fluent's offsetToFraction insets it by the thumb's 11 DIP radius.
	if x, _, over := s.PointerPosition(); over && s.Pressed() {
		setHSV(color, hue, saturation, clampf((x-11)/(ColorPickerWidth-22), 0, 1))
	}
	pressed, hovered := s.Pressed(), s.Hovered()
	s.Draw(func(p *ui.Painter, r ui.Rect) {
		_, _, value := ColorToHSV(*color)
		cy := r.Y + r.H/2
		rail := ui.Rect{X: r.X, Y: cy - 6, W: r.W, H: 12}
		p.FillGradient(rail, ui.LinearGradient{Angle: 90, From: ui.Hex("#000000"), To: ColorFromHSV(hue, saturation, 1)}, 6)
		// The thumb is the control solid, ringed in the control stroke, its
		// 12 DIP bullet in the text colour: 14 hovered, 10 pressed.
		x := r.X + thumbCenter(value, r.W)
		const rim = float32(22)
		thumb := ui.Rect{X: x - rim/2, Y: cy - rim/2, W: rim, H: rim}
		p.Fill(thumb, t.ControlSolid, rim/2)
		p.Stroke(thumb, t.Stroke.Control, rim/2, 1)
		d := float32(12)
		ink := t.Text.Primary
		switch {
		case pressed:
			d = 10
			// ColorPicker hands SliderDefaults.Thumb only the colour its
			// inner thumb rests in, so pressed it keeps the dragging colour
			// those defaults name, fillAccent.tertiary (Slider.kt:688-690,
			// 744-747), rather than the resting one.
			ink = t.AccentFill.Tertiary
		case hovered:
			d = 14
		}
		p.Fill(ui.Rect{X: x - d/2, Y: cy - d/2, W: d, H: d}, ink, d/2)
		// The rail names its value over the thumb while it is dragged.
		if pressed {
			pct := strconv.Itoa(int(math.Round(float64(value) * 100)))
			tooltipChip(p, t, "Value "+pct, x, cy-11-tooltipGap)
		}
	})
}

// Keep incomplete edits across builds, resetting them on blur or a model update.
type colorEdit struct{ Text, Model string }

func colorDraft(c *ui.Context, label, model string) (ui.Element, *colorEdit) {
	box := ui.Row(c.Key(label)).Label(label).MinWidth(64).Radius(ControlRadius).Clip().Shrink(0)
	d := ui.Local(box, "draft", func() colorEdit { return colorEdit{model, model} })
	if d.Model != model || !box.FocusWithin() {
		d.Text, d.Model = model, model
	}
	fieldInput(c, box, &d.Text, TextFieldOptions{HideClear: true})
	return box, d
}

// HexColorTextField shows *color in a box as wide as its own digits, taking a
// typed value back into it: #RRGGBB, or #AARRGGBB with its alpha when the
// picker asked for alpha, as HexColorTextField shows both. HexColorTextField
// takes no width of its own (ColorPicker.kt:283-290), so TextField measures
// the text it holds and keeps 12 DIPs either side of it
// (TextField.kt:588-590), which is why the field stands about 76 wide where
// the format button beside it is 120.
func HexColorTextField(c *ui.Context, color *ui.Color, alpha bool) ui.Element {
	text := ColorHex(*color)
	if alpha {
		text = ColorHexAlpha(*color)
	}
	tb, draft := colorDraft(c, "Hex color", text)
	tb.Width(colorHexWidth(text))
	if tb.Changed() {
		var v ui.Color
		var ok bool
		if alpha {
			v, ok = ParseColorHexAlpha(draft.Text)
		} else {
			v, ok = ParseColorHex(draft.Text)
			v.A = color.A
		}
		if ok {
			*color = v
			draft.Model = ColorHex(v)
			if alpha {
				draft.Model = ColorHexAlpha(v)
			}
		}
	}
	return tb
}

// colorHexWidth is how wide the hex field stands while it holds text: the
// digits plus the 12 DIPs TextField keeps either side of them
// (TextField.kt:588-590), 24 DIPs in all. The field's own 1 DIP stroke takes
// layout room here where Compose's Layer does not (textbox.go:72), so the
// stroke and the padding cancel and the box is the text and 24. A layout
// measures whole DIPs, and so does Compose: digits 52.6 DIPs wide stand 53 and
// their field 77.
func colorHexWidth(text string) float32 {
	font := ui.Font{Size: BodySize, LineHeight: BodyLineHeight / BodySize}
	w, _ := ui.ShapeText(text, font, 0).Size()
	return float32(math.Ceil(float64(w))) + 2*ControlPaddingX
}

// colorNumber shows one channel of *color in a 120 DIP box, named by label,
// as ColorTextField lays it out: the box, 8 DIPs, then the label. The box shows
// the value and the suffix, which a typed value may leave off, as ColorTextField
// removes its suffix before reading. Values outside lo to hi are refused, as
// ColorTextField refuses its range.
func colorNumber(c *ui.Context, label string, value, lo, hi int, suffix string, set func(int)) {
	t := TokensOf(c)
	row := ui.Row(c).Gap(8).AlignItems(ui.Center)
	row.Children(func() {
		tb, text := colorDraft(c, label, strconv.Itoa(value)+suffix)
		tb.Width(ColorFieldWidth).Label(label)
		if tb.Changed() {
			typed := strings.TrimSuffix(strings.TrimSpace(text.Text), suffix)
			if v, err := strconv.Atoi(strings.TrimSpace(typed)); err == nil && v >= lo && v <= hi && v != value {
				set(v)
				if suffix == "" {
					text.Model = strconv.Itoa(v)
				}
			}
		}
		Body(ui.Text(c, label)).TextColor(t.Text.Secondary)
	})
}

// ColorFromHSV returns the colour of a hue in degrees, and a saturation
// and value from 0 to 1, as Color.hsv builds it.
func ColorFromHSV(h, s, v float32) ui.Color {
	h = float32(math.Mod(float64(h), 360))
	if h < 0 {
		h += 360
	}
	s, v = clampf(s, 0, 1), clampf(v, 0, 1)
	ch := v * s
	x := ch * (1 - float32(math.Abs(math.Mod(float64(h/60), 2)-1)))
	m := v - ch
	var r, g, b float32
	switch {
	case h < 60:
		r, g, b = ch, x, 0
	case h < 120:
		r, g, b = x, ch, 0
	case h < 180:
		r, g, b = 0, ch, x
	case h < 240:
		r, g, b = 0, x, ch
	case h < 300:
		r, g, b = x, 0, ch
	default:
		r, g, b = ch, 0, x
	}
	// Round, so that HSV reads back the byte it came from: 128/255 is
	// 0.50196 and back at 127.9999, which must not truncate to 127.
	return ui.Color{
		R: uint8(math.Round(float64((r + m) * 255))),
		G: uint8(math.Round(float64((g + m) * 255))),
		B: uint8(math.Round(float64((b + m) * 255))),
		A: 255,
	}
}

// ColorToHSV returns the hue in degrees, the saturation and the value of a
// colour, as Color.hsv reads them.
func ColorToHSV(c ui.Color) (h, s, v float32) {
	r, g, b := float32(c.R)/255, float32(c.G)/255, float32(c.B)/255
	hi := max(r, g, b)
	lo := min(r, g, b)
	v = hi
	if hi != 0 {
		s = (hi - lo) / hi
	}
	if hi == lo {
		return 0, s, v
	}
	switch hi {
	case r:
		h = 60 * (g - b) / (hi - lo)
	case g:
		h = 60 * (2 + (b-r)/(hi-lo))
	default:
		h = 60 * (4 + (r-g)/(hi-lo))
	}
	h = float32(math.Mod(float64(h+360), 360))
	return h, s, v
}

// ColorHex writes a colour as #RRGGBB, as the picker's hex box shows it.
func ColorHex(c ui.Color) string {
	const hex = "0123456789ABCDEF"
	out := []byte{'#', 0, 0, 0, 0, 0, 0}
	for i, b := range []uint8{c.R, c.G, c.B} {
		out[1+i*2] = hex[b>>4]
		out[2+i*2] = hex[b&0xF]
	}
	return string(out)
}

// ColorHexAlpha writes a colour as #AARRGGBB, as the picker's hex box shows it
// once alpha is on, where ColorHex writes #RRGGBB.
func ColorHexAlpha(c ui.Color) string {
	const hex = "0123456789ABCDEF"
	out := []byte{'#', 0, 0, 0, 0, 0, 0, 0, 0}
	for i, b := range []uint8{c.A, c.R, c.G, c.B} {
		out[1+i*2] = hex[b>>4]
		out[2+i*2] = hex[b&0xF]
	}
	return string(out)
}

// hexByte reads two upper case hex digits.
func hexByte(s string) (byte, bool) {
	var b byte
	for _, c := range []byte(s) {
		var d byte
		switch {
		case c >= '0' && c <= '9':
			d = c - '0'
		case c >= 'A' && c <= 'F':
			d = c - 'A' + 10
		default:
			return 0, false
		}
		b = b<<4 | d
	}
	return b, true
}

// ParseColorHex reads #RRGGBB or RRGGBB, with an opaque alpha.
func ParseColorHex(s string) (ui.Color, bool) {
	s = strings.ToUpper(strings.TrimPrefix(strings.TrimSpace(s), "#"))
	if len(s) != 6 {
		return ui.Color{}, false
	}
	var parts [3]uint8
	for i := 0; i < 3; i++ {
		b, ok := hexByte(s[i*2 : i*2+2])
		if !ok {
			return ui.Color{}, false
		}
		parts[i] = b
	}
	return ui.Color{R: parts[0], G: parts[1], B: parts[2], A: 255}, true
}

// ParseColorHexAlpha reads #AARRGGBB, or #RRGGBB as a solid colour, the two
// lengths HexColorTextField reads once alpha is on.
func ParseColorHexAlpha(s string) (ui.Color, bool) {
	s = strings.ToUpper(strings.TrimPrefix(strings.TrimSpace(s), "#"))
	if len(s) == 6 {
		return ParseColorHex(s)
	}
	if len(s) != 8 {
		return ui.Color{}, false
	}
	var parts [4]uint8
	for i := 0; i < 4; i++ {
		b, ok := hexByte(s[i*2 : i*2+2])
		if !ok {
			return ui.Color{}, false
		}
		parts[i] = b
	}
	return ui.Color{A: parts[0], R: parts[1], G: parts[2], B: parts[3]}, true
}

// colorLuminance is the perceived brightness of a colour, from 0 to 1, as
// Compose's Color.luminance reads it.
func colorLuminance(c ui.Color) float32 {
	lin := func(v uint8) float32 {
		f := float32(v) / 255
		if f <= 0.03928 {
			return f / 12.92
		}
		return float32(math.Pow(float64((f+0.055)/1.055), 2.4))
	}
	return 0.2126*lin(c.R) + 0.7152*lin(c.G) + 0.0722*lin(c.B)
}

func clampf(v, lo, hi float32) float32 { return min(hi, max(lo, v)) }
