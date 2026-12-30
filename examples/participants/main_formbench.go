//go:build formbench

// Run with go run -tags formbench ./examples/participants. Each sample
// starts on the UI thread after the previous display update. Only the
// synchronous text change, binding, selection and card updates are timed.
package main

import (
	"fmt"
	"slices"
	"time"

	goforms "github.com/Go-Forms/GoForms"
)

func main() {
	goforms.NewApplication("org.goforms.participants.measure")
	const count, trials = 10000, 50
	f := NewMainForm(sampleRoster(count))
	later := func(delay time.Duration, fn func()) {
		time.AfterFunc(delay, func() { f.BeginInvoke(fn) })
	}
	var times []time.Duration
	var measure func()
	measure = func() {
		query, want := "се", count/2
		if len(times)%2 != 0 {
			query, want = "с", count
		}
		start := time.Now()
		f.search.SetText(query)
		elapsed := time.Since(start)
		if len(f.view) != want || f.grid.RowCount() != want ||
			f.grid.SelectedRow() != want-1 || f.currentID != 1 || f.name.Text() != f.view[want-1].Name {
			panic("the selection or card no longer matches the filter")
		}
		times = append(times, elapsed)
		fmt.Println("SEARCH", len(times), want, elapsed.Nanoseconds())
		if len(times) < trials {
			later(32*time.Millisecond, measure)
			return
		}
		slices.Sort(times)
		median := (times[trials/2-1] + times[trials/2]) / 2
		fmt.Println("median", median, "p95", times[(trials*95+99)/100-1])
		later(150*time.Millisecond, f.Close)
	}
	f.Shown.Handle(func(any, goforms.EventArgs) {
		later(300*time.Millisecond, func() {
			f.sortBy.SetSelectedIndex(2)
			f.search.SetText("с")
			later(200*time.Millisecond, measure)
		})
	})
	goforms.Run(f.Form)
}
