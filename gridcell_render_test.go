package goforms

import (
	"bytes"
	"fmt"
	"image"
	"image/draw"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"
)

// TestGridCellIsAWidget pins the invariant that made every cell render blank
// once: Fyne's render-tree walker descends into `*fyne.Container` (by exact
// type) and `fyne.Widget` (via its renderer), and treats anything else as a
// childless leaf. A gridCell that stops being a Widget silently stops
// painting its label - with no compile error and no runtime warning.
func TestGridCellIsAWidget(t *testing.T) {
	test.NewApp()
	var obj fyne.CanvasObject = newGridCell()
	if _, ok := obj.(fyne.Widget); !ok {
		t.Fatal("gridCell must implement fyne.Widget or its contents are never drawn")
	}
}

// TestGridRendersCellText is the end-to-end guard: render the grid headlessly
// and confirm actual pixels change in the first data row. This catches the
// blank-cell failure even if it returns by some other route than the type
// switch above.
func TestGridRendersCellText(t *testing.T) {
	test.NewApp()

	g := NewDataGridView("Order", "Customer", "Total")
	g.SetRowHeight(28)
	g.SetBounds(0, 0, 520, 180)

	w := test.NewWindow(g.Object())
	w.Resize(fyne.NewSize(520, 180))

	// Capture the empty grid first, so the comparison is against this exact
	// theme and layout rather than a hardcoded background color.
	w.Content().Refresh()
	blank := countInkedPixels(w.Canvas().Capture(), firstRowRect())

	g.AddRow("1001", "Acme Corp", "$1,240.00")
	w.Content().Refresh()
	filled := countInkedPixels(w.Canvas().Capture(), firstRowRect())

	if filled <= blank {
		t.Fatalf("adding a row should paint text in the first data row: %d inked pixels before, %d after", blank, filled)
	}
}

// TestGridUpdateCellReceivesGridCell guards the other half of the contract:
// updateCell type-asserts its argument and silently does nothing on a
// mismatch, so a change in what CreateCell returns would blank the grid
// without any test noticing.
func TestGridUpdateCellReceivesGridCell(t *testing.T) {
	test.NewApp()

	g := NewDataGridView("A", "B")
	seen := map[bool]int{}
	inner := g.w.UpdateCell
	g.w.UpdateCell = func(id widget.TableCellID, obj fyne.CanvasObject) {
		_, ok := obj.(*gridCell)
		seen[ok]++
		inner(id, obj)
	}

	g.AddRow("x", "y")
	g.SetBounds(0, 0, 300, 120)
	w := test.NewWindow(g.Object())
	w.Resize(fyne.NewSize(300, 120))
	w.Content().Refresh()

	if seen[true] == 0 {
		t.Fatalf("Table never passed a *gridCell to UpdateCell (mismatches: %d)", seen[false])
	}
	if seen[false] != 0 {
		t.Fatalf("Table passed %d objects that were not *gridCell; updateCell would skip them", seen[false])
	}
}

// firstRowRect is the band of the captured image covering the first data
// row: just below the header, tall enough to include the text baseline.
func firstRowRect() image.Rectangle {
	top := int(headerRowHeight()) + 2
	return image.Rect(0, top, 520, top+26)
}

// countInkedPixels counts pixels in r that differ from the image's dominant
// (background) color, which is what text amounts to on a flat cell.
func countInkedPixels(img image.Image, r image.Rectangle) int {
	r = r.Intersect(img.Bounds())
	bg := img.At(r.Min.X+2, r.Min.Y+2)
	br, bgg, bb, _ := bg.RGBA()

	n := 0
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			cr, cg, cb, _ := img.At(x, y).RGBA()
			if abs32(int32(cr)-int32(br))+abs32(int32(cg)-int32(bgg))+abs32(int32(cb)-int32(bb)) > 6000 {
				n++
			}
		}
	}
	return n
}

func abs32(v int32) int32 {
	if v < 0 {
		return -v
	}
	return v
}

func gridCapture(g *DataGridView) func() []byte {
	cv := fyne.CurrentApp().Driver().CanvasForObject(g.Object())
	return func() []byte { return captureGridPixels(cv) }
}

func captureGridPixels(cv fyne.Canvas) []byte {
	img := cv.Capture()
	dst := image.NewRGBA(img.Bounds())
	draw.Draw(dst, dst.Bounds(), img, img.Bounds().Min, draw.Src)
	return dst.Pix
}

// Compare against an empty grid painted by the same Fyne driver. A stale
// scroll offset used to leave the last viewport on screen after Clear.
func TestGridPaintAfterScrolledClear(t *testing.T) {
	g := visibleGrid(t)
	g.SetAllowUserToAddRows(true)
	capture := gridCapture(g)
	empty := capture()
	g.AddRows(gridSampleRows(64)...)
	g.ScrollToBottom()
	full := capture()
	g.Clear()
	cleared := capture()
	if bytes.Equal(full, cleared) || !bytes.Equal(empty, cleared) {
		t.Fatal("Clear must restore the empty viewport after scrolling")
	}
}

func TestGridBoundViewportAfterFilter(t *testing.T) {
	for _, height := range []float32{30, 42} {
		t.Run(fmt.Sprint(height), func(t *testing.T) {
			g := visibleGrid(t)
			g.SetRowHeight(height)
			type item struct{ ID, Name, Qty string }
			full := make([]item, 1000)
			for i, row := range gridSampleRows(len(full)) {
				full[i] = item{row[0], row[1], row[2]}
			}
			view := full[10:14]
			source := NewBindingSource()
			source.SetDataSource(&view)
			source.SetPosition(2)
			g.SetDataSource(source)
			capture := gridCapture(g)
			want := capture()

			for _, batched := range []bool{false, true} {
				view = full
				source.ResetBindingsAt(len(view) - 1)
				if g.SelectedRow() != 999 {
					t.Fatalf("selected row after growing = %d", g.SelectedRow())
				}
				g.ScrollToBottom()
				if batched {
					g.BeginUpdate()
				}
				view = full[10:14]
				source.ResetBindingsAt(2)
				if batched {
					g.EndUpdate()
				}
				if got := capture(); !bytes.Equal(got, want) {
					t.Errorf("filtered viewport differs after scrolling (batch %t)", batched)
				}
				if g.SelectedRow() != 2 || g.Cell(2, 1) != view[2].Name {
					t.Errorf("filtered selection not restored (batch %t)", batched)
				}
			}
		})
	}
}

func TestGridCaptionMatchesLabel(t *testing.T) {
	test.NewApp()
	label := widget.NewLabel("")
	label.Truncation = fyne.TextTruncateEllipsis
	caption := newGridCaption()
	w := test.NewWindow(label)
	defer w.Close()
	w.SetPadded(false)
	for _, tc := range []struct {
		text  string
		align fyne.TextAlign
		width float32
	}{
		{"Первая строка", fyne.TextAlignLeading, 230},
		{"123,45", fyne.TextAlignTrailing, 120},
		{"Длинное название команды с многоточием", fyne.TextAlignCenter, 116},
		{"Зал Б\nРяд 12", fyne.TextAlignCenter, 136},
		{"", fyne.TextAlignLeading, 75},
		{"123,45", fyne.TextAlignLeading, 120},
	} {
		size := fyne.NewSize(tc.width, 72)
		w.SetContent(label)
		w.Resize(size)
		setGridLabel(label, tc.text, tc.align)
		want := captureGridPixels(w.Canvas())
		w.SetContent(caption)
		w.Resize(size)
		caption.setText(tc.text, tc.align)
		if got := captureGridPixels(w.Canvas()); !bytes.Equal(got, want) {
			t.Errorf("different layout for %q at width %v", tc.text, tc.width)
		}
		if caption.AccessibilityLabel() != label.AccessibilityLabel() ||
			caption.AccessibilityRole() != label.AccessibilityRole() {
			t.Errorf("missing accessibility text or role for %q", tc.text)
		}
	}
}

func TestGridFilterSharesFinalOffsetWithExplicitScroll(t *testing.T) {
	g := visibleGrid(t)
	g.SetRowHeight(42)
	type item struct{ ID, Name, Qty string }
	full := make([]item, 1000)
	for i, row := range gridSampleRows(len(full)) {
		full[i] = item{row[0], row[1], row[2]}
	}
	view := full
	source := NewBindingSource()
	source.SetDataSource(&view)
	g.SetDataSource(source)
	capture := gridCapture(g)
	for _, selected := range []int{499, 0} {
		view = full
		// In the second case the selection doesn't change. The user had
		// scrolled to inspect another record when the filter arrived.
		if selected == 0 {
			source.ResetBindingsAt(0)
		} else {
			source.ResetBindingsAt(999)
		}
		g.ScrollToBottom()
		view = full[:500]
		source.ResetBindingsAt(selected)
		got := capture()
		if selected == 0 {
			g.ScrollToTop()
		} else {
			g.ScrollToBottom()
		}
		if want := capture(); !bytes.Equal(got, want) {
			t.Errorf("viewport left in the wrong position after selecting %d", selected)
		}
	}
}
