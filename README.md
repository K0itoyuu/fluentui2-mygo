# Fluent 2 for MyGo

Build Fluent 2 interfaces in Go with [MyGo](https://mygo.run), then run the same views on the desktop or in a browser with WebAssembly.

**English** · [简体中文](README.zh-CN.md) · [Quick start](#quick-start) · [Components](#components) · [Example source](gallery/examples.go)

![Fluent 2 for MyGo Gallery showing a dark preview with a custom gold accent and seven color shades](assets/banner.webp)

## Quick start

With **Go 1.27.3 or later** installed, run the desktop Gallery from the repository root:

```sh
go run ./gallery
```

Open **Design → Theme** and enter `#D5A651` to try the palette above. Toggle **Dark preview** to change just the example. Expand **Source Code** under any preview to see the Go code that builds it.

### Run in a browser

```sh
go run ./cmd/web
python -m http.server 8787 --directory dist/web
```

Open [localhost:8787](http://localhost:8787). The first command builds the Gallery and exports the icon batches. Any static server can serve the entire `dist/web` directory. For Cloudflare Workers, `npx wrangler@4 deploy` runs the same build using [wrangler.jsonc](wrangler.jsonc).

## Use a component

Inside this module, import `github.com/K0itoyuu/fluentui2-mygo/components` and `github.com/egoist/mygo/ui`. Keep the switch value in your app so it survives redraws. The switch below changes the theme for the whole window.

```go
type app struct{ dark bool }

func (a *app) view(c *ui.Context) {
    c.SetTheme(components.Theme(a.dark))
    ui.Row(c).Padding(24).Gap(12).AlignItems(ui.Center).Children(func() {
        components.Body(ui.Text(c, "Dark mode"))
        components.ToggleSwitch(c, &a.dark)
    })
}
```

See [gallery/main.go](gallery/main.go) for window setup. For a local accent, pass a theme from `components.ThemeWithAccent` to `ui.Themed`.

## Components

The Gallery has **52 pages in 10 categories**. These are the page names; see [the examples](gallery/examples.go) for exact Go calls and [components](components/) for implementations.

| Category | Gallery pages |
| --- | --- |
| Basic input | Button, DropDownButton, HyperlinkButton, RepeatButton, ToggleButton, SplitButton, ToggleSplitButton, PillButton, CheckBox, RadioButton, ToggleSwitch, Slider, RatingControl, ComboBox, LiteFilter, SegmentedControl, ColorPicker |
| Collections | Expander, FlipView, GridView, ListItem |
| Date and time | Calendar, CalendarDatePicker |
| Design | Theme, Typography, Icons, Card |
| Dialogs and flyouts | ContentDialog, Flyout, Popup |
| Menus and toolbars | CommandBar, CommandBarFlyout, MenuBar, MenuFlyout |
| Navigation | BreadcrumbBar, NavigationView, SideNav, TopNav, SelectorBar, TabView |
| Scrolling | PipsPager, Scrollbar |
| Status and info | Badge, InfoBar, ProgressBar, ProgressRing, Tooltip |
| Text | AutoSuggestBox, TextBox, PasswordBox, SearchBox, TextArea |

For large collections, try **FlipView** with 1,000 pages or **GridView** with 10,000 items. `LazyFlipView` builds only visible pages. `VirtualGridView` builds visible rows plus a small scroll buffer.

**Design → Icons** lets you search 3,726 [Fluent System Icons](icons/) and click one to copy its Go call. Direct calls such as `icons.Regular.Home()` let Go omit unused icons. Dynamic `Lookup` includes the entire selected style.

## Acknowledgments

| Project | License | Contribution |
| --- | --- | --- |
| [Windows UI Kit](https://www.figma.com/community/file/1440832812269040007/windows-ui-kit) | [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/) | Microsoft's Figma kit provided a visual reference for Windows controls, layouts, and interaction states. |
| [Fluent UI System Icons](https://github.com/microsoft/fluentui-system-icons) | [MIT](icons/LICENSE) | Microsoft supplied the Regular and Filled vector artwork used by the icon library. |
| [Compose Fluent UI](https://github.com/compose-fluent/compose-fluent-ui) | [Apache License 2.0](https://github.com/compose-fluent/compose-fluent-ui/blob/master/LICENSE) | The Compose implementation informed the Go port's component behavior, color tokens, and motion. |
