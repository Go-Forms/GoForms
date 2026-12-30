package goforms

import (
	"slices"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/widget"
)

// ListBox mirrors System.Windows.Forms.ListBox: a scrollable list of string
// items with single selection.
type ListBox struct {
	ControlBase
	w                    *widget.List
	items                []string
	selected             int // -1 = none, mirrors ListBox.SelectedIndex
	SelectedIndexChanged Event[EventArgs]
	// binding is the BindingSource the items come from, if any.
	binding listBinding
}

// NewListBox mirrors `new ListBox { Items = { ... } }`.
func NewListBox(items ...string) *ListBox {
	lb := &ListBox{items: slices.Clone(items), selected: -1}
	surface := &listBoxWidget{}
	w := &surface.List
	w.ExtendBaseWidget(surface)
	w.Length = func() int { return len(lb.items) }
	selectItem := func(id int) {
		if id < 0 || id >= len(lb.items) {
			return
		}
		w.Highlight(id)
		w.Select(id)
	}
	w.CreateItem = func() fyne.CanvasObject { return newSelectionLabel(&lb.ControlBase, selectItem) }
	w.UpdateItem = func(id widget.ListItemID, obj fyne.CanvasObject) {
		text := ""
		if id >= 0 && id < len(lb.items) {
			text = lb.items[id]
		}
		obj.(*selectionLabel[int]).update(id, text)
	}
	// Fyne unselects the old row on every switch. Only an explicit clear
	// should publish a transient -1 to a binding or event handler.
	w.OnSelected = func(id widget.ListItemID) {
		if lb.selected == id {
			return
		}
		lb.selected = id
		lb.SelectedIndexChanged.Fire(lb, EventArgs{})
	}
	lb.w = w
	lb.initGuarded(surface, &surface.inputGuard, 150, 120)
	return lb
}

// Items mirrors ListBox.Items.
func (lb *ListBox) Items() []string { return lb.items }

// SetItems replaces unbound items and clears selection. Bound items follow the source.
func (lb *ListBox) SetItems(items []string) {
	if lb.DataSource() != nil {
		return
	}
	lb.setBoundItems(slices.Clone(items), -1)
}

func (lb *ListBox) setBoundItems(items []string, selected int) {
	lb.items = items
	// Fyne remembers the last selected ID. Updating only lb.selected would
	// make selecting that ID after a reset a no-op.
	if selected != lb.selected {
		lb.SetSelectedIndex(selected)
	} else {
		lb.w.Refresh()
	}
}

func (lb *ListBox) setBoundItem(index int, text string) {
	if index < 0 || index >= len(lb.items) || lb.items[index] == text {
		return
	}
	lb.items[index] = text
	lb.w.RefreshItem(index)
}

// SelectedIndex mirrors ListBox.SelectedIndex (-1 when nothing is selected).
func (lb *ListBox) SelectedIndex() int { return lb.selected }

// SetSelectedIndex selects an item by its zero-based index. A negative
// index clears the selection. An index past the end is ignored.
func (lb *ListBox) SetSelectedIndex(i int) {
	if i >= len(lb.items) {
		return
	}
	if i < 0 {
		if lb.selected >= 0 {
			lb.w.UnselectAll()
			lb.selected = -1
			lb.SelectedIndexChanged.Fire(lb, EventArgs{})
		}
		return
	}
	lb.w.Select(widget.ListItemID(i))
}

// SetSelectedItem selects the first matching item, if present.
func (lb *ListBox) SetSelectedItem(item string) {
	if i := slices.Index(lb.items, item); i >= 0 {
		lb.SetSelectedIndex(i)
	}
}

// SelectedItem mirrors ListBox.SelectedItem ("" when nothing is selected).
func (lb *ListBox) SelectedItem() string {
	if lb.selected < 0 || lb.selected >= len(lb.items) {
		return ""
	}
	return lb.items[lb.selected]
}
