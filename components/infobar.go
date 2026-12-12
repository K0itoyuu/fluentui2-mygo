package components

import "github.com/egoist/mygo/ui"

// Severity is how loudly an info bar speaks: as information, a success, a
// warning or an error.
type Severity int

const (
	Info Severity = iota
	Success
	Warning
	Error
)

// The spacings of Fluent's info bar, which InfoBarLayout places by hand: 16
// DIPs of padding at the start, 12 after the status badge and after a
// single-line title, 14 above and 16 below a stacked one, and 5 DIPs from the
// end for the close button.
const (
	infoBarMinHeight    float32 = 48
	infoBarStartPad     float32 = 16
	infoBarIconSpacing  float32 = 12
	infoBarTitleSpacing float32 = 12
	infoBarMessageEnd   float32 = 16
	infoBarTopSpacing   float32 = 14
	infoBarBottomSpace  float32 = 16
	infoBarCloseSpacing float32 = 5
	// infoBarOneLine is the height of one line, which InfoBarLayout calls
	// singleLineHeight: 30 DIPs. Past it a title or a message has wrapped
	// and the bar stacks the two.
	infoBarOneLine float32 = 30
	// infoBarBorder is the 1 DIP stroke.card that Layer strokes round the
	// bar. MyGo's border takes its width out of the box where Compose's
	// draws over it, so each padding below is set that much short.
	infoBarBorder float32 = 1
	// infoBarBadge is the circle Badge draws behind its content, 16 DIPs
	// across, and infoBarBadgeGlyph the 12 DIP icon inside it.
	infoBarBadge      float32 = 16
	infoBarBadgeGlyph float32 = 12
	// infoBarCloseButton is the square InfoBar's close action takes, 38
	// DIPs, and infoBarCloseGlyph the 16 DIP cross inside it.
	infoBarCloseButton float32 = 38
	infoBarCloseGlyph  float32 = 16
)

// InfoBar creates Fluent's info bar: a card in a status color, at least 48
// DIPs high, with a 16 DIP status badge, a title, a message and a close
// button. onClose may be nil.
func InfoBar(c *ui.Context, severity Severity, title, message string, onClose func()) ui.Element {
	return InfoBarWithOptions(c, InfoBarOptions{Severity: severity, Title: title, Message: message, OnClose: onClose})
}

type InfoBarOptions struct {
	Severity               Severity
	Title, Message         string
	Icon, Action, OnClose  func()
	Background, Foreground *ui.Color
}

func InfoBarWithOptions(c *ui.Context, o InfoBarOptions) ui.Element {
	severity, title, message, onClose := o.Severity, o.Title, o.Message, o.OnClose
	t := TokensOf(c)
	fg, bg := t.System.Attention, t.System.AttentionBackground
	switch severity {
	case Success:
		fg, bg = t.System.Success, t.System.SuccessBackground
	case Warning:
		fg, bg = t.System.Caution, t.System.CautionBackground
	case Error:
		fg, bg = t.System.Critical, t.System.CriticalBackground
	}
	// Layer fills the card and strokes a 1 DIP border of stroke.card round
	// the control's 4 DIP corner; InfoBarLayout pads 16 DIPs at the start
	// alone, and the close button, 5 DIPs from the end, is what keeps the
	// content off the far edge.
	if o.Background != nil {
		bg = *o.Background
	}
	if o.Foreground != nil {
		fg = *o.Foreground
	}
	card := ui.Row(c).MinHeight(infoBarMinHeight).
		PaddingLeft(infoBarStartPad-infoBarBorder).
		PaddingRight(infoBarCloseSpacing-infoBarBorder).
		Gap(infoBarIconSpacing).Radius(ControlRadius).
		Background(bg).Border(infoBarBorder, t.Stroke.Card)
	// A bar of one line sets the message beside the title, 12 DIPs after
	// it, and centres both in its 48; one whose title or message wraps
	// stacks them, 14 DIPs down from the top and 16 above the foot. Which
	// holds is what the last frame measured: a build cannot measure the
	// text it is about to lay out, and a bar of unknown width stacks.
	stacked := o.Action != nil || infoBarLayout(card, title, message)
	// Each 16 DIP badge uses the severity fill and on-accent ink.
	badge := func() {
		if o.Icon != nil {
			o.Icon()
			return
		}
		circle := ui.Box(c).Size(infoBarBadge, infoBarBadge).Radius(infoBarBadge / 2).
			Background(fg).Shrink(0).Justify(ui.Center).AlignItems(ui.Center)
		if severity != Success && severity != Error {
			// Draw at the badge's final size. A two-DIP stem and a distinct
			// dot stay legible at 100% scale and scale with the display.
			ink := t.OnAccent.Primary
			circle.DrawOver(func(p *ui.Painter, r ui.Rect) {
				x, y := r.X+r.W/2, r.Y+r.H/2
				stem, dot := y-1, y-4
				if severity == Warning {
					stem, dot = y-5, y+4
				}
				p.Fill(ui.Rect{X: x - 1, Y: stem, W: 2, H: 6}, ink, 1)
				p.Fill(ui.Rect{X: x - 1.25, Y: dot - 1.25, W: 2.5, H: 2.5}, ink, 1.25)
			})
			return
		}
		circle.Children(func() {
			// Compose's BadgeDefaults.Icon is a real 12 DIP vector inside the
			// 16 DIP badge. Keeping the vector as an Icon (rather than painting
			// a line approximation over the circle) preserves the filled
			// checkmark/dismiss shapes and their round ends on every renderer.
			ui.Icon(c, infoBarBadgeSVG(severity)).FontSize(infoBarBadgeGlyph).
				TextColor(t.OnAccent.Primary)
		})
	}
	// The close action is SubtleButton's icon-only form in a 38 DIP square,
	// filled with subtleFill.secondary under the pointer and tertiary under
	// a press, its cross moving from text.primary to text.secondary as it
	// is pressed.
	closeAction := func() {
		if onClose == nil {
			return
		}
		btn := ui.ButtonBase(c).Size(infoBarCloseButton, infoBarCloseButton).
			Radius(ControlRadius).Justify(ui.Center).AlignItems(ui.Center).DimDisabled(false)
		switch {
		case btn.Pressed():
			btn.Background(t.Subtle.Tertiary)
		case btn.Hovered():
			btn.Background(t.Subtle.Secondary)
		}
		btn.Children(func() {
			// The cross is the action's decoration, as InfoBarDefaults.CloseActionButton
			// puts an Icon inside its SubtleButton: the whole 38 DIP square
			// must answer the pointer, so the glyph lets it through.
			cross := ui.Icon(c, infoBarDismissSVG).FontSize(infoBarCloseGlyph).PassThrough()
			cross.TextColor(cross.AnimateColor("content",
				states(cross, t.Text.Primary, t.Text.Primary, t.Text.Secondary), quickAnim))
		})
		btn.OnClick(onClose).Label("Close")
	}
	if stacked {
		// InfoBarLayout centres the badge and the close action in the bar's
		// 48 DIP height rather than in the taller column, so each takes a
		// box of its own while the text runs on below them: 48 DIPs of
		// Fluent, the 2 the border takes off the 46 left here.
		card.AlignItems(ui.Start).Children(func() {
			// The 48 DIP box the badge centres in starts at the card's outer
			// edge in Fluent and inside the border here: 46 of content keep
			// the circle at the same height.
			ui.Box(c).Height(infoBarMinHeight - 2*infoBarBorder).Justify(ui.Center).
				AlignItems(ui.Center).Shrink(0).Children(badge)
			// InfoBarLayout measures the stacked title and message at
			// contentWidth, which stops MessageEndSpacing, 16 DIPs, short of
			// the close action: the card's 12 DIP gap already keeps 12 of
			// them, so the column holds the other 4 off its own text.
			endPad := float32(0)
			if onClose != nil {
				endPad = infoBarMessageEnd - infoBarIconSpacing
			}
			col := ui.Column(c).Grow(1).
				PaddingTop(infoBarTopSpacing - infoBarBorder).
				PaddingBottom(infoBarBottomSpace - infoBarBorder).
				PaddingRight(endPad)
			col.Children(func() {
				BodyStrong(ui.Text(c, title))
				if message != "" {
					// InfoBarColors.contentColor is text.primary for every
					// severity, and the message takes it.
					Body(ui.Text(c, message)).TextColor(t.Text.Primary)
				}
				if o.Action != nil {
					ui.Row(c).MarginTop(8).Children(o.Action)
				}
			})
			if onClose != nil {
				ui.Box(c).Height(infoBarMinHeight - 2*infoBarBorder).Justify(ui.Center).
					AlignItems(ui.Center).Shrink(0).Children(closeAction)
			}
		})
	} else {
		card.AlignItems(ui.Center).Children(func() {
			badge()
			// The title and the message stand IconEndSpacing 12 apart, which
			// SingleLineTitleEndSpacing also is: the row's one gap serves
			// both.
			BodyStrong(ui.Text(c, title)).SingleLine()
			if message != "" {
				Body(ui.Text(c, message)).SingleLine().TextColor(t.Text.Primary)
			}
			ui.Box(c).Grow(1)
			closeAction()
		})
	}
	return card
}

// infoBarBadgeSVG returns the same filled vectors selected by
// InfoBarDefaults.Badge in compose-fluent-ui. Their view box is the 24 DIP
// Fluent icon field; ui.Icon scales that field to the 12 DIP content size.
func infoBarBadgeSVG(severity Severity) *ui.SVG {
	switch severity {
	case Success:
		return infoBarSuccessSVG
	default:
		return infoBarErrorSVG
	}
}

type infoBarMeasure struct {
	title, message string
	width          float32
	stacked        bool
}

func infoBarLayout(card ui.Element, title, message string) bool {
	width := card.Bounds().W
	if width <= 0 {
		return true
	}
	m := ui.Local(card, "measure", func() infoBarMeasure { return infoBarMeasure{} })
	if m.width != width || m.title != title || m.message != message {
		*m = infoBarMeasure{title, message, width, infoBarStacked(title, message, width)}
	}
	return m.stacked
}

// infoBarStacked reports whether InfoBarLayout would stack the title over the
// message rather than set the message beside it: such a bar is multiline when
// the title, at the width the bar leaves it, is taller than the 30 DIPs of one
// line, or, the title on a line of its own, when the message is.
func infoBarStacked(title, message string, width float32) bool {
	// isMultilineContent holds the badge and its 12 DIPs, the close button
	// and its 5, 12 more after the title and 16 after the message out of
	// the bar's width, and measures the title in what is left; the message
	// then takes what the title did not.
	avail := width - infoBarStartPad -
		(infoBarBadge + infoBarIconSpacing) -
		(infoBarCloseButton + infoBarCloseSpacing) -
		infoBarTitleSpacing - infoBarMessageEnd
	if avail <= 0 {
		return true
	}
	strong := ui.Font{Size: BodySize, Weight: 600, LineHeight: BodyLineHeight / BodySize}
	body := ui.Font{Size: BodySize, LineHeight: BodyLineHeight / BodySize}
	if _, h := ui.ShapeText(title, strong, avail).Size(); h > infoBarOneLine {
		return true
	}
	if message == "" {
		return false
	}
	tw, _ := ui.ShapeText(title, strong, 0).Size()
	if left := avail - tw; left > 0 {
		_, h := ui.ShapeText(message, body, left).Size()
		return h > infoBarOneLine
	}
	return true
}

// infoBarDismissSVG is the close action's cross: Fluent's regular Dismiss,
// whose 1.5 DIP stroke over a 24 DIP field comes to one DIP at the 16 the
// button draws, running from 3 to 13 of 16.
var infoBarDismissSVG = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" viewBox="0 0 16 16"><path d="M3 3L13 13M13 3L3 13" stroke="currentColor" stroke-width="1" stroke-linecap="round"/></svg>`))

var (
	// Filled.Checkmark (icons/filled/Checkmark.kt).
	infoBarSuccessSVG = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24"><path d="M8.5 16.59l-3.8-3.8a1 1 0 0 0-1.4 1.42l4.5 4.5a1 1 0 0 0 1.4 0l11-11a1 1 0 0 0-1.4-1.42L8.5 16.59z" fill="currentColor"/></svg>`))
	// Filled.Dismiss (icons/filled/Dismiss.kt), kept as its filled vector
	// rather than approximated with two strokes so its rounded joins match the
	// Compose fallback exactly.
	infoBarErrorSVG = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24"><path d="M4.21 4.39l.08-.1a1 1 0 0 1 1.32-.08l.1.08L12 10.6l6.3-6.3a1 1 0 1 1 1.4 1.42L13.42 12l6.3 6.3a1 1 0 0 1 .08 1.31l-.08.1a1 1 0 0 1-1.32.08l-.1-.08L12 13.4l-6.3 6.3a1 1 0 1 1-1.4-1.42L10.58 12l-6.3-6.3a1 1 0 0 1-.08-1.31l.08-.1-.08.1z" fill="currentColor"/></svg>`))
)

// dismissSVG is the close cross of a tab, which draws it at 16 DIPs from a 12
// DIP field.
var dismissSVG = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="12" viewBox="0 0 12 12"><path d="M2 2L10 10M10 2L2 10" stroke="currentColor" stroke-width="1.4" stroke-linecap="round"/></svg>`))
