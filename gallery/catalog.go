package main

import (
	_ "embed"
	"go/ast"
	"go/parser"
	"go/token"
	"strconv"
	"strings"

	"github.com/K0itoyuu/fluentui2-mygo/components"
	"github.com/K0itoyuu/fluentui2-mygo/icons"

	"github.com/egoist/mygo/ui"
)

type category struct {
	title    string
	icon     *ui.SVG
	children []componentPage
}

type componentPage struct {
	title, description string
	examples           []example
}

type preview func(*app, *ui.Context)
type example struct {
	title           string
	render, options preview
}

func demo(title string, render preview, options ...preview) example {
	ex := example{title: title, render: render}
	if len(options) > 0 {
		ex.options = options[0]
	}
	return ex
}

// Read the actual preview closures once. The binary also works outside the source tree.
//
//go:embed examples.go
var examplesFile string

var sources = exampleSources()

func exampleSources() map[string]string {
	src := strings.ReplaceAll(examplesFile, "\r\n", "\n")
	fs := token.NewFileSet()
	file, err := parser.ParseFile(fs, "examples.go", src, parser.SkipObjectResolution)
	if err != nil {
		panic(err)
	}
	result := make(map[string]string)
	ast.Inspect(file, func(node ast.Node) bool {
		call, ok := node.(*ast.CallExpr)
		if !ok {
			return true
		}
		id, ok := call.Fun.(*ast.Ident)
		if !ok || id.Name != "demo" {
			return true
		}
		title, err := strconv.Unquote(call.Args[0].(*ast.BasicLit).Value)
		if err != nil {
			panic(err)
		}
		if _, exists := result[title]; exists {
			panic("duplicate example: " + title)
		}
		body := call.Args[1].(*ast.FuncLit).Body
		code := src[fs.Position(body.Lbrace).Offset+1 : fs.Position(body.Rbrace).Offset]
		lines := strings.Split(strings.Trim(code, "\n"), "\n")
		indent := lines[0][:len(lines[0])-len(strings.TrimLeft(lines[0], "\t"))]
		for i, line := range lines {
			lines[i] = strings.TrimPrefix(line, indent)
		}
		result[title] = strings.ReplaceAll(strings.TrimSpace(strings.Join(lines, "\n")), "\t", "    ")
		return false
	})
	return result
}

var pages = func() []componentPage {
	var list []componentPage
	for _, group := range categories {
		list = append(list, group.children...)
	}
	return list
}()

func (a *app) setupNavigation() {
	for i, group := range categories {
		expanded := i == 0
		parent := components.NavItem{Label: group.title, Icon: group.icon, Expanded: &expanded}
		for _, page := range group.children {
			parent.Children = append(parent.Children, components.NavItem{Label: page.title})
			for _, ex := range page.examples {
				a.source[ex.title] = new(bool)
			}
		}
		a.nav = append(a.nav, parent)
	}
}

func (a *app) view(c *ui.Context) {
	c.SetTheme(components.Theme(a.dark))
	page := pages[a.page]
	width, _ := c.Size()
	mode, collapsed := components.NavigationLeft, &a.paneCollapsed
	if width < 800 {
		mode, collapsed = components.NavigationLeftCollapsed, nil
	}
	components.NavigationView(c, components.NavigationViewOptions{
		PaneTitle: "Fluent", Header: page.title, Items: a.nav, Selected: &a.page,
		DisplayMode: mode, Collapsed: collapsed,
		Footer: func() {
			if mode == components.NavigationLeft && a.paneCollapsed {
				components.IconButton(c, icons.Regular.DarkTheme(), "Toggle dark mode").AlignSelf(ui.Center).
					Tooltip("Toggle dark mode").OnClick(func() { a.dark = !a.dark })
				return
			}
			ui.Row(c).Gap(8).PaddingX(6).PaddingY(4).AlignItems(ui.Center).Children(func() {
				components.ToggleButton(c, &a.dark, "Dark")
				ui.Spacer(c)
				hint(c, "Fluent 2")
			})
		},
		Content: func() {
			ui.Scroll(c.Key(page.title)).Grow(1).FillHeight().Children(func() {
				ui.Column(c).Gap(28).Children(func() {
					components.Body(ui.Text(c, page.description))
					for _, ex := range page.examples {
						a.showExample(c, ex)
					}
				})
			})
		},
	})
}

func (a *app) showExample(c *ui.Context, ex example) {
	t := components.TokensOf(c)
	ui.Column(c.Key(ex.title)).Gap(16).Children(func() {
		components.BodyStrong(ui.Text(c, ex.title))
		ui.Column(c).Radius(8).Clip().Border(1, t.Stroke.Card).Children(func() {
			width, _ := c.Size()
			layout := ui.Row(c).Background(t.Background.Solid).AlignItems(ui.Stretch)
			if width < 600 {
				layout.Column()
			}
			layout.Children(func() {
				ui.Column(c).Grow(1).MinWidth(0).MinHeight(100).Padding(16).Gap(12).Justify(ui.Center).Children(func() { ex.render(a, c) })
				if ex.options != nil {
					divider := ui.Box(c).Background(t.Stroke.Divider)
					if width < 600 {
						divider.Height(1)
					} else {
						divider.Width(1)
					}
					ui.Column(c).Padding(16).Gap(8).Background(t.Background.Card).Children(func() { ex.options(a, c) })
				}
			})
			components.ExpanderItemSeparator(c)
			components.ExpanderWithOptions(c, components.ExpanderOptions{Header: "Source Code", Open: a.source[ex.title], Content: func() {
				ui.Text(c, sources[ex.title]).Font("Consolas").Selectable().FontSize(13).Padding(16).Background(t.Background.CardSecondary)
			}})
		})
	})
}
