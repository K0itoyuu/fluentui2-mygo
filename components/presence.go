package components

import "github.com/egoist/mygo/ui"

// Presence is the availability a presence badge shows.
type Presence int

const (
	Available Presence = iota
	Away
	Busy
	DoNotDisturb
	Offline
)

// PresenceBadge creates the small round badge Fluent draws on an avatar to
// show whether someone is available.
func PresenceBadge(c *ui.Context, p Presence) ui.Element {
	t := TokensOf(c)
	fill := t.System.Success
	switch p {
	case Away:
		fill = t.System.Caution
	case Busy, DoNotDisturb:
		fill = t.System.Critical
	case Offline:
		fill = t.Text.Tertiary
	}
	// Fluent's presence badge is a 16 DIP circle whose outer 2 DIPs are the
	// surface showing through, as the presence icons cut it: a 24 unit
	// circle with an 18 unit hole (PresenceAvailable.kt:17-24), drawn at the
	// 16 DIPs a Fluent icon is (Icons.kt:62), leaves a 12 DIP dot in a 2 DIP
	// ring. MyGo's border fills its box's edge, so the box is 16 and the
	// dot 12.
	dot := ui.Box(c).Size(16, 16).Border(2, t.Background.Solid).Radius(8).
		Background(fill).Justify(ui.Center).AlignItems(ui.Center)
	// The marks the filled presence icons cut into the dot: a clock's hand
	// for away (PresenceAway.kt:21-28) and a 9 by 3 bar for do not disturb
	// (PresenceDnd.kt:21-25), 4.5 by 1.5 DIPs of the 12 DIP dot. Available
	// and busy are bare circles (PresenceAvailable.kt:17-20,
	// PresenceBusy.kt:17-19), and offline has no filled icon to follow. They
	// take the color contentColorFor gives the fill, text.onAccent.primary
	// (Colors.kt:704-720), which is white in the light theme and black on the
	// pale fills of the dark one.
	switch p {
	case Away:
		dot.Children(func() {
			ui.Text(c, "-").FontSize(8).Bold().TextColor(t.OnAccent.Primary)
		})
	case DoNotDisturb:
		dot.Children(func() {
			ui.Box(c).Size(4.5, 1.5).Radius(0.75).Background(t.OnAccent.Primary)
		})
	}
	return dot
}

// BadgeIcon creates a glyph in a fill, as a badge of an icon set.
func BadgeIcon(c *ui.Context, svg *ui.SVG, fill ui.Color) ui.Element {
	b := ui.Box(c).Size(20, 20).Radius(10).Background(fill).Justify(ui.Center).AlignItems(ui.Center)
	b.Children(func() {
		// The 12 DIP glyph of Badge.kt:199, in the color contentColorFor
		// gives a system fill (Colors.kt:704-720).
		ui.Icon(c, svg).FontSize(12).TextColor(TokensOf(c).OnAccent.Primary)
	})
	return b
}
