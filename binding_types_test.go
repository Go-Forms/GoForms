package goforms

import (
	"testing"
	"time"

	"fyne.io/fyne/v2/test"
)

func TestBindingFieldTypesAndFailedWrites(t *testing.T) {
	type name string
	row := struct {
		Count  uint8
		Delta  int8
		Name   name
		Active bool
		Ratio  float32
		Bytes  []byte
		hidden int
	}{}
	b := NewBindingSource()
	b.SetDataSource(&row)
	if b.DataSource() != &row || b.Item(-1) != nil || b.Item(1) != nil {
		t.Fatal("wrong record boundaries")
	}
	changes, failures := 0, 0
	b.ItemChanged.Handle(func(any, BindingItemEventArgs) { changes++ })
	var last BindingErrorEventArgs
	b.DataError.Handle(func(_ any, e BindingErrorEventArgs) { failures++; last = e })
	for _, tc := range []struct{ field, input, output string }{
		{"Count", "255", "255"}, {"Delta", "-128", "-128"}, {"Name", "Елена", "Елена"},
		{"Active", "1", "true"}, {"Ratio", " 1,25 ", "1.25"}, {"Ratio", "2.5", "2.5"},
	} {
		if err := b.SetField(0, tc.field, tc.input); err != nil || b.Field(0, tc.field) != tc.output {
			t.Fatalf("%s = %q, err %v", tc.field, b.Field(0, tc.field), err)
		}
	}
	successes := changes
	for _, tc := range []struct {
		index        int
		field, input string
	}{
		{0, "Count", "256"}, {0, "Count", "-1"}, {0, "Delta", "128"}, {0, "Active", "неизвестно"},
		{0, "Ratio", "1,5,0"}, {0, "Ratio", "NaN"}, {0, "Ratio", "+Inf"}, {0, "Ratio", "3.5e38"},
		{0, "Bytes", "abc"}, {0, "hidden", "12"}, {0, "Missing", "0"}, {10, "Count", "0"},
	} {
		before, prev := b.Field(tc.index, tc.field), failures
		err := b.SetField(tc.index, tc.field, tc.input)
		if err == nil || last.Err != err || last.Row != tc.index || last.Member != tc.field || last.Value != tc.input || failures != prev+1 || changes != successes || before != b.Field(tc.index, tc.field) {
			t.Fatalf("failed write %+v, error %v, event %+v", tc, err, last)
		}
	}
	b.SetDataSource([]int{12})
	if b.Field(0, "") != "12" || b.Field(0, "Name") != "" || b.SetField(0, "Name", "13") == nil {
		t.Fatal("scalar record field handling")
	}
	b.SetDataSource([]*struct{ X int }{nil})
	if b.Field(0, "X") != "" || b.SetField(0, "X", "1") == nil {
		t.Fatal("nil pointer record")
	}
}

func TestBindingEditorsAndReadOnlyViews(t *testing.T) {
	test.NewApp()
	b := NewBindingSource()
	var missing *TextBox
	for _, c := range []Control{nil, missing} {
		if b.Bind(c, "Text", "Code") == nil || b.Unbind(c, "Text") {
			t.Fatal("bound a nil editor")
		}
	}
	row := struct {
		Code  string
		Score int
	}{"127", 47}
	b.SetDataSource(&row)
	box, rich, link := NewMaskedTextBox("000"), NewRichTextBox(""), NewLinkLabel("")
	progress, track, bar := NewProgressBar(), NewTrackBar(0, 100), NewHScrollBar(0, 100)
	for _, item := range []struct {
		c           Control
		name, field string
	}{
		{box, "Text", "Code"}, {rich, "Text", "Code"}, {link, "Text", "Code"},
		{progress, "Value", "Score"}, {track, "Value", "Score"}, {bar, "Value", "Score"},
	} {
		if err := b.Bind(item.c, item.name, item.field); err != nil {
			t.Fatal(err)
		}
	}
	if box.Text() != "127" || rich.Text() != "127" || link.Text() != "127" || progress.Value() != 47 || track.Value() != 47 || bar.Value() != 47 {
		t.Fatal("initial values")
	}
	box.SetText("342")
	track.SetValue(71)
	if row.Code != "342" || link.Text() != row.Code || rich.Text() != row.Code || row.Score != 71 || bar.Value() != 71 || progress.Value() != 71 {
		t.Fatal("an edit did not reach other views")
	}
	bar.SetValue(84)
	progress.SetValue(0)
	if row.Score != 84 || track.Value() != 84 {
		t.Fatal("progress bar is display-only")
	}
	if b.Unbind(box, "Value") || !b.Unbind(box, "Text") || b.Unbind(box, "Text") {
		t.Fatal("unbind by property")
	}
	b.SetDataSource(nil)
	if box.Text() != "342" || link.Text() != "" || rich.Text() != "" || bar.Value() != 0 || track.Value() != 0 || progress.Value() != 0 {
		t.Fatal("stale value after clearing source")
	}
	n := NewNumericUpDown(0, 2e6, 0)
	b.SetDataSource(&row)
	if err := b.Bind(n, "Value", "Score"); err != nil {
		t.Fatal(err)
	}
	n.SetValue(1e6)
	if row.Score != 1000000 || b.EndEdit() != nil {
		t.Fatalf("integer converted to scientific notation, %d %v", row.Score, b.EndEdit())
	}
}

func TestBindingDatesStayInSyncWithGrid(t *testing.T) {
	test.NewApp()
	loc := time.FixedZone("MSK", 3*60*60)
	day := time.Date(2028, 2, 29, 0, 0, 0, 0, loc)
	rows := []struct{ Day time.Time }{{day}, {day.Add(4*time.Hour + 7*time.Nanosecond)}}
	b := NewBindingSource()
	b.SetDataSource(&rows)
	grid := NewDataGridView("Day")
	grid.SetDataSource(b)
	picker := NewDateTimePicker(time.Time{})
	calendar := NewMonthCalendar(day)
	if err := b.Bind(picker, "Value", "Day"); err != nil {
		t.Fatal(err)
	}
	if err := b.Bind(calendar, "SelectionStart", "Day"); err != nil {
		t.Fatal(err)
	}
	if picker.Value() != day || calendar.Value() != day || grid.Cell(0, 0) != "2028-02-29" {
		t.Fatal("date lost during initial binding")
	}
	if err := grid.TrySetCell(0, 0, "29.02.2027"); err == nil || rows[0].Day != day {
		t.Fatal("accepted a non-leap day")
	}
	if err := grid.TrySetCell(0, 0, "01.03.2028"); err != nil || picker.Value() != day.AddDate(0, 0, 1) || calendar.Value() != picker.Value() {
		t.Fatalf("date edit %v, %v", picker.Value(), err)
	}
	calendar.cal.OnChanged(day)
	if rows[0].Day != day || picker.Value() != day || grid.Cell(0, 0) != "2028-02-29" {
		t.Fatal("date chosen in calendar was not propagated")
	}
	b.MoveNext()
	if picker.Value() != rows[1].Day || b.Field(1, "Day") != "2028-02-29T04:00:00.000000007+03:00" {
		t.Fatal("lost timestamp or location on navigation")
	}
	next := day.AddDate(3, 2, 1)
	picker.SetValue(next)
	if rows[1].Day != next || calendar.Value() != next || grid.Cell(1, 0) != "2031-04-30" {
		t.Fatalf("picker edit %v %v %s", rows[1].Day, calendar.Value(), grid.Cell(1, 0))
	}
	if err := b.SetField(1, "Day", "2031-05-01T22:13:45+03:00"); err != nil || picker.Value() != time.Date(2031, 5, 1, 22, 13, 45, 0, loc) {
		t.Fatalf("RFC3339 edit %v, %v", picker.Value(), err)
	}
	if err := b.SetField(1, "Day", ""); err != nil || !picker.Value().IsZero() || b.Field(1, "Day") != "" {
		t.Fatal("clearing a date")
	}
	b.MoveFirst()
	b.SetDataSource(nil)
	if !picker.Value().IsZero() || !calendar.Value().IsZero() {
		t.Fatal("stale dates after source removed")
	}
}
