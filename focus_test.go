package goforms

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
)

func TestTabOrderSkipsDisabledNonTabStopsAndPassiveLabels(t *testing.T) {
	newHostedApp(t, false)
	f := NewForm("Keys", 420, 260)
	defer f.Close()
	a, b, skip, disabled := NewTextBox(), NewButton("Submit"), NewTextBox(), NewTextBox()
	a.SetTabIndex(3)
	b.SetTabIndex(1)
	skip.SetTabStop(false)
	disabled.SetEnabled(false)
	f.AddControls(a, NewLabel("Name"), skip, disabled, b)
	f.Show()
	canvas := f.Window().Canvas()
	canvas.FocusNext()
	if !b.Focused() {
		t.Fatalf("first tab stop is %T, want button", canvas.Focused())
	}
	canvas.FocusNext()
	if !a.Focused() {
		t.Fatalf("second tab stop is %T, want textbox", canvas.Focused())
	}
	canvas.FocusPrevious()
	if !b.Focused() {
		t.Fatal("backward focus traversal did not return to button")
	}
	if !skip.Focus() || !skip.Focused() {
		t.Fatal("TabStop=false should still allow explicit focus")
	}
	if disabled.Focus() {
		t.Fatal("disabled control took keyboard focus")
	}
	canvas.Unfocus()
	a.SetTabIndex(0)
	canvas.FocusNext()
	if !a.Focused() {
		t.Fatal("runtime TabIndex change did not take effect")
	}
	if f.Controls()[0] != a || f.Controls()[4] != b {
		t.Fatal("keyboard order changed layout order")
	}
	a.SetVisible(false)
	canvas.FocusNext()
	if !b.Focused() {
		t.Fatal("hidden editor took keyboard focus")
	}
}

func TestDisabledAndHiddenButtonsIgnoreInput(t *testing.T) {
	test.NewApp()
	p := NewPanel(200, 100)
	btn := NewButton("Save")
	btn.SetBounds(0, 0, 180, 52)
	p.AddControl(btn)
	w := test.NewWindow(p.Object())
	defer w.Close()
	w.SetPadded(false)
	w.Resize(fyne.NewSize(200, 100))
	pos := fyne.NewPos(60, 22)
	clicks := 0
	btn.Click.Handle(func(any, MouseEventArgs) { clicks++ })
	reject := func() {
		t.Helper()
		test.MoveMouse(w.Canvas(), pos)
		test.TapCanvas(w.Canvas(), pos)
		btn.PerformClick()
		btn.overlay.TypedKey(&fyne.KeyEvent{Name: fyne.KeySpace})
		if clicks != 0 {
			t.Fatalf("disabled or hidden button fired %d times", clicks)
		}
	}
	btn.SetEnabled(false)
	reject()
	btn.SetEnabled(true)
	p.SetEnabled(false)
	if btn.Enabled() || !btn.w.Disabled() {
		t.Fatal("parent did not disable button")
	}
	reject()
	btn.SetEnabled(false)
	p.SetEnabled(true)
	if btn.Enabled() {
		t.Fatal("enabling a parent undid the child's own disabled state")
	}
	btn.SetEnabled(true)
	btn.SetVisible(false)
	reject()
	btn.SetVisible(true)
	test.TapCanvas(w.Canvas(), pos)
	btn.overlay.TypedKey(&fyne.KeyEvent{Name: fyne.KeySpace})
	btn.overlay.TypedKey(&fyne.KeyEvent{Name: fyne.KeyReturn})
	if clicks != 3 {
		t.Fatalf("want exactly three activations, got %d", clicks)
	}
}

func TestDialogKeysAndReadOnlyText(t *testing.T) {
	newHostedApp(t, false)
	f := NewForm("Keys", 400, 300)
	defer f.Close()
	panel := NewPanel(390, 290)
	box, notes := NewTextBox(), NewMultilineTextBox()
	ok, cancel := NewButton("OK"), NewButton("Cancel")
	panel.AddControls(box, notes, ok, cancel)
	f.AddControl(panel)
	f.SetAcceptButton(ok)
	f.SetCancelButton(cancel)
	a, b := 0, 0
	ok.Click.Handle(func(any, MouseEventArgs) { a++ })
	cancel.Click.Handle(func(any, MouseEventArgs) { b++ })
	f.Show()
	if box.FindForm() != f || !box.Focus() {
		t.Fatal("missing nested focus or parent")
	}
	press := func(key fyne.KeyName) { f.Window().Canvas().Focused().TypedKey(&fyne.KeyEvent{Name: key}) }
	press(fyne.KeyReturn)
	press(fyne.KeyEscape)
	ok.SetEnabled(false)
	press(fyne.KeyEnter)
	ok.SetEnabled(true)
	if a != 1 || b != 1 {
		t.Fatalf("accepted %d cancelled %d", a, b)
	}
	notes.Focus()
	press(fyne.KeyReturn)
	if a != 1 || notes.Text() != "\n" {
		t.Fatalf("multiline Enter accepted form or lost newline: %q", notes.Text())
	}
	box.Focus()
	box.SetText("Тест")
	box.AppendText(" 🐹")
	box.SetReadOnly(true)
	box.SelectAll()
	if box.TextLength() != 6 || box.SelectedText() != box.Text() {
		t.Fatalf("selection %q, length %d", box.SelectedText(), box.TextLength())
	}
	clip := fyne.CurrentApp().Clipboard()
	box.overlay.TypedShortcut(&fyne.ShortcutCopy{Clipboard: clip})
	if clip.Content() != "Тест 🐹" {
		t.Fatalf("copy failed: %q", clip.Content())
	}
	clip.SetContent("Changed")
	box.overlay.TypedShortcut(&fyne.ShortcutPaste{Clipboard: clip})
	box.overlay.TypedRune('Z')
	press(fyne.KeyDelete)
	if box.Text() != "Тест 🐹" || !box.Enabled() {
		t.Fatalf("read-only changed to %q", box.Text())
	}
	box.SetReadOnly(false)
	box.SelectAll()
	box.overlay.TypedShortcut(&fyne.ShortcutPaste{Clipboard: clip})
	if box.Text() != "Changed" {
		t.Fatalf("write after read-only got %q", box.Text())
	}
	box.Clear()
	if box.Text() != "" {
		t.Fatal("Clear failed")
	}
}

func TestShowDialogAsyncRespectsVetoAndUnsubscribes(t *testing.T) {
	newHostedApp(t, true)
	root := NewForm("Parent", 640, 480)
	root.Show()
	defer root.Close()
	dlg := NewForm("Child", 250, 120)
	reject := true
	dlg.Closing.Handle(func(_ any, e *CancelEventArgs) { e.Cancel = reject })
	calls := 0
	dlg.ShowDialogAsync(func(result DialogResult) {
		calls++
		if result != DialogOK {
			t.Errorf("result %v", result)
		}
	})
	dlg.CloseWithResult(DialogCancel)
	if calls != 0 || !root.app.host.shade.Visible() {
		t.Fatal("a cancelled close dismissed the dialog")
	}
	reject = false
	dlg.CloseWithResult(DialogOK)
	if calls != 1 || len(dlg.Closed.handlers) != 0 || root.app.host.shade.Visible() {
		t.Fatalf("callbacks %d, retained subscriptions %d", calls, len(dlg.Closed.handlers))
	}
}

func TestMouseClickKeepsFocusRequestedInTheHandler(t *testing.T) {
	newHostedApp(t, false)
	f := NewForm("Focus", 360, 200)
	defer f.Close()
	button, name := NewButton("New"), NewTextBox()
	button.SetBounds(10, 10, 110, 40)
	name.SetBounds(10, 70, 200, 36)
	f.AddControls(button, name)
	f.Show()
	button.Click.Handle(func(any, MouseEventArgs) {
		if !name.Focus() {
			t.Fatal("cannot focus an attached textbox")
		}
	})
	test.Tap(button.overlay)
	if !name.Focused() {
		t.Fatal("a native button stole focus after Click")
	}
}
