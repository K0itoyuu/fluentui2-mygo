package components

import "github.com/egoist/mygo/ui"

// Content dialog widths in DIPs, matching Compose DialogSize.
const (
	DialogWidthMin      = 320
	DialogWidthStandard = 448
	DialogWidthMax      = 540
	dialogFooterHeight  = 80
)

// DialogHost keeps one active request per window. Show can be called from
// an action, including an action on the dialog that is about to close.
type DialogHost struct {
	Open       bool
	options    DialogOptions
	generation int
}

func (h *DialogHost) Show(o DialogOptions) { h.options = o; h.Open = true; h.generation++ }

func ContentDialogHost(c *ui.Context, h *DialogHost) ui.Element {
	return ContentDialog(c.Key(h.generation), &h.Open, h.options)
}

// DialogOptions describe a Fluent content dialog.
type DialogOptions struct {
	Close string
	// OnClose runs for the close button, Escape and backdrop dismissal.
	OnClose     func()
	Title       string
	Message     string
	Primary     string
	Secondary   string
	OnPrimary   func()
	OnSecondary func()
	// Width defaults to DialogWidthStandard and is limited by the window.
	Width   float32
	Content func()
}

// Dialog shows a Fluent content dialog over a dimmed window while *open is
// true, with a title, a message, optional content and its buttons.
func Dialog(c *ui.Context, open *bool, o DialogOptions) ui.Element {
	return ContentDialog(c, open, o)
}

// ContentDialog keeps the action bar visible while long content scrolls.
func ContentDialog(c *ui.Context, open *bool, o DialogOptions) ui.Element {
	if !*open {
		return ui.Element{}
	}
	t := TokensOf(c)
	width := o.Width
	if width <= 0 {
		width = DialogWidthStandard
	}
	w, h := c.Size()
	width = min(width, max(1, w-32))
	bodyHeight := h - 32
	hasActions := o.Primary != "" || o.Secondary != "" || o.Close != ""
	if hasActions {
		bodyHeight -= dialogFooterHeight + 1
	}
	panel := ui.DialogBase(c, open, func(back, panel ui.Element) {
		back.Background(t.Background.Smoke).Transition(dialogEnter)
		// The translucent body layer sits over the same opaque base as the footer.
		panel.Width(width).Radius(8).Clip().Background(t.Background.Solid).TextColor(t.Text.Primary).
			Shadow(0, 16, 32, 0, argb(0x40000000))
		panel.DrawOver(func(p *ui.Painter, r ui.Rect) {
			p.Stroke(r, t.Stroke.Surface, 8, 1)
		})
		panel.Children(func() {
			ui.Scroll(c).MaxHeight(max(1, bodyHeight)).Background(t.Background.LayerAlt).Children(func() {
				ui.Column(c).Padding(24).Gap(12).Shrink(0).Children(func() {
					if o.Title != "" {
						Subtitle(ui.Text(c, o.Title))
					}
					if o.Message != "" {
						Body(ui.Text(c, o.Message))
					}
					if o.Content != nil {
						o.Content()
					}
				})
			})
			if hasActions {
				ui.Box(c).Height(1).Background(t.Stroke.Surface)
				dialogActions(c, open, o)
			}
		})
	})
	if panel.Dismissed() && o.OnClose != nil {
		o.OnClose()
	}
	return panel
}

func dialogActions(c *ui.Context, open *bool, o DialogOptions) {
	ui.Row(c).Height(dialogFooterHeight).Gap(8).PaddingX(25).AlignItems(ui.Center).Children(func() {
		action := func(label string, variant ButtonVariant, fn func()) {
			if label == "" {
				return
			}
			ButtonOf(c, label, variant).Basis(0).Grow(1).MinWidth(0).OnClick(func() {
				*open = false
				if fn != nil {
					fn()
				}
			})
		}
		action(o.Primary, Accent, o.OnPrimary)
		action(o.Secondary, Standard, o.OnSecondary)
		action(o.Close, Standard, o.OnClose)
	})
}
