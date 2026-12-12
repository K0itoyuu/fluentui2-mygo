package components

import "github.com/egoist/mygo/ui"

// The metrics of Fluent's rating, in MyGo's DIPs.
const (
	// RatingStarWidth is the width of one star.
	RatingStarWidth float32 = 16
	// RatingStarGap is the space between two stars, which Fluent calls
	// ratingSpacing.
	RatingStarGap float32 = 4
	// ratingCaptionGap is the row's spacing between the stars and the
	// caption.
	ratingCaptionGap float32 = 8
)

// RatingWidth returns the width of maxStars stars in a row, which leaves the
// gap after the last star out, as RatingControl's star row measures.
func RatingWidth(maxStars int) float32 {
	if maxStars < 1 {
		maxStars = 1
	}
	return float32(maxStars)*RatingStarWidth + float32(maxStars-1)*RatingStarGap
}

// ratingFraction returns the part of the row value fills, as
// parseValueToFraction measures it between the right edges of the stars the
// value covers rather than between whole slots: five stars 16 DIPs wide 4
// apart are 96 across, of which the first one is 16/96.
func ratingFraction(value float32, maxStars int) float32 {
	last := float32(maxStars-1)*(RatingStarWidth+RatingStarGap) + RatingStarWidth
	if last <= 0 || value <= 0 {
		return 0
	}
	// A value past the last star fills the row and no more: Fluent requires
	// it within the range, and a clip wider than the row would paint on past
	// it.
	whole := int(value)
	if float32(whole) == value {
		whole--
	}
	frac := (float32(whole)*(RatingStarWidth+RatingStarGap) + (value-float32(whole))*RatingStarWidth) / last
	return min(1, frac)
}

// ratingStarAt returns the one-based star that the pointer at x inside the row
// rests on, as getValueByOffset buckets it into the slots the stars' bounds
// make: a star's slot reaches from its left edge to the right edge of the next
// star, so the gap after a star rates as that star.
func ratingStarAt(x float32, maxStars int) int {
	n := int(x/(RatingStarWidth+RatingStarGap)) + 1
	switch {
	case n < 1:
		return 1
	case n > maxStars:
		return maxStars
	}
	return n
}

// Rating creates a row of maxStars stars of which value are filled, as
// Fluent's rating control: 16 DIP stars 4 apart, the ones the value covers
// drawn solid in the accent over the outline stars of the secondary text
// color. A click fills the row up to the star it lands in, and clears the
// rating when it lands on the star the value already ends at, as
// RatingControl reads a value from the pointer's x with isClearEnabled. While
// the pointer rests on the row it previews the star it would rate, which
// Fluent draws by clipping the filled row to the pointer rather than to the
// value.
func Rating(c *ui.Context, value *int, maxStars int) ui.Element {
	return rating(c, value, maxStars, 0, false)
}

// RatingPlaceholder creates a rating that shows placeholder stars while value
// is zero and the pointer is away, as RatingControl's placeholderValue shows
// an average rating a reader has not rated yet. The placeholder fills in the
// primary text color rather than the accent, so that it reads as a rating
// already there rather than one the reader gave.
func RatingPlaceholder(c *ui.Context, value *int, maxStars, placeholder int) ui.Element {
	return rating(c, value, maxStars, placeholder, false)
}

// RatingDisabled creates a rating that takes no clicks, as Fluent's
// disabled = true, whose filled stars take the secondary text color.
func RatingDisabled(c *ui.Context, value *int, maxStars int) ui.Element {
	return rating(c, value, maxStars, 0, true)
}

func rating(c *ui.Context, value *int, maxStars, placeholder int, disabled bool) ui.Element {
	v := float32(*value)
	b := RatingControl(c, &v, RatingOptions{MaxStars: max(1, maxStars), Placeholder: float32(placeholder), Disabled: disabled, ClearEnabled: true})
	if b.Changed() {
		*value = int(v)
	}
	return b
}

// RatingOptions defaults to five whole stars. Fractional allows partial stars.
type RatingOptions struct {
	MaxStars                                     int
	Placeholder                                  float32
	Disabled, ReadOnly, Fractional, ClearEnabled bool
	Caption                                      string
}

func RatingControl(c *ui.Context, value *float32, o RatingOptions) ui.Element {
	if o.Caption != "" {
		row := ui.Row(c).Gap(ratingCaptionGap).AlignItems(ui.Center)
		row.Children(func() {
			label := o.Caption
			o.Caption = ""
			if RatingControl(c, value, o).Changed() {
				row.SetChanged()
			}
			Caption(ui.Text(c, label)).TextColor(TokensOf(c).Text.Secondary).SingleLine()
		})
		return row
	}
	maxStars, placeholder, disabled := o.MaxStars, o.Placeholder, o.Disabled
	if maxStars <= 0 {
		maxStars = 5
	}
	t := TokensOf(c)
	pitch := RatingStarWidth + RatingStarGap
	// The stars are a row of 16 DIP boxes 4 apart, which the pointer reads as
	// the 20 DIP slots ratingStarAt buckets its x into.
	box := ui.ButtonBase(c).Width(RatingWidth(maxStars)).Height(RatingStarWidth).
		FocusRing(false).DimDisabled(false).Label("Rating")
	at := func(x float32) float32 {
		n := ratingStarAt(x, maxStars)
		if !o.Fractional {
			return float32(n)
		}
		start := float32(n-1) * pitch
		return float32(n-1) + clampf((x-start)/RatingStarWidth, 0, 1)
	}
	hoverX, _, hovering := box.PointerPosition()
	if disabled || o.ReadOnly {
		box.Disabled(true)
		hovering = false
	} else {
		next := *value
		switch {
		case box.Shortcut(0, ui.KeyRight), box.Shortcut(0, ui.KeyUp):
			next = min(float32(maxStars), *value+1)
		case box.Shortcut(0, ui.KeyLeft), box.Shortcut(0, ui.KeyDown):
			next = max(0, *value-1)
		case box.Clicked():
			next = at(hoverX)
			if next == *value && o.ClearEnabled {
				next = 0
			}
		}
		if next != *value {
			*value = next
			box.SetChanged()
		}
	}
	fill := t.AccentFill.Default
	frac := ratingFraction(*value, maxStars)
	// outline is Fluent's RatingStar drawn over a filled star, which it does
	// only where a still empty rating shows the preview: the solid glyph in
	// placeholderColor under the hollow one in the secondary text color.
	outline := false
	switch {
	case disabled:
		fill = t.Text.Secondary
	case hovering:
		frac = ratingFraction(at(hoverX), maxStars)
		if *value == 0 {
			// An unrated row previews in the hovered placeholder color,
			// which Fluent takes from controlAlt.tertiary, under the hollow
			// glyph in the secondary text color.
			fill, outline = t.ControlAlt.Tertiary, true
		}
	case placeholder > 0 && *value == 0:
		frac, fill = ratingFraction(placeholder, maxStars), t.Text.Primary
	}
	// The star glyph is a five point star, which Fluent draws with the icon
	// font: hollow as RatingStar and solid as FavoriteStarFull.
	const outer, inner, weight = float32(7.5), float32(3.5), float32(1)
	box.Draw(func(p *ui.Painter, r ui.Rect) {
		cy := r.Y + r.H/2
		// The row of hollow stars, which the filled ones cover: Fluent clips
		// the hollow row at the value and the filled row up to it.
		for i := 0; i < maxStars; i++ {
			cx := r.X + float32(i)*pitch + RatingStarWidth/2
			p.StrokePath(starPath(cx, cy, outer, inner), weight, t.Text.Secondary)
		}
		if frac <= 0 {
			return
		}
		p.Clip(ui.Rect{X: r.X, Y: r.Y, W: r.W * frac, H: r.H}, 0, func() {
			for i := 0; i < maxStars; i++ {
				cx := r.X + float32(i)*pitch + RatingStarWidth/2
				star := starPath(cx, cy, outer, inner)
				p.FillPath(star, fill)
				if outline {
					p.StrokePath(star, weight, t.Text.Secondary)
				}
			}
		})
	})
	return box
}

// RatingWithLabel creates a rating with a caption after it, as
// RatingControl spaces its caption 8 DIPs from the stars in the same row.
func RatingWithLabel(c *ui.Context, value *int, maxStars int, label string) ui.Element {
	t := TokensOf(c)
	row := ui.Row(c).Gap(ratingCaptionGap).AlignItems(ui.Center)
	row.Children(func() {
		if Rating(c, value, maxStars).Changed() {
			row.SetChanged()
		}
		Caption(ui.Text(c, label)).TextColor(t.Text.Secondary).SingleLine()
	})
	return row
}
