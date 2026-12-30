// The same three-column data used by TestGridProfile, on a Windows desktop.
package main

import (
	"fmt"
	"image/png"
	"os"
	"runtime"
	"strconv"
	"time"

	"fyne.io/fyne/v2"
	gf "github.com/Go-Forms/GoForms"
)

type gridRecord struct{ ID, Name, Qty string }

func main() {
	gf.NewApplication("org.goforms.review.grid")
	f := gf.NewForm("GoForms / grid test", 480, 240)
	grid := gf.NewDataGridView("ID", "Name", "Qty")
	grid.SetBounds(0, 0, 480, 240)
	f.AddControl(grid)
	source := gf.NewBindingSource()
	grid.SetDataSource(source)
	data := make([]gridRecord, 1000)
	for i := range data {
		data[i] = gridRecord{strconv.Itoa(i), fmt.Sprintf("Order %06d", i), strconv.Itoa(i % 100)}
	}
	f.Shown.Handle(func(any, gf.EventArgs) {
		time.AfterFunc(300*time.Millisecond, func() {
			fyne.Do(func() {
				runtime.GC()
				var begin, end runtime.MemStats
				runtime.ReadMemStats(&begin)
				start := time.Now()
				source.SetDataSource(data)
				dt := time.Since(start)
				runtime.ReadMemStats(&end)
				if grid.RowCount() != len(data) || grid.Cell(999, 1) != data[999].Name {
					panic("grid content mismatch")
				}
				fmt.Printf("BIND %d %d %d %d %s\n", grid.RowCount(), dt.Microseconds(),
					end.TotalAlloc-begin.TotalAlloc, end.Mallocs-begin.Mallocs, grid.Cell(999, 1))
				time.AfterFunc(350*time.Millisecond, func() {
					fyne.Do(func() {
						if len(os.Args) > 1 {
							file, err := os.OpenFile(os.Args[1], os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
							if err != nil {
								panic(err)
							}
							err = png.Encode(file, f.Window().Canvas().Capture())
							if err != nil {
								panic(err)
							}
							if err := file.Close(); err != nil {
								panic(err)
							}
						}
						f.Close()
					})
				})
			})
		})
	})
	gf.Run(f)
}
