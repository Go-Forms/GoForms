package goforms

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

// gridCell is one table cell: a text caption swapped for an Entry while the
// cell is the one being edited, or for a Button or Check when the column says
// so. Fyne recycles a small pool of these across every visible cell, so
// updateCell must set *every* field on each call - nothing may be assumed to
// carry over from the previous cell that used this same object.
//
// It must be a real fyne.Widget, not just a struct wrapping a *fyne.Container.
// Fyne's render-tree walker descends only into `*fyne.Container` (by exact
// type) and `fyne.Widget` (via its renderer); any other CanvasObject is
// treated as a leaf primitive. A type that merely *embeds* *fyne.Container
// matches neither, so its children are never drawn - the cells come out
// blank while the header, which uses a plain widget.Label, renders fine.
type gridCell struct {
	widget.BaseWidget
	height float32
	label  *gridCaption
	entry  *widget.Entry
	button *widget.Button
	check  *widget.Check
	stack  *fyne.Container
}

// gridCell must satisfy fyne.Widget for its contents to be painted at all;
// see the type's doc comment.
var _ fyne.Widget = (*gridCell)(nil)

// Fyne repeatedly creates throwaway templates just to ask for MinSize.
// Only cells actually put on screen need editors, buttons and renderers.
func newGridTemplate(height float32) *gridCell {
	c := &gridCell{height: height}
	c.ExtendBaseWidget(c)
	return c
}

func (c *gridCell) MinSize() fyne.Size {
	// All columns receive explicit widths. Row heights are shared unless
	// a compact header or a measured row requires explicit overrides.
	return fyne.NewSize(20, c.height)
}

// Most cells show plain text for their entire lifetime. Allocate the
// heavier controls only when Fyne asks this cell to display one of them.
// Keep them in the stack for subsequent edits and column changes.
func (c *gridCell) initFaces() {
	if c.stack != nil {
		return
	}
	c.label = newGridCaption()
	c.stack = container.NewStack(c.label)
}

func (c *gridCell) showOnly(keep fyne.CanvasObject) {
	for _, o := range c.stack.Objects {
		if o == keep {
			if !o.Visible() {
				o.Show()
			}
		} else if o.Visible() {
			o.Hide()
		}
	}
}

func (c *gridCell) CreateRenderer() fyne.WidgetRenderer {
	c.initFaces()
	return widget.NewSimpleRenderer(c.stack)
}

// A table cell has a single, non-selectable text segment. Reusing the
// segment lets Fyne lay out the text once per update. A regular Label
// refreshes its RichText both when setting the value and in its renderer.
type gridCaption struct {
	*widget.RichText
	segment *widget.TextSegment
}

func newGridCaption() *gridCaption {
	segment := &widget.TextSegment{Style: widget.RichTextStyleInline}
	label := &gridCaption{RichText: widget.NewRichText(segment), segment: segment}
	label.Truncation = fyne.TextTruncateEllipsis
	label.ExtendBaseWidget(label)
	return label
}

func (l *gridCaption) AccessibilityLabel() string             { return l.segment.Text }
func (l *gridCaption) AccessibilityRole() fyne.AccessibleRole { return fyne.AccessibleRoleText }

func (l *gridCaption) setText(text string, align fyne.TextAlign) {
	if l.segment.Text == text && l.segment.Style.Alignment == align {
		return
	}
	l.segment.Text = text
	l.segment.Style.Alignment = align
	l.Refresh()
}

var _ fyne.Accessible = (*gridCaption)(nil)

// Setting the same label text via SetText would re-shape every visible
// string on each refresh. Compare both fields, since Fyne recycles cells.
func setGridLabel(label *widget.Label, text string, align fyne.TextAlign) {
	if label.Text == text && label.Alignment == align {
		return
	}
	label.Alignment = align
	label.SetText(text)
}

func (g *DataGridView) updateCell(id widget.TableCellID, obj fyne.CanvasObject) {
	c, ok := obj.(*gridCell)
	if !ok {
		return
	}
	c.initFaces()
	row, col := id.Row, g.modelCol(id.Col)
	text := g.cellText(row, col)
	column := g.Column(col)

	// Every face's callback is cleared first: these objects are recycled
	// across cells, so a closure left from the cell rendered here a moment
	// ago would write into the wrong row.
	if c.entry != nil {
		c.entry.OnChanged = nil
	}
	if c.button != nil {
		c.button.OnTapped = nil
	}
	if c.check != nil {
		c.check.OnChanged = nil
	}
	if c.entry != nil && c.entry == g.editor && (row != g.editingRow || col != g.editingCol ||
		column == nil || column.Kind != GridColumnText || !g.cellEditable(row, col)) {
		g.editor = nil
		c.entry.FocusLost()
	}

	if column != nil {
		switch column.Kind {
		case GridColumnButton:
			if g.isNewRow(row) {
				// A row that is not a row yet has nothing to act on.
				c.label.setText("", fyne.TextAlignLeading)
				c.showOnly(c.label)
				return
			}
			caption := column.ButtonText
			if caption == "" {
				caption = text
			}
			if c.button == nil {
				c.button = widget.NewButton(caption, nil)
				c.stack.Add(c.button)
			} else if c.button.Text != caption {
				c.button.SetText(caption)
			}
			c.button.OnTapped = func() {
				if g.acceptsInput() && row >= 0 && row < len(g.rows) {
					g.CellButtonClick.Fire(g, GridCellEventArgs{Row: row, Col: col})
				}
			}
			// A button in a read-only grid is still a button: read-only is
			// about editing values, and an action column has no value to edit.
			if g.Enabled() {
				c.button.Enable()
			} else {
				c.button.Disable()
			}
			c.showOnly(c.button)
			return
		case GridColumnCheckBox:
			if c.check == nil {
				c.check = widget.NewCheck("", nil)
				c.stack.Add(c.check)
			}
			c.check.SetChecked(text == "true")
			if g.cellEditable(row, col) {
				c.check.Enable()
			} else {
				c.check.Disable()
			}
			c.check.OnChanged = func(v bool) {
				if !g.cellEditable(row, col) {
					return
				}
				next := "false"
				if v {
					next = "true"
				}
				old := g.cellText(row, col)
				if old == next {
					return
				}
				newRow := g.isNewRow(row)
				if newRow && !g.addNewRow() {
					return
				}
				g.setCellQuiet(row, col, next)
				g.fireEdit(GridCellValueEventArgs{
					GridCellEventArgs: GridCellEventArgs{Row: row, Col: col},
					OldValue:          old,
					NewValue:          next,
				})
				if newRow {
					g.refreshAll()
				}
			}
			c.showOnly(c.check)
			return
		}
	}

	if row == g.editingRow && col == g.editingCol && g.cellEditable(row, col) {
		if c.entry == nil {
			c.entry = widget.NewEntry()
			c.stack.Add(c.entry)
		}
		if c.entry.Text != text {
			c.entry.SetText(text)
		}
		c.entry.OnChanged = func(s string) {
			if !g.cellEditable(row, col) {
				return
			}
			old := g.cellText(row, col)
			if old == s {
				return
			}
			// Typing into the row for new records makes it a row; the next
			// one appears below it.
			newRow := g.isNewRow(row)
			if newRow && !g.addNewRow() {
				return
			}
			g.setCellQuiet(row, col, s)
			g.fireEdit(GridCellValueEventArgs{
				GridCellEventArgs: GridCellEventArgs{Row: row, Col: col},
				OldValue:          old,
				NewValue:          s,
			})
			if newRow {
				g.refreshAll()
			}
		}
		c.showOnly(c.entry)
		// The keyboard stays with the table, which hands keys to this entry
		// (see gridTable); the entry is only told it has the focus, so it
		// draws its caret.
		if g.editor != c.entry {
			if g.editor != nil {
				g.editor.FocusLost()
			}
			c.entry.FocusGained()
		}
		g.editor, g.editorRow, g.editorCol = c.entry, row, col
		return
	}
	if g.isNewRow(row) && text == "" && id.Col == 0 {
		// The row for new records, marked as WinForms marks it.
		text = "*"
	}
	align := fyne.TextAlignLeading
	if column != nil {
		align = column.Align.toFyne()
	}
	c.label.setText(text, align)
	c.showOnly(c.label)
}

func (g *DataGridView) cellEditable(row, col int) bool {
	if !g.Enabled() || g.readOnly || row < 0 || row >= g.drawnRows() || col < 0 || col >= len(g.columns) {
		return false
	}
	// A button column has no value to edit - its cells are actions - so it is
	// never editable however the column is configured.
	if g.columns[col].Kind == GridColumnButton {
		return false
	}
	return !g.columns[col].ReadOnly
}

func (g *DataGridView) cellText(row, col int) string {
	if row < 0 || row >= len(g.rows) {
		return ""
	}
	if col < 0 || col >= len(g.rows[row]) {
		return ""
	}
	return g.rows[row][col]
}

// setCellQuiet writes a cell without firing CellValueChanged or refreshing,
// used from inside the edit path where both are handled by the caller.
func (g *DataGridView) setCellQuiet(row, col int, value string) {
	if row < 0 || row >= len(g.rows) || col < 0 {
		return
	}
	for len(g.rows[row]) <= col {
		g.rows[row] = append(g.rows[row], "")
	}
	g.rows[row][col] = value
}

func (g *DataGridView) fireEdit(e GridCellValueEventArgs) {
	row, col := g.writingRow, g.writingCol
	g.writingRow, g.writingCol = e.Row+1, e.Col
	defer func() { g.writingRow, g.writingCol = row, col }()
	if g.source != nil && !g.writeEdit(g.source, e) {
		return
	}
	g.CellValueChanged.Fire(g, e)
}
