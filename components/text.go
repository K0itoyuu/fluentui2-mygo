package components

import "github.com/egoist/mygo/ui"

// TypeStyle selects a step of Fluent's type ramp.
type TypeStyle int

const (
	// TypeCaption is 12 DIPs, for labels and annotations.
	TypeCaption TypeStyle = iota
	// TypeBody is 14 DIPs, the standard body text.
	TypeBody
	// TypeBodyStrong is body text in semibold.
	TypeBodyStrong
	// TypeBodyLarge is 18 DIPs.
	TypeBodyLarge
	// TypeSubtitle is 20 DIPs semibold.
	TypeSubtitle
	// TypeTitle is 28 DIPs semibold.
	TypeTitle
	// TypeTitleLarge is 40 DIPs semibold.
	TypeTitleLarge
	// TypeDisplay is 68 DIPs semibold.
	TypeDisplay
)

// Text creates text of a step of Fluent's type ramp, in the theme's color.
func Text(c *ui.Context, s string, style TypeStyle) ui.Element {
	return styleText(ui.Text(c, s), style)
}

// RichText applies the same type ramp to annotated text. Individual runs can
// override the inherited size, weight, colour and decoration.
func RichText(c *ui.Context, style TypeStyle, spans ...ui.Span) ui.Element {
	return styleText(ui.RichText(c, spans...), style)
}

func styleText(e ui.Element, style TypeStyle) ui.Element {
	switch style {
	case TypeCaption:
		return Caption(e)
	case TypeBodyStrong:
		return BodyStrong(e)
	case TypeBodyLarge:
		return BodyLarge(e)
	case TypeSubtitle:
		return Subtitle(e)
	case TypeTitle:
		return Title(e)
	case TypeTitleLarge:
		return TitleLarge(e)
	case TypeDisplay:
		return Display(e)
	}
	return Body(e)
}

// SecondaryText creates text in the secondary color, for supporting copy.
func SecondaryText(c *ui.Context, s string, style TypeStyle) ui.Element {
	return Text(c, s, style).TextColor(TokensOf(c).Text.Secondary)
}
