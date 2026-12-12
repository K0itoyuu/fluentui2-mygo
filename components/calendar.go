package components

import (
	"fmt"
	"strconv"
	"time"

	"github.com/egoist/mygo/ui"
)

// The metrics of Fluent's calendar view, in MyGo's DIPs.
const (
	// CalendarWidth is the width of the calendar, header and tables alike.
	CalendarWidth float32 = 300
	// CalendarHeaderHeight is the height of the month header, its 4 DIP
	// padding included.
	CalendarHeaderHeight float32 = 48
	// CalendarContentHeight is the height of the table under the header.
	CalendarContentHeight float32 = 300
	// CalendarCellSize is the diameter of a day, and the height of a row.
	CalendarCellSize float32 = 40
	// CalendarMonthYearSize is the diameter of a month or a year.
	CalendarMonthYearSize float32 = 56
	// CalendarCellGap is the space between two rows of days.
	CalendarCellGap float32 = 2
	// CalendarGridPadding is the space around the months and years.
	CalendarGridPadding float32 = 12
)

// The table leaving a calendar's zoom, as CalendarView's zoomIn and zoomOut
// name it: a fade over ShortDuration and a scale to its target over
// MediumDuration, both on FastInvoke (FluentDuration.kt:5-6,
// FluentEasing.kt:12).
var (
	calendarLeaveAnim = ui.Animation{Duration: ShortDuration, Ease: quickEase, NonMotion: true}
	calendarScaleAnim = ui.Animation{Duration: MediumDuration, Ease: quickEase}
)

// CalendarChoose is the table a calendar view shows.
type CalendarChoose int

const (
	// ChooseDay lists the days of a month.
	ChooseDay CalendarChoose = iota
	// ChooseMonth offers the months of a year.
	ChooseMonth
	// ChooseYear offers sixteen years.
	ChooseYear
)

// CalendarState is what a calendar view remembers between frames: the table
// it shows and the month whose days it lists. Leave View zero to start at
// the chosen day's month.
type CalendarState struct {
	Choose CalendarChoose
	View   time.Time
	// Today overrides the current day, normally read in View's location.
	Today time.Time
	// FirstDayOfWeek defaults to Sunday. Names are indexed from Sunday and
	// January respectively. Empty entries use the English abbreviations.
	FirstDayOfWeek time.Weekday
	WeekdayNames   [7]string
	MonthNames     [12]string
	// shown is the table the last frame drew, which a change of Choose zooms
	// from: a build cannot see its own frame's Choose, so the transition
	// reads the table before. shownView is the month it drew, which the
	// table leaving shows.
	shown     CalendarChoose
	shownView time.Time
	hasShown  bool
	// leave is the table leaving as the new one arrives, with the month it
	// showed and the scale it shrinks or grows to; leaveStart is when it
	// started, and leaveNew says its animations have to begin this build.
	leave      CalendarChoose
	leaveView  time.Time
	leaveStart time.Time
	leaveTo    float32
	leaving    bool
	leaveNew   bool
}

var weekdayNames = [7]string{"Sun", "Mon", "Tue", "Wed", "Thu", "Fri", "Sat"}

var monthShort = [12]string{"Jan", "Feb", "Mar", "Apr", "May", "Jun", "Jul", "Aug", "Sep", "Oct", "Nov", "Dec"}

func (st *CalendarState) monthName(m time.Month) string {
	if name := st.MonthNames[m-1]; name != "" {
		return name
	}
	return monthShort[m-1]
}

// Keep implicit navigation on the field so dismissing its popover doesn't
// discard the page. A replacement date from the caller starts a new view.
func calendarModel(owner ui.Element, date *time.Time, st *CalendarState) (*time.Time, *CalendarState) {
	if date == nil {
		date = ui.Local(owner, "calendarDate", func() time.Time { return time.Time{} })
	}
	if st == nil {
		st = ui.Local(owner, "calendar", func() CalendarState { return CalendarState{} })
		last := ui.Local(owner, "calendarLast", func() time.Time { return *date })
		if !sameDay(*last, *date) || last.Location() != date.Location() {
			*last, *st = *date, CalendarState{}
		}
	}
	return date, st
}

// CalendarView creates Fluent's calendar view: a 300 DIP acrylic card whose
// 48 DIP header sits over a 1 DIP rule, holding six rows of 40 DIP days, and
// choosing the day of *date. Paging and changing tables leave *date alone.
// Changed reports a day choice, including choosing the same day again.
func CalendarView(c *ui.Context, date *time.Time) ui.Element {
	return CalendarViewState(c, date, nil)
}

// CalendarViewState creates Fluent's calendar view with its header stepping
// days to months to years, as CalendarViewLayout does, paging the month the
// state holds.
func CalendarViewState(c *ui.Context, date *time.Time, st *CalendarState) ui.Element {
	return calendarView(c, date, st, nil)
}

func calendarView(c *ui.Context, date *time.Time, st *CalendarState, open *bool) ui.Element {
	t := TokensOf(c)
	col := ui.Column(c).Width(CalendarWidth).Background(t.Background.AcrylicFallback)
	date, st = calendarModel(col, date, st)
	chosen := *date
	if chosen.IsZero() {
		chosen = st.Today
		if chosen.IsZero() {
			chosen = time.Now()
			if !st.View.IsZero() {
				chosen = chosen.In(st.View.Location())
			}
		}
	}
	if st.View.IsZero() && !st.hasShown {
		st.View = monthOf(chosen)
	}
	view := monthOf(st.View)
	if st.Choose < ChooseDay || st.Choose > ChooseYear {
		st.Choose = ChooseDay
	}
	choose := st.Choose
	pick := func(d time.Time) {
		*date = d
		col.SetChanged()
		if open != nil {
			*open = false
		}
	}
	// Paging steps a decade, a year or a month, by the table showing.
	step := func(sign int) {
		// Each table steps by its own span, so next is set in every branch.
		var next time.Time
		switch choose {
		case ChooseYear:
			next = view.AddDate(sign*10, 0, 0)
		case ChooseMonth:
			next = view.AddDate(sign, 0, 0)
		default:
			next = view.AddDate(0, sign, 0)
		}
		st.View = next
	}
	header := func() string {
		switch choose {
		case ChooseYear:
			first := calendarDecade(view.Year())
			return fmt.Sprintf("%d-%d", first, first+9)
		case ChooseMonth:
			return strconv.Itoa(view.Year())
		}
		// computeHeaderText names the month with getLocalMonthNames, the
		// locale's short standalone names.
		return st.monthName(view.Month()) + " " + strconv.Itoa(view.Year())
	}

	col.Children(func() {
		head := ui.Row(c).Height(CalendarHeaderHeight).Padding(4).AlignItems(ui.Center)
		head.Children(func() {
			// CalendarHeader: its button fills the 4 DIP inset the header
			// box gives it, 30 DIPs tall with the text 8 DIPs in again,
			// stepping the table out to years and stopping there, as
			// toggleChooseType does.
			hbox := ui.Row(c).Grow(1).Height(CalendarCellSize).PaddingX(4).AlignItems(ui.Center)
			hbox.Children(func() {
				title := ui.ButtonBase(c).Grow(1).Height(30).Radius(ControlRadius).
					PaddingX(8).Justify(ui.Start).AlignItems(ui.Center).DimDisabled(false)
				title.Disabled(choose == ChooseYear)
				title.Background(states(title, ui.Color{}, t.Subtle.Secondary, t.Subtle.Tertiary)).
					TextColor(t.Text.Primary)
				if choose == ChooseYear {
					title.TextColor(t.Text.Disabled)
				}
				title.Children(func() {
					BodyStrong(ui.Text(c, header())).SingleLine()
				})
				if title.Clicked() && choose != ChooseYear {
					st.Choose = choose + 1
				}
			})
			calendarPageButton(c, true, func() { step(-1) })
			calendarPageButton(c, false, func() { step(1) })
		})
		ui.Box(c).Height(1).Background(t.Stroke.Card)
		// CalendarView cross-fades one table to the next, as its
		// AnimatedContent does (CalendarView.kt:133-142): the table arriving
		// grows from 1.5, or from 0.8 when the view steps back out, fading in
		// over MediumDuration after a QuickDuration delay on FastInvoke,
		// while the table leaving fades out over ShortDuration and scales to
		// 0.5, or to 1.5, over MediumDuration, both on FastInvoke
		// (CalendarView.kt:154-211, FluentDuration.kt:4-6,
		// FluentEasing.kt:12).
		zoomFrom := float32(1)
		if st.hasShown {
			prev := st.shown
			if prev != choose {
				zoomFrom = 1.5
				st.leaveTo = 0.5
				if choose < prev {
					zoomFrom = 0.8
					st.leaveTo = 1.5
				}
				st.leave, st.leaveView = prev, st.shownView
				st.leaveStart, st.leaving, st.leaveNew = c.Now(), true, true
			}
			if st.leaving && c.Now().Sub(st.leaveStart) >= MediumDuration {
				st.leaving = false
			}
		}
		leaving := st.leaving
		st.shown, st.shownView, st.hasShown = choose, view, true
		// The table fills the box under the header, clipped to it so that a
		// table growing in past its edge does not paint over the header.
		box := ui.Column(c).Height(CalendarContentHeight).
			Background(t.Background.LayerOnAcrylic).Clip()
		box.Children(func() {
			// The table leaving sits under the one arriving, as AnimatedContent
			// draws its initial content under its target, and takes no input.
			gone := ui.Column(c).Absolute().Fill().
				Hidden(!leaving).IgnoreInput(true).AccessHidden(true)
			gone.Children(func() {
				if !leaving {
					return
				}
				if st.leaveNew {
					// AnimatedContent starts the leaving table as the frame
					// before showed it: at rest, before either run begins.
					gone.Jump("fade", 1)
					gone.Jump("scale", 1)
					st.leaveNew = false
				}
				fade := gone.AnimateTo("fade", 0, calendarLeaveAnim)
				scale := gone.AnimateTo("scale", st.leaveTo, calendarScaleAnim)
				out := calendarTable(c, t, st, st.leave, st.leaveView, chosen, pick)
				out.Scale(scale, scale).Opacity(fade)
			})
			table := calendarTable(c, t, st, choose, view, chosen, pick)
			if zoomFrom != 1 {
				// The frame the table changes starts it at that scale,
				// transparent, and the moves that follow carry it to 1.
				table.Scale(zoomFrom, zoomFrom).Opacity(0)
				table.Jump("zoom", zoomFrom)
				table.Jump("fade", 0)
			}
			zoom := table.AnimateTo("zoom", 1, zoomAnim)
			fade := table.AnimateTo("fade", 1, zoomAnim)
			table.Scale(zoom, zoom).Opacity(fade)
		})
	})
	return col
}

// calendarTable builds one of the calendar's tables — the days of a month,
// the months of a year or its sixteen years — as the box under the header
// fills it.
func calendarTable(c *ui.Context, t *Tokens, st *CalendarState, choose CalendarChoose, view, chosen time.Time, pick func(time.Time)) ui.Element {
	table := ui.Column(c).Fill()
	switch choose {
	case ChooseYear:
		table.Padding(CalendarGridPadding).Justify(ui.SpaceAround)
		table.Children(func() { calendarYearTable(c, t, st, view) })
	case ChooseMonth:
		table.Padding(CalendarGridPadding).Justify(ui.SpaceAround)
		table.Children(func() { calendarMonthTable(c, t, st, view) })
	default:
		// DateTable: 4 DIPs of padding, the weekday row, 2 DIPs, then six
		// rows of seven days 2 DIPs apart.
		table.Padding(4)
		table.Children(func() { calendarDayTable(c, t, st, view, chosen, pick) })
	}
	return table
}

// calendarPageButton draws one of the header's carets: a 30 DIP subtle
// button centred in a 40 DIP box.
func calendarPageButton(c *ui.Context, up bool, action func()) {
	t := TokensOf(c)
	box := ui.Box(c).Size(CalendarCellSize, CalendarCellSize).
		Justify(ui.Center).AlignItems(ui.Center)
	box.Children(func() {
		b := ui.ButtonBase(c).Width(32).Height(30).Radius(ControlRadius).
			Justify(ui.Center).AlignItems(ui.Center).DimDisabled(false)
		b.Background(states(b, ui.Color{}, t.Subtle.Secondary, t.Subtle.Tertiary)).
			TextColor(t.Text.Primary)
		b.Children(func() {
			icon := caretUpSVG
			if !up {
				icon = caretDownSVG
			}
			// CalendarView.kt:392 and :397 draw the carets with
			// FontIconSolid8, an icon of 8 DIPs (FontIcon.kt:227-232).
			ui.Icon(c, icon).FontSize(8)
		})
		name := "Previous"
		if !up {
			name = "Next"
		}
		b.Label(name).Tooltip(name)
		b.OnClick(action)
	})
}

func calendarDecade(year int) int { return year - (year%10+10)%10 }

func (st *CalendarState) today(view time.Time) time.Time {
	if !st.Today.IsZero() {
		return st.Today
	}
	return time.Now().In(view.Location())
}

func calendarDayTable(c *ui.Context, t *Tokens, st *CalendarState, view, chosen time.Time, pick func(time.Time)) {
	today := st.today(view)
	offset := (int(st.FirstDayOfWeek)%7 + 7) % 7
	week := ui.Row(c).Height(CalendarCellSize)
	week.Children(func() {
		for i := range weekdayNames {
			index := (i + offset) % 7
			n := st.WeekdayNames[index]
			if n == "" {
				n = weekdayNames[index]
			}
			cell := ui.Box(c).Grow(1).Height(CalendarCellSize).
				Justify(ui.Center).AlignItems(ui.Center)
			cell.Children(func() { BodyStrong(ui.Text(c, n)) })
		}
	})
	ui.Box(c).Height(CalendarCellGap)
	first := time.Date(view.Year(), view.Month(), 1, 0, 0, 0, 0, view.Location())
	start := first.AddDate(0, 0, -(int(first.Weekday())+7-offset)%7)
	for r := 0; r < 6; r++ {
		if r > 0 {
			ui.Box(c).Height(CalendarCellGap)
		}
		row := ui.Row(c).Height(CalendarCellSize)
		row.Children(func() {
			for k := 0; k < 7; k++ {
				d := start.AddDate(0, 0, r*7+k)
				cell := ui.Box(c).Grow(1).Height(CalendarCellSize).
					Justify(ui.Center).AlignItems(ui.Center)
				caption := ""
				if d.Day() == 1 {
					caption = st.monthName(d.Month())
				}
				cell.Children(func() {
					item := calendarCircle(c, t, CalendarCellSize, strconv.Itoa(d.Day()),
						sameDay(d, today), sameDay(d, chosen), d.Month() != view.Month(), caption)
					if item.Label(st.monthName(d.Month()) + d.Format(" 2, 2006")).Clicked() {
						st.View = monthOf(d)
						pick(d)
					}
				})
			}
		})
	}
}

// calendarMonthTable offers the sixteen months from January, as
// calculateCandidateMonths lists them, four to a row.
func calendarMonthTable(c *ui.Context, t *Tokens, st *CalendarState, view time.Time) {
	today := st.today(view)
	for row := 0; row < 4; row++ {
		row := row
		r := ui.Row(c).Height(CalendarMonthYearSize).Justify(ui.SpaceAround)
		r.Children(func() {
			for col := 0; col < 4; col++ {
				i := row*4 + col
				year := view.Year()
				if i >= 12 {
					year++
				}
				month := time.Month(i%12 + 1)
				label := st.monthName(month)
				// MonthTable gives the month with monthValue 0 its year as a
				// header, which both Januaries of the sixteen carry.
				caption := ""
				if i%12 == 0 {
					caption = strconv.Itoa(year)
				}
				// MonthTable marks the month of currentDay (CalendarView.kt:257)
				// and passes selected = false always (:267): this port hands
				// the calendar one date, and marks it here.
				// Item marks the month today falls in as current
				// (CalendarView.kt:257 reads state.currentDay, the day the
				// state opened); a month cell names no selected state, so the
				// day the picker holds is not marked here
				// (CalendarView.kt:262-270).
				item := calendarCircle(c, t, CalendarMonthYearSize, label,
					today.Year() == year && today.Month() == month, false, year != view.Year(), caption)
				item.Label(label + " " + strconv.Itoa(year))
				item.OnClick(func() {
					if st == nil {
						return
					}
					st.View = time.Date(year, month, 1, 0, 0, 0, 0, view.Location())
					st.Choose = ChooseDay
				})
			}
		})
	}
}

// calendarYearTable offers the sixteen years from the decade's first, as
// calculateCandidateYears lists them, four to a row.
func calendarYearTable(c *ui.Context, t *Tokens, st *CalendarState, view time.Time) {
	first := calendarDecade(view.Year())
	today := st.today(view)
	for row := 0; row < 4; row++ {
		row := row
		r := ui.Row(c).Height(CalendarMonthYearSize).Justify(ui.SpaceAround)
		r.Children(func() {
			for col := 0; col < 4; col++ {
				year := first + row*4 + col
				// YearTable marks the year of currentDay (CalendarView.kt:230)
				// and never a chosen year (:231): the port's one date.
				// The year today falls in is current (CalendarView.kt:230),
				// not the year the picker holds.
				item := calendarCircle(c, t, CalendarMonthYearSize, strconv.Itoa(year),
					today.Year() == year, false, false, "")
				item.Label(strconv.Itoa(year))
				item.OnClick(func() {
					if st == nil {
						return
					}
					st.View = time.Date(year, view.Month(), 1, 0, 0, 0, 0, view.Location())
					st.Choose = ChooseMonth
				})
			}
		})
	}
}

// calendarCircle draws one cell of a calendar table as Item does: a round
// fill the accent takes while the cell is today, an accent border while it
// is today or chosen, and the text in the colour of its state.
func calendarCircle(c *ui.Context, t *Tokens, size float32, text string, current, selected, outOfRange bool, caption string) ui.Element {
	item := ui.ButtonBase(c).Size(size, size).Radius(size / 2).
		Justify(ui.Center).AlignItems(ui.Center).DimDisabled(false)
	fg := t.Text.Primary
	switch {
	case current:
		fg = t.OnAccent.Primary
	case selected:
		fg = t.AccentText.Primary
	case outOfRange:
		fg = t.Text.Tertiary
	}
	// A calendar cell is painted at once: CalendarView's Item takes its
	// scheme without animateColorAsState.
	bg := instantStates(item, ui.Color{}, t.Subtle.Secondary, t.Subtle.Tertiary)
	if current && !selected {
		bg = instantStates(item, t.AccentFill.Default, t.AccentFill.Secondary, t.AccentFill.Tertiary)
	}
	item.Background(bg).TextColor(fg)
	if current || selected {
		item.Border(1, t.AccentFill.Default)
	}
	item.Children(func() {
		inner := ui.Box(c).Size(size-4, size-4).Radius((size - 4) / 2).
			Justify(ui.Center).AlignItems(ui.Center)
		if current && selected {
			inner.Background(instantStates(item, t.AccentFill.Default, t.AccentFill.Secondary, t.AccentFill.Tertiary))
		}
		inner.Children(func() {
			Body(ui.Text(c, text)).TextColor(fg)
		})
		if caption != "" {
			// Item hangs a cell's header from the cell's top edge, 2 DIPs
			// down, in 8 DIPs over a line of 12: CalendarView.kt:500 sets
			// padding(top = 2.dp) and :504-505 fontSize 8.sp over
			// lineHeight 12.sp, which MyGo's LineHeight takes as a multiple
			// of the size, hence 1.5. Out of the flow, the header leaves
			// the cell's own text centred as it is without one.
			label := ui.Text(c, caption).FontSize(8).LineHeight(1.5).TextColor(fg)
			label.Attach(ui.AnchorTop, ui.AnchorTop)
			label.Top(2)
		}
	})
	return item
}

// monthOf returns the first day of a date's month, which is how the calendar
// holds the month it shows.
func monthOf(d time.Time) time.Time {
	return time.Date(d.Year(), d.Month(), 1, 0, 0, 0, 0, d.Location())
}

func sameDay(a, b time.Time) bool {
	ay, am, ad := a.Date()
	by, bm, bd := b.Date()
	return ay == by && am == bm && ad == bd
}

var caretUpSVG = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" viewBox="0 0 16 16"><path d="M8 5L13 11H3z" fill="currentColor"/></svg>`))

var caretDownSVG = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" viewBox="0 0 16 16"><path d="M8 11L3 5h10z" fill="currentColor"/></svg>`))

// CalendarDatePicker creates the field of Fluent's calendar date picker: a
// button showing the day of *date and opening the calendar below it while
// *open is true.
//
// A nil open shows the field without its calendar: the picker writes the flag
// as it opens and closes, and one that is nobody's would be lost every frame,
// so it stays shut rather than appearing to open. Keep a `new(bool)` beside
// the view to have it open and close on its own.
func CalendarDatePicker(c *ui.Context, date *time.Time, open *bool) ui.Element {
	return CalendarDatePickerState(c, date, open, nil)
}

// CalendarDatePickerState uses the supplied calendar settings and navigation state.
func CalendarDatePickerState(c *ui.Context, date *time.Time, open *bool, st *CalendarState) ui.Element {
	t := TokensOf(c)
	// Button pads its content 12 DIPs (Button.kt:738) and spaces the icon 8
	// from the text (Button.kt:790). MyGo's 1 DIP border insets the content by
	// one, so the padding is one less and the text starts 12 DIPs in, where
	// Compose's border, which paints over the content, leaves it.
	b := ui.ButtonBase(c).Height(ControlHeight).PaddingX(ControlPaddingX-1).Radius(ControlRadius).
		Gap(8).Border(1, t.Stroke.Control).AlignItems(ui.Center)
	b.Background(states(b, t.Control.Default, t.Control.Secondary, t.Control.Tertiary)).
		TextColor(t.Text.Primary)
	date, st = calendarModel(b, date, st)
	b.Children(func() {
		label := "Pick a date"
		if date != nil && !date.IsZero() {
			// CalendarDatePicker writes the day as year/month/day.
			label = fmt.Sprintf("%d/%d/%d", date.Year(), int(date.Month()), date.Day())
		}
		Body(ui.Text(c, label)).Grow(1).SingleLine()
		// ButtonDefaults.buttonColors paints the field and its icon with
		// the text primary, which FontIcon takes from LocalContentColor.
		// FontIcon takes FontIconSize.Standard, 16 DIPs (FontIcon.kt:403).
		ui.Icon(c, calendarSVG).FontSize(16).TextColor(t.Text.Primary)
	})
	if open == nil {
		// The field alone, as a reading of the date: there is no flag to open
		// the calendar with.
		return b
	}
	if b.Clicked() {
		*open = !*open
	}
	// BasicFlyout gives the calendar no content padding of its own
	// (CalendarDatePicker.kt:38) and Fluent places it 8 DIPs under the field
	// (flyoutDefaultPadding, Flyout.kt:528), in a panel of the flyout's
	// acrylic, 1 DIP of stroke.surface.flyout and its radius and shadow
	// (Flyout.kt:320-330, as this package's Flyout draws it).
	ui.PopoverBase(c, b, open, func(panel ui.Element) {
		panel.Padding(0).Radius(8).Background(t.Background.Acrylic).
			Border(1, t.Stroke.SurfaceFlyout).
			Shadow(0, 8, 16, 0, argb(0x33000000)).Top(8)
		panel.Children(func() {
			if calendarView(c, date, st, open).Changed() {
				b.SetChanged()
			}
		})
	})
	return b
}

var calendarSVG = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" viewBox="0 0 16 16"><rect x="2.5" y="3.5" width="11" height="10" rx="1.5" fill="none" stroke="currentColor" stroke-width="1.2"/><path d="M2.5 6.5H13.5M5 2V4.5M11 2V4.5" stroke="currentColor" stroke-width="1.2" stroke-linecap="round"/></svg>`))
