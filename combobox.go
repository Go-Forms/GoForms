package goforms

import (
	"slices"

	"fyne.io/fyne/v2/lang"
	"fyne.io/fyne/v2/widget"
)

// ComboBox mirrors System.Windows.Forms.ComboBox (drop-down list style).
type ComboBox struct {
	ControlBase
	w                    *widget.Select
	selected             int
	SelectedIndexChanged Event[EventArgs]
	binding              listBinding
}

// Fyne 2.8 has no Russian translation for its default select prompt.
func comboPlaceholder() string {
	if russianLocale() {
		return "Выберите значение"
	}
	return lang.L("(Select one)")
}

// NewComboBox mirrors `new ComboBox { Items = { ... } }`.
func NewComboBox(items ...string) *ComboBox {
	cb := &ComboBox{selected: -1}
	cb.w = &widget.Select{Options: slices.Clone(items), PlaceHolder: comboPlaceholder(), OnChanged: func(value string) {
		// Fyne reports a caption for user selections. Prefer distinct display
		// values. Setting an index from code also supports duplicate names.
		cb.selectIndex(slices.Index(cb.w.Options, value))
	}}
	cb.initInteractive(cb.w, 0, 0)
	cb.onInputReset(func() {
		// Select.Hide dismisses its private menu. Preserve the widget's own
		// visibility when only an ancestor changed state.
		if cb.w.Visible() {
			cb.w.Hide()
			cb.w.Show()
		}
	})
	return cb
}

// Items mirrors ComboBox.Items.
func (cb *ComboBox) Items() []string { return cb.w.Options }

// SetItems replaces unbound items and retains the selection if present.
// Bound items follow the source.
func (cb *ComboBox) SetItems(items []string) {
	if cb.DataSource() != nil {
		return
	}
	index := -1
	if cb.selected >= 0 {
		index = slices.Index(items, cb.SelectedItem())
	}
	cb.setBoundItems(slices.Clone(items), index)
}

func (cb *ComboBox) setBoundItems(items []string, selected int) {
	cb.w.Options = items
	cb.selectIndex(selected)
}

func (cb *ComboBox) setBoundItem(index int, text string) {
	if index < 0 || index >= len(cb.w.Options) || cb.w.Options[index] == text {
		return
	}
	cb.w.Options[index] = text
	if index == cb.selected {
		cb.w.Selected = text
	}
	cb.w.Refresh()
}

// SelectedItem returns the current caption or an empty string.
func (cb *ComboBox) SelectedItem() string { return cb.w.Selected }

// SetSelectedItem selects the first option with this caption, if present.
func (cb *ComboBox) SetSelectedItem(s string) {
	if i := slices.Index(cb.w.Options, s); i >= 0 {
		cb.SetSelectedIndex(i)
	}
}

// SelectedIndex returns the current index, or -1 for no selection.
func (cb *ComboBox) SelectedIndex() int { return cb.selected }

// SetSelectedIndex selects an item by index. Pass -1 to clear selection.
func (cb *ComboBox) SetSelectedIndex(i int) {
	if i >= -1 && i < len(cb.w.Options) && i != cb.selected {
		cb.selectIndex(i)
	}
}

func (cb *ComboBox) selectIndex(i int) {
	previous := cb.selected
	cb.selected = i
	cb.w.Selected = ""
	if i >= 0 {
		cb.w.Selected = cb.w.Options[i]
	}
	cb.w.Refresh()
	if previous != i {
		cb.SelectedIndexChanged.Fire(cb, EventArgs{})
	}
}

// SetPlaceholder mirrors ComboBox's empty-selection prompt text.
func (cb *ComboBox) SetPlaceholder(text string) {
	if text == "" {
		text = comboPlaceholder()
	}
	cb.w.PlaceHolder = text
	cb.w.Refresh()
}
