package goforms

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/widget"
)

// gridTable routes input through the form, selection and active editor.
// Navigation and drawing stay with the native table.
type gridTable struct {
	widget.Table
	grid   *DataGridView
	sizing int
}

// SetRowHeight and SetColumnWidth each call Refresh, even if the remaining
// dimensions have yet to be set. Defer that paint until relayout has applied
// the full geometry. All other renderer methods stay with Fyne.
type gridRenderer struct {
	fyne.WidgetRenderer
	table *gridTable
}

func (t *gridTable) CreateRenderer() fyne.WidgetRenderer {
	return &gridRenderer{WidgetRenderer: t.Table.CreateRenderer(), table: t}
}

func (r *gridRenderer) Refresh() {
	if r.table.sizing == 0 {
		r.WidgetRenderer.Refresh()
	}
}

func (t *gridTable) finishSizing() {
	t.sizing--
	if t.sizing == 0 && t.grid.updateDepth == 0 {
		t.Table.Refresh()
	}
}

// Tapped makes the second click on a cell reach OnSelected. Fyne's Table
// ignores a tap on the cell already selected, and for a DataGridView that
// tap is the one that opens the cell's editor - without this a cell could
// only be edited from code. The selection is forgotten quietly first, so
// the tap selects afresh and OnSelected sees it unchanged; a tap that lands
// on no cell (a gap, the area below the last row) puts it back as it was.
func (t *gridTable) Tapped(e *fyne.PointEvent) {
	if !t.grid.acceptsInput() {
		return
	}
	g := t.grid
	if g.selectedRow < 0 {
		t.Table.Tapped(e)
		return
	}
	row, col, seq := g.selectedRow, g.selectedCol, g.selectSeq
	g.retapping = true
	t.Table.UnselectAll()
	g.retapping = false
	t.Table.Tapped(e)
	if g.selectSeq == seq {
		if drawn := g.drawnCol(col); drawn >= 0 {
			g.retapping = true
			t.Table.Select(widget.TableCellID{Row: row, Col: drawn})
			g.retapping = false
		}
	}
}

// ContextMenuSupported reports support on the table surface. An active cell
// editor still owns its native editing menu.
func (g *DataGridView) ContextMenuSupported() bool { return true }

// TappedSecondary handles a right click without changing the current row.
// The grid owns its table widget, so ordinary cell taps stay with Fyne.
func (t *gridTable) TappedSecondary(e *fyne.PointEvent) {
	g := t.grid
	if !g.acceptsInput() {
		return
	}
	g.MouseUp.Fire(g, MouseEventArgs{
		Button: MouseButtonRight, Clicks: 1, X: e.Position.X, Y: e.Position.Y,
	})
	if g.acceptsInput() {
		g.ctxMenu.showAt(t, e.AbsolutePosition)
	}
}

func (t *gridTable) FocusGained() { t.grid.focusGained(&t.Table) }
func (t *gridTable) FocusLost()   { t.grid.focusLost(&t.Table) }

// TypedRune types into the cell being edited. On a selected cell that is
// not being edited, a character starts the edit and replaces the cell's
// text, as typing over a cell does in a DataGridView.
func (t *gridTable) TypedRune(r rune) {
	if t.grid.dispatchRune(r) {
		return
	}
	g := t.grid
	if e := g.openEditor(); e != nil {
		e.TypedRune(r)
		return
	}
	if g.selectedRow < 0 || !g.cellEditable(g.selectedRow, g.selectedCol) {
		t.Table.TypedRune(r)
		return
	}
	g.BeginEdit(g.selectedRow, g.selectedCol)
	if e := g.openEditor(); e != nil {
		e.SetText(string(r))
		e.CursorColumn = len([]rune(e.Text))
		e.Refresh()
	}
}

// TypedKey edits in the open editor - Delete and the arrows move through
// its text, Escape and Enter close it - and otherwise is the table's, with
// Delete deleting the selected row when the grid allows it.
func (t *gridTable) TypedKey(e *fyne.KeyEvent) {
	if t.grid.dispatchKey(currentKeyArgs(e.Name, 0)) {
		return
	}
	g := t.grid
	if ed := g.openEditor(); ed != nil {
		switch e.Name {
		case fyne.KeyEscape, fyne.KeyReturn, fyne.KeyEnter:
			g.EndEdit()
		default:
			ed.TypedKey(e)
		}
		return
	}
	if e.Name == fyne.KeyF2 && g.selectedRow >= 0 {
		g.BeginEdit(g.selectedRow, g.selectedCol)
		return
	}
	if e.Name == fyne.KeyEscape {
		if f := g.FindForm(); f != nil && f.dialogKey(e.Name) {
			return
		}
	}
	if e.Name == fyne.KeyDelete && g.deleteSelectedRow() {
		return
	}
	t.Table.TypedKey(e)
}

// KeyDown and KeyUp implement desktop.Keyable for selection with Shift in
// the editor. The GoForms KeyDown event is emitted once, by TypedKey.
func (t *gridTable) KeyDown(e *fyne.KeyEvent) {
	if ed := t.grid.openEditor(); ed != nil && t.grid.acceptsInput() {
		ed.KeyDown(e)
	}
}

func (t *gridTable) KeyUp(e *fyne.KeyEvent) {
	if !t.grid.acceptsInput() {
		return
	}
	if ed := t.grid.openEditor(); ed != nil {
		ed.KeyUp(e)
	}
	t.grid.KeyUp.Fire(t.grid, currentKeyArgs(e.Name, 0))
}

// TypedShortcut hands copy, paste and select-all to the open editor.
func (t *gridTable) TypedShortcut(s fyne.Shortcut) {
	if !t.grid.acceptsInput() {
		return
	}
	if ed := t.grid.openEditor(); ed != nil {
		ed.TypedShortcut(s)
	}
}

// openEditor is the entry of the cell being edited, or nil.
func (g *DataGridView) openEditor() *widget.Entry {
	if g.editingRow < 0 || g.editor == nil || g.editorRow != g.editingRow || g.editorCol != g.editingCol {
		return nil
	}
	return g.editor
}

// Exclude disabled and non-tab-stop grids from keyboard traversal.
func (t *gridTable) Disabled() bool {
	return !t.grid.acceptsInput() || (!t.grid.tabStop && !t.grid.requestingFocus)
}

func (t *gridTable) Disable() {
	t.grid.editingRow, t.grid.editingCol = -1, -1
	t.Refresh()
}

func (t *gridTable) Enable() { t.Refresh() }
