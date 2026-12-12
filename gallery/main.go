// Gallery tours the Fluent Design System that package components builds for
// MyGo: Fluent's buttons, inputs, status, collections, navigation, dialogs,
// dates, colors and type, with one page per component.
//
//	go run ./gallery
package main

import (
	"log"
	"time"

	"github.com/K0itoyuu/fluentui2-mygo/components"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

func main() {
	a := newApp()
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title:   "Fluent Gallery",
			Width:   1200,
			Height:  820,
			Content: ui.View(a.view),
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}

type app struct {
	paneCollapsed bool
	samples       variantSamples
	page          int
	dark          bool
	nav           []components.NavItem
	source        map[string]*bool

	// Buttons.
	splitEnabled, toggleEnabled                                              bool
	cardResult, confirmResult                                                string
	toolbarResult, flyoutResult, fileResult, overflowResult, editResult      string
	toggle, enabled, tag, favorite, details, bullets, bulletMenu, periodOpen bool
	clicks, count                                                            int
	period, dropResult, saveResult, mark                                     string

	// Inputs.
	submitText, submitted                                  string
	name, password, bio, search, city, fruit, plan, filter string

	// Selection.
	agree, mixed                 bool
	checkState                   ui.CheckState
	choice                       int
	on                           bool
	volume                       float64
	stars                        int
	fractional                   float32
	verticalPage, horizontalPage int
	verticalDrag                 components.FlipDrag
	// unrated stays zero so the placeholder shows; fixedIn is a read-only
	// average rating shown in the disabled color.
	unrated int
	fixedIn int

	// Collections.
	listChoice int
	grid       int
	// checks holds which of the check-marked list rows are chosen, a flag
	// per row, as a list that lets any number of them be chosen keeps them.
	checks []bool

	// Navigation.
	closedTabs    [2]bool
	dismissedBars [4]bool
	selector      int
	tab           int
	segment       int
	crumb         int
	menuBar       []bool
	// navBar holds the overflow bar's open flags, one per entry, and navOver
	// how many of them fit the room the bar has, which it learns a frame at a
	// time (OverflowMenuBar).
	navBar  []bool
	navOver *components.MenuBarOverflow
	// query is the rail's suggestion field.
	query string
	// navFold is whether the navigation view's pane is folded to its rail.
	navFold bool

	// Overlays.
	dialog, flyout, popup, menu, split, cmdFlyout, cmdLargeFlyout bool
	dateOpen                                                      bool

	// Dates and colors.
	day  time.Time
	tint ui.Color
	// cal holds the calendar's table, so its header can step from days to
	// months to years; cp holds the picker's format, so its button switches
	// between RGB and HSV, and whether it shows the More button and the
	// opacity rail, which the checks below the picker set as Fluent's own
	// gallery does.
	cal components.CalendarState
	cp  components.ColorPickerState
	// more, alpha and round are the picker's three switches, kept apart from
	// cp so the boxes can tell what they set.
	more, alpha, round bool
	// chips holds where the lite filter's row is scrolled, and flip how far
	// a press has dragged the flip view's page.
	chips ui.ScrollState
	flip  components.FlipDrag
}

func newApp() *app {
	a := &app{
		enabled:       true,
		splitEnabled:  true,
		toggleEnabled: true,
		mark:          "•",
		period:        "Week",
		submitText:    "London",
		source:        make(map[string]*bool),
		samples:       newVariantSamples(),
		fractional:    3.5,
		name:          "Ada Lovelace",
		bio:           "Writes the first algorithm.",
		city:          "London",
		fruit:         "Apple",
		plan:          "Pro",
		filter:        "All",
		checkState:    ui.CheckMixed,
		choice:        1,
		on:            true,
		volume:        60,
		stars:         3,
		fixedIn:       4,
		menuBar:       make([]bool, 2),
		navBar:        make([]bool, 5),
		navOver:       new(components.MenuBarOverflow),
		checks:        []bool{true, false, true},
		day:           time.Now(),
		tint:          ui.Hex("#0078D4"),
		password:      "hunter2",
	}
	a.setupNavigation()
	return a
}

var (
	buttonIconSVG      = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" viewBox="0 0 16 16"><rect x="2.5" y="4.5" width="11" height="7" rx="2" fill="none" stroke="currentColor" stroke-width="1.2"/></svg>`))
	inputIconSVG       = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" viewBox="0 0 16 16"><rect x="2.5" y="4.5" width="11" height="7" rx="1.5" fill="none" stroke="currentColor" stroke-width="1.2"/><path d="M5.5 6.5V9.5" stroke="currentColor" stroke-width="1.2" stroke-linecap="round"/></svg>`))
	selectionIconSVG   = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" viewBox="0 0 16 16"><path d="M3 8.6L6.2 11.8L13 4.6" fill="none" stroke="currentColor" stroke-width="1.4" stroke-linecap="round" stroke-linejoin="round"/></svg>`))
	statusIconSVG      = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" viewBox="0 0 16 16"><circle cx="8" cy="8" r="5.6" fill="none" stroke="currentColor" stroke-width="1.2"/><path d="M8 4.8V8" stroke="currentColor" stroke-width="1.3" stroke-linecap="round"/><circle cx="8" cy="10.6" r="0.85" fill="currentColor"/></svg>`))
	collectionsIconSVG = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" viewBox="0 0 16 16"><rect x="2.5" y="2.5" width="4.6" height="4.6" rx="1" fill="none" stroke="currentColor" stroke-width="1.2"/><rect x="8.9" y="2.5" width="4.6" height="4.6" rx="1" fill="none" stroke="currentColor" stroke-width="1.2"/><rect x="2.5" y="8.9" width="4.6" height="4.6" rx="1" fill="none" stroke="currentColor" stroke-width="1.2"/><rect x="8.9" y="8.9" width="4.6" height="4.6" rx="1" fill="none" stroke="currentColor" stroke-width="1.2"/></svg>`))
	navigationIconSVG  = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" viewBox="0 0 16 16"><path d="M2.5 4H13.5M2.5 8H9.5M2.5 12H13.5" stroke="currentColor" stroke-width="1.3" stroke-linecap="round"/><path d="M11.4 6.4L13.2 8L11.4 9.6" fill="none" stroke="currentColor" stroke-width="1.2" stroke-linecap="round" stroke-linejoin="round"/></svg>`))
	overlayIconSVG     = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" viewBox="0 0 16 16"><rect x="2.5" y="5.5" width="8" height="8" rx="1.5" fill="none" stroke="currentColor" stroke-width="1.2"/><path d="M5.5 5.5V3.9A1.4 1.4 0 0 1 6.9 2.5H12.1A1.4 1.4 0 0 1 13.5 3.9V9.1A1.4 1.4 0 0 1 12.1 10.5H10.5" fill="none" stroke="currentColor" stroke-width="1.2"/></svg>`))
	dateIconSVG        = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" viewBox="0 0 16 16"><rect x="2.5" y="3.5" width="11" height="10" rx="1.5" fill="none" stroke="currentColor" stroke-width="1.2"/><path d="M2.5 6.5H13.5M5.5 2.2V4.4M10.5 2.2V4.4" stroke="currentColor" stroke-width="1.2" stroke-linecap="round"/></svg>`))
	typeIconSVG        = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" viewBox="0 0 16 16"><path d="M3.4 12.8L8 3.2L12.6 12.8" fill="none" stroke="currentColor" stroke-width="1.3" stroke-linecap="round" stroke-linejoin="round"/><path d="M5.3 9.4H10.7" stroke="currentColor" stroke-width="1.2" stroke-linecap="round"/></svg>`))
	navViewIconSVG     = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" viewBox="0 0 16 16"><rect x="2.5" y="3.5" width="11" height="9" rx="1.5" fill="none" stroke="currentColor" stroke-width="1.2"/><path d="M6.5 3.5V12.5M8.5 6.2H11.5M8.5 8.6H11.5" stroke="currentColor" stroke-width="1.2" stroke-linecap="round"/></svg>`))
	tabsIconSVG        = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" viewBox="0 0 16 16"><path d="M2.5 3.5H7V6H2.5zM8.5 3.5H13V6H8.5z" fill="none" stroke="currentColor" stroke-width="1.1"/><path d="M2.5 6V12.5H13.5V6" fill="none" stroke="currentColor" stroke-width="1.2"/></svg>`))
)

var (
	starSVG              = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" viewBox="0 0 16 16"><path d="M8 2L9.9 6.2L14.5 6.8L11.2 10L12 14.5L8 12.3L4 14.5L4.8 10L1.5 6.8L6.1 6.2L8 2Z" fill="none" stroke="currentColor" stroke-width="1.2" stroke-linejoin="round"/></svg>`))
	homeSVG              = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" viewBox="0 0 16 16"><path d="M2.5 7L8 2.5L13.5 7V13H9.8V9.5H6.2V13H2.5V7Z" fill="none" stroke="currentColor" stroke-width="1.2" stroke-linejoin="round"/></svg>`))
	imageSVG             = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" viewBox="0 0 16 16"><rect x="2.5" y="3.5" width="11" height="9" rx="1.5" fill="none" stroke="currentColor" stroke-width="1.2"/><circle cx="6" cy="6.5" r="1.1" fill="currentColor"/><path d="M3.5 11L6.8 7.8L9.2 10L11 8.4L13 10.4" fill="none" stroke="currentColor" stroke-width="1.2" stroke-linejoin="round"/></svg>`))
	docSVG               = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" viewBox="0 0 16 16"><path d="M3.5 2.5H9L13 6.5V13.5H3.5V2.5Z" fill="none" stroke="currentColor" stroke-width="1.2" stroke-linejoin="round"/><path d="M9 2.5V6.5H13" fill="none" stroke="currentColor" stroke-width="1.2" stroke-linejoin="round"/></svg>`))
	shareSVG             = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" viewBox="0 0 16 16"><circle cx="12" cy="4" r="2" fill="none" stroke="currentColor" stroke-width="1.2"/><circle cx="4" cy="8" r="2" fill="none" stroke="currentColor" stroke-width="1.2"/><circle cx="12" cy="12" r="2" fill="none" stroke="currentColor" stroke-width="1.2"/><path d="M6 7L10 5M6 9L10 11" stroke="currentColor" stroke-width="1.2"/></svg>`))
	settingsSVG          = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" viewBox="0 0 16 16"><circle cx="8" cy="8" r="2.2" fill="none" stroke="currentColor" stroke-width="1.2"/><path d="M8 1.8V3.4M8 12.6V14.2M1.8 8H3.4M12.6 8H14.2M3.6 3.6L4.8 4.8M11.2 11.2L12.4 12.4M12.4 3.6L11.2 4.8M4.8 11.2L3.6 12.4" stroke="currentColor" stroke-width="1.2" stroke-linecap="round"/></svg>`))
	chevronRightSVGSmall = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="12" viewBox="0 0 12 12"><path d="M4.5 2.5L8 6L4.5 9.5" fill="none" stroke="currentColor" stroke-width="1.3" stroke-linecap="round" stroke-linejoin="round"/></svg>`))
)
