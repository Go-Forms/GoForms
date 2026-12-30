package goforms

import (
	"slices"
	"testing"

	"fyne.io/fyne/v2/test"
)

func TestBindingSingleRecordAndNilFields(t *testing.T) {
	b := NewBindingSource()
	record := bindCustomer{Name: "Original"}
	b.SetDataSource(record)
	if err := b.SetField(0, "Name", "Copy"); err == nil {
		t.Fatal("a write to a non-addressable record reported success")
	}
	b.SetDataSource(&record)
	if err := b.SetField(0, "Name", "Edited"); err != nil || record.Name != "Edited" {
		t.Fatalf("pointer edit %q, err %v", record.Name, err)
	}
	type customer struct{ *bindCustomer }
	b.SetDataSource([]any{customer{}, &record, nil, struct{ Name string }{"Other"}})
	if b.Field(0, "Name") != "" || b.SetField(0, "Name", "panic") == nil || b.Field(2, "Name") != "" {
		t.Fatal("a missing record or field should return an empty value")
	}
	if b.Field(1, "Name") != "Edited" || b.Field(3, "Name") != "Other" {
		t.Fatal("field paths were confused across types")
	}
	var ptr *[]bindCustomer
	b.SetDataSource(ptr)
	if b.Count() != 0 || b.Current() != nil || b.Position() != -1 || b.AllowNew() {
		t.Fatal("typed nil pointer should clear the source")
	}
}

func TestBindingSelectionSurvivesResetAndRemovals(t *testing.T) {
	test.NewApp()
	list := append(bindCustomers(), bindCustomer{Name: "Third"})
	b := NewBindingSource()
	b.SetDataSource(&list)
	lb, cb := NewListBox(), NewComboBox()
	lb.SetDisplayMember("Name")
	cb.SetDisplayMember("Name")
	grid := NewDataGridView("ID", "Name")
	clicks := 0
	grid.CellClick.Handle(func(any, GridCellEventArgs) { clicks++ })
	for _, control := range []interface{ SetDataSource(*BindingSource) }{lb, cb, grid} {
		control.SetDataSource(b)
	}
	check := func(index int, name string) {
		t.Helper()
		if b.Position() != index || grid.SelectedRow() != index || lb.SelectedIndex() != index ||
			cb.SelectedIndex() != index || lb.SelectedItem() != name || cb.SelectedItem() != name || grid.Cell(index, 1) != name {
			t.Fatalf("want %d %q, source %d, grid %d %v, list %d %q, combo %d %q", index, name,
				b.Position(), grid.SelectedRow(), grid.Rows(), lb.SelectedIndex(), lb.SelectedItem(), cb.SelectedIndex(), cb.SelectedItem())
		}
	}
	b.ResetBindings()
	check(0, "Acme")
	grid.BeginEdit(2, 1)
	check(2, "Third")
	b.ResetBindings()
	if grid.SelectedColumn() != 1 || grid.editingRow != -1 || clicks != 0 {
		t.Fatalf("reset dropped the column, left an editor or synthesized clicks (%d)", clicks)
	}
	if err := b.RemoveAt(0); err != nil {
		t.Fatal(err)
	}
	check(1, "Third")
	if err := b.RemoveCurrent(); err != nil {
		t.Fatal(err)
	}
	check(0, "Globex")
	changed := 0
	b.PositionChanged.Handle(func(any, EventArgs) { changed++ })
	list = nil
	b.ResetBindings()
	check(-1, "")
	list = bindCustomers()
	b.ResetBindings()
	check(0, "Acme")
	if changed != 2 {
		t.Fatalf("expected two position changes when clearing and refilling, got %d", changed)
	}
}

func TestEditorValidationAndSiblingUpdates(t *testing.T) {
	test.NewApp()
	b := NewBindingSource()
	rows := bindCustomers()
	b.SetDataSource(&rows)
	box, label := NewTextBox(), NewLabel("")
	for _, c := range []Control{box, label} {
		if err := b.Bind(c, "Text", "ID"); err != nil {
			t.Fatal(err)
		}
	}
	g := NewDataGridView("Name", "ID")
	g.SetDataSource(b)
	lb, cb := NewListBox(), NewComboBox()
	lb.SetDisplayMember("ID")
	cb.SetDisplayMember("ID")
	lb.SetDataSource(b)
	cb.SetDataSource(b)
	var last BindingErrorEventArgs
	b.DataError.Handle(func(_ any, e BindingErrorEventArgs) { last = e })
	box.SetText("-")
	if last.Value != "-" || last.Row != 0 || last.Member != "ID" || last.Err == nil || b.EndEdit() == nil {
		t.Fatalf("conversion error was lost: %+v", last)
	}
	if rows[0].ID != 1 || box.Text() != "-" || label.Text() != "1" {
		t.Fatal("an incomplete draft must not corrupt other controls")
	}
	box.SetText("-02")
	if b.EndEdit() != nil || box.Text() != "-02" || rows[0].ID != -2 || label.Text() != "-2" ||
		g.Cell(0, 1) != "-2" || lb.SelectedItem() != "-2" || cb.SelectedItem() != "-2" {
		t.Fatalf("editor %q, row %+v, label %q, grid %v, list %q, combo %q",
			box.Text(), rows[0], label.Text(), g.Rows(), lb.SelectedItem(), cb.SelectedItem())
	}
	box.SetText("bad")
	b.ResetCurrentItem()
	if b.EndEdit() != nil || box.Text() != "-2" {
		t.Fatal("reset did not discard the invalid draft")
	}
	if err := g.TrySetCell(0, 1, "bad"); err == nil || rows[0].ID != -2 || g.Cell(0, 1) != "-2" {
		t.Fatal("a bad programmatic edit must leave the display and model intact")
	}
	g.SetCell(0, 1, "17")
	if rows[0].ID != 17 || box.Text() != "17" || cb.SelectedItem() != "17" {
		t.Fatal("SetCell did not propagate to peers")
	}
	rows[0].ID = 33
	b.ResetCurrentItem()
	if box.Text() != "33" || g.Cell(0, 1) != "33" || lb.SelectedItem() != "33" {
		t.Fatal("a direct edit did not propagate")
	}
}

func TestBindingLifetimes(t *testing.T) {
	test.NewApp()
	a, b := NewBindingSource(), NewBindingSource()
	old, current := bindCustomers(), bindCustomers()
	a.SetDataSource(&old)
	b.SetDataSource(&current)
	lb, cb, grid := NewListBox(), NewComboBox(), NewDataGridView("Name")
	box := NewTextBox()
	for _, source := range []*BindingSource{a, a, b, b, b} {
		lb.SetDataSource(source)
		cb.SetDataSource(source)
		grid.SetDataSource(source)
		if err := source.Bind(box, "Text", "Name"); err != nil {
			t.Fatal(err)
		}
	}
	if len(a.bindings) != 0 || len(a.ListChanged.handlers) != 0 || len(a.PositionChanged.handlers) != 0 || len(a.ItemChanged.handlers) != 0 {
		t.Fatal("old source retained control handlers after rebind")
	}
	calls := 0
	grid.RowsChanged.Handle(func(any, EventArgs) { calls++ })
	a.ResetBindings()
	b.ResetBindings()
	if calls != 1 || len(b.bindings) != 1 || len(box.TextChanged.handlers) != 1 {
		t.Fatalf("duplicate subscriptions: rows %d, bindings %d", calls, len(b.bindings))
	}
	box.SetText("Only B")
	if current[0].Name != "Only B" || old[0].Name != "Acme" {
		t.Fatal("editor retained a write handler on the previous source")
	}
	if a.Unbind(box, "Text") || !b.Unbind(box, "Text") || b.Unbind(box, "Text") {
		t.Fatal("Unbind returned the wrong registration state")
	}
	box.SetText("Detached")
	lb.SetDataSource(nil)
	cb.SetDataSource(nil)
	grid.SetDataSource(nil)
	if current[0].Name != "Only B" || len(b.ListChanged.handlers)+len(b.ItemChanged.handlers)+len(b.PositionChanged.handlers) != 0 {
		t.Fatal("source still owns a detached control")
	}
}

func TestListIndexesAfterReplace(t *testing.T) {
	test.NewApp()
	lb := NewListBox("A", "B")
	lb.SetSelectedIndex(0)
	lb.SetItems([]string{"C"})
	lb.SetSelectedIndex(0)
	if lb.SelectedItem() != "C" {
		t.Fatal("could not select the same ID after replacing the list")
	}
	cb := NewComboBox("A", "A")
	cb.SetSelectedIndex(1)
	if cb.SelectedIndex() != 1 {
		t.Fatal("duplicate captions changed a programmatically selected index")
	}
	cb.SetItems([]string{"C"})
	if cb.SelectedItem() != "" || cb.SelectedIndex() != -1 {
		t.Fatal("stale combo selection")
	}
}

func TestBoundCollectionsUseOneSourceOfTruth(t *testing.T) {
	test.NewApp()
	rows := bindCustomers()
	b := NewBindingSource()
	b.SetDataSource(&rows)
	g := NewDataGridView("Name")
	g.SetDataSource(b)
	g.AddColumn(&GridColumn{Title: "Credit"})
	if g.Cell(0, 1) != "12.5" {
		t.Errorf("column added after binding did not read data: %v", g.Rows())
	}
	g.AddRow("Extra")
	g.AddRows([]string{"Extra"})
	g.InsertRow(0, "Shifted")
	g.RemoveRow(1)
	g.Clear()
	if g.RowCount() != len(rows) || g.Cell(0, 0) != rows[0].Name {
		t.Errorf("direct row mutation detached grid from model: %v", g.Rows())
	}
	lb, cb := NewListBox(), NewComboBox()
	for _, list := range []interface {
		SetDataSource(*BindingSource)
		SetDisplayMember(string)
		SetItems([]string)
		Items() []string
	}{lb, cb} {
		list.SetDisplayMember("Name")
		list.SetDataSource(b)
		list.SetItems([]string{"Extra"})
		if len(list.Items()) != 2 || list.Items()[0] != rows[0].Name {
			t.Errorf("%T accepted mismatched items: %v", list, list.Items())
		}
	}
	if err := b.RemoveAt(0); err != nil {
		t.Fatal(err)
	}
	if g.RowCount() != 1 || g.Cell(0, 0) != "Globex" || lb.SelectedItem() != "Globex" || cb.SelectedItem() != "Globex" {
		t.Fatal("removing a record did not synchronize views")
	}
	g.SetDataSource(nil)
	g.Clear()
	g.AddRow("New")
	if g.RowCount() != 1 || g.Cell(0, 0) != "New" || len(rows) != 1 || rows[0].Name != "Globex" {
		t.Fatal("cannot edit detached grid")
	}
}

func TestBoundCellNotifiesOnlyAfterSuccessfulWrite(t *testing.T) {
	test.NewApp()
	rows := bindCustomers()
	b := NewBindingSource()
	b.SetDataSource(&rows)
	g := NewDataGridView("Credit")
	values, writes, rejected := 0, 0, 0
	// Register first to ensure observer order cannot affect data consistency.
	g.CellValueChanged.Handle(func(_ any, e GridCellValueEventArgs) {
		values++
		if e.NewValue != "28.5" || rows[0].Credit != 28.5 || g.Cell(0, 0) != e.NewValue {
			t.Errorf("premature value notification: %+v, model=%v", e, rows[0].Credit)
		}
	})
	b.ItemChanged.Handle(func(any, BindingItemEventArgs) { writes++ })
	b.DataError.Handle(func(any, BindingErrorEventArgs) { rejected++ })
	g.SetDataSource(b)
	g.BeginEdit(0, 0)
	cell := newGridCell()
	g.updateCell(tableCell(0, 0), cell)
	cell.entry.SetText("bad")
	if g.Cell(0, 0) != "12.5" || rows[0].Credit != 12.5 {
		t.Fatal("invalid draft reached grid or model")
	}
	cell.entry.SetText("28.5")
	if values != 1 || writes != 1 || rejected != 1 {
		t.Fatalf("got %d grid changes, %d model writes and %d rejections", values, writes, rejected)
	}
}

func TestResetBindingsAtAppliesOnlyFinalPosition(t *testing.T) {
	test.NewApp()
	type row struct{ Name string }
	rows := []row{{"A"}, {"B"}, {"C"}, {"D"}}
	b := NewBindingSource()
	b.SetDataSource(&rows)
	list := NewListBox()
	list.SetDisplayMember("Name")
	list.SetDataSource(b)
	grid := NewDataGridView("Name")
	grid.SetDataSource(b)
	editor := NewTextBox()
	if err := b.Bind(editor, "Text", "Name"); err != nil {
		t.Fatal(err)
	}
	b.MoveLast()
	var indices, selected, positions []int
	list.SelectedIndexChanged.Handle(func(any, EventArgs) { indices = append(indices, list.SelectedIndex()) })
	grid.SelectionChanged.Handle(func(_ any, e GridCellEventArgs) { selected = append(selected, e.Row) })
	b.PositionChanged.Handle(func(any, EventArgs) { positions = append(positions, b.Position()) })
	rows = []row{{"D"}, {"B"}}
	b.ResetBindingsAt(0)
	if grid.Cell(0, 0) != "D" || editor.Text() != "D" || list.SelectedItem() != "D" {
		t.Fatal("the current record was not preserved")
	}
	b.ResetBindingsAt(42)
	b.ResetBindingsAt(1)
	b.ResetBindingsAt(-5)
	rows = nil
	b.ResetBindingsAt(9)
	want := []int{0, 1, 0, -1}
	if !slices.Equal(indices, want) || !slices.Equal(positions, want) || !slices.Equal(selected, want) {
		t.Fatalf("expected %v, got list %v, positions %v, grid %v", want, indices, positions, selected)
	}
}
