package components

import "github.com/egoist/mygo/ui"

// Popup shows fn's content in a Fluent panel beside anchor while *open is
// true, without the padding of a flyout, as Fluent's popup: the same acrylic
// panel 8 DIPs clear of its anchor (flyoutDefaultPadding, Flyout.kt:528).
func Popup(c *ui.Context, anchor ui.Element, open *bool, fn func()) ui.Element {
	t := TokensOf(c)
	return ui.PopoverBase(c, anchor, open, func(panel ui.Element) {
		overlayPanel(panel, t, flyoutEnter).Margin(flyoutGap, 0, 0, 0).Padding(0)
		panel.Children(fn)
	})
}
