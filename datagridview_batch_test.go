package goforms

import (
	"fmt"
	"slices"
	"strconv"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"
)

func visibleGrid(tb testing.TB) *DataGridView {
	tb.Helper()
	test.NewApp()
	g := NewDataGridView("ID", "Name", "Qty")
	g.SetBounds(0, 0, 480, 240)
	w := test.NewWindow(g.Object())
	tb.Cleanup(w.Close)
	w.SetPadded(false)
	w.Resize(fyne.NewSize(480, 240))
	return g
}

func TestGridNestedUpdatesOwnInputAndCoalesceEvents(t *testing.T) {
	g := visibleGrid(t)
	events := 0
	g.RowsChanged.Handle(func(any, EventArgs) { events++ })
	g.BeginUpdate()
	g.BeginUpdate()
	row := []string{"1", "One", "1"}
	g.AddRows(row, row)
	row[1] = "Two"
	g.SetCell(0, 1, "Changed")
	g.AddRow(row...)
	g.InsertRow(0, row...)
	row[1] = "Overwritten"
	g.EndUpdate()
	if events != 0 || g.RowCount() != 4 || g.Cell(1, 1) != "Changed" || g.Cell(2, 1) != "One" ||
		g.Cell(0, 1) != "Two" || g.Cell(3, 1) != "Two" {
		t.Fatalf("batch fired early or aliased input, events %d, rows %v", events, g.Rows())
	}
	g.EndUpdate()
	g.EndUpdate()
	g.AddRows()
	if events != 1 || g.layoutPending || g.rowsPending {
		t.Fatalf("batch did not flush exactly once, got %d events", events)
	}
}

// Check how much work reaches Fyne, independently of processor speed.
// Setting the height of every row used to repaint the viewport 1,000 times.
func TestGridBatchWorkBoundedByVisibleCells(t *testing.T) {
	g := visibleGrid(t)
	updates := make(map[widget.TableCellID]int)
	update := g.w.UpdateCell
	g.w.UpdateCell = func(id widget.TableCellID, obj fyne.CanvasObject) {
		updates[id]++
		update(id, obj)
	}
	g.AddRows(gridSampleRows(1000)...)
	if len(updates) == 0 || len(updates) > 60 {
		t.Fatalf("a 480x240 viewport refreshed %d distinct cells", len(updates))
	}
	for id, n := range updates {
		if n > 6 {
			t.Fatalf("%v updated %d times for one batch", id, n)
		}
	}
	clear(updates)
	g.SetCell(0, 1, "New")
	id := widget.TableCellID{Row: 0, Col: 1}
	if len(updates) != 1 || updates[id] != 1 {
		t.Fatalf("fixed edit did extra work %v", updates)
	}
	clear(updates)
	g.SetCell(0, 1, "New")
	g.SetCell(999, 1, "Offscreen")
	if len(updates) != 0 {
		t.Fatalf("offscreen or unchanged cell repainted %v", updates)
	}
	g.SetColumnHidden(0, true)
	clear(updates)
	g.SetCell(0, 1, "Visible")
	if updates[widget.TableCellID{Row: 0, Col: 0}] != 1 {
		t.Fatal("fixed edit used model instead of visible column")
	}
	clear(updates)
	g.SetCell(0, 0, "hidden")
	if len(updates) != 0 {
		t.Fatal("hidden cell triggered a repaint")
	}
}

func TestGridSwitchesRowModeAndClearsSelection(t *testing.T) {
	g := visibleGrid(t)
	g.AddRows(gridSampleRows(25)...)
	g.SetAllowUserToAddRows(true)
	g.SetRowHeight(29)
	g.SetCell(0, 1, "one\ntwo\nthree")
	g.SetAutoSizeRowsMode(SizeToContent)
	g.SetScrollBars(ScrollBarsHorizontal)
	auto := g.autoHeight
	g.SetRowHeight(29)
	if g.autoHeight >= auto || g.sizedRows != 26 || g.sizedHeight != 29 {
		t.Fatalf("fixed heights lost after autosize: %v vs %v", g.autoHeight, auto)
	}
	g.SetScrollBars(ScrollBarsBoth)
	g.SelectCell(3, 1)
	g.SetColumnHidden(0, true)
	if g.SelectedColumn() != 1 {
		t.Fatal("hidden neighbour dropped selection")
	}
	g.InsertRow(0, "0")
	if g.SelectedRow() != 4 {
		t.Fatal("insert did not keep the same record")
	}
	g.RemoveRow(1)
	if g.SelectedRow() != 3 {
		t.Fatal("remove did not keep the same record")
	}
	g.ScrollToBottom()
	g.Clear()
	if g.SelectedRow() != -1 || g.SelectedColumn() != -1 || g.RowCount() != 0 {
		t.Fatal("stale selection after Clear")
	}
	g.AddRow("0", "Refill")
	g.SelectCell(0, 1)
	if g.SelectedRow() != 0 || g.SelectedColumn() != 1 {
		t.Fatal("cannot re-select after Clear")
	}
}

func gridSampleRows(n int) [][]string {
	rows := make([][]string, n)
	for i := range rows {
		rows[i] = []string{strconv.Itoa(i), fmt.Sprintf("Order %06d", i), strconv.Itoa(i % 100)}
	}
	return rows
}

func BenchmarkGrid(b *testing.B) {
	for _, n := range []int{100, 1000, 10000} {
		rows := gridSampleRows(n)
		b.Run(fmt.Sprintf("AddRows/%d", n), func(b *testing.B) {
			g := visibleGrid(b)
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				g.BeginUpdate()
				g.Clear()
				g.AddRows(rows...)
				g.EndUpdate()
			}
		})
		b.Run(fmt.Sprintf("ResetBindings/%d", n), func(b *testing.B) {
			g := visibleGrid(b)
			type record struct{ ID, Name, Qty string }
			data := make([]record, n)
			for i, row := range rows {
				data[i] = record{row[0], row[1], row[2]}
			}
			source := NewBindingSource()
			source.SetDataSource(data)
			g.SetDataSource(source)
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				source.ResetBindings()
			}
		})
		b.Run(fmt.Sprintf("SetCell/%d", n), func(b *testing.B) {
			g := visibleGrid(b)
			g.AddRows(rows...)
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				g.SetCell(1, 1, rows[i%2][1])
			}
		})
	}
}

func BenchmarkGridScroll(b *testing.B) {
	for _, h := range []float32{30, 42} {
		for _, n := range []int{1000, 100000} {
			b.Run(fmt.Sprintf("rows%d/h%.0f", n, h), func(b *testing.B) {
				g := visibleGrid(b)
				g.SetRowHeight(h)
				g.AddRows(gridSampleRows(n)...)
				b.ReportAllocs()
				b.ResetTimer()
				for i := 0; i < b.N; i++ {
					g.ScrollToBottom()
					g.ScrollToTop()
				}
			})
		}
	}
}

func TestGridFrozenCountsTrackAvailableRowsAndColumns(t *testing.T) {
	g := visibleGrid(t)
	g.SetFrozenRows(2)
	g.SetFrozenColumns(10)
	if g.w.StickyRowCount != 0 || g.w.StickyColumnCount != 3 {
		t.Fatal("invalid frozen area on empty grid")
	}
	g.AddRows(gridSampleRows(6)...)
	g.SetColumnHidden(2, true)
	if g.w.StickyRowCount != 2 || g.w.StickyColumnCount != 2 {
		t.Fatal("frozen area did not follow row or column changes")
	}
	g.Clear()
	if g.w.StickyRowCount != 0 {
		t.Fatal("Clear left frozen rows")
	}
	g.SetFrozenColumns(-42)
	g.SetFrozenRows(-8)
	g.AddRow("one")
	if g.w.StickyRowCount != 0 || g.w.StickyColumnCount != 0 {
		t.Fatal("negative frozen count")
	}
	g.SelectCell(0, 0)
	g.SelectCell(-1, 1)
	g.SelectCell(10, 0)
	g.ScrollToRow(-2)
	g.ScrollToRow(50)
	if g.SelectedRow() != 0 || g.SelectedColumn() != 0 {
		t.Fatal("invalid selection changed the grid")
	}
}

func TestGridTemplatesAndUniformRows(t *testing.T) {
	g := visibleGrid(t)
	g.SetRowHeight(48)
	g.AddRows(gridSampleRows(5000)...)
	if g.explicitHeights {
		t.Fatal("unexpected per-row sizing for uniform rows")
	}
	template := g.w.CreateCell().(*gridCell)
	if template.MinSize().Height != 48 || template.stack != nil {
		t.Fatal("a size query allocated an editor or used the wrong height")
	}
	g.SetRowHeight(55)
	if h := g.w.CreateCell().MinSize().Height; h != 55 {
		t.Fatalf("template height was not updated: %v", h)
	}
	g.ScrollToBottom()
	g.ScrollToTop()
	g.SetAutoSizeRowsMode(SizeToContent)
	g.SetRowHeight(48)
	if !g.explicitHeights || g.sizedRows != g.RowCount() {
		t.Fatal("did not reset the explicit heights after auto-sizing")
	}
}

func TestGridRowsOwnTheirCapacity(t *testing.T) {
	g := visibleGrid(t)
	g.AddRows([]string{"A"}, []string{"B", "C", "D"}, nil, []string{"E"})
	g.SetCell(0, 2, "X")
	g.SetCell(2, 1, "Y")
	if g.Cell(1, 0) != "B" || g.Cell(1, 1) != "C" || g.Cell(3, 0) != "E" {
		t.Fatalf("extending a short row overwrote a neighbour: %v", g.Rows())
	}
}

func TestGridSelectionNotifiesOnlyFinalCell(t *testing.T) {
	g := visibleGrid(t)
	g.AddRows(gridSampleRows(4)...)
	var selected []GridCellEventArgs
	g.SelectionChanged.Handle(func(_ any, e GridCellEventArgs) {
		selected = append(selected, e)
	})
	g.SelectCell(1, 0)
	g.SelectCell(2, 1)
	g.SelectCell(2, 1)
	g.SelectCell(2, 2)
	g.ClearSelection()
	g.ClearSelection()
	want := []GridCellEventArgs{{Row: 1, Col: 0}, {Row: 2, Col: 1}, {Row: 2, Col: 2}, {Row: -1, Col: -1}}
	if !slices.Equal(selected, want) {
		t.Errorf("selection %v, want %v", selected, want)
	}
}

func TestGridBoundSelectionInViewport(t *testing.T) {
	g := visibleGrid(t)
	type item struct{ ID, Name, Qty string }
	full := make([]item, 1000)
	for i, row := range gridSampleRows(len(full)) {
		full[i] = item{row[0], row[1], row[2]}
	}
	view := full[:4]
	b := NewBindingSource()
	b.SetDataSource(&view)
	g.SetDataSource(b)

	// Look only at cells painted during the final refresh. Updating the
	// model and the selection alone can leave a stale or scrolled view.
	var painted []int
	update := g.w.UpdateCell
	g.w.UpdateCell = func(id widget.TableCellID, obj fyne.CanvasObject) {
		update(id, obj)
		if g.table.sizing == 0 && id.Col == 1 {
			if got := obj.(*gridCell).label.AccessibilityLabel(); got != view[id.Row].Name {
				t.Errorf("painted row %d = %q, want %q", id.Row, got, view[id.Row].Name)
			}
			painted = append(painted, id.Row)
		}
	}
	for _, next := range []struct{ size, position int }{{1000, 999}, {1000, 40}, {100, 40}, {5, 1}} {
		painted = painted[:0]
		view = full[:next.size]
		b.ResetBindingsAt(next.position)
		if !slices.Contains(painted, next.position) {
			t.Errorf("with %d rows, selected %d outside visible rows %v", next.size, next.position, painted)
		}
	}
}
