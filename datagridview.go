package goforms

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/widget"
)

// SizeMode mirrors DataGridViewAutoSizeColumnMode / AutoSizeRowsMode: how a
// column's width (or a row's height) is decided on every relayout.
type SizeMode int

const (
	// SizeFixed keeps the explicit width/height the developer set. This is
	// the WinForms "None" mode and the default.
	SizeFixed SizeMode = iota
	// SizeToContent measures every cell in the column/row and uses the
	// largest, mirroring AutoSizeMode.AllCells. Clamped to Min/Max when set.
	SizeToContent
	// SizeFill shares the viewport space left over by the Fixed and
	// ToContent columns, split in proportion to FillWeight - the WinForms
	// "Fill" mode. Columns only; a row with SizeFill behaves as SizeFixed.
	SizeFill
)

// ScrollBars mirrors System.Windows.Forms.ScrollBars, choosing which axes
// the grid may scroll on.
//
// Both axes are honored, but by different mechanisms, because Fyne's
// widget.Table always owns its own scroll container and offers no way to
// switch a scrollbar off:
//
//   - Horizontal off: columns are *fitted* into the viewport width (Fill
//     columns absorb the slack; if there are none and the total still
//     overflows, every column is scaled down proportionally, honoring
//     MinWidth). Content therefore never exceeds the viewport and Fyne's
//     horizontal scrollbar never appears.
//   - Vertical off: the grid grows its own Height to fit every row, so
//     again nothing overflows. This makes the control taller than the
//     Height passed to SetBounds - which is exactly the point of turning
//     vertical scrolling off, and mirrors DataGridView.AutoSize.
//
// With an axis enabled, natural sizes are kept and Fyne scrolls as needed.
type ScrollBars int

const (
	// ScrollBarsNone fits content on both axes (see ScrollBars).
	ScrollBarsNone ScrollBars = iota
	// ScrollBarsHorizontal allows horizontal scrolling only; the grid grows
	// vertically to fit all rows.
	ScrollBarsHorizontal
	// ScrollBarsVertical allows vertical scrolling only; columns are fitted
	// to the viewport width.
	ScrollBarsVertical
	// ScrollBarsBoth allows scrolling on both axes. This is the default and
	// mirrors DataGridView's own default.
	ScrollBarsBoth
)

func (s ScrollBars) horizontal() bool {
	return s == ScrollBarsHorizontal || s == ScrollBarsBoth
}

func (s ScrollBars) vertical() bool {
	return s == ScrollBarsVertical || s == ScrollBarsBoth
}

// GridColumnKind mirrors the DataGridViewColumn subclasses: what a cell in
// this column *is*, as opposed to what it says.
type GridColumnKind int

const (
	// GridColumnText is an ordinary text cell, editable unless the column or
	// the grid is read-only. This is the default and the zero value.
	GridColumnText GridColumnKind = iota
	// GridColumnButton mirrors DataGridViewButtonColumn: every cell is a
	// button. Clicking one fires CellButtonClick with that cell's row and
	// column; the cell's value is the caption unless ButtonText overrides it.
	// This is the column for the per-row actions a grid usually needs - edit,
	// assign, run.
	GridColumnButton
	// GridColumnCheckBox mirrors DataGridViewCheckBoxColumn: the cell value
	// is "true" or "false" and is drawn as a tick the user can toggle.
	// Toggling fires CellValueChanged like any other edit.
	GridColumnCheckBox
)

// GridColumn mirrors DataGridViewColumn: one column's identity, header
// caption and sizing policy.
type GridColumn struct {
	// Name mirrors DataGridViewColumn.Name, the programmatic key used by
	// CellByName; it never appears on screen.
	Name string
	// Title mirrors HeaderText, the caption drawn in the header row.
	Title string
	// Width is the column's width under SizeFixed, and the starting point
	// for the proportional shrink when content must be fitted.
	Width float32
	// MinWidth/MaxWidth clamp the result of SizeToContent and SizeFill, and
	// MinWidth is the floor honored by the proportional shrink. MaxWidth of
	// 0 means unbounded.
	MinWidth, MaxWidth float32
	// SizeMode selects how Width is derived on relayout.
	SizeMode SizeMode
	// FillWeight mirrors DataGridViewColumn.FillWeight: the share of the
	// leftover space this column takes among all SizeFill columns. Values
	// <= 0 are treated as 1.
	FillWeight float32
	// ReadOnly mirrors DataGridViewColumn.ReadOnly - cells in this column
	// never enter edit mode even when the grid itself is editable.
	ReadOnly bool
	// Align mirrors DefaultCellStyle.Alignment for this column's cells.
	Align TextAlign
	// Kind selects what the cells are: text, a button, a checkbox.
	Kind GridColumnKind
	// ButtonText is the caption on every button of a GridColumnButton column.
	// Empty means each cell's own value is its caption, which is what makes a
	// per-row label ("Approve" / "Revoke") possible.
	ButtonText string
	// Hidden mirrors DataGridViewColumn.Visible == false: the column keeps
	// its data - CellByName and Cell still read it, AddRow still fills it -
	// but it is not drawn and takes no width. This is how a row carries the
	// id it was loaded by without showing it.
	//
	// It is spelled negatively so that the zero value of GridColumn is a
	// visible column; a `Visible bool` would make every hand-built column
	// disappear by default.
	Hidden bool
	// DataPropertyName mirrors DataGridViewColumn.DataPropertyName: the field
	// of a record this column shows once the grid is bound to a
	// BindingSource (see binding.go).
	DataPropertyName string
}

// GridCellEventArgs mirrors DataGridViewCellEventArgs: which cell an event
// is about. Row/Col are -1 when no cell applies (e.g. selection cleared).
type GridCellEventArgs struct {
	EventArgs
	Row, Col int
}

// GridCellValueEventArgs extends GridCellEventArgs with the text on either
// side of an edit, mirroring the value inspection handlers do inside
// CellValueChanged.
type GridCellValueEventArgs struct {
	GridCellEventArgs
	OldValue string
	NewValue string
}

// DataGridView mirrors System.Windows.Forms.DataGridView: a scrollable,
// optionally editable grid of string cells with a header row, per-column
// sizing policies and per-axis scrolling.
//
// It is the tabular counterpart to ListView: ListView is a read-only report
// list, DataGridView is an editable spreadsheet-like grid.
type DataGridView struct {
	ControlBase
	w     *widget.Table
	table *gridTable // w's outer widget, which takes the keys

	// source is the BindingSource the rows come from, if any.
	source                 *BindingSource
	sourceLinks            subscriptions
	writingRow, writingCol int // one-based row, zero when not writing

	columns []*GridColumn
	rows    [][]string

	// shown maps a drawn column position to its index in columns. Hidden
	// columns are absent from it, which is the whole of how hiding works:
	// the table is told there are fewer columns, and every index crossing
	// that boundary is translated. Everything public - Cell, SelectCell,
	// event args - speaks in *columns* indices, so hiding a column never
	// renumbers the data.
	shown []int

	scrollBars             ScrollBars
	frozenRows, frozenCols int
	rowMode                SizeMode
	rowHeight              float32

	readOnly    bool
	showHeader  bool
	gridLines   bool
	selectedRow int
	selectedCol int
	editingRow  int // -1 when no cell is in edit mode
	editingCol  int
	autoHeight  float32 // height the grid grew to when vertical scrolling is off; 0 = not grown
	// Fyne stores explicit heights. A fixed-height append only needs new rows.
	sizedRows       int
	sizedHeight     float32
	explicitHeights bool

	updateDepth   int
	layoutPending bool
	rowsPending   bool

	// selectSeq counts the table's OnSelected calls, so a tap can tell
	// whether it selected anything; retapping is set while a tap forgets
	// and re-makes the selection (see gridTable.Tapped).
	selectSeq int
	retapping bool
	syncing   bool
	// editor is the entry of the cell being edited, as last drawn. Keys
	// reach the table rather than the entry when the control's overlay
	// holds the focus, and the table hands them on (see gridTable).
	editor               *widget.Entry
	editorRow, editorCol int

	// CellClick mirrors DataGridView.CellClick.
	CellClick Event[GridCellEventArgs]
	// SelectionChanged mirrors DataGridView.SelectionChanged.
	SelectionChanged Event[GridCellEventArgs]
	// CellValueChanged mirrors DataGridView.CellValueChanged; it fires once
	// per accepted edit, never for programmatic SetCell calls.
	CellValueChanged Event[GridCellValueEventArgs]
	// RowsChanged reports structural changes to the rows. A batch between
	// BeginUpdate and EndUpdate emits one event at the outermost EndUpdate.
	RowsChanged Event[EventArgs]
	// CellButtonClick mirrors DataGridView.CellContentClick for a button
	// column: it fires when one of that column's buttons is pressed, with the
	// row and column the button belongs to.
	CellButtonClick Event[GridCellEventArgs]
	// UserAddedRow mirrors DataGridView.UserAddedRow: typing into the row for
	// new records made it a row (see SetAllowUserToAddRows).
	UserAddedRow Event[GridRowEventArgs]
	// UserDeletingRow mirrors DataGridView.UserDeletingRow: the user pressed
	// Delete on a row; set Cancel to keep it.
	UserDeletingRow Event[*GridRowCancelEventArgs]
	// UserDeletedRow mirrors DataGridView.UserDeletedRow.
	UserDeletedRow Event[GridRowEventArgs]

	allowAdd    bool
	allowDelete bool
	// adding is set while a new record is being added to the BindingSource,
	// so the grid does not rebuild its rows from under the cell being typed.
	adding bool
}

// GridRowEventArgs mirrors DataGridViewRowEventArgs: which row.
type GridRowEventArgs struct {
	EventArgs
	Row int
}

// GridRowCancelEventArgs mirrors DataGridViewRowCancelEventArgs: a row about
// to go, and the chance to keep it.
type GridRowCancelEventArgs struct {
	Row    int
	Cancel bool
}

// NewDataGridView mirrors `new DataGridView()` with the given columns. Pass
// titles only; use Column(i) to refine width and sizing afterwards, or
// NewDataGridViewColumns for full control up front.
func NewDataGridView(titles ...string) *DataGridView {
	cols := make([]*GridColumn, len(titles))
	for i, t := range titles {
		cols[i] = &GridColumn{Name: t, Title: t, Width: 100, MinWidth: 40, FillWeight: 1}
	}
	return NewDataGridViewColumns(cols)
}

// NewDataGridViewColumns builds a grid from fully specified columns.
func NewDataGridViewColumns(columns []*GridColumn) *DataGridView {
	g := &DataGridView{
		columns:     append([]*GridColumn(nil), columns...),
		scrollBars:  ScrollBarsBoth,
		rowMode:     SizeFixed,
		rowHeight:   30,
		showHeader:  true,
		gridLines:   true,
		selectedRow: -1,
		selectedCol: -1,
		editingRow:  -1,
		editingCol:  -1,
	}
	for i, c := range g.columns {
		if c == nil {
			c = &GridColumn{}
			g.columns[i] = c
		}
		if c.FillWeight <= 0 {
			c.FillWeight = 1
		}
		if c.Width <= 0 {
			c.Width = 100
		}
	}

	g.rebuildShown()

	// The table is the grid's own subtype of widget.Table, which is how it
	// gets the Delete key (see gridTable).
	t := &gridTable{grid: g}
	t.Length = func() (int, int) { return g.drawnRows(), len(g.shown) }
	t.CreateCell = func() fyne.CanvasObject {
		return newGridTemplate(g.rowHeight)
	}
	t.UpdateCell = func(id widget.TableCellID, obj fyne.CanvasObject) {
		// Scrolling can refresh recycled cells even inside a deferred
		// renderer refresh. Paint only the final viewport.
		if t.sizing == 0 {
			g.updateCell(id, obj)
		}
	}
	t.ExtendBaseWidget(t)
	g.table = t
	w := &t.Table
	w.ShowHeaderRow = true
	w.CreateHeader = func() fyne.CanvasObject {
		l := widget.NewLabel("")
		l.TextStyle = fyne.TextStyle{Bold: true}
		return l
	}
	w.UpdateHeader = func(id widget.TableCellID, obj fyne.CanvasObject) {
		lbl := obj.(*widget.Label)
		col := g.modelCol(id.Col)
		if c := g.Column(col); c != nil {
			setGridLabel(lbl, c.Title, c.Align.toFyne())
		} else {
			setGridLabel(lbl, "", fyne.TextAlignLeading)
		}
	}
	w.OnSelected = func(id widget.TableCellID) {
		if g.syncing {
			return
		}
		g.selectSeq++
		col := g.modelCol(id.Col)
		changed := g.selectedRow != id.Row || g.selectedCol != col
		g.selectedRow, g.selectedCol = id.Row, col
		if g.retapping && !changed {
			// Putting back the selection a tap on no cell took away.
			return
		}

		// Mirror DataGridView's click-to-select, click-again-to-edit: the
		// first tap only selects, a second tap on the already-selected cell
		// opens the editor. Fyne's Table has no DoubleTapped of its own, so
		// this is the closest faithful gesture available.
		if !changed && g.cellEditable(id.Row, col) {
			g.editingRow, g.editingCol = id.Row, col
		} else {
			g.editingRow, g.editingCol = -1, -1
		}

		g.CellClick.Fire(g, GridCellEventArgs{Row: id.Row, Col: col})
		if changed {
			g.SelectionChanged.Fire(g, GridCellEventArgs{Row: id.Row, Col: col})
		}
		g.w.Refresh()
	}
	// A move between cells also calls Fyne's OnUnselected. Only an
	// explicit ClearSelection should publish an empty selection.
	g.w = w
	g.initBaseComposite(t, 400, 200)
	g.relayout()
	return g
}

// drawnRows is how many rows the table shows: the grid's, and the row for
// new records below them when there is one.
func (g *DataGridView) drawnRows() int {
	if g.newRowShown() {
		return len(g.rows) + 1
	}
	return len(g.rows)
}

// newRowShown reports whether the row for new records is drawn: the grid
// allows it, it can be edited, and - for a bound grid - its BindingSource can
// add records (it holds a pointer to its slice).
func (g *DataGridView) newRowShown() bool {
	return g.allowAdd && !g.readOnly && (g.source == nil || g.source.AllowNew())
}

// isNewRow reports whether row is the row for new records.
func (g *DataGridView) isNewRow(row int) bool {
	return g.newRowShown() && row == len(g.rows)
}

// SetAllowUserToAddRows mirrors DataGridView.AllowUserToAddRows: an empty
// row below the others, which becomes a row - a new record, on a bound
// grid - as soon as something is typed into it. Off by default, unlike
// WinForms, so grids built before it existed do not grow a row.
func (g *DataGridView) SetAllowUserToAddRows(on bool) {
	g.allowAdd = on
	g.relayout()
}

// AllowUserToAddRows mirrors DataGridView.AllowUserToAddRows.
func (g *DataGridView) AllowUserToAddRows() bool { return g.allowAdd }

// SetAllowUserToDeleteRows mirrors DataGridView.AllowUserToDeleteRows: the
// Delete key deletes the selected row (raising UserDeletingRow first, which
// can keep it). Off by default.
func (g *DataGridView) SetAllowUserToDeleteRows(on bool) { g.allowDelete = on }

// AllowUserToDeleteRows mirrors DataGridView.AllowUserToDeleteRows.
func (g *DataGridView) AllowUserToDeleteRows() bool { return g.allowDelete }

// addNewRow turns the row for new records into a row, adding a record to the
// BindingSource first when the grid is bound. It reports whether it could.
func (g *DataGridView) addNewRow() bool {
	if g.source != nil {
		g.adding = true
		_, err := g.source.AddNew()
		g.adding = false
		if err != nil {
			return false
		}
	}
	cells := make([]string, len(g.columns))
	if g.source != nil {
		// The new record's zero values, in the columns not being typed into.
		i := g.source.Count() - 1
		for c := range g.columns {
			if m := g.memberOf(c); m != "" {
				cells[c] = g.source.Field(i, m)
			}
		}
	}
	g.rows = append(g.rows, cells)
	row := len(g.rows) - 1
	g.UserAddedRow.Fire(g, GridRowEventArgs{Row: row})
	g.raiseRowsChanged()
	return true
}

// deleteSelectedRow is what Delete does: it reports whether it handled the
// key, so the table's own key handling is left alone otherwise.
func (g *DataGridView) deleteSelectedRow() bool {
	row := g.selectedRow
	if !g.allowDelete || g.readOnly || g.editingRow >= 0 || row < 0 || row >= len(g.rows) {
		return false
	}
	args := &GridRowCancelEventArgs{Row: row}
	g.UserDeletingRow.Fire(g, args)
	if args.Cancel || row >= len(g.rows) {
		return true
	}
	if g.source != nil {
		g.adding = true
		err := g.source.RemoveAt(row)
		g.adding = false
		if err != nil {
			return true
		}
	}
	copy(g.rows[row:], g.rows[row+1:])
	g.rows[len(g.rows)-1] = nil
	g.rows = g.rows[:len(g.rows)-1]
	g.editingRow, g.editingCol = -1, -1
	g.refreshAll()
	if g.source != nil {
		g.followPosition(g.source)
	} else {
		g.syncSelection(-1, -1)
	}
	g.UserDeletedRow.Fire(g, GridRowEventArgs{Row: row})
	g.raiseRowsChanged()
	return true
}

// SetColumnReadOnly mirrors DataGridViewColumn.ReadOnly.
func (g *DataGridView) SetColumnReadOnly(col int, on bool) {
	if c := g.Column(col); c != nil {
		c.ReadOnly = on
		if on && g.editingCol == col {
			g.editingRow, g.editingCol = -1, -1
		}
		g.w.Refresh()
	}
}

// SetColumnAlign mirrors DataGridViewColumn.DefaultCellStyle.Alignment:
// where the column's text sits, header included.
func (g *DataGridView) SetColumnAlign(col int, a TextAlign) {
	if c := g.Column(col); c != nil {
		c.Align = a
		g.w.Refresh()
	}
}

// --- hidden columns -----------------------------------------------------

// rebuildShown recomputes the drawn-position -> column-index mapping. It must
// run after anything that adds, removes or hides a column, and before the
// table is asked how many columns it has.
func (g *DataGridView) rebuildShown() {
	g.shown = g.shown[:0]
	for i, c := range g.columns {
		if !c.Hidden {
			g.shown = append(g.shown, i)
		}
	}
}

// modelCol translates a drawn position into a column index, or -1 when there
// is nothing there. Every callback Fyne hands us speaks in drawn positions
// and every value we hand back out speaks in column indices.
func (g *DataGridView) modelCol(drawn int) int {
	if drawn < 0 || drawn >= len(g.shown) {
		return -1
	}
	return g.shown[drawn]
}

// drawnCol is modelCol backwards: where a column is drawn, or -1 if it is
// hidden. Used by the calls that take a column index from the developer and
// have to point Fyne at a cell.
func (g *DataGridView) drawnCol(col int) int {
	for drawn, model := range g.shown {
		if model == col {
			return drawn
		}
	}
	return -1
}

// --- selection and editing ----------------------------------------------

// SelectedRow mirrors CurrentCell.RowIndex (-1 when nothing is selected).
func (g *DataGridView) SelectedRow() int { return g.selectedRow }

// SelectedColumn mirrors CurrentCell.ColumnIndex (-1 when nothing is selected).
func (g *DataGridView) SelectedColumn() int { return g.selectedCol }

// SelectCell mirrors setting CurrentCell. A hidden column cannot be selected,
// because there is nothing on screen to put the selection on.
func (g *DataGridView) SelectCell(row, col int) {
	if row < 0 || row >= g.drawnRows() {
		return
	}
	drawn := g.drawnCol(col)
	if drawn < 0 {
		return
	}
	g.w.Select(widget.TableCellID{Row: row, Col: drawn})
}

// syncSelection updates the model and the widget as one operation. Unlike
// a tap it cannot start an edit or raise CellClick. Re-selecting a cell in
// Fyne is a no-op, so never rely on OnSelected to repair a reset.
func (g *DataGridView) syncSelection(row, col int) {
	drawn := g.drawnCol(col)
	if row < 0 || row >= g.drawnRows() || drawn < 0 {
		row, col = -1, -1
	}
	changed := row != g.selectedRow || col != g.selectedCol
	if changed {
		g.editingRow, g.editingCol = -1, -1
	}
	g.selectedRow, g.selectedCol = row, col
	g.syncing = true
	if row < 0 {
		g.w.UnselectAll()
	} else {
		g.w.Select(widget.TableCellID{Row: row, Col: drawn})
	}
	g.syncing = false
	if changed {
		g.SelectionChanged.Fire(g, GridCellEventArgs{Row: row, Col: col})
	}
}

// ClearSelection mirrors DataGridView.ClearSelection().
func (g *DataGridView) ClearSelection() {
	if g.selectedRow >= 0 {
		g.syncSelection(-1, -1)
		g.w.Refresh()
	}
}

// BeginEdit mirrors DataGridView.BeginEdit(), opening the cell's editor
// without waiting for the second click. It is a no-op on a read-only cell.
func (g *DataGridView) BeginEdit(row, col int) {
	if !g.cellEditable(row, col) {
		return
	}
	drawn := g.drawnCol(col)
	if drawn < 0 {
		return // a hidden column has no editor to open
	}
	g.syncSelection(row, col)
	if g.selectedRow != row || g.selectedCol != col || !g.cellEditable(row, col) {
		return
	}
	g.editingRow, g.editingCol = row, col
	g.w.Refresh()
}

// EndEdit mirrors DataGridView.EndEdit(), closing any open cell editor. The
// value typed so far is already committed (edits apply as you type).
func (g *DataGridView) EndEdit() {
	g.editingRow, g.editingCol = -1, -1
	g.w.Refresh()
}

// ReadOnly mirrors DataGridView.ReadOnly.
func (g *DataGridView) ReadOnly() bool { return g.readOnly }

// SetReadOnly mirrors DataGridView.ReadOnly = value. Turning it on closes
// any editor that is currently open.
func (g *DataGridView) SetReadOnly(v bool) {
	if g.readOnly == v {
		return
	}
	g.readOnly = v
	if v {
		g.editingRow, g.editingCol = -1, -1
	}
	g.relayout()
}

// --- columns ------------------------------------------------------------

// Column returns the column definition for in-place tweaking; call
// Relayout afterwards (or any Set* that already does) to apply size changes.
// Returns nil for an out-of-range index.
func (g *DataGridView) Column(i int) *GridColumn {
	if i < 0 || i >= len(g.columns) {
		return nil
	}
	return g.columns[i]
}

// Columns returns a snapshot of the column definitions.
func (g *DataGridView) Columns() []*GridColumn {
	out := make([]*GridColumn, len(g.columns))
	copy(out, g.columns)
	return out
}

// AddColumn mirrors `Columns.Add(name, headerText)`.
func (g *DataGridView) AddColumn(col *GridColumn) {
	if col == nil {
		return
	}
	if col.FillWeight <= 0 {
		col.FillWeight = 1
	}
	if col.Width <= 0 {
		col.Width = 100
	}
	g.columns = append(g.columns, col)
	if g.source != nil {
		// The first explicit DataPropertyName changes how every column
		// maps to its field, so refresh the complete record projection.
		g.fillFrom(g.source)
		return
	}
	g.refreshAll()
}

// SetColumnKind mirrors replacing a column with a DataGridViewButtonColumn or
// DataGridViewCheckBoxColumn: it changes what the cells are, not what they
// hold. See GridColumnKind.
func (g *DataGridView) SetColumnKind(col int, kind GridColumnKind) {
	c := g.Column(col)
	if c == nil {
		return
	}
	c.Kind = kind
	// An editor left open on a cell that has just become a button would be
	// drawn over the button until the next click somewhere else.
	if kind != GridColumnText && g.editingCol == col {
		g.editingRow, g.editingCol = -1, -1
	}
	g.relayout()
}

// ColumnKind reports what a column's cells are.
func (g *DataGridView) ColumnKind(col int) GridColumnKind {
	if c := g.Column(col); c != nil {
		return c.Kind
	}
	return GridColumnText
}

// SetColumnButtonText fixes the caption on every button of a button column.
// Passing "" goes back to each cell's own value being its caption.
func (g *DataGridView) SetColumnButtonText(col int, text string) {
	if c := g.Column(col); c != nil {
		c.ButtonText = text
		g.relayout()
	}
}

// SetColumnHidden mirrors DataGridViewColumn.Visible = !hidden. The column's
// data stays exactly where it is - Cell, CellByName and AddRow are unaffected
// - so an id column can be carried by every row without being shown.
func (g *DataGridView) SetColumnHidden(col int, hidden bool) {
	c := g.Column(col)
	if c == nil || c.Hidden == hidden {
		return
	}
	c.Hidden = hidden
	// Selection and editing point at a column that may have just gone away.
	if hidden && g.selectedCol == col {
		g.ClearSelection()
	}
	if hidden && g.editingCol == col {
		g.editingRow, g.editingCol = -1, -1
	}
	g.relayout()
}

// ColumnHidden reports whether a column is currently not drawn.
func (g *DataGridView) ColumnHidden(col int) bool {
	if c := g.Column(col); c != nil {
		return c.Hidden
	}
	return false
}

// VisibleColumns lists the indices of the columns that are drawn, in the
// order they appear. Useful when mapping a click's position back to data.
func (g *DataGridView) VisibleColumns() []int {
	out := make([]int, len(g.shown))
	copy(out, g.shown)
	return out
}

// ColumnByName finds a column by its Name, or -1. It is what makes a hidden
// id column usable: look the column up once, then read it per row with Cell.
func (g *DataGridView) ColumnByName(name string) int {
	for i, c := range g.columns {
		if c.Name == name {
			return i
		}
	}
	return -1
}

// SetColumnWidth pins a column to an explicit width, switching it to
// SizeFixed - mirroring the effect of assigning DataGridViewColumn.Width.
func (g *DataGridView) SetColumnWidth(col int, width float32) {
	if c := g.Column(col); c != nil {
		c.Width = width
		c.SizeMode = SizeFixed
		g.relayout()
	}
}

// SetColumnSizeMode mirrors DataGridViewColumn.AutoSizeMode.
func (g *DataGridView) SetColumnSizeMode(col int, mode SizeMode) {
	if c := g.Column(col); c != nil {
		c.SizeMode = mode
		g.relayout()
	}
}

// SetAutoSizeColumnsMode mirrors DataGridView.AutoSizeColumnsMode, applying
// one policy to every column at once.
func (g *DataGridView) SetAutoSizeColumnsMode(mode SizeMode) {
	for _, c := range g.columns {
		c.SizeMode = mode
	}
	g.relayout()
}

// --- rows sizing --------------------------------------------------------

// SetRowHeight pins every row to a fixed height, mirroring
// DataGridView.RowTemplate.Height with AutoSizeRowsMode = None.
func (g *DataGridView) SetRowHeight(h float32) {
	if h <= 0 || (g.rowMode == SizeFixed && h == g.rowHeight) {
		return
	}
	g.rowHeight = h
	g.rowMode = SizeFixed
	g.relayout()
}

// RowHeight returns the fixed row height (meaningless under SizeToContent).
func (g *DataGridView) RowHeight() float32 { return g.rowHeight }

// SetAutoSizeRowsMode mirrors DataGridView.AutoSizeRowsMode: SizeToContent
// measures each row's tallest cell, SizeFixed uses SetRowHeight's value.
func (g *DataGridView) SetAutoSizeRowsMode(mode SizeMode) {
	g.rowMode = mode
	g.relayout()
}

// --- appearance and scrolling -------------------------------------------

// SetScrollBars mirrors DataGridView.ScrollBars; see the ScrollBars docs for
// exactly how each axis is honored.
func (g *DataGridView) SetScrollBars(s ScrollBars) {
	g.scrollBars = s
	g.relayout()
}

// ScrollBars returns the current scroll policy.
func (g *DataGridView) ScrollBars() ScrollBars { return g.scrollBars }

// SetShowHeader mirrors DataGridView.ColumnHeadersVisible.
func (g *DataGridView) SetShowHeader(v bool) {
	g.showHeader = v
	g.w.ShowHeaderRow = v
	g.relayout()
}

// SetGridLines mirrors DataGridView.CellBorderStyle (on/off).
func (g *DataGridView) SetGridLines(v bool) {
	g.gridLines = v
	g.w.HideSeparators = !v
	g.w.Refresh()
}

// SetFrozenColumns mirrors DataGridViewColumn.Frozen for the first n
// columns: they stay put while the rest scroll horizontally.
func (g *DataGridView) SetFrozenColumns(n int) {
	g.frozenCols = max(0, n)
	g.relayout()
}

// SetFrozenRows freezes the first n data rows against vertical scrolling.
func (g *DataGridView) SetFrozenRows(n int) {
	g.frozenRows = max(0, n)
	g.relayout()
}

// ScrollToRow mirrors DataGridView.FirstDisplayedScrollingRowIndex.
func (g *DataGridView) ScrollToRow(row int) {
	if row < 0 || row >= g.drawnRows() || len(g.shown) == 0 {
		return
	}
	g.w.ScrollTo(widget.TableCellID{Row: row, Col: 0})
}

// ScrollToTop / ScrollToBottom mirror the equivalent scroll requests.
func (g *DataGridView) ScrollToTop()    { g.w.ScrollToTop() }
func (g *DataGridView) ScrollToBottom() { g.w.ScrollToBottom() }
