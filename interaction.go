package goforms

import (
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/driver/mobile"
	"fyne.io/fyne/v2/widget"
)

// ControlEvents is the interaction event surface every Control exposes,
// mirroring the events System.Windows.Forms.Control declares. ControlBase
// embeds it, so `button.MouseDown.Handle(...)` works on any control.
//
// Events a control raises for its own semantics (Button has no separate
// Click, but TextBox has TextChanged, TrackBar has ValueChanged, ...) are
// declared on that control instead.
type ControlEvents struct {
	// Click mirrors Control.Click. Clicks is 1; for the second click of a
	// double click see DoubleClick.
	Click Event[MouseEventArgs]
	// DoubleClick mirrors Control.DoubleClick (Clicks == 2).
	DoubleClick Event[MouseEventArgs]

	MouseDown  Event[MouseEventArgs]
	MouseUp    Event[MouseEventArgs]
	MouseMove  Event[MouseEventArgs]
	MouseEnter Event[EventArgs]
	MouseLeave Event[EventArgs]
	// MouseWheel mirrors Control.MouseWheel; Delta is positive when the
	// wheel moves away from the user.
	MouseWheel Event[MouseEventArgs]

	// KeyDown/KeyUp receive key codes. On desktop the driver supplies the
	// current modifiers. Shortcuts and tab navigation may be handled by
	// the driver before a TypedKey reaches the widget.
	KeyDown Event[KeyEventArgs]
	KeyUp   Event[KeyEventArgs]
	// KeyPress mirrors Control.KeyPress: the character produced, not the
	// physical key.
	KeyPress Event[KeyPressEventArgs]

	GotFocus  Event[EventArgs]
	LostFocus Event[EventArgs]

	// Resize/Move mirror Control.Resize and Control.Move, raised from
	// SetBounds and friends.
	Resize Event[EventArgs]
	Move   Event[EventArgs]
	// VisibleChanged/EnabledChanged mirror the same-named WinForms events.
	VisibleChanged Event[EventArgs]
	EnabledChanged Event[EventArgs]
}

// interactionArea extends interactive Fyne widgets directly. A passive
// canvas object gets a transparent surface above it. In containers the
// surface is below the children, so empty space belongs to the container.
type interactionArea struct {
	fyne.Widget

	content  fyne.CanvasObject
	owner    *ControlBase
	activate func()
	readOnly bool

	// lastMod is a fallback for drivers without CurrentKeyModifiers.
	lastMod fyne.KeyModifier

	// lastTap is when the previous click landed, for spotting a double click
	// without making Fyne delay every single one. See Tapped.
	lastTap time.Time

	// dragTarget is who the gesture in progress belongs to, decided on its
	// first move and held until it ends. See Dragged.
	dragTarget fyne.Draggable
}

// Leaf widgets are extended in place (initInteractive). Plain canvas
// objects and container backgrounds need a transparent event surface.
type eventSurface struct{ widget.BaseWidget }

func (s *eventSurface) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(container.NewWithoutLayout())
}

func newInteractionArea(content fyne.CanvasObject, owner *ControlBase) *interactionArea {
	surface := &eventSurface{}
	a := &interactionArea{Widget: surface, content: content, owner: owner}
	surface.ExtendBaseWidget(a)
	return a
}

// --- argument construction ----------------------------------------------

func toMouseButton(b desktop.MouseButton) MouseButton {
	switch b {
	case desktop.MouseButtonPrimary:
		return MouseButtonLeft
	case desktop.MouseButtonSecondary:
		return MouseButtonRight
	case desktop.MouseButtonTertiary:
		return MouseButtonMiddle
	}
	return MouseButtonNone
}

func (a *interactionArea) mouseArgs(pos fyne.Position, btn MouseButton, clicks int) MouseEventArgs {
	return MouseEventArgs{X: pos.X, Y: pos.Y, Button: btn, Clicks: clicks}
}

func (a *interactionArea) fromDesktop(e *desktop.MouseEvent, clicks int) MouseEventArgs {
	a.lastMod = e.Modifier
	return a.mouseArgs(e.Position, toMouseButton(e.Button), clicks)
}

func (a *interactionArea) keyArgs(e *fyne.KeyEvent) KeyEventArgs {
	return currentKeyArgs(e.Name, a.lastMod)
}

// --- pointer ------------------------------------------------------------

// Tapped raises Click - and, for a second tap inside the system's
// double-click time, DoubleClick.
//
// Detecting the double click here, rather than implementing
// fyne.DoubleTappable, is what makes clicks feel immediate. Fyne's driver
// holds a single tap back for the *whole* double-click interval whenever the
// object it hit is DoubleTappable, so it can tell the two apart:
//
//	_, doubleTap := co.(fyne.DoubleTappable)
//	if doubleTap { go w.waitForDoubleTap(co, ev) } else { wid.Tapped(ev) }
//
// The interaction overlay wins every hit test (that is its whole point), so
// one DoubleTapped method on it delayed every click on every control by
// GetDoubleClickTime() - 500ms by default on Windows, and more if the user
// has slowed their double-click setting down. Half a second of lag on every
// button in the application.
//
// Deciding here costs nothing and matches WinForms, which raises Click on
// the first click immediately and DoubleClick on the second rather than
// waiting to find out which it was.
func (a *interactionArea) Tapped(e *fyne.PointEvent) {
	if !a.owner.acceptsInput() {
		return
	}
	// widget.Button.Tapped clears canvas focus before playing its animation.
	// Run it first so a Click handler can give focus to the next field.
	// Other controls retain their original event order.
	button := a.activate != nil
	if button {
		if t, ok := a.content.(fyne.Tappable); ok {
			t.Tapped(e)
		}
	}
	now := time.Now()
	if !a.lastTap.IsZero() && now.Sub(a.lastTap) <= doubleTapWindow() {
		// A third rapid click starts a fresh sequence rather than reporting
		// another double click, as Windows does.
		a.lastTap = time.Time{}
		a.owner.DoubleClick.Fire(a.owner.self(), a.mouseArgs(e.Position, MouseButtonLeft, 2))
		if button || !a.owner.acceptsInput() {
			return
		}
		if t, ok := a.content.(fyne.DoubleTappable); ok {
			t.DoubleTapped(e)
		} else if t, ok := a.content.(fyne.Tappable); ok {
			// A widget with no notion of double tapping still expects the
			// second click, the same as any other.
			t.Tapped(e)
		}
		return
	}

	a.lastTap = now
	a.owner.Click.Fire(a.owner.self(), a.mouseArgs(e.Position, MouseButtonLeft, 1))
	if button || !a.owner.acceptsInput() {
		return
	}
	if t, ok := a.content.(fyne.Tappable); ok {
		t.Tapped(e)
	}
}

// doubleTapWindow is how close two clicks must be to count as a double
// click. It follows the driver, which on Windows reads the user's own
// GetDoubleClickTime() setting.
func doubleTapWindow() time.Duration {
	if app := fyne.CurrentApp(); app != nil {
		if d := app.Driver(); d != nil {
			return d.DoubleTapDelay()
		}
	}
	return 300 * time.Millisecond
}

// TappedSecondary raises MouseUp with the right button and pops the context
// menu. This is also what finally makes Control.SetContextMenu work on
// interactive controls - the overlay always wins the hit test.
func (a *interactionArea) TappedSecondary(e *fyne.PointEvent) {
	if !a.owner.acceptsInput() {
		return
	}
	a.owner.MouseUp.Fire(a.owner.self(), a.mouseArgs(e.Position, MouseButtonRight, 1))
	if a.owner.ctxMenu != nil {
		a.owner.ctxMenu.showAt(a, e.AbsolutePosition)
		return
	}
	if a.readOnly {
		a.showReadOnlyMenu(e)
		return
	}
	if t, ok := a.content.(fyne.SecondaryTappable); ok {
		t.TappedSecondary(e)
	}
}

// --- touch --------------------------------------------------------------
//
// A phone reports touches, not mouse buttons, and the driver treats the two
// interfaces quite differently: it looks for the topmost object that is
// mobile.Touchable *or* fyne.Focusable, calls TouchDown only on a Touchable,
// and then unfocuses unless what it found is already the focused object.
//
// The overlay is Focusable and was not Touchable, so it won every hit test
// and then dropped the touch on the floor: widget.Entry.TouchDown - the only
// place an entry asks for focus on mobile - was never reached, the canvas
// unfocused on every tap, and the driver never asked for a keyboard. Text
// fields could not be typed into on Android at all.

// TouchDown focuses the overlay for a control that takes typing, so the
// driver raises the on-screen keyboard, and forwards the touch on.
func (a *interactionArea) TouchDown(e *mobile.TouchEvent) {
	if !a.owner.acceptsInput() {
		return
	}
	if t, ok := a.content.(mobile.Touchable); ok {
		t.TouchDown(e)
	}
	// Focus goes to the overlay, and *after* the widget has had the touch -
	// an Entry focuses itself in TouchDown, and the driver unfocuses again
	// unless the object it hit (the overlay) is the focused one. The overlay
	// is also what keystrokes are routed through (see TypedRune), so this is
	// the state that both keeps the keyboard up and raises KeyPress.
	if _, wantsKeyboard := a.content.(mobile.Keyboardable); wantsKeyboard && a.owner.Enabled() {
		a.owner.Focus()
	}
}

func (a *interactionArea) TouchUp(e *mobile.TouchEvent) {
	if !a.owner.acceptsInput() {
		return
	}
	if t, ok := a.content.(mobile.Touchable); ok {
		t.TouchUp(e)
	}
}

func (a *interactionArea) TouchCancel(e *mobile.TouchEvent) {
	if t, ok := a.content.(mobile.Touchable); ok {
		t.TouchCancel(e)
	}
}

// Keyboard reports which on-screen keyboard the control wants - a number pad
// for a numeric field, the password keyboard for a masked one - since the
// driver asks the focused object, which is the overlay.
func (a *interactionArea) Keyboard() mobile.KeyboardType {
	if k, ok := a.content.(mobile.Keyboardable); ok {
		return k.Keyboard()
	}
	return mobile.DefaultKeyboard
}

func (a *interactionArea) MouseDown(e *desktop.MouseEvent) {
	if !a.owner.acceptsInput() {
		return
	}
	if !a.owner.tabStop {
		if _, ok := a.content.(fyne.Focusable); ok {
			a.owner.Focus()
		}
	}
	a.owner.MouseDown.Fire(a.owner.self(), a.fromDesktop(e, 1))
	if m, ok := a.content.(desktop.Mouseable); ok {
		m.MouseDown(e)
	}
}

func (a *interactionArea) MouseUp(e *desktop.MouseEvent) {
	if !a.owner.acceptsInput() {
		return
	}
	a.owner.MouseUp.Fire(a.owner.self(), a.fromDesktop(e, 1))
	if m, ok := a.content.(desktop.Mouseable); ok {
		m.MouseUp(e)
	}
}

func (a *interactionArea) MouseIn(e *desktop.MouseEvent) {
	if !a.owner.acceptsInput() {
		return
	}
	a.owner.MouseEnter.Fire(a.owner.self(), EventArgs{})
	if h, ok := a.content.(desktop.Hoverable); ok {
		h.MouseIn(e)
	}
}

func (a *interactionArea) MouseMoved(e *desktop.MouseEvent) {
	if !a.owner.acceptsInput() {
		return
	}
	a.owner.MouseMove.Fire(a.owner.self(), a.fromDesktop(e, 0))
	if h, ok := a.content.(desktop.Hoverable); ok {
		h.MouseMoved(e)
	}
}

func (a *interactionArea) MouseOut() {
	if !a.owner.acceptsInput() {
		return
	}
	a.owner.MouseLeave.Fire(a.owner.self(), EventArgs{})
	if h, ok := a.content.(desktop.Hoverable); ok {
		h.MouseOut()
	}
}

func (a *interactionArea) Scrolled(e *fyne.ScrollEvent) {
	if !a.owner.acceptsInput() {
		return
	}
	args := a.mouseArgs(e.Position, MouseButtonNone, 0)
	args.Delta = e.Scrolled.DY
	a.owner.MouseWheel.Fire(a.owner.self(), args)
	if s, ok := a.content.(fyne.Scrollable); ok {
		s.Scrolled(e)
	}
}

// Dragged forwards the gesture the way every other event here is forwarded:
// to the widget underneath if it drags, and otherwise to the scroll the
// control is sitting in.
//
// The second half is what makes a form usable on a phone. The overlay wins
// the hit test for every control (that is its job), and Fyne gives a drag to
// the innermost object that can take one - so an overlay that implements
// Draggable and does nothing with it stops the gesture dead. A form larger
// than the screen then only panned where bare background showed through:
// drag a group box, a label or a button and nothing moved.
func (a *interactionArea) Dragged(e *fyne.DragEvent) {
	if !a.owner.acceptsInput() {
		return
	}
	if a.dragTarget == nil {
		a.dragTarget = a.dragRecipient()
		if a.dragTarget == nil {
			return
		}
	}
	a.dragTarget.Dragged(e)
}

func (a *interactionArea) DragEnd() {
	if a.dragTarget != nil {
		a.dragTarget.DragEnd()
		a.dragTarget = nil
	}
}

// dragRecipient picks who owns a gesture that started on this control, once
// per gesture: the control itself, then a list that scrolls but hides its
// scroller, then whatever the control is scrolling inside.
func (a *interactionArea) dragRecipient() fyne.Draggable {
	if d, ok := a.content.(fyne.Draggable); ok {
		return d
	}
	if s, ok := a.content.(offsetScroller); ok && onPhone() {
		return &listDrag{list: s, owner: a}
	}
	return dragFallback(a)
}

// offsetScroller is a widget that scrolls itself but keeps its scroller
// private - widget.List, and so ListBox and CheckedListBox. The overlay hides
// that scroller from the hit test the same way it hides everything else, so
// the drag is turned back into the one move the widget does expose.
//
// A mouse has a wheel and needs none of this, which is why it is a phone-only
// path: on the desktop a drag over a list goes on meaning nothing.
type offsetScroller interface {
	GetScrollOffset() float32
	ScrollToOffset(offset float32)
}

// listDrag scrolls a list by the drag, and hands the gesture on to the form
// when the list has nowhere left to go - a list too short to scroll, or one
// already at its end, must not trap the finger on a form that can still pan.
type listDrag struct {
	list  offsetScroller
	owner *interactionArea
}

func (l *listDrag) Dragged(e *fyne.DragEvent) {
	was := l.list.GetScrollOffset()
	to := was - e.Dragged.DY
	if to < 0 {
		to = 0
	}
	l.list.ScrollToOffset(to)
	if l.list.GetScrollOffset() != was {
		return
	}
	// Nothing moved - a sideways drag, or the end of the list. Whatever is
	// behind takes this event and the rest of the gesture.
	if next := dragFallback(l.owner); next != nil {
		l.owner.dragTarget = next
		next.Dragged(e)
	}
}

func (l *listDrag) DragEnd() {}

// dragFallback is the "who else could want this drag" lookup, replaceable in
// tests - a *container.Scroll only takes drags in a mobile build, so on any
// other platform there is nothing real to find.
var dragFallback = func(obj fyne.CanvasObject) fyne.Draggable {
	app := fyne.CurrentApp()
	if app == nil {
		return nil
	}
	driver := app.Driver()
	if driver == nil {
		return nil
	}
	canvas := driver.CanvasForObject(obj)
	if canvas == nil {
		return nil
	}
	scroll := enclosingScroll(canvas.Content(), obj)
	if scroll == nil {
		return nil
	}
	// Scroll is Draggable on phones only; on the desktop a drag over a
	// control that does not drag goes on meaning nothing, as it always has.
	if d, ok := any(scroll).(fyne.Draggable); ok {
		return d
	}
	return nil
}

// enclosingScroll returns the innermost scroll container between root and
// target - the one a drag over target should pan. A control inside a
// ScrollBox therefore pans the ScrollBox, not the whole form.
//
// The walk only descends through containers and scrollers, which is the whole
// path for a form's controls: window content, the form's body, each control's
// stack. A control buried inside another widget's renderer is not reachable
// this way, and drags over it keep doing what they did before.
func enclosingScroll(root, target fyne.CanvasObject) *container.Scroll {
	var found *container.Scroll
	var walk func(node fyne.CanvasObject, inside *container.Scroll) bool
	walk = func(node fyne.CanvasObject, inside *container.Scroll) bool {
		if node == target {
			found = inside
			return true
		}
		switch n := node.(type) {
		case *container.Scroll:
			return walk(n.Content, n)
		case *fyne.Container:
			for _, child := range n.Objects {
				if walk(child, inside) {
					return true
				}
			}
		}
		return false
	}
	if !walk(root, nil) {
		return nil
	}
	return found
}

// Cursor forwards the underlying widget's cursor so hovering a TextBox
// still shows a text caret rather than the default arrow.
func (a *interactionArea) Cursor() desktop.Cursor {
	if !a.owner.acceptsInput() {
		return desktop.DefaultCursor
	}
	if c, ok := a.content.(desktop.Cursorable); ok {
		return c.Cursor()
	}
	return desktop.DefaultCursor
}

// --- focus and keys -----------------------------------------------------

func (a *interactionArea) FocusGained() {
	f, _ := a.content.(fyne.Focusable)
	a.owner.focusGained(f)
}

func (a *interactionArea) FocusLost() {
	f, _ := a.content.(fyne.Focusable)
	a.owner.focusLost(f)
}

func (a *interactionArea) TypedRune(r rune) {
	if a.owner.dispatchRune(r) || a.readOnly {
		return
	}
	if f, ok := a.content.(fyne.Focusable); ok {
		f.TypedRune(r)
	}
}

func (a *interactionArea) TypedKey(e *fyne.KeyEvent) {
	if a.owner.dispatchKey(a.keyArgs(e)) {
		return
	}
	if a.activate != nil && (e.Name == fyne.KeySpace || e.Name == fyne.KeyReturn || e.Name == fyne.KeyEnter) {
		a.activate()
		return
	}
	if a.dialogKey(e.Name) {
		return
	}
	if a.readOnly {
		switch e.Name {
		case fyne.KeyBackspace, fyne.KeyDelete, fyne.KeyEnter, fyne.KeyReturn, fyne.KeyTab:
			return
		}
	}
	if f, ok := a.content.(fyne.Focusable); ok {
		f.TypedKey(e)
	}
}

// KeyDown/KeyUp complete desktop.Keyable, which is what gives a control real
// key-up notification (fyne.Focusable only reports key *down* via TypedKey).
func (a *interactionArea) KeyDown(e *fyne.KeyEvent) {
	if !a.owner.acceptsInput() {
		return
	}
	if k, ok := a.content.(desktop.Keyable); ok {
		k.KeyDown(e)
	}
}

func (a *interactionArea) KeyUp(e *fyne.KeyEvent) {
	if !a.owner.acceptsInput() {
		return
	}
	a.owner.KeyUp.Fire(a.owner.self(), a.keyArgs(e))
	if k, ok := a.content.(desktop.Keyable); ok {
		k.KeyUp(e)
	}
}
