package goforms

import (
	"slices"
	"testing"

	"fyne.io/fyne/v2"
)

func TestFormKeyPreviewOrdersAndConsumesInput(t *testing.T) {
	newHostedApp(t, false)
	f := NewForm("Keys", 360, 200)
	defer f.Close()
	input, ok := NewTextBox(), NewButton("Save")
	f.SetAcceptButton(ok)
	p := NewPanel(350, 180)
	p.AddControls(input, ok)
	f.AddControl(p)
	f.Show()
	var calls []string
	f.PreviewKeyDown.Handle(func(sender any, e *KeyEventArgs) {
		if sender != f {
			t.Error("wrong sender")
		}
		calls = append(calls, "preview")
		e.Handled = e.KeyCode == string(fyne.KeyReturn)
	})
	f.KeyDown.Handle(func(any, KeyEventArgs) { calls = append(calls, "form") })
	input.KeyDown.Handle(func(any, KeyEventArgs) { calls = append(calls, "field") })
	ok.Click.Handle(func(any, MouseEventArgs) { calls = append(calls, "click") })
	assertCalls := func(want ...string) {
		t.Helper()
		if !slices.Equal(calls, want) {
			t.Fatalf("got %v, want %v", calls, want)
		}
		calls = nil
	}
	if f.KeyPreview() || !input.Focus() {
		t.Fatal("unexpected initial state")
	}
	press := func(key fyne.KeyName) { f.Window().Canvas().Focused().TypedKey(&fyne.KeyEvent{Name: key}) }
	press(fyne.KeyReturn)
	assertCalls("field", "click")
	f.SetKeyPreview(true)
	press(fyne.KeyReturn)
	assertCalls("preview")
	press(fyne.KeyLeft)
	assertCalls("preview", "form", "field")
	f.PreviewKeyPress.Handle(func(_ any, e *KeyPressEventArgs) {
		calls = append(calls, "preview char")
		e.Handled = e.KeyChar == '!'
	})
	f.KeyPress.Handle(func(any, KeyPressEventArgs) { calls = append(calls, "form char") })
	input.KeyPress.Handle(func(any, KeyPressEventArgs) { calls = append(calls, "field char") })
	input.overlay.TypedRune('Я')
	assertCalls("preview char", "form char", "field char")
	input.overlay.TypedRune('!')
	assertCalls("preview char")
	if input.Text() != "Я" {
		t.Fatalf("text is %q", input.Text())
	}
	f.PreviewKeyPress.Handle(func(any, *KeyPressEventArgs) { p.SetEnabled(false) })
	input.overlay.TypedRune('Ю')
	assertCalls("preview char", "form char")
	if input.Text() != "Я" {
		t.Fatal("disabled by handler, still received character")
	}
}

func TestHostedKeyPressGoesToTopFormOnly(t *testing.T) {
	newHostedApp(t, true)
	f := NewForm("Root", 360, 240)
	defer f.Close()
	f.Show()
	canvas := f.Window().Canvas()
	d := NewForm("Dialog", 220, 110)
	var root, dialog string
	f.KeyPress.Handle(func(_ any, e KeyPressEventArgs) { root += string(e.KeyChar) })
	d.KeyPress.Handle(func(_ any, e KeyPressEventArgs) { dialog += string(e.KeyChar) })
	canvas.OnTypedRune()('А')
	d.Show()
	canvas.OnTypedRune()('Б')
	d.Close()
	canvas.OnTypedRune()('В')
	if root != "АВ" || dialog != "Б" {
		t.Fatalf("root %q dialog %q", root, dialog)
	}
}

func TestGridKeysPreviewAndEdit(t *testing.T) {
	newHostedApp(t, false)
	f := NewForm("Keys", 460, 230)
	defer f.Close()
	g := NewDataGridView("Name")
	g.AddRow("Name")
	f.AddControl(g)
	f.Show()
	g.SelectCell(0, 0)
	gridKeys := 0
	g.KeyDown.Handle(func(any, KeyEventArgs) { gridKeys++ })
	g.SetAllowUserToDeleteRows(true)
	f.SetKeyPreview(true)
	f.PreviewKeyDown.Handle(func(_ any, e *KeyEventArgs) { e.Handled = e.KeyCode == string(fyne.KeyDelete) })
	f.PreviewKeyPress.Handle(func(_ any, e *KeyPressEventArgs) { e.Handled = e.KeyChar == 'X' })
	g.table.TypedKey(&fyne.KeyEvent{Name: fyne.KeyDelete})
	g.table.TypedRune('X')
	if g.RowCount() != 1 || gridKeys != 0 || g.editingRow != -1 || g.Cell(0, 0) != "Name" {
		t.Fatal("preview was ignored")
	}
	g.table.TypedKey(&fyne.KeyEvent{Name: fyne.KeyF2})
	if g.editingRow != 0 || gridKeys != 1 {
		t.Fatalf("F2 failed, row %d keys %d", g.editingRow, gridKeys)
	}
	g.table.TypedKey(&fyne.KeyEvent{Name: fyne.KeyEscape})
	if g.editingRow != -1 {
		t.Fatal("Escape did not exit editor")
	}
}
