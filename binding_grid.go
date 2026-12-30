package goforms

import (
	"slices"

	"fyne.io/fyne/v2/widget"
)

// SetDataSource mirrors DataGridView.DataSource = bindingSource: one row per
// record, each column showing the field its DataPropertyName names - or,
// for a grid none of whose columns names one, the field with the column's
// title. Selecting a row moves the source's position, and an edited cell is
// written back into its record (and put back if the text does not convert).
func (g *DataGridView) SetDataSource(b *BindingSource) {
	if g.source == b {
		return
	}
	g.sourceLinks.disconnect()
	g.source = b
	if b == nil {
		g.relayout()
		return
	}
	g.sourceLinks = subscriptions{
		b.ListChanged.Subscribe(func(any, EventArgs) {
			// A grid-initiated append or delete already updates its own rows.
			if g.source == b && !g.adding {
				g.fillFrom(b)
			}
		}),
		b.ItemChanged.Subscribe(func(_ any, e BindingItemEventArgs) {
			if g.source == b && !g.adding {
				g.refreshRecord(b, e)
			}
		}),
		b.PositionChanged.Subscribe(func(any, EventArgs) {
			if g.source == b && !g.adding && b.Position() != g.selectedRow {
				g.followPosition(b)
			}
		}),
		g.SelectionChanged.Subscribe(func(_ any, e GridCellEventArgs) {
			// The row for new records is not a record until the first edit.
			if g.source == b && e.Row >= 0 && e.Row < b.Count() {
				b.SetPosition(e.Row)
			}
		}),
		g.CellValueChanged.Subscribe(func(_ any, e GridCellValueEventArgs) {
			// Keep explicitly fired events from custom editors working.
			// A native edit has already been validated before notification.
			if g.source == b && !g.isWriting(e.Row, e.Col) {
				g.writeEdit(b, e)
			}
		}),
	}
	g.fillFrom(b)
}

func (g *DataGridView) isWriting(row, col int) bool {
	return g.writingRow == row+1 && g.writingCol == col
}

// writeEdit commits a bound cell before any observer can read the value.
// A DataError handler may replace the source or change the current record.
func (g *DataGridView) writeEdit(b *BindingSource, e GridCellValueEventArgs) bool {
	member := g.memberOf(e.Col)
	if member == "" {
		return true
	}
	if err := b.SetField(e.Row, member, e.NewValue); err != nil {
		if g.source == b && e.Row >= 0 && e.Row < len(g.rows) && g.memberOf(e.Col) == member {
			g.setDisplayCell(e.Row, e.Col, b.Field(e.Row, member))
		}
		return false
	}
	return g.source == b
}

// DataSource mirrors DataGridView.DataSource.
func (g *DataGridView) DataSource() *BindingSource { return g.source }

// SetColumnDataPropertyName mirrors DataGridViewColumn.DataPropertyName: the
// field of a bound record this column shows.
func (g *DataGridView) SetColumnDataPropertyName(col int, name string) {
	if col < 0 || col >= len(g.columns) {
		return
	}
	g.columns[col].DataPropertyName = name
	if g.source != nil {
		g.fillFrom(g.source)
	}
}

// memberOf is the field a column shows from a bound record.
func (g *DataGridView) memberOf(col int) string {
	if col < 0 || col >= len(g.columns) {
		return ""
	}
	if g.hasNamedColumns() {
		return g.columns[col].DataPropertyName
	}
	return g.columns[col].Title
}

func (g *DataGridView) hasNamedColumns() bool {
	for _, c := range g.columns {
		if c.DataPropertyName != "" {
			return true
		}
	}
	return false
}

// Resolve the implicit title convention once for the whole grid.
func (g *DataGridView) members() []string {
	named := g.hasNamedColumns()
	members := make([]string, len(g.columns))
	for i, c := range g.columns {
		if named {
			members[i] = c.DataPropertyName
		} else {
			members[i] = c.Title
		}
	}
	return members
}

func (g *DataGridView) followPosition(b *BindingSource) {
	col := g.selectedCol
	if g.drawnCol(col) < 0 && len(g.shown) != 0 {
		col = g.shown[0]
	}
	g.syncSelection(b.Position(), col)
}

// fillFrom replaces the rows without desynchronizing Fyne's current cell.
func (g *DataGridView) fillFrom(b *BindingSource) {
	members := g.members()
	rows := make([][]string, b.Count())
	offset := 0
	for chunk := range slices.Chunk(rows, 256) {
		cols := len(members)
		cells := make([]string, len(chunk)*cols)
		for i := range chunk {
			row := cells[:cols:cols]
			cells = cells[cols:]
			chunk[i] = row
			if record, ok := b.record(offset + i); ok {
				for c, member := range members {
					if member != "" {
						row[c] = b.formatField(record, member)
					}
				}
			}
		}
		offset += len(chunk)
	}
	g.replaceBoundRows(rows, b)
	g.raiseRowsChanged()
}

// Lay out the new rows and restore selection together. Shape text once
// for the resulting view.
func (g *DataGridView) replaceBoundRows(rows [][]string, b *BindingSource) {
	g.table.sizing++
	defer g.table.finishSizing()
	// Fyne's Select ignores a repeated selection. On shrink, the old
	// offset may be past the end even when the row number hasn't changed.
	restore := len(rows) < len(g.rows) && g.selectedRow == b.Position()
	g.replaceRows(rows)
	g.followPosition(b)
	if restore && g.selectedRow >= 0 {
		g.w.ScrollTo(widget.TableCellID{Row: g.selectedRow, Col: g.drawnCol(g.selectedCol)})
	}
}

func (g *DataGridView) refreshRecord(b *BindingSource, e BindingItemEventArgs) {
	if e.Row < 0 || e.Row >= len(g.rows) {
		return
	}
	for i, member := range g.members() {
		if member == "" || (e.Member != "" && member != e.Member) {
			continue
		}
		// Preserve the spelling the user is still typing (e.g. 1. or 01)
		// when this is the editor that initiated the change.
		if g.isWriting(e.Row, i) {
			continue
		}
		g.setDisplayCell(e.Row, i, b.Field(e.Row, member))
	}
}
