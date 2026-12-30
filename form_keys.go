package goforms

import "fyne.io/fyne/v2"

// SetAcceptButton sets the action invoked by Enter from a single-line
// editor or the form background. A focused button takes precedence.
func (f *Form) SetAcceptButton(button *Button) { f.acceptButton = button }

// AcceptButton returns the default action for Enter, or nil.
func (f *Form) AcceptButton() *Button { return f.acceptButton }

// SetCancelButton sets the action invoked by Escape. The button decides
// whether to close the form, for example with CloseWithResult(DialogCancel).
func (f *Form) SetCancelButton(button *Button) { f.cancelButton = button }

// CancelButton returns the action for Escape, or nil.
func (f *Form) CancelButton() *Button { return f.cancelButton }

func (f *Form) dialogKey(key fyne.KeyName) bool {
	var button *Button
	switch key {
	case fyne.KeyEnter, fyne.KeyReturn:
		button = f.acceptButton
	case fyne.KeyEscape:
		button = f.cancelButton
	}
	if button == nil || f.closed || !button.acceptsInput() || button.FindForm() != f {
		return false
	}
	button.PerformClick()
	return true
}

// FindForm returns the host form, or nil before this control is parented.
func (c *ControlBase) FindForm() *Form {
	for node := c; node != nil; node = node.parentControl() {
		if node.parent == nil {
			continue
		}
		if form, ok := node.parent.owner.(*Form); ok {
			return form
		}
	}
	return nil
}

func (a *interactionArea) dialogKey(key fyne.KeyName) bool {
	switch key {
	case fyne.KeyEscape:
	case fyne.KeyEnter, fyne.KeyReturn:
		if a.AcceptsTab() {
			return false
		}
	default:
		return false
	}
	form := a.owner.FindForm()
	return form != nil && form.dialogKey(key)
}
