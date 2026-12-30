package goforms

import (
	"fmt"
	"slices"

	"fyne.io/fyne/v2/widget"
)

// BeginUpdate batches row changes and layout work. Pair it with EndUpdate,
// normally using defer. RowCount and Cell reflect writes immediately.
func (g *DataGridView) BeginUpdate() { g.updateDepth++ }

// EndUpdate refreshes the table once after the outermost BeginUpdate.
// RowsChanged fires once if the row collection changed during the batch.
// Calling EndUpdate without BeginUpdate has no effect.
func (g *DataGridView) EndUpdate() {
	if g.updateDepth == 0 {
		return
	}
	g.updateDepth--
	if g.updateDepth != 0 {
		return
	}
	layout, rows := g.layoutPending, g.rowsPending
	g.layoutPending, g.rowsPending = false, false
	if layout {
		g.relayout()
	}
	if rows {
		g.raiseRowsChanged()
	}
}

func (g *DataGridView) raiseRowsChanged() {
	if g.updateDepth > 0 {
		g.rowsPending = true
		return
	}
	g.RowsChanged.Fire(g, EventArgs{})
}

// AddRows mirrors Rows.AddRange for an unbound grid. It copies the supplied
// rows and updates the display and RowsChanged subscribers once.
func (g *DataGridView) AddRows(rows ...[]string) {
	if g.source != nil || len(rows) == 0 {
		return
	}
	g.rows = appendRowCopies(g.rows, rows)
	g.refreshAll()
	g.raiseRowsChanged()
}

// appendRowCopies makes ListView and DataGridView own their input, with
// a capacity boundary around each row so a later append cannot touch a neighbour.
func appendRowCopies(dst, rows [][]string) [][]string {
	dst = slices.Grow(dst, len(rows))
	// Allocate in blocks so deleting most rows does not leave a single
	// surviving record holding every cell of a very large import.
	for chunk := range slices.Chunk(rows, 256) {
		count := 0
		for _, row := range chunk {
			count += len(row)
		}
		cells := make([]string, count)
		for _, row := range chunk {
			n := copy(cells, row)
			dst = append(dst, cells[:n:n])
			cells = cells[n:]
		}
	}
	return dst
}

// AddRow appends to an unbound grid. On a bound grid use BindingSource.AddNew.
func (g *DataGridView) AddRow(cells ...string) {
	if g.source != nil {
		return
	}
	g.rows = append(g.rows, append([]string(nil), cells...))
	g.refreshAll()
	g.raiseRowsChanged()
}

// InsertRow mirrors `Rows.Insert(index, cells)`; an out-of-range index
// appends, matching the forgiving behavior of AddRow. Bound rows belong
// to the source. Insert into its slice and call ResetBindings.
func (g *DataGridView) InsertRow(index int, cells ...string) {
	if g.source != nil {
		return
	}
	if index < 0 || index >= len(g.rows) {
		g.AddRow(cells...)
		return
	}
	g.rows = append(g.rows, nil)
	copy(g.rows[index+1:], g.rows[index:])
	g.rows[index] = append([]string(nil), cells...)
	if g.selectedRow >= index {
		g.syncSelection(g.selectedRow+1, g.selectedCol)
	}
	g.refreshAll()
	g.raiseRowsChanged()
}

// RemoveRow removes an unbound row. On a bound grid use BindingSource.RemoveAt.
func (g *DataGridView) RemoveRow(index int) {
	if g.source != nil || index < 0 || index >= len(g.rows) {
		return
	}
	copy(g.rows[index:], g.rows[index+1:])
	g.rows[len(g.rows)-1] = nil
	g.rows = g.rows[:len(g.rows)-1]
	if g.selectedRow == index {
		g.syncSelection(-1, -1)
	} else if g.selectedRow > index {
		g.syncSelection(g.selectedRow-1, g.selectedCol)
	}
	g.editingRow, g.editingCol = -1, -1
	g.refreshAll()
	g.raiseRowsChanged()
}

// Clear empties an unbound grid. While bound, clear the source instead.
func (g *DataGridView) Clear() {
	if g.source != nil {
		return
	}
	g.syncSelection(-1, -1)
	g.replaceRows(nil)
	g.raiseRowsChanged()
}

func (g *DataGridView) replaceRows(rows [][]string) {
	// An empty or remeasured grid may otherwise keep the old viewport
	// beyond the new end. A bound grid with fixed rows already has a
	// target to scroll to. Jumping to the top first recycles cells twice.
	followsRecord := g.source != nil && g.source.Position() >= 0 && len(g.shown) > 0 && g.rowMode == SizeFixed
	if len(rows) < len(g.rows) && !followsRecord {
		g.w.ScrollToTop()
	}
	g.rows = rows
	g.editingRow, g.editingCol = -1, -1
	g.refreshAll()
}

// RowCount mirrors DataGridView.RowCount.
func (g *DataGridView) RowCount() int { return len(g.rows) }

// ColumnCount mirrors DataGridView.ColumnCount.
func (g *DataGridView) ColumnCount() int { return len(g.columns) }

// Rows returns the backing cell data. The outer slice is a copy, so adding
// or removing rows through it won't affect the grid, but the inner []string
// rows are shared - write to them via SetCell to keep the view in sync.
func (g *DataGridView) Rows() [][]string {
	out := make([][]string, len(g.rows))
	copy(out, g.rows)
	return out
}

// Cell mirrors `dataGridView[col, row].Value` (note WinForms' column-first
// indexer; this takes row first, matching AddRow).
func (g *DataGridView) Cell(row, col int) string { return g.cellText(row, col) }

// SetCell writes a cell without raising CellValueChanged. Bound cells update
// the underlying field. Use TrySetCell to handle conversion errors directly.
func (g *DataGridView) SetCell(row, col int, value string) {
	_ = g.TrySetCell(row, col, value)
}

// TrySetCell updates a cell and returns an error on an invalid index or
// rejected conversion. A failed write does not change the displayed value.
func (g *DataGridView) TrySetCell(row, col int, value string) error {
	if row < 0 || row >= len(g.rows) || col < 0 || col >= len(g.columns) {
		return fmt.Errorf("cell (%d, %d) is outside the grid", row, col)
	}
	if g.source != nil {
		if member := g.memberOf(col); member != "" {
			return g.source.SetField(row, member, value)
		}
	}
	g.setDisplayCell(row, col, value)
	return nil
}

func (g *DataGridView) setDisplayCell(row, col int, value string) {
	if col < len(g.rows[row]) && g.rows[row][col] == value {
		return
	}
	g.setCellQuiet(row, col, value)
	g.refreshCell(row, col)
}

// Editing a fixed-size cell cannot change the bounds of its neighbours.
func (g *DataGridView) refreshCell(row, col int) {
	if g.updateDepth > 0 || g.rowMode == SizeToContent || g.columns[col].SizeMode == SizeToContent {
		g.relayout()
		return
	}
	if drawn := g.drawnCol(col); drawn >= 0 {
		g.w.RefreshItem(widget.TableCellID{Row: row, Col: drawn})
	}
}

// CellByName resolves a cell through GridColumn.Name rather than an index,
// which keeps handler code readable when columns get reordered.
func (g *DataGridView) CellByName(row int, columnName string) string {
	for i, c := range g.columns {
		if c.Name == columnName {
			return g.cellText(row, i)
		}
	}
	return ""
}
