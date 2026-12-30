package goforms

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"
)

// --- layout -------------------------------------------------------------

// headerRowHeight is what Fyne reserves for the header row; it tracks the
// same metric widget.Table uses so the fit math below stays honest.
func headerRowHeight() float32 {
	return fyne.MeasureText("Ag", theme.TextSize(), fyne.TextStyle{Bold: true}).Height + theme.Padding()*4
}

// measureCellWidth is the width one cell's text needs, including the padding
// widget.Label puts around it.
func measureCellWidth(text string) float32 {
	return measureTextWidth(text, false)
}

// measureHeaderWidth is measureCellWidth for a column title. Headers render
// bold and so draw wider than the same text in the plain style; measuring
// them plain would let SizeToContent pick a column width too small to show
// the title it was sized for.
func measureHeaderWidth(text string) float32 {
	return measureTextWidth(text, true)
}

func measureTextWidth(text string, bold bool) float32 {
	return fyne.MeasureText(text, theme.TextSize(), fyne.TextStyle{Bold: bold}).Width + theme.Padding()*4
}

// lineHeight is one line of cell text plus the Label's vertical padding.
func lineHeight() float32 {
	return fyne.MeasureText("Ag", theme.TextSize(), fyne.TextStyle{}).Height + theme.Padding()*2
}

// Relayout recomputes every column width and row height from the current
// data, size modes and scroll policy. It runs automatically on resize and
// on any data or sizing change; call it directly only after mutating a
// *GridColumn returned by Column in place.
func (g *DataGridView) Relayout() { g.relayout() }

func (g *DataGridView) relayout() {
	if g.w == nil || len(g.columns) == 0 {
		return
	}
	if g.updateDepth > 0 {
		g.layoutPending = true
		return
	}
	g.table.sizing++
	defer g.table.finishSizing()
	previous := g.drawnCol(g.selectedCol)
	g.rebuildShown()
	g.w.StickyColumnCount = min(g.frozenCols, len(g.shown))
	g.w.StickyRowCount = min(g.frozenRows, len(g.rows))
	if g.source != nil && g.selectedRow >= g.drawnRows() {
		// A filtered source already knows the final position. Sending -1
		// here first would show an empty card between two real records.
		g.followPosition(g.source)
	} else if g.selectedRow >= 0 && (g.selectedRow >= g.drawnRows() || g.drawnCol(g.selectedCol) != previous) {
		g.syncSelection(g.selectedRow, g.selectedCol)
	}
	g.layoutColumns()
	g.layoutRows()
}

// layoutColumns applies the computed widths. computeWidths speaks in drawn
// positions, which is also what SetColumnWidth takes, so hidden columns
// simply never appear on either side.
func (g *DataGridView) layoutColumns() {
	for drawn, w := range g.computeWidths() {
		g.w.SetColumnWidth(drawn, w)
	}
}

// computeWidths is the whole column-fitting policy, kept free of any Fyne
// widget state so it can be reasoned about (and tested) on its own.
//
// It works in drawn positions: hidden columns are not in the result and take
// no part in the fitting, which is what makes hiding one actually give its
// width back to the others rather than leaving a gap.
func (g *DataGridView) computeWidths() []float32 {
	avail := g.bounds.Width
	if g.scrollBars.vertical() {
		// Leave room for the vertical scrollbar so fitted columns don't end
		// up half a scrollbar too wide and trigger a horizontal one.
		avail -= theme.ScrollBarSize()
	}

	drawn := g.drawnColumns()
	widths := make([]float32, len(drawn))
	var fixedTotal, fillWeight float32
	for i, c := range drawn {
		switch c.SizeMode {
		case SizeToContent:
			w := measureHeaderWidth(c.Title)
			model := g.shown[i]
			for _, row := range g.rows {
				if model < len(row) {
					if cw := measureCellWidth(row[model]); cw > w {
						w = cw
					}
				}
			}
			widths[i] = clampWidth(c, w)
			fixedTotal += widths[i]
		case SizeFill:
			widths[i] = clampWidth(c, c.MinWidth)
			fillWeight += c.FillWeight
		default:
			widths[i] = clampWidth(c, c.Width)
			fixedTotal += widths[i]
		}
	}

	// Fill columns divide whatever the other columns left behind.
	if fillWeight > 0 {
		var fillFloor float32
		for i, c := range drawn {
			if c.SizeMode == SizeFill {
				fillFloor += widths[i]
			}
		}
		slack := avail - fixedTotal - fillFloor
		if slack > 0 {
			for i, c := range drawn {
				if c.SizeMode == SizeFill {
					widths[i] = clampWidth(c, widths[i]+slack*(c.FillWeight/fillWeight))
				}
			}
		}
	}

	// With horizontal scrolling off, anything still overflowing has to be
	// squeezed: shrink every column proportionally, but never below its
	// MinWidth (columns already at their floor keep it and the remaining
	// overflow is simply clipped - the honest outcome when the viewport is
	// narrower than the sum of all minimums).
	if !g.scrollBars.horizontal() {
		var total float32
		for _, w := range widths {
			total += w
		}
		if total > avail && avail > 0 {
			overflow := total - avail
			var shrinkable float32
			for i, c := range drawn {
				shrinkable += widths[i] - minWidthOf(c)
			}
			if shrinkable > 0 {
				ratio := overflow / shrinkable
				if ratio > 1 {
					ratio = 1
				}
				for i, c := range drawn {
					floor := minWidthOf(c)
					widths[i] -= (widths[i] - floor) * ratio
				}
			}
		}
	}

	return widths
}

// drawnColumns lists the columns that are on screen, in drawn order.
func (g *DataGridView) drawnColumns() []*GridColumn {
	out := make([]*GridColumn, 0, len(g.shown))
	for _, i := range g.shown {
		out = append(out, g.columns[i])
	}
	return out
}

func minWidthOf(c *GridColumn) float32 {
	if c.MinWidth > 0 {
		return c.MinWidth
	}
	return 20
}

func clampWidth(c *GridColumn, w float32) float32 {
	if min := minWidthOf(c); w < min {
		w = min
	}
	if c.MaxWidth > 0 && w > c.MaxWidth {
		w = c.MaxWidth
	}
	return w
}

func (g *DataGridView) layoutRows() {
	total := float32(0)
	if g.showHeader {
		total += headerRowHeight()
	}
	if g.rowMode == SizeToContent {
		// Once any row may have a custom height, switching back to fixed
		// must reset every row, even when the requested height is the same.
		g.sizedRows = 0
		g.explicitHeights = g.explicitHeights || g.drawnRows() != 0
		for r := range g.rows {
			h := g.measureRowHeight(r)
			g.w.SetRowHeight(r, h)
			total += h
		}
		if g.newRowShown() {
			g.w.SetRowHeight(len(g.rows), g.rowHeight)
			total += g.rowHeight
		}
	} else {
		n := g.drawnRows()
		// With no explicit row heights Fyne can calculate the visible
		// range arithmetically. It takes the taller of the cell and header
		// templates, so compact rows still require explicit heights. Once
		// individual overrides exist they must also be kept up to date.
		if g.explicitHeights || (n > 0 && g.showHeader && g.rowHeight < total) {
			g.explicitHeights = true
			if g.sizedHeight != g.rowHeight {
				g.sizedRows = 0
				g.sizedHeight = g.rowHeight
			}
			for r := g.sizedRows; r < n; r++ {
				g.w.SetRowHeight(r, g.rowHeight)
			}
			g.sizedRows = n
		}
		total += float32(n) * g.rowHeight
	}

	// Vertical scrolling off means the grid must be tall enough to show
	// everything, so grow past the requested Height (see ScrollBars).
	if !g.scrollBars.vertical() {
		if total < g.bounds.Height {
			total = g.bounds.Height
		}
		if total != g.autoHeight {
			g.autoHeight = total
			g.applyObjectSize()
		}
	} else if g.autoHeight != 0 {
		g.autoHeight = 0
		g.applyObjectSize()
	}
}

// measureRowHeight is the tallest cell in a row, counting embedded newlines
// so multi-line values get the room they need.
func (g *DataGridView) measureRowHeight(row int) float32 {
	lines := 1
	for _, cell := range g.rows[row] {
		n := 1
		for _, r := range cell {
			if r == '\n' {
				n++
			}
		}
		if n > lines {
			lines = n
		}
	}
	h := float32(lines)*lineHeight() + theme.Padding()*2
	if h < g.rowHeight {
		h = g.rowHeight
	}
	return h
}

// applyObjectSize resizes the underlying widget to the grown height while
// leaving ControlBase.bounds (what the designer round-trips) untouched.
func (g *DataGridView) applyObjectSize() {
	h := g.bounds.Height
	if g.autoHeight > 0 {
		h = g.autoHeight
	}
	g.innerObject().Resize(fyne.NewSize(g.bounds.Width, h))
}

// SetBounds shadows ControlBase.SetBounds so a resize re-fits the columns
// and re-applies any auto-grown height.
func (g *DataGridView) SetBounds(x, y, w, h float32) {
	g.ControlBase.SetBounds(x, y, w, h)
	g.relayout()
	g.applyObjectSize()
}

func (g *DataGridView) SetSize(w, h float32) {
	g.SetBounds(g.Bounds().X, g.Bounds().Y, w, h)
}

func (g *DataGridView) SetLocation(x, y float32) {
	g.SetBounds(x, y, g.Bounds().Width, g.Bounds().Height)
}

// refreshAll re-fits and redraws after a data change.
func (g *DataGridView) refreshAll() {
	g.relayout()
}
