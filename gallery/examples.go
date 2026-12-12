package main

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/K0itoyuu/fluentui2-mygo/components"
	"github.com/K0itoyuu/fluentui2-mygo/icons"
	"github.com/K0itoyuu/fluentui2-mygo/internal/iconpage"

	"github.com/egoist/mygo/ui"
)

var categories = []category{
	{"Basic input", buttonIconSVG, []componentPage{
		{"Button", "A button runs an action when you click it or activate it with the keyboard.", []example{
			demo("A simple button with text", func(a *app, c *ui.Context) {
				components.ButtonState(c, "Standard", components.Standard, !a.enabled).AlignSelf(ui.Start).OnClick(func() { a.clicks++ })
				hint(c, fmt.Sprintf("Clicks · %d", a.clicks))
			}, func(a *app, c *ui.Context) {
				components.Checkbox(c, &a.enabled, "Enabled")
			}),
			demo("Buttons with graphical content", func(a *app, c *ui.Context) {
				ui.Row(c).Gap(10).Wrap().AlignItems(ui.Center).Children(func() {
					components.IconButton(c, starSVG, "Favourite")
					components.IconButtonOf(c, settingsSVG, "Settings", components.Standard)
				})
			}),
			demo("Accent and subtle styles", func(a *app, c *ui.Context) {
				ui.Row(c).Gap(10).Wrap().AlignItems(ui.Center).Children(func() {
					components.AccentButton(c, "Accent")
					components.SubtleButton(c, "Subtle")
					components.OutlineButton(c, "Outline")
					components.TransparentButton(c, "Transparent")
				})
			}),
			demo("Disabled buttons", func(a *app, c *ui.Context) {
				ui.Row(c).Gap(10).Wrap().AlignItems(ui.Center).Children(func() {
					components.ButtonState(c, "Disabled", components.Standard, true)
					components.ButtonState(c, "Disabled accent", components.Accent, true)
				})
			}),
		}},
		{"DropDownButton", "Open a menu to choose one action from a list.", []example{
			demo("Simple DropDownButton", func(a *app, c *ui.Context) {
				var items []components.MenuItem
				for _, name := range []string{"Day", "Week", "Month"} {
					items = append(items, components.MenuItem{Label: name, Action: func() { a.period = name }})
				}
				ui.Row(c).Children(func() { components.DropdownButton(c, a.period, &a.periodOpen, items) })
			}),
			demo("DropDownButton with icons", func(a *app, c *ui.Context) {
				ui.Row(c).Children(func() {
					components.DropdownButton(c, "More actions", &a.menu, []components.MenuItem{
						{Label: "Rename", Icon: docSVG, Action: func() { a.dropResult = "Rename" }},
						{Label: "Duplicate", Icon: docSVG, Action: func() { a.dropResult = "Duplicate" }},
						{Label: "-"},
						{Label: "Delete", Shortcut: "Del", Action: func() { a.dropResult = "Delete" }},
					})
				})
				if a.dropResult != "" {
					hint(c, "Selected · "+a.dropResult)
				}
			}),
		}},
		{"HyperlinkButton", "Handle a click using a link styled as text.", []example{
			demo("A hyperlink with a click action", func(a *app, c *ui.Context) {
				components.HyperlinkButton(c, "Show details").AlignSelf(ui.Start).OnClick(func() { a.details = !a.details })
				if a.details {
					hint(c, "This action toggles details within the page.")
				}
			}),
		}},
		{"RepeatButton", "Hold down a button to repeat an action.", []example{
			demo("Increase or decrease a value", func(a *app, c *ui.Context) {
				ui.Row(c).Gap(10).Wrap().AlignItems(ui.Center).Children(func() {
					components.RepeatButton(c, "−", func() { a.count-- })
					components.BodyStrong(ui.Text(c, strconv.Itoa(a.count)))
					components.RepeatButton(c, "+", func() { a.count++ })
				})
			}),
		}},
		{"ToggleButton", "A toggle button keeps its pressed state between clicks.", []example{
			demo("Toggle a setting", func(a *app, c *ui.Context) {
				if a.toggleEnabled {
					components.ToggleButton(c, &a.toggle, "Toggle").AlignSelf(ui.Start)
				} else {
					components.ToggleButtonState(c, a.toggle, "Toggle").AlignSelf(ui.Start)
				}
				if a.toggle {
					hint(c, "On")
				} else {
					hint(c, "Off")
				}
			}, func(a *app, c *ui.Context) {
				components.Checkbox(c, &a.toggleEnabled, "Enabled")
			}),
		}},
		{"SplitButton", "Use the main button for the default action or open the arrow for more choices.", []example{
			demo("A SplitButton with text", func(a *app, c *ui.Context) {
				sb := components.SplitButtonWithOptions(c, "Save", components.SplitButtonOptions{Disabled: !a.splitEnabled})
				sb.Group.Width(156)
				sb.Button.OnClick(func() { a.saveResult = "Saved" })
				if sb.Arrow.Clicked() {
					a.split = !a.split
				}
				components.MenuFlyout(c, sb.Arrow, &a.split, 160, []components.MenuItem{
					{Label: "Save as…", Icon: docSVG, Action: func() { a.saveResult = "Save as…" }},
					{Label: "Save a copy", Action: func() { a.saveResult = "Copy saved" }},
					{Label: "-"},
					{Label: "Export", Shortcut: "Ctrl+E", Action: func() { a.saveResult = "Exported" }},
				})
				if a.saveResult != "" {
					hint(c, a.saveResult)
				}
			}, func(a *app, c *ui.Context) {
				components.Checkbox(c, &a.splitEnabled, "Enabled")
			}),
			demo("Accent and disabled SplitButtons", func(a *app, c *ui.Context) {
				s := &a.samples
				ui.Row(c).Wrap().Gap(12).AlignItems(ui.Center).Children(func() {
					b := components.SplitButtonWithOptions(c, "Export "+s.format, components.SplitButtonOptions{Accent: true, Content: func() { components.Icon(c, docSVG) }})
					b.Group.Width(174)
					b.Button.OnClick(func() { s.exportResult = "Sample export · Report." + s.format })
					if b.Arrow.Clicked() {
						s.exportOpen = !s.exportOpen
					}
					var entries []components.MenuItem
					for _, format := range []string{"PDF", "PNG", "SVG"} {
						entries = append(entries, components.MenuItem{Label: format, Action: func() { s.format = format; s.exportResult = "" }})
					}
					components.MenuFlyout(c, b.Arrow, &s.exportOpen, 130, entries)
					components.SplitButtonWithOptions(c, "Unavailable", components.SplitButtonOptions{Disabled: true}).Group.Width(156)
				})
				if s.exportResult != "" {
					hint(c, s.exportResult)
				} else {
					hint(c, "Choose a format with the arrow, then preview the export.")
				}
			}),
		}},
		{"ToggleSplitButton", "Toggle an option with the main button and choose a style with the arrow.", []example{
			demo("Bulleted list styles", func(a *app, c *ui.Context) {
				b := components.NewToggleSplitButton(c, &a.bullets, "Bullets")
				b.Group.Width(152)
				if b.Arrow.Clicked() {
					a.bulletMenu = !a.bulletMenu
				}
				var items []components.MenuItem
				for _, mark := range []string{"•", "–", "○"} {
					items = append(items, components.MenuItem{Label: mark + "  List", Action: func() { a.mark = mark; a.bullets = true }})
				}
				components.MenuFlyout(c, b.Arrow, &a.bulletMenu, 140, items)
				for _, line := range []string{"Apples", "Pears", "Oranges"} {
					if a.bullets {
						line = a.mark + "  " + line
					}
					components.Body(ui.Text(c, line))
				}
			}),
		}},
		{"PillButton", "Use rounded toggles as tags or filters.", []example{
			demo("Pill buttons with text and icons", func(a *app, c *ui.Context) {
				ui.Row(c).Gap(10).Wrap().AlignItems(ui.Center).Children(func() {
					components.PillButton(c, &a.tag, "Design")
					components.PillButtonContent(c, &a.favorite, "Favorite", func() { components.Icon(c, starSVG) })
				})
			}),
		}},
		{"CheckBox", "Select independent options or represent a mixed selection.", []example{
			demo("Checked and mixed states", func(a *app, c *ui.Context) {
				components.Checkbox(c, &a.agree, "I agree to the terms")
				components.CheckboxState(c, &a.checkState, "Select all")
			}),
			demo("Disabled check boxes", func(a *app, c *ui.Context) {
				components.CheckboxDisabled(c, &a.mixed, "Receive news", true)
				components.CheckboxStateDisabled(c, &a.samples.mixed, "Some folders selected", true)
			}),
		}},
		{"RadioButton", "Choose one option in a group using the pointer or arrow keys.", []example{
			demo("Choose a calendar view", func(a *app, c *ui.Context) {
				components.RadioGroup(c, "", func() {
					components.Radio(c, &a.choice, 0, "Day")
					components.Radio(c, &a.choice, 1, "Week")
					components.Radio(c, &a.choice, 2, "Month")
				})
			}),
		}},
		{"ToggleSwitch", "Apply a setting immediately by switching it on or off.", []example{
			demo("Notification preferences", func(a *app, c *ui.Context) {
				components.Switcher(c, &a.on, "Enable notifications", false, false)
				components.Switcher(c, &a.samples.sound, "Play a sound", true, !a.on)
			}),
		}},
		{"Slider", "Drag the thumb or use arrow keys to select a value.", []example{
			demo("Stepped volume slider", func(a *app, c *ui.Context) {
				components.SliderStep(c, &a.volume, 0, 100, 10)
				components.Caption(ui.Text(c, "Volume")).TextColor(components.TokensOf(c).Text.Secondary)
			}),
			demo("Free dragging with a value tooltip", func(a *app, c *ui.Context) {
				s := &a.samples
				percent := func(v float64) string { return fmt.Sprintf("%.0f%%", v) }
				components.SliderWithOptions(c, &s.zoom, 50, 200, components.SliderOptions{Step: 25, FreeDrag: true, Tooltip: percent, OnFinished: func(v float64) { s.committed = v }}).Label("Zoom")
				hint(c, "Zoom "+percent(s.committed)+" · Release to apply")
			}),
		}},
		{"RatingControl", "Select a rating or show a read-only average.", []example{
			demo("Whole stars, placeholder and disabled ratings", func(a *app, c *ui.Context) {
				ui.Row(c).Wrap().Gap(24).Children(func() {
					components.Rating(c, &a.stars, 5)
					components.RatingPlaceholder(c, &a.unrated, 5, 3)
					components.RatingDisabled(c, &a.fixedIn, 5)
				})
			}),
			demo("Fractional and read-only ratings", func(a *app, c *ui.Context) {
				s := &a.samples
				ui.Row(c).Wrap().Gap(24).Children(func() {
					components.RatingControl(c, &a.fractional, components.RatingOptions{Fractional: true, ClearEnabled: true, Caption: fmt.Sprintf("Your rating %.1f", a.fractional)})
					components.RatingControl(c, &s.average, components.RatingOptions{ReadOnly: true, Caption: "Average 4.3"})
				})
			}),
		}},
		{"ComboBox", "Choose from a list or type to filter suggestions.", []example{
			demo("Editable ComboBox", func(a *app, c *ui.Context) {
				components.ComboBox(c, &a.fruit, []string{"Apple", "Banana", "Cherry", "Grape", "Lemon"})
			}),
			demo("Selection only", func(a *app, c *ui.Context) {
				s := &a.samples
				components.ComboBoxWithOptions(c, &s.region, []string{"Americas", "Europe", "Asia Pacific"}, components.ComboBoxOptions{Header: "Region", Placeholder: "Choose a region", SelectOnly: true})
			}),
			demo("Plan dropdown", func(a *app, c *ui.Context) {
				components.Dropdown(c, &a.plan, []string{"Free", "Pro", "Team", "Enterprise"})
			}),
		}},
		{"LiteFilter", "Filter content using a horizontal list of chips.", []example{
			demo("File types", func(a *app, c *ui.Context) {
				components.LiteFilter(c, &a.filter, []string{"All", "Images", "Documents", "Videos", "Audio", "Archives", "Other"}, &a.chips)
			}),
		}},
		{"SegmentedControl", "Switch between related views using text or icons.", []example{
			demo("Text segments", func(a *app, c *ui.Context) {
				components.SegmentedControl(c, &a.segment, "List", "Grid", "Gallery")
			}),
			demo("Icon segments", func(a *app, c *ui.Context) {
				s := &a.samples
				components.SegmentedControlOf(c, &s.layout, []components.ChoiceItem{{Name: "List view", Icon: navigationIconSVG}, {Name: "Grid view", Icon: collectionsIconSVG}, {Name: "Photo view", Icon: imageSVG}})
				hint(c, []string{"List", "Grid", "Photos"}[s.layout])
			}),
		}},
		{"ColorPicker", "Choose a tint using the spectrum, sliders or a hexadecimal value.", []example{
			demo("Color picker with optional controls", func(a *app, c *ui.Context) {
				a.cp.More, a.cp.Alpha, a.cp.Round = a.more, a.alpha, a.round
				components.ColorPickerWith(c, &a.tint, &a.cp)
			}, func(a *app, c *ui.Context) {
				components.Checkbox(c, &a.more, "More button")
				components.Checkbox(c, &a.alpha, "Opacity")
				components.Checkbox(c, &a.round, "Round spectrum")
			}),
			demo("Color well and hexadecimal input", func(a *app, c *ui.Context) {
				components.Body(ui.Text(c, "Tint"))
				components.ColorWell(c, &a.tint)
				components.Caption(ui.Text(c, "Hex value"))
				components.HexColorTextField(c, &a.tint, a.alpha).Width(140)
			}),
			demo("Round color spectrum", func(a *app, c *ui.Context) {
				components.RoundColorSpectrum(c, &a.tint, 200)
			}),
		}},
	}},
	{"Collections", collectionsIconSVG, []componentPage{
		{"Expander", "An expander control that can be used to create Windows 11 style settings experiences.", []example{
			demo("Basic Expander", func(a *app, c *ui.Context) {
				s := &a.samples.power
				components.ExpanderWithOptions(c, components.ExpanderOptions{
					Header: powerTitle, Caption: powerCaption, Open: &s.expanded[0],
					Icon:     func() { components.Icon(c, powerSVG) },
					Trailing: func() { powerSwitch(c, &s.on[0]) },
					Content: func() {
						s.actions[0].item(c, "When I press the power button on battery", func() {})
						components.ExpanderItemSeparator(c)
						s.actions[1].item(c, "When I press the power button when plugged in", func() {})
					},
				})

			}),
			demo("Expander without icon", func(a *app, c *ui.Context) {
				s := &a.samples.power
				components.ExpanderWithOptions(c, components.ExpanderOptions{
					Header: powerTitle, Caption: powerCaption, Open: &s.expanded[1],
					Trailing: func() { powerSwitch(c, &s.on[1]) },
					Content:  func() { s.actions[2].item(c, "When I press the power button on battery", nil) },
				})

			}),
			demo("Card Expander Item", func(a *app, c *ui.Context) {
				s := &a.samples.power
				components.CardExpanderItemWithOptions(c, components.CardExpanderItemOptions{
					Heading: powerTitle, Caption: powerCaption,
					Icon:     func() { components.Icon(c, powerSVG) },
					Trailing: func() { powerSwitch(c, &s.on[2]) },
				})

			}),
			demo("Clickable Card Expander Item", func(a *app, c *ui.Context) {
				s := &a.samples.power
				components.CardExpanderItemWithOptions(c, components.CardExpanderItemOptions{
					Heading: powerTitle, Caption: powerCaption, Disabled: !s.enabled,
					Icon:     func() { components.Icon(c, powerSVG) },
					Dropdown: func() { components.Icon(c, chevronRightSVGSmall) },
					OnClick:  func() { s.details = true },
				})
				components.Dialog(c, &s.details, components.DialogOptions{Title: powerTitle, Message: "Use the expanders above to choose what happens on battery and when plugged in.", Close: "Close"})

			}, func(a *app, c *ui.Context) {
				components.Checkbox(c, &a.samples.power.enabled, "Enabled")
			}),
		}},
		{"FlipView", "Browse one page at a time using arrows or a drag gesture.", []example{
			demo("1,000 pages on demand", func(a *app, c *ui.Context) {
				s := &a.samples
				ui.Column(c).Height(160).Children(func() {
					components.LazyFlipView(c, &s.lazyPage, 1000, &s.lazyDrag, components.FlipViewOptions{}, func(i int) {
						ui.Column(c).Fill().Center().Gap(8).Children(func() {
							components.Icon(c, icons.Regular.Document()).FontSize(32).TextColor(components.TokensOf(c).Accent())
							components.BodyStrong(ui.Text(c, fmt.Sprintf("Page %d of 1,000", i+1)))
						})
					})
				})
			}),
			demo("Horizontal flip view", func(a *app, c *ui.Context) {
				ui.Column(c).Height(180).Children(func() {
					components.FlipView(c, &a.horizontalPage, []func(){
						func() { components.Body(ui.Text(c, "First page")) },
						func() { components.Body(ui.Text(c, "Second page")) },
						func() { components.Body(ui.Text(c, "Third page")) },
					}, &a.flip)
				})
			}),
			demo("Vertical flip view", func(a *app, c *ui.Context) {
				ui.Column(c).Height(180).Children(func() {
					components.VerticalFlipView(c, &a.verticalPage, []func(){func() { components.Body(ui.Text(c, "Top")) }, func() { components.Body(ui.Text(c, "Middle")) }, func() { components.Body(ui.Text(c, "Bottom")) }}, &a.verticalDrag)
				})
			}),
		}},
		{"GridView", "Arrange related items in a grid.", []example{
			demo("Virtual grid · 10,000 items", func(a *app, c *ui.Context) {
				s := &a.samples
				width, _ := c.Size()
				columns := 4
				if width < 600 {
					columns = 2
				}
				components.VirtualGridView(c, &s.grid, 10000, columns, func(i int) components.GridItem {
					label := fmt.Sprintf("Item %d", i+1)
					return components.GridItem{Title: label, Icon: imageSVG, Action: func() { s.gridSelection = label }}
				}).Height(320)
				if s.gridSelection != "" {
					hint(c, "Selected · "+s.gridSelection)
				}
			}),
			demo("A three-column grid", func(a *app, c *ui.Context) {
				items := make([]components.GridItem, 6)
				for i := range items {
					items[i] = components.GridItem{Title: "Item", Subtitle: "12 MB", Icon: imageSVG}
				}
				components.GridView(c, items, 3)
			}),
		}},
		{"ListItem", "Show a collection of rows with optional selection controls.", []example{
			demo("List items with icons and badges", func(a *app, c *ui.Context) {
				ui.Column(c).Gap(2).Children(func() {
					components.ListItem(c, components.ListItemOptions{Title: "Photos", Subtitle: "1,024 items", Icon: imageSVG, Selected: true})
					components.ListItem(c, components.ListItemOptions{Title: "Documents", Subtitle: "242 items", Icon: docSVG})
					components.ListItem(c, components.ListItemOptions{Title: "Shared", Subtitle: "18 items", Icon: shareSVG, Trailing: func() {
						components.Badge(c, "3")
					}})
				})
			}),
			demo("Single and multiple selection", func(a *app, c *ui.Context) {
				ui.Row(c).Wrap().Gap(24).Children(func() {
					// A list that lets one row be chosen marks it with a dot in the
					// slot at its start, as ListItemSelectionType.Radio does.
					ui.Column(c).Width(240).Gap(2).Children(func() {
						for i, label := range []string{"One", "Two", "Three"} {
							n := i
							components.ListItem(c, components.ListItemOptions{
								Title: label, Icon: docSVG, Selection: components.ListItemSelectRadio,
								Selected: a.listChoice == n,
								OnClick:  func() { a.listChoice = n },
							})
						}
					})
					// One that lets any number marks the chosen rows with a check.
					ui.Column(c).Width(240).Gap(2).Children(func() {
						for i, label := range []string{"Photos", "Documents", "Shared"} {
							n := i
							components.ListItem(c, components.ListItemOptions{
								Title: label, Subtitle: "1,024 items", Icon: imageSVG,
								Selection: components.ListItemSelectCheck, Selected: a.checks[n],
								OnClick: func() { a.checks[n] = !a.checks[n] },
							})
						}
					})
				})
			}),
		}},
	}},
	{"Date and time", dateIconSVG, []componentPage{
		{"Calendar", "Browse days, months and years to choose a date.", []example{
			demo("Calendar view", func(a *app, c *ui.Context) {
				components.CalendarViewState(c, &a.day, &a.cal)
			}),
		}},
		{"CalendarDatePicker", "Choose a date from a calendar anchored to a field.", []example{
			demo("Date field", func(a *app, c *ui.Context) {
				ui.Column(c).Width(220).Children(func() {
					components.CalendarDatePicker(c, &a.day, &a.dateOpen)
				})
			}),
			demo("Localized calendar", func(a *app, c *ui.Context) {
				s := &a.samples
				ui.Row(c).Gap(16).AlignItems(ui.Center).Children(func() {
					components.CalendarDatePickerState(c, &s.date, &s.dateOpen, &s.calendar).Width(220)
					hint(c, "Chinese month and weekday labels · Monday first")
				})
			}),
		}},
	}},
	{"Design", typeIconSVG, []componentPage{
		{"Theme", "Accent colors and local appearance.", []example{
			demo("Local accent palette", func(a *app, c *ui.Context) {
				s := &a.samples
				if s.accent.A == 0 {
					s.accent = ui.Hex("#9861DE")
				}
				ui.Row(c).Gap(12).Wrap().AlignItems(ui.Center).Children(func() {
					components.HexColorTextField(c, &s.accent, false).Width(132)
					components.Checkbox(c, &s.previewDark, "Dark preview")
				})
				if s.previewTheme == nil || s.previewTheme.Dark != s.previewDark || s.previewAccent != s.accent {
					s.previewTheme = components.ThemeWithAccent(s.previewDark, s.accent)
					s.previewAccent = s.accent
				}
				ui.Themed(c, s.previewTheme).Padding(16).Gap(16).Radius(6).Children(func() {
					ramp := components.TokensOf(c).Shades
					ui.Row(c).Gap(2).Children(func() {
						for _, color := range []ui.Color{ramp.Dark3, ramp.Dark2, ramp.Dark1, ramp.Base, ramp.Light1, ramp.Light2, ramp.Light3} {
							ui.Box(c).Grow(1).Height(32).Radius(3).Background(color).Tooltip(components.ColorHex(color))
						}
					})
					ui.Row(c).Wrap().Gap(12).AlignItems(ui.Center).Children(func() {
						components.AccentButton(c, "Toggle").OnClick(func() { s.previewChecked = !s.previewChecked })
						components.ToggleSwitch(c, &s.previewChecked)
						components.ProgressRing(c, -1)
					})
				})
			}),
		}},
		{"Typography", "Compare text styles in the Fluent type ramp.", []example{
			demo("Display, headings and body text", func(a *app, c *ui.Context) {
				ui.Column(c).Gap(8).Children(func() {
					components.Display(ui.Text(c, "Display"))
					components.TitleLarge(ui.Text(c, "Title large"))
					components.Title(ui.Text(c, "Title"))
					components.Subtitle(ui.Text(c, "Subtitle"))
					components.BodyLarge(ui.Text(c, "Body large"))
					components.BodyStrong(ui.Text(c, "Body strong"))
					components.Body(ui.Text(c, "Body"))
					components.Caption(ui.Text(c, "Caption")).TextColor(components.TokensOf(c).Text.Secondary)
				})
			}),
		}},
		{"Icons", "Fluent System Icons, animated icons and compact font glyphs.", []example{
			demo("Fluent System Icons", func(a *app, c *ui.Context) {
				s := &a.samples
				ui.Row(c).Wrap().Gap(12).AlignItems(ui.Center).Children(func() {
					components.SearchBox(c, &s.iconQuery).Width(220).OnChange(func() { s.iconPage = 0 })
					components.Checkbox(c, &s.iconFilled, "Filled").OnChange(func() { s.iconPage = 0 })
				})
				style, names := "Regular", icons.Regular.Names
				if s.iconFilled {
					style, names = "Filled", icons.Filled.Names
				}
				query := strings.ToLower(strings.TrimSpace(s.iconQuery))
				if s.iconStyle != style || s.iconFilter != query {
					if s.iconStyle != style {
						s.iconNames = names()
					}
					s.iconStyle, s.iconFilter, s.iconPage = style, query, 0
					s.iconMatches = s.iconMatches[:0]
					for index, name := range s.iconNames {
						if query == "" || strings.Contains(strings.ToLower(name), query) {
							s.iconMatches = append(s.iconMatches, index)
						}
					}
				}
				matches := s.iconMatches
				if len(matches) == 0 {
					hint(c, "No matching icons")
					return
				}
				const size = iconpage.Size
				pages := (len(matches) + size - 1) / size
				page := min(s.iconPage, pages-1)
				ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
					components.IconButton(c, icons.Regular.ChevronLeft(), "Previous page").Disabled(page == 0).OnClick(func() { s.iconPage = page - 1 })
					ui.Text(c, fmt.Sprintf("%d / %d · %d icons", page+1, pages, len(matches)))
					components.IconButton(c, icons.Regular.ChevronRight(), "Next page").Disabled(page+1 == pages).OnClick(func() { s.iconPage = page + 1 })
				})
				failed := false
				ui.Row(c).Wrap().Gap(8).Children(func() {
					for _, index := range matches[page*size : min((page+1)*size, len(matches))] {
						name := s.iconNames[index]
						call := "icons." + style + "." + name + "()"
						ctx := c.Key(call)
						svg, loadFailed := s.iconStore.get(ctx, style, index, name)
						if svg == nil {
							failed = failed || loadFailed
							ui.Box(ctx).Size(32, 32).Radius(4).Background(components.TokensOf(c).Subtle.Secondary)
							continue
						}
						button := components.IconButton(ctx, svg, name).OnClick(func() { c.WriteClipboard(call); s.iconCopied = call })
						components.Tooltip(ctx, button, "Copy "+call)
					}
				})
				if failed {
					components.Button(c, "Retry loading icons").AlignSelf(ui.Start).OnClick(s.iconStore.retry)
				}
				if s.iconCopied != "" {
					hint(c, "Copied "+s.iconCopied)
				}
			}),
			demo("Press and hold an icon", func(a *app, c *ui.Context) {
				ui.Row(c).Gap(28).AlignItems(ui.Start).Children(func() {
					ui.Column(c).Gap(6).AlignItems(ui.Center).Children(func() {
						components.BackIcon(c, 16)
						components.Caption(ui.Text(c, "Back")).TextColor(components.TokensOf(c).Text.Secondary)
					})
					ui.Column(c).Gap(6).AlignItems(ui.Center).Children(func() {
						components.NavigationIcon(c, 16)
						components.Caption(ui.Text(c, "Navigation")).TextColor(components.TokensOf(c).Text.Secondary)
					})
					ui.Column(c).Gap(6).AlignItems(ui.Center).Children(func() {
						components.SettingIcon(c, 16)
						components.Caption(ui.Text(c, "Settings")).TextColor(components.TokensOf(c).Text.Secondary)
					})
				})
			}),
			demo("Compact font icons", func(a *app, c *ui.Context) {
				ui.Row(c).Gap(12).AlignItems(ui.Center).Children(func() {
					for _, glyph := range []string{"\uedd9", "\uedda", "\ueddb", "\ueddc"} {
						components.FontIconSolid8(c, glyph)
					}
					components.Caption(ui.Text(c, "8 DIP carets"))
				})
			}),
		}},
		{"Card", "Group related information on a surface.", []example{
			demo("A card with a heading", func(a *app, c *ui.Context) {
				components.Card(c, 16, func() {
					components.BodyStrong(ui.Text(c, "Card"))
					components.Body(ui.Text(c, "A card holds related content on the page."))
				})
			}),
			demo("Clickable cards", func(a *app, c *ui.Context) {
				ui.Row(c).Wrap().Gap(12).AlignItems(ui.Start).Children(func() {
					components.CardButton(c, 16, func() { a.cardResult = "Card selected" }, func() {
						ui.Column(c).Gap(4).Children(func() {
							components.BodyStrong(ui.Text(c, "A card"))
							components.Caption(ui.Text(c, "Hover or press me")).TextColor(components.TokensOf(c).Text.Secondary)
						})
					}).Width(200)
					components.CardButton(c, 16, func() { a.cardResult = "Report.docx selected" }, func() {
						ui.Column(c).Gap(4).Children(func() {
							ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
								ui.Icon(c, docSVG).FontSize(16)
								components.Body(ui.Text(c, "Report.docx"))
							})
							components.Caption(ui.Text(c, "12 KB")).TextColor(components.TokensOf(c).Text.Secondary)
						})
					}).Width(200)
				})
				if a.cardResult != "" {
					hint(c, a.cardResult)
				}
			}),
		}},
	}},
	{"Dialogs and flyouts", overlayIconSVG, []componentPage{
		{"ContentDialog", "Ask for a decision before continuing.", []example{
			demo("Confirmation dialog", func(a *app, c *ui.Context) {
				if components.AccentButton(c, "Show dialog").AlignSelf(ui.Start).Clicked() {
					a.dialog = true
				}
				components.ContentDialog(c, &a.dialog, components.DialogOptions{
					Width:     components.DialogWidthMax,
					Title:     "Replace the existing file?",
					Message:   "A file named Report.docx already exists in Documents. Replacing it will overwrite the saved version with your current changes.\n\nChoose Cancel to keep the original and return to editing.",
					Primary:   "Replace",
					Close:     "Cancel",
					OnPrimary: func() { a.confirmResult = "Sample file replaced" },
					OnClose:   func() { a.confirmResult = "Original file kept" },
				})
				if a.confirmResult != "" {
					hint(c, a.confirmResult)
				}
			}),
			demo("Dialog host with three actions", func(a *app, c *ui.Context) {
				s := &a.samples
				ui.Row(c).Gap(16).AlignItems(ui.Center).Children(func() {
					components.Button(c, "Review changes").OnClick(func() {
						s.dialog.Show(components.DialogOptions{Title: "Save your changes?", Message: "Choose what to do with the sample document.", Primary: "Save", Secondary: "Discard", Close: "Cancel",
							OnPrimary: func() { s.dialogResult = "Changes saved" }, OnSecondary: func() { s.dialogResult = "Changes discarded" }, OnClose: func() { s.dialogResult = "Editing resumed" }})
					})
					hint(c, s.dialogResult)
				})
				components.ContentDialogHost(c, &s.dialog)
			}),
		}},
		{"Flyout", "Display temporary content next to a control.", []example{
			demo("Anchored flyout", func(a *app, c *ui.Context) {
				ui.Row(c).Gap(10).Wrap().AlignItems(ui.Center).Children(func() {
					fb := components.Button(c, "Flyout")
					if fb.Clicked() {
						a.flyout = !a.flyout
					}
					components.Flyout(c, fb, &a.flyout, components.FlyoutOptions{Width: 260}, func() {
						components.BodyStrong(ui.Text(c, "Quick settings"))
						components.Caption(ui.Text(c, "Sound, brightness and themes")).TextColor(components.TokensOf(c).Text.Secondary)
					})
				})
			}),
			demo("Flyout placement", func(a *app, c *ui.Context) {
				s := &a.samples
				ui.Row(c).Gap(10).AlignItems(ui.Center).Children(func() {
					for i, side := range []components.FlyoutPlacement{components.FlyoutBelow, components.FlyoutAbove, components.FlyoutLeft, components.FlyoutRight} {
						label := []string{"Below", "Above", "Left", "Right"}[i]
						b := components.Button(c, label)
						if b.Clicked() {
							s.placements[i] = !s.placements[i]
						}
						components.Flyout(c, b, &s.placements[i], components.FlyoutOptions{Placement: side, Width: 170}, func() {
							components.BodyStrong(ui.Text(c, "Placement · "+label))
							components.SubtleButton(c, "Dismiss").OnClick(func() { s.placements[i] = false })
						})
					}
				})
			}),
		}},
		{"Popup", "Display custom content in an anchored popup.", []example{
			demo("Custom popup", func(a *app, c *ui.Context) {
				ui.Row(c).Gap(10).Wrap().AlignItems(ui.Center).Children(func() {
					pb := components.Button(c, "Popup")
					if pb.Clicked() {
						a.popup = !a.popup
					}
					components.Popup(c, pb, &a.popup, func() {
						ui.Column(c).Padding(12).Gap(6).Children(func() {
							components.Body(ui.Text(c, "A popup of your own"))
						})
					})
				})
			}),
		}},
	}},
	{"Menus and toolbars", navigationIconSVG, []componentPage{
		{"CommandBar", "Organize common actions in a toolbar.", []example{
			demo("Standard and large commands", func(a *app, c *ui.Context) {
				cmds := []components.Command{
					{Label: "Save", Icon: docSVG, Action: func() { a.toolbarResult = "Save" }},
					{Label: "Share", Icon: shareSVG, Action: func() { a.toolbarResult = "Share" }},
					{Label: "", Icon: nil},
					{Label: "Settings", Icon: settingsSVG, Action: func() { a.toolbarResult = "Settings" }},
				}
				ui.Column(c).Gap(12).Children(func() {
					components.CommandBar(c, cmds, nil)
					// The large bar stacks an icon over its label with room between
					// them; expanded, it takes the acrylic fill behind them.
					components.LargeCommandBar(c, true, cmds, nil)
					if a.toolbarResult != "" {
						hint(c, "Selected · "+a.toolbarResult)
					}
				})
			}),
			demo("Expandable commands", func(a *app, c *ui.Context) {
				s := &a.samples
				components.CommandBarWithOptions(c, []components.Command{
					{Label: "Pin", Icon: starSVG, Toggle: &s.pinned}, {}, {Label: "Share", Icon: shareSVG, Action: func() { s.commandResult = "Sharing preview" }}, {Label: "Print", Disabled: true},
				}, components.CommandBarOptions{Expanded: &s.commandsOpen, Spacing: 6, Secondary: func() {
					ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
						components.CommandBarButton(c, components.Command{Label: "Archive", Icon: docSVG, Action: func() { s.commandResult = "Archived" }}, false)
						components.CommandBarSeparator(c, false)
						components.CommandBarButton(c, components.Command{Label: "Restore", Action: func() { s.commandResult = "Restored" }}, false)
					})
				}})
				state := "Unpinned"
				if s.pinned {
					state = "Pinned"
				}
				if s.commandResult != "" {
					state += " · " + s.commandResult
				}
				hint(c, state)
			}),
		}},
		{"CommandBarFlyout", "Open a contextual toolbar from a button.", []example{
			demo("Regular and large flyouts", func(a *app, c *ui.Context) {
				cmds := []components.Command{
					{Label: "Cut", Icon: docSVG, Action: func() { a.flyoutResult = "Cut" }},
					{Label: "Copy", Icon: docSVG, Action: func() { a.flyoutResult = "Copy" }},
					{Label: "Share", Icon: shareSVG, Action: func() { a.flyoutResult = "Share" }},
				}
				ui.Row(c).Gap(16).AlignItems(ui.Start).Children(func() {
					// The flyout is a 48 DIP row of 64 by 36 DIP commands with their
					// icon over their label.
					cb := components.Button(c, "More commands")
					if cb.Clicked() {
						a.cmdFlyout = !a.cmdFlyout
					}
					components.CommandBarFlyout(c, cb, &a.cmdFlyout, cmds)
					// The large one is the same panel at Fluent's large metrics: a 64
					// DIP row whose commands stand 52 DIPs tall.
					lb := components.Button(c, "Large flyout")
					if lb.Clicked() {
						a.cmdLargeFlyout = !a.cmdLargeFlyout
					}
					components.LargeCommandBarFlyout(c, lb, &a.cmdLargeFlyout, cmds)
				})
				if a.flyoutResult != "" {
					hint(c, "Selected · "+a.flyoutResult)
				}
			}),
		}},
		{"MenuBar", "Group commands in menus and fold excess entries into an overflow menu.", []example{
			demo("File and edit menus", func(a *app, c *ui.Context) {
				components.MenuBar(c, a.menuBar, []components.MenuBarEntry{
					{Label: "File", Items: []components.MenuItem{
						{Label: "New", Shortcut: "Ctrl+N", Action: func() { a.fileResult = "New" }},
						{Label: "Open…", Shortcut: "Ctrl+O", Action: func() { a.fileResult = "Open" }},
						{Label: "-"},
						{Label: "Exit", Action: func() { a.fileResult = "Exit" }},
					}},
					{Label: "Edit", Items: []components.MenuItem{
						{Label: "Undo", Shortcut: "Ctrl+Z", Action: func() { a.fileResult = "Undo" }},
						{Label: "Redo", Shortcut: "Ctrl+Y", Disabled: true},
					}},
				})
				if a.fileResult != "" {
					hint(c, "Selected · "+a.fileResult)
				}
			}),
			demo("Overflow at 220 DIP", func(a *app, c *ui.Context) {
				components.OverflowMenuBar(c, a.navBar, []components.MenuBarEntry{
					{Label: "File", Items: []components.MenuItem{{Label: "New", Action: func() { a.overflowResult = "New" }}}},
					{Label: "Edit", Items: []components.MenuItem{{Label: "Undo", Action: func() { a.overflowResult = "Undo" }}}},
					{Label: "View", Items: []components.MenuItem{{Label: "Zoom", Action: func() { a.overflowResult = "Zoom" }}}},
					{Label: "Format", Items: []components.MenuItem{{Label: "Bold", Action: func() { a.overflowResult = "Bold" }}}},
					{Label: "Help", Items: []components.MenuItem{{Label: "About", Action: func() { a.overflowResult = "About" }}}},
				}, a.navOver).Width(220)
				if a.overflowResult != "" {
					hint(c, "Selected · "+a.overflowResult)
				}
			}),
		}},
		{"MenuFlyout", "Show a list of actions and nested menus.", []example{
			demo("Editing commands", func(a *app, c *ui.Context) {
				ui.Row(c).Gap(10).Wrap().AlignItems(ui.Center).Children(func() {
					mb := components.Button(c, "Menu flyout")
					if mb.Clicked() {
						a.samples.editMenu = !a.samples.editMenu
					}
					components.MenuFlyout(c, mb, &a.samples.editMenu, 180, []components.MenuItem{
						{Label: "Cut", Shortcut: "Ctrl+X", Action: func() { a.editResult = "Cut" }},
						{Label: "Copy", Shortcut: "Ctrl+C", Action: func() { a.editResult = "Copy" }},
						{Label: "Paste", Shortcut: "Ctrl+V", Action: func() { a.editResult = "Paste" }},
					})
					if a.editResult != "" {
						hint(c, "Selected · "+a.editResult)
					}
				})
			}),
			demo("Nested export menu", func(a *app, c *ui.Context) {
				s := &a.samples
				ui.Row(c).Gap(12).AlignItems(ui.Center).Children(func() {
					anchor := components.Button(c, "Export menu")
					if anchor.Clicked() {
						s.nested = !s.nested
					}
					components.MenuFlyoutAt(c, anchor, &s.nested, 156, components.FlyoutRight, []components.MenuItem{
						{Label: "Image", Icon: imageSVG, Children: []components.MenuItem{{Label: "PNG image", Action: func() { s.menuResult = "PNG selected" }}, {Label: "JPEG image", Action: func() { s.menuResult = "JPEG selected" }}}},
						{Label: "Document", Icon: docSVG, Action: func() { s.menuResult = "Document selected" }},
					})
					hint(c, s.menuResult)
				})
			}),
		}},
	}},
	{"Navigation", navViewIconSVG, []componentPage{
		{"BreadcrumbBar", "Navigate through a hierarchy using a path.", []example{
			demo("Document path", func(a *app, c *ui.Context) {
				components.BreadcrumbBar(c, []string{"Home", "Documents", "Project", "Report"}, &a.crumb)
			}),
			demo("Large breadcrumb with overflow", func(a *app, c *ui.Context) {
				s := &a.samples
				path := []components.BreadcrumbItem{{Label: "Library", Inactive: true}, {Label: "Projects", Inactive: true}, {Label: "Design"}, {Label: "Assets"}}
				components.LargeBreadcrumbBar(c, path[:s.path+1], &s.path, &s.pathOpen).Width(360)
				components.Button(c, "Reset path").AlignSelf(ui.Start).OnClick(func() { s.path = len(path) - 1 })
			}),
		}},
		{"NavigationView", "Switch between left, compact, collapsed and top navigation layouts.", []example{
			demo("Navigation display modes", func(a *app, c *ui.Context) {
				s := &a.samples
				components.SegmentedControl(c, &s.mode, "Left", "Compact", "Collapsed", "Top").OnChange(func() { a.navFold = s.mode == 1 || s.mode == 2 })
				labels := []string{"Inbox", "Starred", "Sent", "Settings"}
				ui.Box(c).Height(420).Radius(8).Clip().Border(1, components.TokensOf(c).Stroke.Card).Children(func() {
					components.NavigationView(c, components.NavigationViewOptions{
						DisplayMode: []components.NavigationDisplayMode{components.NavigationLeft, components.NavigationLeftCompact, components.NavigationLeftCollapsed, components.NavigationTop}[s.mode],
						PaneTitle:   "Mail",
						Header:      labels[max(0, s.mail)],
						Items: []components.NavItem{
							{Label: "Inbox", Icon: homeSVG},
							{Label: "Starred", Icon: starSVG},
							{Label: "Sent", Icon: shareSVG},
							{Label: "Settings", Icon: settingsSVG},
						},
						Selected: &s.mail,
						// The pane's own head button folds it between its 320 DIPs and the
						// 48 DIP rail over 187 ms on FastInvoke (NavigationView.kt:563-620,
						// SideNav.kt:133-139), where its rows keep their icon alone.
						Collapsed: &a.navFold,
						Content: func() {
							if s.mail == 3 {
								components.Switcher(c, &s.preview, "Show message previews", false, false)
								return
							}
							if s.mail == 2 {
								components.Body(ui.Text(c, "No sent messages"))
								return
							}
							message := func(sender, subject string, selected bool) {
								if !s.preview {
									subject = ""
								}
								components.ListItem(c, components.ListItemOptions{Title: sender, Subtitle: subject, Selected: selected})
							}
							message("Ada Lovelace", "Re: Analytical Engine", true)
							if s.mail == 1 {
								return
							}
							message("Grace Hopper", "Compilers", false)
						},
					})
				})
				components.Caption(ui.Text(c, "Choose a layout above, then select a mailbox.")).TextColor(components.TokensOf(c).Text.Secondary)
			}),
		}},
		{"SideNav", "Expand or fold a rail of destinations.", []example{
			demo("Library navigation", func(a *app, c *ui.Context) {
				ui.Box(c).Height(360).Radius(8).Clip().Border(1, components.TokensOf(c).Stroke.Card).Children(func() {
					components.SideNav(c, components.SideNavOptions{
						Title: "Library", Expanded: a.samples.rail, OnToggle: func() { a.samples.rail = !a.samples.rail },
						Footer: func() {
							if a.samples.rail {
								components.Caption(ui.Text(c, "Personal account")).PaddingX(16)
							}
						},
						Items: []components.NavItem{
							{Label: "Home", Icon: homeSVG},
							{Label: "Photos", Icon: imageSVG},
							{Label: "Settings", Icon: settingsSVG},
						},
						Selected: &a.samples.railPage,
						Header:   homeSVG,
						AutoSuggest: func() {
							components.SearchBox(c, &a.query)
						},
						Content: func() {
							components.Title(ui.Text(c, []string{"Home", "Photos", "Settings"}[a.samples.railPage]))
						},
					})
				})
			}),
		}},
		{"TopNav", "Place the destinations above the content.", []example{
			demo("Top navigation", func(a *app, c *ui.Context) {
				components.TopNav(c, &a.samples.top, []components.NavItem{
					{Label: "Home", Icon: homeSVG},
					{Label: "Photos", Icon: imageSVG},
					{Label: "Documents", Icon: docSVG},
				})
			}),
		}},
		{"SelectorBar", "Select a view from a row of named destinations.", []example{
			demo("Text choices", func(a *app, c *ui.Context) {
				components.SelectorBar(c, &a.selector, "Overview", "Activity", "Settings")
			}),
			demo("Icons and disabled choices", func(a *app, c *ui.Context) {
				s := &a.samples
				components.SelectorBarOf(c, &s.selector, []components.ChoiceItem{{Label: "Recent", Icon: docSVG}, {Label: "Favorites", Icon: starSVG}, {Label: "Shared", Icon: shareSVG, Disabled: true}})
				hint(c, []string{"Recent", "Favorites", "Shared"}[s.selector])
			}),
		}},
		{"TabView", "Switch between documents or related views.", []example{
			demo("Document tabs", func(a *app, c *ui.Context) {
				var tabs []components.TabViewItem
				for i, text := range []string{"The first document.", "The second document."} {
					if a.closedTabs[i] {
						continue
					}
					index := len(tabs)
					tabs = append(tabs, components.TabViewItem{Title: fmt.Sprintf("Document %d", i+1), Icon: docSVG,
						Content: func() { components.Body(ui.Text(c, text)) }, OnClose: func() {
							a.closedTabs[i] = true
							if index < a.tab {
								a.tab--
							}
						}})
				}
				tabs = append(tabs, components.TabViewItem{Title: "Photos", Icon: imageSVG, Content: func() { components.Body(ui.Text(c, "A grid of photos.")) }})
				components.TabView(c, &a.tab, tabs)
				if len(tabs) < 3 {
					components.Button(c, "Restore tabs").AlignSelf(ui.Start).OnClick(func() { a.closedTabs = [2]bool{}; a.tab = 0 })
				}
			}),
			demo("Tab row with actions", func(a *app, c *ui.Context) {
				s := &a.samples
				components.TabViewWithOptions(c, &s.tab, []components.TabViewItem{
					{Title: "Overview", Icon: homeSVG}, {Title: "Updates", Trailing: func() { components.CountBadge(c, 3) }}, {Title: "Archive", Disabled: true},
				}, components.TabViewOptions{RowOnly: true, Header: func() { components.Icon(c, docSVG) }, Footer: func() { components.SubtleButton(c, "Next tab").OnClick(func() { s.tab = 1 - s.tab }) }})
				hint(c, []string{"Project overview", "Three new updates"}[s.tab])
			}),
		}},
	}},
	{"Scrolling", selectionIconSVG, []componentPage{
		{"PipsPager", "Move through a set of pages using dots and optional arrows.", []example{
			demo("Page button visibility", func(a *app, c *ui.Context) {
				ui.Column(c).Gap(10).Children(func() {
					components.PipsPager(c, 6, &a.grid)
					// Fluent's page buttons are 20 DIP boxes either side of the window,
					// holding an 8 DIP caret that shrinks to seven eighths over 187 ms
					// while pressed (PipsPager.kt:430-500). A strategy hides them but
					// keeps their boxes, so the row does not jump (PipsPager.kt:509).
					components.PipsPagerButtons(c, 6, &a.grid, components.PageButtonsAlways)
					components.PipsPagerButtons(c, 6, &a.grid, components.PageButtonsOnHover)
				})
			}),
			demo("Linked horizontal and vertical pagers", func(a *app, c *ui.Context) {
				s := &a.samples
				ui.Row(c).Height(168).Gap(20).AlignItems(ui.Center).Children(func() {
					components.VerticalPipsPager(c, 8, &s.slide)
					ui.Column(c).Width(330).FillHeight().Gap(8).Children(func() {
						var slides []func()
						for i := range 8 {
							slides = append(slides, func() {
								ui.Box(c).Fill().Background(components.TokensOf(c).Background.Card).Justify(ui.Center).AlignItems(ui.Center).Children(func() { components.Title(ui.Text(c, fmt.Sprintf("Page %d", i+1))) })
							})
						}
						ui.Box(c).Height(132).Children(func() {
							components.FlipViewWithOptions(c, &s.slide, slides, &s.drag, components.FlipViewOptions{HidePager: true, HideButtons: true})
						})
						components.PipsPagerWithOptions(c, 8, &s.slide, components.PagerOptions{VisibleCount: 3, Buttons: components.PageButtonsAlways}).AlignSelf(ui.Center)
					})
				})
			}),
		}},
		{"Scrollbar", "Scroll a list with a draggable thumb or arrow buttons.", []example{
			demo("Custom scrollbar", func(a *app, c *ui.Context) {
				s := &a.samples
				ui.Row(c).Height(160).Width(360).Gap(6).Children(func() {
					components.ScrollbarContainer(c, &s.scroll, true, func() {
						for i := range 16 {
							components.Body(ui.Text(c, fmt.Sprintf("Report %02d.pdf", i+1))).Height(32).Shrink(0)
						}
					}).Grow(1).FillHeight().ScrollbarAxes(false, false)
					ui.Column(c).Width(16).FillHeight().AlignItems(ui.Center).Children(func() {
						components.ScrollbarIndicator(c, &s.scroll, true, false)
						ui.Box(c).Height(128).Width(12).Children(func() { components.Scrollbar(c, &s.scroll, true, false) })
						components.ScrollbarIndicator(c, &s.scroll, true, true)
					})
				})
			}),
		}},
	}},
	{"Status and info", statusIconSVG, []componentPage{
		{"Badge", "Display counts, attention indicators and presence.", []example{
			demo("Badges and presence states", func(a *app, c *ui.Context) {
				ui.Row(c).Gap(10).AlignItems(ui.Center).Children(func() {
					components.Badge(c, "New")
					components.CountBadge(c, 8)
					components.CountBadge(c, 120)
					components.InfoBadge(c)
					components.AttentionBadge(c, "Live")
					components.PresenceBadge(c, components.Available)
					components.PresenceBadge(c, components.Away)
					components.PresenceBadge(c, components.Busy)
					components.PresenceBadge(c, components.Offline)
				})
			}),
		}},
		{"InfoBar", "Communicate status and offer an action in context.", []example{
			demo("Information, success, warning and error", func(a *app, c *ui.Context) {
				for i, notice := range []components.InfoBarOptions{
					{Severity: components.Info, Title: "Heads up", Message: "A new version is available."},
					{Severity: components.Success, Title: "Saved", Message: "Your changes are on the device."},
					{Severity: components.Warning, Title: "Check your input", Message: "Three fields need attention."},
					{Severity: components.Error, Title: "Could not save", Message: "The device is out of space."},
				} {
					if !a.dismissedBars[i] {
						components.InfoBar(c.Key(i), notice.Severity, notice.Title, notice.Message, func() { a.dismissedBars[i] = true })
					}
				}
				if a.dismissedBars != [4]bool{} {
					components.Button(c, "Restore notices").AlignSelf(ui.Start).OnClick(func() { a.dismissedBars = [4]bool{} })
				}
			}),
			demo("Update progress with an action", func(a *app, c *ui.Context) {
				s := &a.samples
				color := components.TokensOf(c).System.Success
				progress := 0.72
				if s.updated {
					progress = 1
				}
				ui.Row(c).Gap(18).AlignItems(ui.Center).Children(func() {
					components.ProgressRingWithOptions(c, progress, components.ProgressOptions{Size: 44, StrokeWidth: 5, Color: &color, Name: "Update ring"})
					components.ProgressBarWithOptions(c, progress, components.ProgressOptions{Color: &color, Name: "Update progress"}).Width(260)
					components.BodyStrong(ui.Text(c, fmt.Sprintf("%.0f%%", progress*100)))
				})
				if s.dismissed {
					components.Button(c, "Restore notice").OnClick(func() { s.dismissed = false })
					return
				}
				o := components.InfoBarOptions{Title: "Update paused", Message: "Resume the sample download.", OnClose: func() { s.dismissed = true }, Icon: func() { components.Icon(c, statusIconSVG) }}
				label := "Resume update"
				if s.updated {
					o.Title = "Update complete"
					o.Message = "All files are ready."
					o.Severity = components.Success
					label = "Reset demo"
				}
				o.Action = func() { components.Button(c, label).OnClick(func() { s.updated = !s.updated }) }
				components.InfoBarWithOptions(c, o)
			}),
		}},
		{"ProgressBar", "Show known or indeterminate progress on a horizontal track.", []example{
			demo("Determinate and indeterminate bars", func(a *app, c *ui.Context) {
				components.ProgressBar(c, 0.35)
				components.ProgressBar(c, -1)
			}),
		}},
		{"ProgressRing", "Show progress with a circular indicator.", []example{
			demo("Determinate, indeterminate and dots", func(a *app, c *ui.Context) {
				ui.Row(c).Gap(16).AlignItems(ui.Center).Children(func() {
					components.ProgressRing(c, 0.65)
					components.ProgressRing(c, -1)
					components.ProgressDots(c)
				})
			}),
		}},
		{"Tooltip", "Hover over a control to see a short explanation.", []example{
			demo("Text tooltip", func(a *app, c *ui.Context) {
				ui.Row(c).Gap(10).Wrap().AlignItems(ui.Center).Children(func() {
					tb := components.Button(c, "Tooltip")
					components.Tooltip(c, tb, "A Fluent tooltip")
				})
			}),
			demo("Rich tooltip", func(a *app, c *ui.Context) {
				ui.Row(c).Gap(10).Wrap().AlignItems(ui.Center).Children(func() {
					tip := components.Button(c, "Rich tooltip")
					components.TooltipBox(c, tip, func() {
						ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
							components.Icon(c, starSVG)
							components.BodyStrong(ui.Text(c, "Add to favorites"))
							hint(c, "Ctrl+D")
						})
					})
				})
			}),
		}},
	}},
	{"Text", inputIconSVG, []componentPage{
		{"AutoSuggestBox", "Type the beginning of a city name to see matches.", []example{
			demo("City suggestions", func(a *app, c *ui.Context) {
				components.AutoSuggestBox(c, &a.city, []string{"London", "Paris", "Tokyo", "Toronto"})
			}),
		}},
		{"TextBox", "Edit a line of text or add actions to an input field.", []example{
			demo("Name with a placeholder", func(a *app, c *ui.Context) {
				ui.Column(c).Gap(4).Children(func() {
					components.Caption(ui.Text(c, "Name")).TextColor(components.TokensOf(c).Text.Secondary)
					components.TextBoxWith(c, &a.name, "Your name")
				})
			}),
			demo("Leading and trailing controls", func(a *app, c *ui.Context) {
				s := &a.samples
				components.TextField(c, &s.secret, components.TextFieldOptions{Header: "Access key", Secure: !s.reveal, Leading: func() { components.Icon(c, settingsSVG) }, Trailing: func() {
					components.ToggleTextButton(c, &s.reveal, "Reveal key", starSVG).Tooltip("Show or hide the key")
				}})
				components.TextField(c, &s.quantity, components.TextFieldOptions{Header: "Copies", HideClear: true, Trailing: func() {
					for _, step := range []int{-1, 1} {
						label := "−"
						if step > 0 {
							label = "+"
						}
						components.RepeatTextBoxButton(c, label, nil, func() {
							n, _ := strconv.Atoi(s.quantity)
							s.quantity = strconv.Itoa(min(99, max(1, n+step)))
						}, 0, 0)
					}
				}})
				hint(c, "Use the star to reveal the key. Hold + or − to change the number of copies.")
			}),
			demo("Read-only account", func(a *app, c *ui.Context) {
				s := &a.samples
				components.TextField(c, &s.account, components.TextFieldOptions{Header: "Account (read only)", ReadOnly: true})
			}),
			demo("Text box with an action", func(a *app, c *ui.Context) {
				ui.Column(c).Gap(4).Children(func() {
					components.Caption(ui.Text(c, "Submit")).TextColor(components.TokensOf(c).Text.Secondary)
					_, button := components.TextBoxButton(c, &a.submitText, "Go", chevronRightSVGSmall)
					button.OnClick(func() { a.submitted = a.submitText })
					hint(c, a.submitted)
				})
			}),
		}},
		{"PasswordBox", "Enter text with its characters masked.", []example{
			demo("Password field", func(a *app, c *ui.Context) {
				ui.Column(c).Gap(4).Children(func() {
					components.Caption(ui.Text(c, "Password")).TextColor(components.TokensOf(c).Text.Secondary)
					components.PasswordBox(c, &a.password)
				})
			}),
		}},
		{"SearchBox", "Enter a query and clear it using the field action.", []example{
			demo("Search field", func(a *app, c *ui.Context) {
				ui.Column(c).Gap(4).Children(func() {
					components.Caption(ui.Text(c, "Search")).TextColor(components.TokensOf(c).Text.Secondary)
					components.SearchBox(c, &a.search)
				})
			}),
		}},
		{"TextArea", "Edit longer text across multiple lines.", []example{
			demo("Biography", func(a *app, c *ui.Context) {
				ui.Column(c).Gap(4).Children(func() {
					components.Caption(ui.Text(c, "Bio")).TextColor(components.TokensOf(c).Text.Secondary)
					components.TextArea(c, &a.bio)
				})
			}),
			demo("A field growing from two to four lines", func(a *app, c *ui.Context) {
				s := &a.samples
				components.TextField(c, &s.notes, components.TextFieldOptions{Header: "Notes", Multiline: true, MinLines: 2, MaxLines: 4, Placeholder: "Write a short note"})
			}),
		}},
	}},
}
