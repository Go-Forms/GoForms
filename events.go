package goforms

// EventArgs is the base marker type, mirroring System.EventArgs. Most events
// use it directly; richer events (Closing, KeyPress, ...) define their own
// struct that embeds it.
type EventArgs struct{}

// CancelEventArgs mirrors System.ComponentModel.CancelEventArgs, used by
// Form.Closing so a handler can veto the close.
type CancelEventArgs struct {
	EventArgs
	Cancel bool
}

// KeyEventArgs mirrors System.Windows.Forms.KeyEventArgs: which key, plus
// the modifier state at the time.
//
// Set Handled in Form.PreviewKeyDown to consume the key. KeyDown itself
// passes a copy for compatibility. A printable character is a separate
// event and can be filtered with Form.PreviewKeyPress.
type KeyEventArgs struct {
	EventArgs
	KeyCode string
	Shift   bool
	Control bool
	Alt     bool
	Super   bool
	Handled bool
}

// KeyPressEventArgs mirrors System.Windows.Forms.KeyPressEventArgs: the
// character produced by a keystroke, as opposed to the physical key that
// KeyEventArgs reports. Set Handled in Form.PreviewKeyPress to consume
// the character before the focused editor receives it.
type KeyPressEventArgs struct {
	EventArgs
	KeyChar rune
	Handled bool
}

// MouseButton mirrors System.Windows.Forms.MouseButtons.
type MouseButton int

const (
	// MouseButtonNone is reported for events that carry no button, such as
	// MouseMove and MouseWheel.
	MouseButtonNone MouseButton = iota
	MouseButtonLeft
	MouseButtonRight
	MouseButtonMiddle
)

// MouseEventArgs mirrors System.Windows.Forms.MouseEventArgs.
//
// X/Y are relative to the control that raised the event, matching WinForms
// (not the form and not the screen).
type MouseEventArgs struct {
	EventArgs
	X, Y float32
	// Button is the button involved, or MouseButtonNone for move/wheel.
	Button MouseButton
	// Clicks is 1 for a single click and 2 for the second click of a double
	// click, mirroring MouseEventArgs.Clicks.
	Clicks int
	// Delta is the wheel movement; positive is away from the user. It is 0
	// for every non-wheel event.
	Delta float32
}

// EventHandler is the Go equivalent of a C# delegate/event signature:
// void Handler(object sender, TArgs e). sender is typically the Control or
// *Form that raised the event.
type EventHandler[T any] func(sender any, args T)

// Event calls delegates in registration order. Its zero value is ready to
// use. Like controls, an Event belongs to the UI goroutine. Handlers added
// or removed during Fire take effect on the next call (including nested calls).
type Event[T any] struct {
	handlers []*EventHandler[T]
}

// Handle registers a handler, equivalent to `control.Click += handler`.
// Use Subscribe when the handler needs a shorter lifetime than the control.
func (e *Event[T]) Handle(h EventHandler[T]) {
	if h != nil {
		e.handlers = append(e.handlers, &h)
	}
}

// Subscribe registers h and returns an idempotent function that removes
// just this registration, equivalent to `control.Click -= handler`.
//
//	stop := button.Click.Subscribe(onClick)
//	defer stop()
func (e *Event[T]) Subscribe(h EventHandler[T]) func() {
	if h == nil {
		return func() {}
	}
	entry := &h
	e.handlers = append(e.handlers, entry)
	return func() {
		if e == nil {
			return
		}
		for i, current := range e.handlers {
			if current == entry {
				// Detach from any slice being iterated by Fire. This keeps
				// the hot path allocation-free and preserves the current call.
				next := make([]*EventHandler[T], 0, len(e.handlers)-1)
				next = append(next, e.handlers[:i]...)
				e.handlers = append(next, e.handlers[i+1:]...)
				break
			}
		}
		entry = nil
		e = nil
	}
}

// Fire invokes the handlers registered at the start of this call.
func (e *Event[T]) Fire(sender any, args T) {
	for _, h := range e.handlers {
		(*h)(sender, args)
	}
}

// subscriptions owns the connections between a control and its current
// data source. Disconnect both ends whenever the source changes.
type subscriptions []func()

func (s *subscriptions) disconnect() {
	for _, stop := range *s {
		stop()
	}
	*s = nil
}
