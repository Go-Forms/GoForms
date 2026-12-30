package goforms

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/theme"
	"testing"
)

func TestDialogContainsFocusAndRestoresParent(t *testing.T) {
	for _, hosted := range []bool{false, true} {
		t.Run(map[bool]string{false: "desktop", true: "hosted"}[hosted], func(t *testing.T) {
			newHostedApp(t, hosted)
			parent := NewForm("Main", 800, 600)
			defer parent.Close()
			input, save := NewTextBox(), NewButton("Save")
			save.SetBounds(14, 14, 100, 44)
			input.SetBounds(14, 70, 200, 40)
			parent.AddControls(input, save, NewNumericUpDown(0, 100, 1))
			calls, keys := 0, 0
			save.Click.Handle(func(any, MouseEventArgs) { calls++ })
			parent.KeyDown.Handle(func(any, KeyEventArgs) { keys++ })
			parent.SetAcceptButton(save)
			parent.Show()
			canvas := parent.Window().Canvas()
			if !input.Focus() {
				t.Fatal("could not focus the main editor")
			}
			child := NewForm("Edit", 390, 270)
			editor := NewTextBox()
			editor.SetBounds(12, 40, 170, 40)
			child.AddControl(editor)
			completed := 0
			child.ShowDialogAsync(func(result DialogResult) {
				completed++
				if result != DialogOK || !input.Focused() {
					t.Errorf("parent focus at callback %v, result %v", input.Focused(), result)
				}
			})
			if input.Focused() || input.Focus() {
				t.Fatal("parent can still take focus while editing")
			}
			test.TapCanvas(canvas, fyne.NewPos(56, 38))
			canvas.OnTypedKey()(&fyne.KeyEvent{Name: fyne.KeyReturn})
			save.PerformClick()
			if calls != 0 || keys != 0 {
				t.Fatalf("parent received input while blocked: clicks %d keys %d", calls, keys)
			}
			if !editor.Focus() {
				t.Fatal("could not focus the child")
			}
			cc := child.Window().Canvas()
			for i := 0; i < 8; i++ {
				cc.FocusNext()
				if input.Focused() || save.Focused() {
					t.Fatal("Tab left a modal dialog")
				}
			}
			if !editor.Focus() {
				t.Fatal("lost child focus")
			}
			confirm := NewForm("Confirm", 240, 130)
			confirm.ShowDialogAsync(nil)
			if input.Focus() || editor.Focus() {
				t.Fatal("focus escaped the nested dialog")
			}
			confirm.Close()
			if !editor.Focused() || input.Focus() {
				t.Fatal("wrong parent restored after the nested dialog")
			}
			child.Hide()
			if !input.Focus() || completed != 0 {
				t.Fatal("hidden dialog kept blocking or returned a result")
			}
			child.Show()
			if input.Focus() {
				t.Fatal("reshown dialog let focus escape")
			}
			child.CloseWithResult(DialogOK)
			if completed != 1 || canvas.Overlays().Top() != nil {
				t.Fatal("dialog result or overlay was left behind")
			}
			test.TapCanvas(canvas, fyne.NewPos(56, 38))
			if calls != 1 {
				t.Fatalf("unblocked save clicks %d", calls)
			}
		})
	}
}

func TestHostedFrameShortcutsAndWindowManager(t *testing.T) {
	newHostedApp(t, true)
	parent := NewForm("Main", 800, 600)
	parent.Show()
	defer parent.Close()
	tool := NewForm("Tool", 320, 220)
	tool.Show()
	iw := tool.Window().(*innerWindow)
	other := NewForm("Other", 220, 150)
	other.Show()
	defer other.Close()
	tool.Show()
	if iw.host.top() != iw || len(iw.host.open) != 2 {
		t.Fatal("show should raise, not duplicate")
	}
	icon := theme.HomeIcon()
	iw.SetIcon(icon)
	if iw.Icon() != icon || iw.inner.Icon != icon {
		t.Fatal("title bar icon not applied")
	}
	iw.inner.OnDragged(&fyne.DragEvent{Dragged: fyne.NewDelta(900, -300)})
	pos := iw.inner.Position()
	if pos.X <= 0 || pos.Y != 0 || pos.X+iw.inner.Size().Width > iw.host.layer.Size().Width {
		t.Fatalf("drag offscreen: %v", pos)
	}
	before := iw.inner.Size()
	iw.SetFixedSize(true)
	iw.inner.OnResized(&fyne.DragEvent{Dragged: fyne.NewDelta(20, 30)})
	if !iw.FixedSize() || iw.inner.Size() != before {
		t.Fatal("fixed window resized")
	}
	iw.SetFixedSize(false)
	iw.inner.OnResized(&fyne.DragEvent{Dragged: fyne.NewDelta(20, 30)})
	after := iw.inner.Size()
	if after.Width <= before.Width || iw.inner.Position().X+after.Width > iw.host.layer.Size().Width {
		t.Fatal("resize moved part of the window offscreen")
	}
	dialog := NewForm("Confirm", 220, 120)
	var result DialogResult
	dialog.ShowDialogAsync(func(r DialogResult) { result = r })
	iw.RequestFocus()
	iw.inner.OnTappedBar()
	if iw.host.top() != dialog.Window() {
		t.Fatal("modeless window rose above the modal dialog")
	}
	dialog.Window().(*innerWindow).inner.CloseIntercept()
	if result != DialogCancel {
		t.Fatalf("closing the title bar returned %v", result)
	}
	iw.SetFullScreen(true)
	if iw.inner.Size() != iw.host.layer.Size() {
		t.Fatal("did not maximize")
	}
	iw.inner.CloseIntercept()
	iw.Hide()
	iw.Close()
	iw.Show()
	if iw.visible || !iw.closed {
		t.Fatal("closed frame reappeared")
	}
}

func TestHostedDialogTabStartsInClientArea(t *testing.T) {
	newHostedApp(t, true)
	root := NewForm("Main", 620, 400)
	root.Show()
	defer root.Close()
	d := NewForm("Confirm", 300, 140)
	yes, no := NewButton("OK"), NewButton("Cancel")
	d.AddControls(yes, no)
	d.ShowDialogAsync(nil)
	defer d.Close()
	c := root.Window().Canvas()
	host := root.app.host
	for _, want := range []*Button{yes, no, yes} {
		c.FocusNext()
		host.skipTitleButtons(false)
		if !want.Focused() {
			t.Fatalf("expected %q, got %T", want.Text(), c.Focused())
		}
	}
	c.FocusPrevious()
	host.skipTitleButtons(true)
	if !no.Focused() {
		t.Fatalf("backward navigation stopped on %T", c.Focused())
	}
	yes.SetEnabled(false)
	no.SetTabStop(false)
	c.Unfocus()
	c.FocusNext()
	host.skipTitleButtons(false)
	if c.Focused() != nil {
		t.Fatalf("no focusable client controls, got %T", c.Focused())
	}
}
