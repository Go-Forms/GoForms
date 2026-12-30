package goforms

import "slices"

// Editing the local options of a bound list would leave its indices out of
// sync with the source. Mutate the BindingSource instead.
type itemList interface {
	Items() []string
	SelectedIndex() int
	DataSource() *BindingSource
	setBoundItems(items []string, selected int)
}

func appendItems(list itemList, items []string) int {
	if len(items) == 0 || list.DataSource() != nil {
		return -1
	}
	old := list.Items()
	list.setBoundItems(append(old, items...), list.SelectedIndex())
	return len(old)
}

func removeItem(list itemList, index int) bool {
	items := list.Items()
	if list.DataSource() != nil || index < 0 || index >= len(items) {
		return false
	}
	selected := list.SelectedIndex()
	if selected == index {
		selected = -1
	} else if index < selected {
		selected--
	}
	list.setBoundItems(slices.Delete(items, index, index+1), selected)
	return true
}

func clearItems(list itemList) {
	if list.DataSource() == nil {
		list.setBoundItems(nil, -1)
	}
}

// AddItem appends to an unbound list and returns the new index, or -1 when bound.
func (lb *ListBox) AddItem(item string) int { return lb.AddItems(item) }

// AddItems appends all items in one refresh. It returns the first new index
// or -1 if nothing was added.
func (lb *ListBox) AddItems(items ...string) int { return appendItems(lb, items) }

// RemoveAt deletes one unbound item and keeps the selected item if possible.
func (lb *ListBox) RemoveAt(index int) bool { return removeItem(lb, index) }

// Clear removes the items and selection from an unbound list.
func (lb *ListBox) Clear() { clearItems(lb) }

// AddItem appends an option and returns the new index, or -1 when bound.
func (cb *ComboBox) AddItem(item string) int { return cb.AddItems(item) }

// AddItems appends all options in one refresh. It returns the first new index
// or -1 if nothing was added.
func (cb *ComboBox) AddItems(items ...string) int { return appendItems(cb, items) }

// RemoveAt deletes one unbound option and keeps the selected item if possible.
func (cb *ComboBox) RemoveAt(index int) bool { return removeItem(cb, index) }

// Clear removes all options and the selection from an unbound drop-down.
func (cb *ComboBox) Clear() { clearItems(cb) }
