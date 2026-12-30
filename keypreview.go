package goforms

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"
)

// KeyPreview reports whether the form receives keys before an active child.
func (f *Form) KeyPreview() bool { return f.keyPreview }

// SetKeyPreview opts into form-level keyboard events before the active
// GoForms control. Use PreviewKeyDown or PreviewKeyPress to consume input.
// Native shortcuts, tab traversal and embedded third-party widgets may own
// their input before it reaches GoForms.
func (f *Form) SetKeyPreview(enabled bool) { f.keyPreview = enabled }

func currentKeyArgs(key fyne.KeyName, fallback fyne.KeyModifier) KeyEventArgs {
	mod := fallback
	if app := fyne.CurrentApp(); app != nil {
		if driver, ok := app.Driver().(desktop.Driver); ok {
			mod = driver.CurrentKeyModifiers()
		}
	}
	return KeyEventArgs{
		KeyCode: string(key),
		Shift:   mod&fyne.KeyModifierShift != 0,
		Control: mod&fyne.KeyModifierControl != 0,
		Alt:     mod&fyne.KeyModifierAlt != 0,
		Super:   mod&fyne.KeyModifierSuper != 0,
	}
}

// A hosted form shares its canvas with the root. Only one router owns
// the background handlers, even when multiple forms are open.
func (f *Form) installKeyboard() {
	key := func(e *fyne.KeyEvent) {
		if !f.handleKey(currentKeyArgs(e.Name, 0)) {
			f.dialogKey(e.Name)
		}
	}
	char := func(r rune) { f.handleRune(KeyPressEventArgs{KeyChar: r}) }
	if iw, ok := f.window.(*innerWindow); ok {
		iw.onTypedKey, iw.onTypedRune = key, char
		return
	}
	if f.app.isRoot(f.window) {
		f.app.host.rootTypedKey, f.app.host.rootTypedRune = key, char
		f.app.host.installKeyRouting()
		return
	}
	f.window.Canvas().SetOnTypedKey(key)
	f.window.Canvas().SetOnTypedRune(char)
}

// dispatchKey and dispatchRune return true if the widget should stop.
// Handlers can close the form or disable a parent during dispatch.
func (c *ControlBase) dispatchKey(args KeyEventArgs) bool {
	if !c.acceptsInput() {
		return true
	}
	f := c.FindForm()
	if f != nil && f.keyPreview && (f.handleKey(args) || !c.acceptsInput()) {
		return true
	}
	c.KeyDown.Fire(c.self(), args)
	return !c.acceptsInput() || (f != nil && f.closed)
}

func (c *ControlBase) dispatchRune(r rune) bool {
	if !c.acceptsInput() {
		return true
	}
	args := KeyPressEventArgs{KeyChar: r}
	f := c.FindForm()
	if f != nil && f.keyPreview && (f.handleRune(args) || !c.acceptsInput()) {
		return true
	}
	c.KeyPress.Fire(c.self(), args)
	return !c.acceptsInput() || (f != nil && f.closed)
}

func (f *Form) handleKey(args KeyEventArgs) bool {
	if f.blockedBy != nil || f.closed {
		return true
	}
	if f.keyPreview && len(f.PreviewKeyDown.handlers) != 0 {
		preview := args
		f.PreviewKeyDown.Fire(f, &preview)
		if preview.Handled || f.closed || f.blockedBy != nil {
			return true
		}
	}
	f.KeyDown.Fire(f, args)
	return f.closed || f.blockedBy != nil
}

func (f *Form) handleRune(args KeyPressEventArgs) bool {
	if f.blockedBy != nil || f.closed {
		return true
	}
	if f.keyPreview && len(f.PreviewKeyPress.handlers) != 0 {
		preview := args
		f.PreviewKeyPress.Fire(f, &preview)
		if preview.Handled || f.closed || f.blockedBy != nil {
			return true
		}
	}
	f.KeyPress.Fire(f, args)
	return f.closed || f.blockedBy != nil
}
