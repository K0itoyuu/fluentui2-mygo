package components

import (
	"time"

	"github.com/egoist/mygo/ui"
)

// RepeatDelay and RepeatInterval are how long Fluent's RepeatButton holds
// before its first repeat, 200 ms, and how long it takes between the next
// ones, 50 ms (Button.kt:333-334).
const (
	RepeatDelay    = 200 * time.Millisecond
	RepeatInterval = 50 * time.Millisecond
)

// RepeatButton creates a button that repeats onClick while it is held down,
// as Fluent's RepeatButton (Button.kt:330-372): onClick fires as the press goes
// down, again after RepeatDelay, and every RepeatInterval after that for as
// long as the press lasts. A click fires it once, and a double click twice
// (Button.kt:344-364).
//
// The button looks as Button does: the standard Fluent face, its content 8
// DIPs apart and centred, without the accent colors (Button.kt:366-372).
func RepeatButton(c *ui.Context, label string, onClick func()) ui.Element {
	return RepeatButtonOf(c, label, onClick, RepeatDelay, RepeatInterval)
}

// RepeatButtonOf creates a RepeatButton whose first repeat comes delay after
// the press and whose repeats come every interval, 0 taking Fluent's
// RepeatDelay and RepeatInterval.
func RepeatButtonOf(c *ui.Context, label string, onClick func(), delay, interval time.Duration) ui.Element {
	if delay <= 0 {
		delay = RepeatDelay
	}
	if interval <= 0 {
		interval = RepeatInterval
	}
	// The same box Button draws: a 32 DIP control fill in its 1 DIP ring, 12
	// DIPs of padding, an 8 DIP gap and the content centred (buttonBox).
	b := buttonPadded(c, label, Standard, false, nil, ControlPaddingX)
	repeatButtonPress(c, b, onClick, delay, interval)
	return b
}

// repeatButtonState is what a RepeatButton keeps from frame to frame: whether
// the press it saw last still holds, and when its next repeat is due.
//
// The button keeps it on itself with ui.Local, as a widget's own state, rather
// than in a value its caller holds as MenuBarOverflow does or in an animation
// key the calendar jumps: the time a repeat is due is a time.Time, which an
// animated value cannot hold, and Fluent's RepeatButton takes no state from
// its caller (Button.kt:330-343).
type repeatButtonState struct {
	pressed bool
	next    time.Time
}

// repeatButtonPress fires onClick from the press b takes, as Fluent's
// RepeatButton does: combinedClickable's onLongClick fires once and a coroutine
// waits delay, then fires every interval while the press lasts
// (Button.kt:345-358), where a click that is no long press fires once
// (Button.kt:344-349).
//
// MyGo reports a long press for a finger alone, held still for half a second
// on a touch screen (ui/touch.go:1030, Element.LongPressed), which a mouse
// never gives. The timing is therefore the button's own: the pressed state of
// each frame, the frame's clock, and a timer Context.After asks for, whose
// frame comes due as the next repeat does.
func repeatButtonPress(c *ui.Context, b ui.Element, onClick func(), delay, interval time.Duration) {
	if onClick == nil {
		return
	}
	st := ui.Local(b, "repeat", func() repeatButtonState { return repeatButtonState{} })
	if st == nil {
		return
	}
	// The click is read in every frame, so that it is this button's and does
	// not fall through to a clickable row holding it.
	clicked, pressed := b.Clicked(), b.Pressed()
	if pressed {
		now := c.Now()
		switch {
		case !st.pressed:
			// The press went down: Fluent's first onClick, then the delay.
			onClick()
			st.next = now.Add(delay)
		case !now.Before(st.next):
			// Still down and the repeat is due: fire, and wait an interval.
			onClick()
			st.next = now.Add(interval)
		}
		st.pressed = true
		// Ask for the frame the next repeat is due in, and ask again in
		// every frame of the press: a frame that asks for none takes away
		// the timer the frame before armed (engine.armTimer, headless's
		// afterTimer).
		c.After(max(st.next.Sub(now), 0))
		return
	}
	// Let go, or never pressed: a click the button saw whole between two
	// frames, as a fast one, still fires once; a press it saw down fired
	// above, so its release fires nothing more.
	if !st.pressed && clicked {
		onClick()
	}
	st.pressed = false
}
