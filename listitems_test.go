package goforms

import (
	"slices"
	"testing"

	"fyne.io/fyne/v2/test"
)

func TestItemCollections(t *testing.T) {
	test.NewApp()
	type listControl interface {
		itemList
		AddItem(string) int
		AddItems(...string) int
		RemoveAt(int) bool
		Clear()
		SelectedItem() string
		SetSelectedItem(string)
		SetSelectedIndex(int)
		SetDataSource(*BindingSource)
	}
	for _, list := range []listControl{NewListBox(), NewComboBox()} {
		if list.AddItem("A") != 0 || list.AddItems("B", "C", "C") != 1 || list.AddItems() != -1 {
			t.Fatalf("bad append index for %T", list)
		}
		list.SetSelectedItem("C")
		list.SetSelectedIndex(98)
		if list.SelectedIndex() != 2 || !list.RemoveAt(0) || list.SelectedIndex() != 1 ||
			list.SelectedItem() != "C" || list.RemoveAt(-1) {
			t.Fatalf("selection lost for %T: %v, %d", list, list.Items(), list.SelectedIndex())
		}
		list.RemoveAt(1)
		if list.SelectedIndex() != -1 {
			t.Fatal("deleted selection still active")
		}
		list.Clear()
		if len(list.Items()) != 0 {
			t.Fatal("Clear failed")
		}
		source := NewBindingSource()
		source.SetDataSource([]string{"one", "two"})
		list.SetDataSource(source)
		list.Clear()
		if list.AddItem("x") != -1 || list.RemoveAt(1) || !slices.Equal(list.Items(), []string{"one", "two"}) {
			t.Fatal("local edits desynchronized a bound list")
		}
		list.SetDataSource(nil)
		if list.AddItem("x") != 2 {
			t.Fatal("detached list rejected additions")
		}
	}
}
