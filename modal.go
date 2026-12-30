package goforms

import "slices"

// Forms on one UI loop share a modal stack. The top dialog owns input.
// Hide temporarily releases its block. Only an accepted Close completes
// the result. A normal Show never disables another form.
func (a *Application) showForm(f *Form) {
	if i := slices.Index(a.openForms, f); i >= 0 {
		if !f.modal || f.blockedBy != nil {
			return
		}
		if i == len(a.openForms)-1 {
			a.syncDialogs()
			return
		}
		a.openForms = slices.Delete(a.openForms, i, i+1)
	}
	a.openForms = append(a.openForms, f)
	a.syncDialogs()
}

func (a *Application) hideForm(f *Form) {
	i := slices.Index(a.openForms, f)
	if i < 0 {
		return
	}
	a.openForms = slices.Delete(a.openForms, i, i+1)
	f.setBlocker(nil)
	a.syncDialogs()
}

func (a *Application) syncDialogs() {
	var top *Form
	for i := len(a.openForms) - 1; i >= 0; i-- {
		if a.openForms[i].modal {
			top = a.openForms[i]
			break
		}
	}
	for _, f := range a.openForms {
		if f == top {
			f.setBlocker(nil)
		} else {
			f.setBlocker(top)
		}
	}
}

// Each desktop canvas gets an overlay with its own focus manager. Fyne
// keeps the previous manager underneath, including its focused control.
// Hosted windows share a canvas and get their overlay in canvasHost.
func (f *Form) setBlocker(dialog *Form) {
	if f.blockedBy == dialog {
		return
	}
	f.blockedBy = dialog
	if f.app.host != nil {
		return
	}
	overlays := f.window.Canvas().Overlays()
	if dialog == nil {
		if f.blocker != nil {
			overlays.Remove(f.blocker)
			f.blocker = nil
		}
		return
	}
	if f.blocker == nil && f.window.Canvas() != dialog.window.Canvas() {
		f.blocker = newModalShade()
		f.blocker.onTap = f.activateDialog
		overlays.Add(f.blocker)
	}
}

func (f *Form) activateDialog() {
	if f.blockedBy != nil {
		f.blockedBy.window.RequestFocus()
	}
}
