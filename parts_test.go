package goforms

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
)

func TestTabAndSplitChildrenFindTheirForm(t *testing.T) {
	newHostedApp(t, false)
	form := NewForm("Focus", 580, 360)
	defer form.Close()
	tabs := NewTabControl(560, 300)
	other := tabs.AddTab("Other")
	page := tabs.AddTab("Main")
	split := NewSplitContainer(540, 230, true)
	page.AddControl(split)
	field := NewTextBox()
	save := NewButton("Save")
	split.Panel1().AddControl(field)
	split.Panel2().AddControl(save)
	form.AddControl(tabs)
	form.SetAcceptButton(save)
	form.Show()
	if field.FindForm() != form || save.FindForm() != form || other.FindForm() != form {
		t.Fatal("broken parent chain")
	}
	calls := 0
	save.Click.Handle(func(any, MouseEventArgs) { calls++ })
	if field.Focus() {
		t.Fatal("inactive tab accepted focus")
	}
	tabs.SetSelectedIndex(1)
	if !field.Focus() {
		t.Fatal("active tab rejected focus")
	}
	field.overlay.TypedKey(&fyne.KeyEvent{Name: fyne.KeyReturn})
	if calls != 1 {
		t.Fatal("Enter in a split pane did not submit the form")
	}
	tabs.SetSelectedIndex(0)
	save.PerformClick()
	if field.Focused() || calls != 1 {
		t.Fatal("inactive page retained focus or accepted input")
	}
	split.Panel1().AddControl(tabs)
	if len(form.Controls()) != 1 || len(split.Panel1().Controls()) != 1 {
		t.Fatal("created a cycle through a split pane")
	}
}

func TestCompositePartsFollowParentAvailability(t *testing.T) {
	newHostedApp(t, false)
	form := NewForm("Parts", 640, 400)
	defer form.Close()
	views := NewViewContainer(630, 380)
	a, b := views.AddPage("A"), views.AddPage("B")
	split := NewHorizontalSplitter(600, 300)
	a.AddControl(split)
	number := NewNumericUpDown(0, 100, 4)
	checks := NewCheckedListBox("A", "B")
	split.Panel1.AddControl(number)
	split.Panel2.AddControl(checks)
	form.AddControl(views)
	form.Show()
	if b.FindForm() != form || checks.FindForm() != form {
		t.Fatal("missing host for a nested view")
	}
	views.SetEnabled(false)
	test.Tap(number.upBtn)
	if number.Enabled() || number.Value() != 4 || !number.entry.Disabled() || !checks.group.Disabled() {
		t.Fatal("a disabled container still accepted input")
	}
	checks.SetEnabled(false)
	views.SetEnabled(true)
	test.Tap(number.upBtn)
	if !number.Enabled() || number.Value() != 5 || checks.Enabled() || !checks.group.Disabled() {
		t.Fatal("explicitly disabled child was re-enabled")
	}
}
