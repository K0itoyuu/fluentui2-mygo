package main

import (
	"time"

	"github.com/K0itoyuu/fluentui2-mygo/components"

	"github.com/egoist/mygo/ui"
)

// Each example owns its bindings so unrelated controls can be tried independently.
type variantSamples struct {
	iconStore                                iconStore
	iconNames                                []string
	iconMatches                              []int
	iconStyle, iconFilter                    string
	lazyPage                                 int
	lazyDrag                                 components.FlipDrag
	grid                                     ui.ListState
	gridSelection                            string
	accent                                   ui.Color
	previewDark, previewChecked              bool
	previewTheme                             *ui.Theme
	previewAccent                            ui.Color
	iconQuery, iconCopied                    string
	iconFilled                               bool
	iconPage                                 int
	exportOpen                               bool
	format, exportResult                     string
	secret, notes, quantity, region, account string
	reveal, sound                            bool
	mixed                                    ui.CheckState
	zoom, committed                          float64
	average                                  float32
	updated, dismissed                       bool
	slide                                    int
	drag                                     components.FlipDrag
	scroll                                   ui.ScrollState
	top, selector, layout, path              int
	pathOpen                                 bool
	editMenu, nested, pinned, commandsOpen   bool
	placements                               [4]bool
	dialog                                   components.DialogHost
	dialogResult, menuResult, commandResult  string
	date                                     time.Time
	calendar                                 components.CalendarState
	dateOpen                                 bool
	mode, mail, railPage                     int
	rail, preview                            bool
	tab                                      int
	power                                    powerExamples
}

func newVariantSamples() variantSamples {
	return variantSamples{
		format: "PDF", secret: "sample-key", quantity: "2", account: "Ada Lovelace", mixed: ui.CheckMixed,
		zoom: 125, committed: 125, average: 4.3, path: 3, rail: true, preview: true, power: powerExamples{enabled: true, on: [3]bool{true, true, true}},
		date: time.Now(), calendar: components.CalendarState{FirstDayOfWeek: time.Monday,
			WeekdayNames: [7]string{"日", "一", "二", "三", "四", "五", "六"},
			MonthNames:   [12]string{"一月", "二月", "三月", "四月", "五月", "六月", "七月", "八月", "九月", "十月", "十一月", "十二月"}},
	}
}

func hint(c *ui.Context, text string) {
	components.Caption(ui.Text(c, text)).TextColor(components.TokensOf(c).Text.Secondary)
}
