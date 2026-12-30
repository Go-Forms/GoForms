package goforms

import (
	"math"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/theme"
)

func TestNativeSelectionsRespectParentAndTabStop(t *testing.T) {
	newHostedApp(t, false)
	f := NewForm("Selections", 580, 480)
	defer f.Close()
	p := NewPanel(560, 440)
	list := NewListBox("A", "B")
	list.SetBounds(0, 0, 180, 140)
	view := NewListView([]string{"Name", "Score"})
	view.SetBounds(190, 0, 300, 150)
	view.AddRow("First", "100")
	tree := NewTreeView()
	tree.SetBounds(0, 160, 230, 200)
	root := tree.AddNode(nil, "Projects")
	child := tree.AddNode(root, "Second")
	tree.w.OpenBranch(root.id)
	end := NewTextBox()
	end.SetBounds(270, 180, 180, 34)
	p.AddControls(list, view, tree, end)
	f.AddControl(p)
	f.Show()
	canvas := f.Window().Canvas()
	f.SetKeyPreview(true)
	keys := 0
	f.KeyDown.Handle(func(any, KeyEventArgs) { keys++ })
	for _, c := range []interface {
		Focus() bool
		SetTabStop(bool)
	}{list, view, tree} {
		if !c.Focus() {
			t.Fatal("enabled composite refused focus")
		}
		canvas.Focused().TypedKey(&fyne.KeyEvent{Name: fyne.KeyDown})
		c.SetTabStop(false)
	}
	if keys != 3 {
		t.Fatalf("expected 3 previewed keys, got %d", keys)
	}
	canvas.Unfocus()
	canvas.FocusNext()
	if !end.Focused() {
		t.Fatalf("non-tab stop took focus: %T", canvas.Focused())
	}
	list.SetSelectedIndex(1)
	view.SetSelectedIndex(0)
	tree.w.Select(child.id)
	if tree.SelectedNode() != child || len(tree.childrenOf(root.id)) != 1 || tree.childrenOf("unknown") != nil {
		t.Fatal("missing tree detail")
	}
	list.Focus()
	p.SetEnabled(false)
	if canvas.Focused() != nil {
		t.Fatal("focus left on a disabled child")
	}
	test.TapCanvas(canvas, fyne.NewPos(42, 20))
	test.TapCanvas(canvas, fyne.NewPos(60, 180))
	if list.SelectedIndex() != 1 || view.SelectedRow() != 0 || tree.SelectedNode() != child || list.Focus() {
		t.Fatal("disabled panel allowed a child selection")
	}
	p.SetEnabled(true)
	test.TapCanvas(canvas, fyne.NewPos(42, 20))
	if list.SelectedIndex() != 0 {
		t.Fatal("re-enabled list did not select")
	}
}

func TestListViewResizeBulkLoadAndSelection(t *testing.T) {
	test.NewApp()
	columns := []string{"ID", "Name", "Score"}
	lv := NewListView(columns)
	columns[0] = "changed"
	lv.SetSize(540, 200)
	lv.SetLocation(14, 32)
	lv.SetColumnWidth(0, 65)
	available := float32(540) - theme.ScrollBarSize() - 2*theme.Padding()
	if lv.ColumnWidth(0) != 65 || lv.ColumnWidth(1) != (available-65)/2 || lv.ColumnWidth(2) != lv.ColumnWidth(1) {
		t.Fatalf("fixed width not deducted: %v %v %v", lv.ColumnWidth(0), lv.ColumnWidth(1), lv.ColumnWidth(2))
	}
	lv.SetSize(640, 240)
	if lv.ColumnWidth(0) != 65 || lv.ColumnWidth(1) != (available+100-65)/2 {
		t.Fatal("resizing lost pinned width")
	}
	lv.SetColumnWidth(1, 80)
	lv.SetColumnWidth(2, 90)
	lv.SetColumnWidth(0, 0)
	lv.SetColumnWidth(5, 200)
	if lv.ColumnWidth(5) != 0 || lv.ColumnWidth(0) != available+100-170 {
		t.Fatal("could not restore automatic width")
	}
	row := []string{"1", "Алина", "85"}
	lv.AddRows(row, []string{"2"})
	row[1] = "changed"
	if lv.Rows[0][1] != "Алина" || lv.Columns[0] != "ID" {
		t.Fatal("report borrowed caller's data")
	}
	lv.SetSelectedIndex(1)
	lv.SetSelectedIndex(2)
	if lv.SelectedIndex() != 1 {
		t.Fatal("selection outside report")
	}
	lv.SetSelectedIndex(-1)
	if lv.SelectedRow() != -1 {
		t.Fatal("did not deselect")
	}
	lv.SetSelectedIndex(0)
	lv.Clear()
	if lv.SelectedIndex() != -1 || len(lv.Rows) != 0 {
		t.Fatal("stale selection after Clear")
	}
	lv.AddRow("3")
	lv.SetSelectedIndex(0)
	if lv.SelectedIndex() != 0 {
		t.Fatal("native widget retained a selection after Clear")
	}
}

func TestSplittersKeepNativePaneBounds(t *testing.T) {
	test.NewApp()
	for _, horizontal := range []bool{false, true} {
		var s *Splitter
		if horizontal {
			s = NewHorizontalSplitter(420, 260)
		} else {
			s = NewVerticalSplitter(420, 260)
		}
		s.SetLocation(22, 13)
		s.SetSplitterDistance(.33)
		s.SetSize(570, 315)
		a, b := s.Panel1.Bounds(), s.Panel2.Bounds()
		if s.SplitterDistance() != .33 || (horizontal && (a.Width >= b.Width || b.X <= a.Width)) || (!horizontal && (a.Height >= b.Height || b.Y <= a.Height)) {
			t.Fatalf("pane overlap: horizontal=%t %v %v", horizontal, a, b)
		}
		s.SetSplitterDistance(2)
		if s.SplitterDistance() != 1 {
			t.Fatal("invalid ratio was accepted")
		}
		s.SetSize(1, 1)
		if s.Panel1.Bounds().Width < 0 || s.Panel2.Bounds().Height < 0 {
			t.Fatal("negative pane")
		}
	}
}

func TestProgressRangeStepAndOverflow(t *testing.T) {
	test.NewApp()
	p := NewProgressBar()
	if p.Value() != 0 || p.Min() != 0 || p.Max() != 100 || p.Step() != 10 {
		t.Fatal("unexpected progress defaults")
	}
	p.SetRange(10, 30)
	p.PerformStep()
	if p.Value() != 20 || p.w.Value != .5 {
		t.Fatal("incorrect progress fraction")
	}
	p.SetRange(0, 25)
	if p.w.Value != .8 {
		t.Fatal("range change did not update progress")
	}
	p.SetStep(-5)
	p.PerformStep()
	if p.Value() != 15 {
		t.Error("wrong step")
	}
	p.Increment(math.MaxInt)
	if p.Value() != 25 {
		t.Error("overflow did not saturate")
	}
	p.SetRange(math.MinInt, math.MaxInt)
	p.SetValue(0)
	if p.w.Value != .5 {
		t.Fatal("large range lost its midpoint")
	}
	p.SetValue(-2)
	p.Increment(math.MinInt)
	if p.Value() != math.MinInt {
		t.Fatal("negative overflow did not saturate")
	}
	p.SetRange(4, 4)
	if p.Value() != 4 || p.w.Value != 0 {
		t.Fatal("empty range")
	}
}

func TestSelectionControlsRouteKeysAndFocus(t *testing.T) {
	newHostedApp(t, false)
	f := NewForm("Focus", 400, 240)
	defer f.Close()
	cancel := NewButton("Cancel")
	f.AddControl(cancel)
	f.SetCancelButton(cancel)
	f.SetKeyPreview(true)
	var cancelled int
	cancel.Click.Handle(func(any, MouseEventArgs) { cancelled++ })
	f.PreviewKeyPress.Handle(func(_ any, e *KeyPressEventArgs) { e.Handled = e.KeyChar == '!' })
	f.Show()
	for _, c := range []interface {
		Control
		Focus() bool
		Events() *ControlEvents
	}{NewListBox("A", "B"), NewListView([]string{"Item"}), NewTreeView(), NewDataGridView("Item")} {
		f.AddControl(c)
		canvas := f.Window().Canvas()
		canvas.Unfocus()
		var order string
		ev := c.Events()
		ev.GotFocus.Handle(func(any, EventArgs) { order += "+" })
		ev.LostFocus.Handle(func(any, EventArgs) { order += "-" })
		ev.KeyPress.Handle(func(_ any, e KeyPressEventArgs) { order += string(e.KeyChar) })
		ev.KeyDown.Handle(func(any, KeyEventArgs) { order += "D" })
		ev.KeyUp.Handle(func(any, KeyEventArgs) { order += "U" })
		if !c.Focus() {
			t.Fatalf("cannot focus %T", c)
		}
		target := canvas.Focused()
		target.TypedRune('Я')
		target.TypedRune('!')
		escape := &fyne.KeyEvent{Name: fyne.KeyEscape}
		k, ok := target.(desktop.Keyable)
		if !ok {
			t.Errorf("%T is missing key-up handling", c)
		} else {
			k.KeyDown(escape)
		}
		target.TypedKey(escape)
		if ok {
			k.KeyUp(escape)
		}
		canvas.Unfocus()
		if order != "+ЯDU-" {
			t.Errorf("%T event order = %q", c, order)
		}
		f.RemoveControl(c)
	}
	if cancelled != 4 {
		t.Fatalf("CancelButton invoked %d times", cancelled)
	}
}
