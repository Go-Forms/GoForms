package main

import (
	"testing"

	"fyne.io/fyne/v2/test"
)

// BenchmarkParticipantSearch times a text change through the complete form,
// including the binding, selection, grid refresh and card. Sample creation
// and initial sorting are outside the timed interval. No display is needed.
func BenchmarkParticipantSearch(b *testing.B) {
	const count = 10000
	test.NewApp()
	f := NewMainForm(sampleRoster(count))
	f.Show()
	defer f.Close()
	f.sortBy.SetSelectedIndex(2)
	f.search.SetText("с")
	if f.grid.RowCount() != count {
		b.Fatal("initial view missing rows")
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if i%2 == 0 {
			f.search.SetText("се")
		} else {
			f.search.SetText("с")
		}
	}
	b.StopTimer()
	want := count
	if b.N%2 != 0 {
		want /= 2
	}
	if f.grid.RowCount() != want || len(f.view) != want || f.grid.SelectedRow() != want-1 || f.currentID != 1 {
		b.Fatalf("visible %d, want %d", f.grid.RowCount(), want)
	}
}
