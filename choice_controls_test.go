package goforms

import (
	"math"
	"slices"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"
)

func TestRadioGroupPreservesSelectionOnRenameAndUnchecksModel(t *testing.T) {
	test.NewApp()
	a, b := NewRadioButton("A"), NewRadioButton("B")
	group := NewRadioButtonGroup()
	group.Add(a)
	group.Add(b)
	model := struct{ A, B bool }{A: true}
	s := NewBindingSource()
	s.SetDataSource(&model)
	if err := s.Bind(a, "Checked", "A"); err != nil {
		t.Fatal(err)
	}
	if err := s.Bind(b, "Checked", "B"); err != nil {
		t.Fatal(err)
	}
	changes := 0
	a.CheckedChanged.Handle(func(any, EventArgs) { changes++ })
	a.SetText("Переименовано")
	if !a.Checked() || a.Text() != "Переименовано" || changes != 0 {
		t.Error("changing a caption lost the selection")
	}
	b.SetChecked(true)
	b.SetChecked(true)
	if a.Checked() || !b.Checked() || model.A || !model.B || changes != 1 {
		t.Errorf("selection and binding out of sync: %#v, changes=%d", model, changes)
	}
	b.SetChecked(false)
	if model.B || b.Checked() {
		t.Error("programmatic clearing was not written back")
	}
	if NewRadioButton("").Checked() {
		t.Error("empty caption starts selected")
	}
}

func TestValueChangeRepresentsOneTransition(t *testing.T) {
	test.NewApp()
	track := NewTrackBar(10, 40)
	count := 0
	track.ValueChanged.Handle(func(any, EventArgs) { count++ })
	track.SetValue(30)
	track.SetValue(30)
	if track.Value() != 30 || count != 1 {
		t.Errorf("ValueChanged fired %d times", count)
	}
	track.SetRange(5, 20)
	if track.Min() != 5 || track.Max() != 20 || track.Value() != 20 || count != 2 {
		t.Errorf("track after range change: %v (%d events)", track.Value(), count)
	}
	track.SetOrientation(true)
	if track.w.Orientation != widget.Vertical {
		t.Error("vertical orientation ignored")
	}
	track.SetOrientation(false)
	for _, bar := range []*ScrollBar{NewHScrollBar(10, 30), NewVScrollBar(10, 30)} {
		bar.SetSmallChange(2)
		bar.SetValue(22)
		bar.SetRange(0, 20)
		if bar.Value() != 20 {
			t.Errorf("ScrollBar is outside its new range: %v", bar.Value())
		}
	}
}

func TestNumericUpDownMaintainsAFiniteValueAndLocalizedInput(t *testing.T) {
	test.NewApp()
	n := NewNumericUpDown(-10, 10, 4)
	n.SetSize(140, 32)
	n.SetLocation(14, 32)
	n.SetIncrement(0.5)
	n.entry.SetText(" 2,5 ")
	n.entry.OnSubmitted(n.entry.Text)
	if n.Value() != 2.5 {
		t.Errorf("decimal comma parsed as %v", n.Value())
	}
	n.entry.SetText("NaN")
	n.entry.OnSubmitted(n.entry.Text)
	if math.IsNaN(n.Value()) || n.entry.Text != "2.5" {
		t.Errorf("invalid number became %q", n.entry.Text)
	}
	n.SetValue(4)
	n.upBtn.OnTapped()
	if n.Value() != 4.5 || n.Increment() != 0.5 {
		t.Fatal(n.Value())
	}
	n.downBtn.OnTapped()
	n.SetMax(3)
	n.SetMin(7)
	if n.Min() != 7 || n.Max() != 7 || n.Value() != 7 {
		t.Errorf("bad raised interval [%v,%v] value %v", n.Min(), n.Max(), n.Value())
	}
	n.SetMax(-1)
	if n.Min() != -1 || n.Value() != -1 {
		t.Errorf("bad lowered interval [%v,%v]", n.Min(), n.Max())
	}
}

func TestCheckedAndDomainListsKeepValidSelection(t *testing.T) {
	test.NewApp()
	options := []string{"А", "Б"}
	checks := NewCheckedListBox(options...)
	domain := NewDomainUpDown(options...)
	options[0] = "changed"
	if checks.Items()[0] != "А" || domain.Items()[0] != "А" {
		t.Error("borrowed caller storage")
	}
	n := 0
	checks.ItemCheck.Handle(func(any, EventArgs) { n++ })
	checks.SetChecked("Б", true)
	checks.SetChecked("Б", true)
	checks.SetChecked("missing", true)
	if n != 1 || !slices.Equal(checks.CheckedItems(), []string{"Б"}) {
		t.Errorf("checked %v (%d events)", checks.CheckedItems(), n)
	}
	checks.SetItems([]string{"В"})
	if len(checks.CheckedItems()) != 0 || checks.Items()[0] != "В" {
		t.Error("selection survived replacement")
	}
	calls := 0
	domain.SelectedItemChanged.Handle(func(any, EventArgs) { calls++ })
	domain.SetSelectedIndex(1)
	domain.SetSelectedIndex(1)
	domain.SetSelectedIndex(8)
	if domain.SelectedIndex() != 1 || domain.SelectedItem() != "Б" || calls != 1 {
		t.Errorf("domain index %d (%d events)", domain.SelectedIndex(), calls)
	}
	domain.SetItems(nil)
	if domain.SelectedIndex() != -1 || domain.SelectedItem() != "" {
		t.Error("empty domain retained selection")
	}
}

func TestToolTipRemovedAndPlacedRelativeToScreen(t *testing.T) {
	test.NewApp()
	parent := NewPanel(530, 250)
	p := NewPanel(240, 130)
	p.SetLocation(80, 40)
	b := NewButton("Item")
	b.SetBounds(18, 16, 110, 34)
	parent.AddControl(p)
	p.AddControl(b)
	w := test.NewWindow(parent.Object())
	defer w.Close()
	w.SetPadded(false)
	w.Resize(fyne.NewSize(530, 250))
	tip := NewToolTip()
	tip.SetToolTip(b, "Подсказка")
	b.MouseEnter.Fire(b, EventArgs{})
	if tip.popup == nil {
		t.Fatal("missing tooltip")
	}
	if pos := tip.popup.Position(); pos.X < 80 || pos.Y < 60 {
		t.Errorf("popup used local bounds %v", pos)
	}
	tip.SetToolTip(b, "")
	if tip.popup != nil || len(b.MouseEnter.handlers) != 0 || len(b.MouseLeave.handlers) != 0 {
		t.Error("removed tooltip retained popup or subscriptions")
	}
}
