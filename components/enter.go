package components

import "github.com/egoist/mygo/ui"

// How Fluent brings an overlay panel in, and how it takes one away.
//
// A flyout's enter is flyoutEnterSpec (Flyout.kt:530-531), a tween over
// ShortDuration, 187 ms (FluentDuration.kt:5), on FastInvokeEasing,
// CubicBezier(0, 0, 0, 1) (FluentEasing.kt:12). Inside it the panel fades in
// and slides from the anchor by half its own extent (Flyout.kt:538-553).
// Flip mirrors that offset when layout chooses the opposite side.
//
// A dialog fades its scrim from transparent to the 30% black over the window
// over the same 187 ms (Dialog.kt:108-117), and brings its panel in by fading
// it and growing it down from 1.05 of its size (:126).
//
// MyGo's ElementTransition plays an enter from the Motion's values on the
// frame its element first appears in a parent that the frame before showed,
// which is the frame a panel opens on. An animation of the element's own would
// have nothing to start from there, as the first value of Element.AnimateTo is
// its target, while a Transition keeps that start itself. A panel that appears
// with the whole window does not enter, as Compose draws a first composition
// at once, and a panel opened again after it left enters again, as the state
// it kept went with it.
//
// The one of those a panel cannot play itself is a dialog's, and its scrim
// plays it instead:
//
//   - A dialog's panel is a child of the scrim, which DialogBase builds in the
//     frame the dialog opens, so the panel is born with its parent and ui
//     counts it as a new part of the interface appearing at once
//     (mygo ui/transition.go:701, appears): a Transition of the panel's own
//     plays nothing. The scrim is what the frame before did not show, so its
//     Transition plays, and DialogBase centers the panel in it
//     (mygo ui/base.go:701, Center) and builds the panel inside it (:707),
//     which puts the panel's own middle on the scrim's. The 1.05 of
//     Dialog.kt:126, then, grows the panel about its own center as the
//     scrim's Transition runs it, and that Transition's fade is the same
//     :126 fadeIn, the panel going with it as it sits inside the scrim's
//     layer. Dialog.kt gives the panel's fadeIn and scaleIn one tween and
//     the scrim another (:108-117, :126), all four ShortDuration on
//     FastInvoke, so one Transition carries both here.
//
// An exit plays, and ui plays it by taking a copy of the element as the last
// frame showed it and painting that copy in the frames after it went
// (ElementTransition's ghost). A copy keeps the element's draw closures, so
// what they ask of the Element they were built with must already be a value
// when the frame ends: ui refuses an element of a pass that is over - "ui:
// element from pass 54 used in pass 55; keep a ui.Handle instead" (mygo
// ui/frame.go:117-126) - and every control of this library therefore reads
// what its ring needs as it builds (fv := b.FocusVisible(), button.go:91),
// not as it paints. Asking the Element from the closure panicked as soon as a
// panel held a button, which is why the panels used to go at once; they now go
// as Fluent takes them away:
//
//   - A flyout, a popup or a menu fades out over the same 187 ms, as
//     exitTransition = fadeOut(flyoutExitSpec()) (Flyout.kt:287) says, with
//     flyoutExitSpec a tween(ShortDuration, FastDismissEasing)
//     (Flyout.kt:533-534) and FastDismissEasing FastInvokeEasing
//     (FluentEasing.kt:26). Fluent's exit is the fade alone, the travel of
//     the enter not run backwards, so the Motion is an opacity and no more.
//   - A drop-down's and a combo box's menu is that same fade
//     (Dropdown.kt:141, ComboBox.kt:113-117).
//   - A dialog fades its scrim back from the 30% black to the window over 187
//     ms on FastInvoke (Dialog.kt:108-113), the panel inside it fading and
//     growing to 1.05 with it (its fadeOut and scaleOut, :127). The copy an
//     exit takes is of the scrim (mygo ui/transition.go:973, ghostOf), which
//     holds the panel, so the panel fades and grows with that copy, about the
//     middle the scrim and the panel share. The panel itself is born and gone
//     with the scrim, and a Transition of its own would end with the parent it
//     went with (mygo ui/transition.go:948-950).
//
// Asking for less motion still fades: ElementTransition applies an enter whose
// Motion fades - an opacity or a blur, and no collapse - and drops the travel
// and the scale of one that moves, which is what NonMotion says of an
// animation that moves nothing.

// enterDuration is ShortDuration, 187 ms (FluentDuration.kt:5), over which
// every overlay comes in: flyoutEnterSpec (Flyout.kt:530-531) and Dialog.kt's
// tween (:114-117) both name it on FastInvokeEasing. It is also the time an
// overlay takes to go: flyoutExitSpec (Flyout.kt:533-534), Dropdown.kt:141 and
// Dialog.kt's tween (:114-117) all name the same 187 ms, the exits on
// FastDismissEasing (FluentEasing.kt:26), which is FastInvokeEasing.
const enterDuration = ShortDuration

// dialogPanelScale is how much larger than its place a dialog's panel starts,
// and goes back to as it leaves, as Dialog.kt:126 asks: scaleIn with
// initialScale = 1.05f, and scaleOut with targetScale = 1.05f (:127), both on
// the dialog's 187 ms tween (:114-117).
const dialogPanelScale = 1.05

func flyoutTransition(side FlyoutPlacement) ui.ElementTransition {
	tr := flyoutEnter
	switch side {
	case FlyoutAbove:
		tr.Enter = &ui.Motion{YPercent: 50, Flip: true}
	case FlyoutLeft:
		tr.Enter = &ui.Motion{XPercent: 50, Flip: true}
	case FlyoutRight:
		tr.Enter = &ui.Motion{XPercent: -50, Flip: true}
	}
	return tr
}

var (
	flyoutEnter = ui.ElementTransition{
		Duration: enterDuration,
		Ease:     quickEase,
		Enter:    &ui.Motion{Opacity: 0, YPercent: -50, Flip: true},
		Exit:     &ui.Motion{Opacity: 0},
	}

	// The command bar animates its own height, so only track position here.
	commandBarTransition = ui.ElementTransition{
		Duration: enterDuration,
		Ease:     quickEase,
		Position: true,
		Enter:    flyoutEnter.Enter,
		Exit:     &ui.Motion{Opacity: 0},
	}

	// dialogEnter brings a dialog's scrim from transparent to the 30% black
	// over the window (Dialog.kt:108-113), its panel fading in with it, as it
	// sits inside the scrim's own layer, and growing from 1.05 of its size to
	// its own (:126). The scrim's middle is the panel's own, DialogBase
	// centering the panel in it (mygo ui/base.go:701), so the one Motion's
	// scale grows the panel about its center as well as the scrim's. As the
	// dialog closes the scrim fades back over the same 187 ms on FastInvoke
	// (:108-113 again) and the panel with it, growing back to 1.05 (its
	// fadeOut and scaleOut, :127).
	dialogEnter = ui.ElementTransition{
		Duration: enterDuration,
		Ease:     quickEase,
		Enter:    &ui.Motion{Opacity: 0, Scale: dialogPanelScale},
		Exit:     &ui.Motion{Opacity: 0, Scale: dialogPanelScale},
	}
)
