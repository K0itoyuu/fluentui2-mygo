// Package components draws Windows' Fluent 2 controls for MyGo: the components
// of compose-fluent-ui, ported value by value from their Kotlin sources, so
// that a page built here measures, paints and behaves as the same page does in
// Compose.
//
// # Pointers are the app's state
//
// A component that carries a value takes a pointer to it — a check box its
// bool, a slider its float, a tab view its chosen index — and keeps nothing
// between frames. The pointer must not be nil: the component reads and writes
// the value as the user acts, and a nil one panics on the first frame rather
// than drawing a control that cannot change. Keep the state as a field of the
// app:
//
//	type app struct {
//		agreed bool
//		volume float64
//		tab    int
//	}
//
//	func (a *app) view(c *ui.Context) {
//		components.Checkbox(c, &a.agreed, "I agree")
//		components.SliderNamed(c, &a.volume, 0, 100, "Volume")
//	}
//
// A few components read their state and take nil to mean "show this without
// it": a calendar view with a nil date shows today, a top navigation with a
// nil selection shows none of its items chosen, and a pager with a nil index
// shows its first page without letting a click change it. Their comments say
// so where they do it.
//
// # Appearance
//
// Set the theme once, with Theme, and every component follows it:
//
//	c.SetTheme(components.Theme(true)) // the dark palette
//
// The tokens are Fluent's own, taken from Colors.kt, so a component paints in
// the same colors as its Compose original in either appearance, and the fills
// move over the same durations and curves as their animateColorAsState
// counterparts.
package components
