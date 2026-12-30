// This separate black-box workload builds against v0.4.0 as well as the
// current tree. Keep it on the public API common to both versions.
package gridbench_test

import (
	"fmt"
	"os"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	gf "github.com/Go-Forms/GoForms"
)

type gridRecord struct{ ID, Name, Qty string }

func measureGrid(name string, n, repeat int, fn func(int)) {
	runtime.GC()
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	start := time.Now()
	for i := 0; i < repeat; i++ {
		fn(i)
	}
	elapsed := time.Since(start)
	runtime.ReadMemStats(&after)
	fmt.Printf("MEASURE %s %d %d %.3f %d %d\n", name, n, repeat,
		float64(elapsed.Nanoseconds())/1000/float64(repeat),
		(after.TotalAlloc-before.TotalAlloc)/uint64(repeat),
		(after.Mallocs-before.Mallocs)/uint64(repeat))
}

func TestGridProfile(t *testing.T) {
	sizes := os.Getenv("GF_GRID_SIZES")
	if sizes == "" {
		t.Skip("Set GF_GRID_SIZES to a comma-separated list of row counts.")
	}
	test.NewApp()
	for _, s := range strings.Split(sizes, ",") {
		n, err := strconv.Atoi(s)
		if err != nil || n < 1 {
			t.Fatal("bad size")
		}
		data := make([]gridRecord, n)
		for i := range data {
			data[i] = gridRecord{strconv.Itoa(i), fmt.Sprintf("Order %06d", i), strconv.Itoa(i % 100)}
		}
		for _, mode := range []string{"bind", "add"} {
			if mode == "add" && os.Getenv("GF_SKIP_ADD") == "1" {
				continue
			}
			g := gf.NewDataGridView("ID", "Name", "Qty")
			g.SetBounds(0, 0, 480, 240)
			w := test.NewWindow(g.Object())
			w.SetPadded(false)
			w.Resize(fyne.NewSize(480, 240))
			g.SetBounds(0, 0, 480, 240)
			if mode == "bind" {
				bs := gf.NewBindingSource()
				g.SetDataSource(bs)
				measureGrid("bind", n, 1, func(int) { bs.SetDataSource(data) })
				measureGrid("reset", n, 3, func(int) { bs.ResetBindings() })
			} else {
				measureGrid("add", n, 1, func(int) {
					for _, d := range data {
						g.AddRow(d.ID, d.Name, d.Qty)
					}
				})
			}
			if g.RowCount() != n || g.Cell(n-1, 1) != data[n-1].Name {
				t.Fatal("grid content mismatch")
			}
			if mode == "bind" {
				measureGrid("set-fixed", n, 30, func(i int) { g.SetCell(0, 1, "Edit "+strconv.Itoa(i)) })
				measureGrid("resize-fixed", n, 20, func(i int) { g.SetSize(float32(481+i%2), 240) })
				g.SetAutoSizeColumnsMode(gf.SizeToContent)
				measureGrid("set-auto", n, 8, func(i int) { g.SetCell(0, 1, "Auto "+strconv.Itoa(i)) })
			}
			w.Close()
		}
	}
}
