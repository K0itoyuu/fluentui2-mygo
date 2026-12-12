package components

import "github.com/egoist/mygo/ui"

// Badge creates a Fluent badge showing text, in the accent color: 16 DIPs
// high, 3 DIPs of padding beside its caption, round.
func Badge(c *ui.Context, text string) ui.Element {
	t := TokensOf(c)
	return BadgeOf(c, text, t.AccentFill.Default, t.OnAccent.Primary)
}

// BadgeOf creates a badge in a fill and a text color of its own: a caption
// at least 16 DIPs across, 3 DIPs clear of either side of its label and 1 DIP
// above the middle, as Badge.kt lays it (Badge.kt:72-105).
func BadgeOf(c *ui.Context, text string, fill, fg ui.Color) ui.Element {
	b := ui.Box(c).Height(16).MinWidth(16).PaddingX(3).Radius(8).
		Background(fill).Justify(ui.Center).AlignItems(ui.Center)
	b.Children(func() {
		// Badge.kt:94-105 pads a label 3 DIPs a side and lifts it 1 DIP off
		// the middle of the badge, which is what its layout offset does.
		Caption(ui.Text(c, text)).TextColor(fg).SingleLine().Translate(0, -1)
	})
	return b
}

// InfoBadge creates a 4 DIP dot, as Fluent's badge without content
// (Badge.kt:72-79).
func InfoBadge(c *ui.Context) ui.Element {
	t := TokensOf(c)
	return ui.Box(c).Size(4, 4).Radius(2).Background(t.AccentFill.Default)
}

// CountBadge creates a numbered badge, at most two digits wide.
func CountBadge(c *ui.Context, n int) ui.Element {
	t := TokensOf(c)
	text := "99+"
	if n >= 0 && n <= 99 {
		text = itoa(n)
	}
	return BadgeOf(c, text, t.AccentFill.Default, t.OnAccent.Primary)
}

// AttentionBadge creates a badge in the critical color, as an alert: content
// in the color contentColorFor gives that fill, text.onAccent.primary
// (Colors.kt:704-720), white in the light theme and black in the dark one.
func AttentionBadge(c *ui.Context, text string) ui.Element {
	t := TokensOf(c)
	return BadgeOf(c, text, t.System.Critical, t.OnAccent.Primary)
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b [3]byte
	i := len(b)
	for n > 0 && i > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	return string(b[i:])
}
