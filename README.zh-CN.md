# Fluent 2 for MyGo

基于 [MyGo](https://mygo.run) 的 Fluent 2 组件库。用 Go 编写一套界面，既能作为桌面应用运行，也能通过 WebAssembly 在浏览器中运行。

[English](README.md) · **简体中文** · [快速开始](#快速开始) · [组件列表](#组件列表) · [示例源码](gallery/examples.go)

![Fluent 2 for MyGo 组件库的深色主题预览，展示自定义金色强调色及七级色阶](assets/banner.webp)

## 快速开始

安装 **Go 1.27.3 或更高版本**，在项目根目录启动桌面版 Gallery：

```sh
go run ./gallery
```

打开 **Design → Theme**，输入 `#D5A651` 即可试用上图的配色。勾选 **Dark preview**，只切换示例区域的明暗主题。展开任意示例下方的 **Source Code**，就能看到构建该示例的 Go 代码。

### 在浏览器中运行

```sh
go run ./cmd/web
python -m http.server 8787 --directory dist/web
```

打开 [localhost:8787](http://localhost:8787)。第一条命令会构建 Gallery 并导出图标分包，第二条命令用 Python 启动本地预览。也可以用其他静态服务器托管整个 `dist/web` 目录。部署到 Cloudflare Workers 时，`npx wrangler@4 deploy` 会根据 [wrangler.jsonc](wrangler.jsonc) 自动执行同一构建流程。

## 使用组件

在本项目的 Go 模块内，导入 `github.com/K0itoyuu/fluentui2-mygo/components` 和 `github.com/egoist/mygo/ui`。把开关状态保存在应用结构体中，界面重绘后就能保留用户的选择。下面的开关控制整个窗口的明暗主题。

```go
type app struct{ dark bool }

func (a *app) view(c *ui.Context) {
    c.SetTheme(components.Theme(a.dark))
    ui.Row(c).Padding(24).Gap(12).AlignItems(ui.Center).Children(func() {
        components.Body(ui.Text(c, "深色模式"))
        components.ToggleSwitch(c, &a.dark)
    })
}
```

窗口初始化见 [gallery/main.go](gallery/main.go)。如果只想改变部分界面的强调色，可用 `components.ThemeWithAccent` 创建主题，再传给 `ui.Themed`。

## 组件列表

Gallery 包含 **10 个分类、52 个页面**。下表沿用界面中的页面名称，具体 Go 调用见[示例源码](gallery/examples.go)，组件实现见 [components](components/)。

| 分类 | Gallery 页面 |
| --- | --- |
| 基础输入 | Button, DropDownButton, HyperlinkButton, RepeatButton, ToggleButton, SplitButton, ToggleSplitButton, PillButton, CheckBox, RadioButton, ToggleSwitch, Slider, RatingControl, ComboBox, LiteFilter, SegmentedControl, ColorPicker |
| 集合 | Expander, FlipView, GridView, ListItem |
| 日期与时间 | Calendar, CalendarDatePicker |
| 设计 | Theme, Typography, Icons, Card |
| 对话框与浮层 | ContentDialog, Flyout, Popup |
| 菜单与工具栏 | CommandBar, CommandBarFlyout, MenuBar, MenuFlyout |
| 导航 | BreadcrumbBar, NavigationView, SideNav, TopNav, SelectorBar, TabView |
| 滚动与分页 | PipsPager, Scrollbar |
| 状态与信息 | Badge, InfoBar, ProgressBar, ProgressRing, Tooltip |
| 文本 | AutoSuggestBox, TextBox, PasswordBox, SearchBox, TextArea |

处理大量内容时，可以试试 **FlipView** 的 1,000 页示例和 **GridView** 的 10,000 项示例。`LazyFlipView` 只构建当前可见的页面，`VirtualGridView` 只构建可见行和少量用于滚动缓冲的行。

在 **Design → Icons** 中可以搜索 3,726 个 [Fluent 系统图标](icons/)，点击图标即可复制 Go 调用。直接调用 `icons.Regular.Home()` 时，Go 可以剔除未使用的图标；使用 `Lookup` 动态查询时，会引入对应样式的整套图标。

## 鸣谢

| 项目 | 许可证 | 项目介绍与贡献 |
| --- | --- | --- |
| [Windows UI Kit](https://www.figma.com/community/file/1440832812269040007/windows-ui-kit) | [CC BY 4.0（署名 4.0 国际）](https://creativecommons.org/licenses/by/4.0/) | 微软发布的 Figma 设计套件，为 Windows 控件的外观、布局与交互状态提供视觉参考。 |
| [Fluent UI System Icons](https://github.com/microsoft/fluentui-system-icons) | [MIT](icons/LICENSE) | 微软的 Fluent 系统图标库，为本项目提供 Regular 和 Filled 两套矢量图标。 |
| [Compose Fluent UI](https://github.com/compose-fluent/compose-fluent-ui) | [Apache License 2.0](https://github.com/compose-fluent/compose-fluent-ui/blob/master/LICENSE) | 基于 Compose 的 Fluent UI 实现，是本项目移植组件行为、主题色值和过渡动画时的参考。 |
