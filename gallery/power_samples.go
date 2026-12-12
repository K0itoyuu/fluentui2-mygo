package main

import (
	"github.com/K0itoyuu/fluentui2-mygo/components"

	"github.com/egoist/mygo/ui"
)

const powerTitle = "Power button functionality"
const powerCaption = "Adjust what your power buttons control"

func powerSwitch(c *ui.Context, on *bool) {
	label := "Off"
	if *on {
		label = "On"
	}
	components.Switcher(c, on, label, true, false).AlignSelf(ui.Center)
}

func (a *powerAction) item(c *ui.Context, heading string, icon func()) {
	choices := []string{"Sleep", "Hibernate", "Shut down", "Do nothing"}
	components.ExpanderItem(c, components.CardExpanderItemOptions{Heading: heading, Icon: icon, Trailing: func() {
		var items []components.MenuItem
		for i, label := range choices {
			items = append(items, components.MenuItem{Label: label, Action: func() { a.choice = i }})
		}
		components.DropdownButton(c, choices[a.choice], &a.open, items)
	}})
}

var powerSVG = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16" width="16" height="16"><path d="M8 1.5V8M5 3.6a5.7 5.7 0 1 0 6 0" stroke="currentColor" stroke-width="1.4" stroke-linecap="round" fill="none"/></svg>`))

type powerExamples struct {
	enabled, details bool
	expanded         [2]bool
	on               [3]bool
	actions          [3]powerAction
}

type powerAction struct {
	open   bool
	choice int
}
