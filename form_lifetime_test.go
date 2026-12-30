package goforms

import "testing"

func TestClosingReentryAndLateClosePreserveDialogResult(t *testing.T) {
	for _, hosted := range []bool{false, true} {
		newHostedApp(t, hosted)
		parent := NewForm("Parent", 500, 300)
		parent.Show()
		child := NewForm("Child", 250, 120)
		var closing, closed, done int
		child.Closing.Handle(func(_ any, e *CancelEventArgs) {
			closing++
			if closing < 5 {
				child.Close()
			}
			e.Cancel = closing == 1
		})
		child.Closed.Handle(func(any, EventArgs) {
			closed++
			if child.DialogResult() != DialogOK {
				t.Error("lost accepted result in Closed")
			}
			child.CloseWithResult(DialogCancel)
		})
		child.ShowDialogAsync(func(result DialogResult) {
			done++
			if result != DialogOK {
				t.Errorf("dialog returned %d", result)
			}
		})
		child.CloseWithResult(DialogCancel)
		if closing != 1 || closed != 0 || child.DialogResult() != DialogNone {
			t.Fatal("veto did not leave form open")
		}
		child.CloseWithResult(DialogOK)
		child.Close()
		child.Show()
		if closing != 2 || closed != 1 || done != 1 || child.DialogResult() != DialogOK {
			t.Fatalf("hosted=%v: closing %d, closed %d, done %d, result %d", hosted, closing, closed, done, child.DialogResult())
		}
		parent.Close()
	}
}

func TestClosingDuringLoadDoesNotShowForm(t *testing.T) {
	newHostedApp(t, false)
	f := NewForm("Reject", 240, 150)
	var loaded, shown, closed int
	f.Load.Handle(func(any, EventArgs) { loaded++; f.Close() })
	f.Shown.Handle(func(any, EventArgs) { shown++ })
	f.Closed.Handle(func(any, EventArgs) { closed++ })
	f.Show()
	f.Show()
	if loaded != 1 || shown != 0 || closed != 1 {
		t.Fatalf("load %d, shown %d, closed %d", loaded, shown, closed)
	}
}
