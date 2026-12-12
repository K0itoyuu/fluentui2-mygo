package components

import "github.com/egoist/mygo/ui"

// CardButton creates Fluent's clickable card, as the onClick Card builds it:
// the control shape's 4 DIP corners (Geometry.kt:110), a surface that rests on
// background.layer.default, takes control.secondary under the pointer and
// control.tertiary while pressed, and content in text.text.primary, moving to
// text.text.secondary while pressed (Card.kt:134-147). Fill and content each
// ease over QuickDuration's 83 ms on FastInvoke (Card.kt:72-80,
// FluentDuration.kt:4, FluentEasing.kt:12), which states and contentStates
// already play. The 1 DIP border is a brush the card reads from its state
// without easing (Card.kt:92, :137-146): stroke.card.default at rest,
// borders.control while the pointer rests on it — the vertical gradient
// controlRing draws (Colors.kt:1027-1029, :1048-1050) — and
// stroke.control.default while pressed, a solid colour, so it changes at once.
// The clickable Card takes no shadow, unlike this library's resting Card.
//
// padding is all the room the card keeps around fn: Fluent's Card lays out
// its content with no padding and no spacing of its own, so the caller gives
// it both.
func CardButton(c *ui.Context, padding float32, onClick func(), fn func()) ui.Element {
	t := TokensOf(c)
	// A button without a look, as Fluent's clickable card is clickable: it
	// answers the pointer, Enter and Space, and reports Clicked.
	// Card.kt's Layer lays its content out at the card's start rather than
	// centring it, so the card starts the row it holds.
	b := ui.ButtonBase(c).Radius(ControlRadius).Padding(padding).Justify(ui.Start)
	fill := states(b, t.Background.Layer, t.Control.Secondary, t.Control.Tertiary)
	fg := contentStates(b, t.Text.Primary, t.Text.Primary, t.Text.Secondary)
	// cardColors names the border's brush for the state the pointer puts the
	// card in (Card.kt:137-146): SolidColor(stroke.card.default) at rest,
	// borders.control while hovered (:141), SolidColor(stroke.control
	// .default) while pressed (:146). borders.control is the vertical
	// gradient a control is ringed with, darker at the top in the dark
	// appearance and at the foot in the light one, so the two states cannot
	// share one colour.
	edge := t.Stroke.Card
	ring := solidRing(t.Stroke.Card)
	if b.Hovered() || b.Pressed() {
		edge = t.Stroke.Control
		ring = solidRing(t.Stroke.Control)
		if !b.Pressed() {
			ring = controlRing(t)
		}
	}
	b.Background(fill).TextColor(fg)
	// BackgroundSizing.InnerBorderEdge keeps the border on the card's own
	// edge rather than taking a DIP out of the content (Card.kt:90), so the
	// stroke is painted over the fill, as Card does. A gradient brush is
	// stroked as a path the way Expander's card item strokes one, since
	// MyGo's BorderLinearGradient takes its DIP out of the box: ringPath
	// insets the card by half a DIP, and the gradient spans the stroke's own
	// bounds as Compose spans a brush over the control it rings.
	b.DrawOver(func(p *ui.Painter, r ui.Rect) {
		if ring.two {
			p.StrokePathGradient(ringPath(r, ControlRadius), 1, ring.gradient())
			return
		}
		p.Stroke(r, edge, ControlRadius, 1)
	})
	if onClick != nil {
		b.OnClick(onClick)
	}
	b.Children(fn)
	return b
}
