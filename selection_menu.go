package goforms

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/widget"
)

// Fyne hit-tests both mouse buttons against the deepest interactive
// object. A handler only on a list would miss the taps owned by its rows.
// Keep the row's current ID on the reusable label and leave native scrolling,
// branch toggles and primary selection with the underlying collection.
type selectionLabel[ID comparable] struct {
	widget.Label
	owner      *ControlBase
	item       ID
	selectItem func(ID)
}

func newSelectionLabel[ID comparable](owner *ControlBase, selectItem func(ID)) *selectionLabel[ID] {
	row := &selectionLabel[ID]{owner: owner, selectItem: selectItem}
	row.ExtendBaseWidget(row)
	return row
}

func (row *selectionLabel[ID]) update(item ID, text string) {
	row.item = item
	if row.Text != text {
		row.SetText(text)
	}
}

func (row *selectionLabel[ID]) Tapped(*fyne.PointEvent) {
	if !row.owner.acceptsInput() {
		return
	}
	id := row.item
	if !fyne.CurrentDevice().IsMobile() {
		row.owner.Focus()
	}
	if row.owner.acceptsInput() {
		row.selectItem(id)
	}
}

func (row *selectionLabel[ID]) TappedSecondary(e *fyne.PointEvent) {
	base := fyne.CurrentApp().Driver().AbsolutePositionForObject(row.owner.Object())
	row.owner.selectionMenu(e.AbsolutePosition.Subtract(base), e.AbsolutePosition)
}

func (g *inputGuard) TappedSecondary(e *fyne.PointEvent) {
	g.owner.selectionMenu(e.Position, e.AbsolutePosition)
}

func (c *ControlBase) selectionMenu(pos, abs fyne.Position) {
	if !c.acceptsInput() {
		return
	}
	c.MouseUp.Fire(c.self(), MouseEventArgs{Button: MouseButtonRight, Clicks: 1, X: pos.X, Y: pos.Y})
	if c.acceptsInput() {
		c.ctxMenu.showAt(c.Object(), abs)
	}
}

// ContextMenuSupported reports support on rows and the list surface.
func (*ListBox) ContextMenuSupported() bool { return true }

// ContextMenuSupported reports support on rows and the report surface.
func (*ListView) ContextMenuSupported() bool { return true }

// ContextMenuSupported reports support on node labels and the tree surface.
// The disclosure arrow belongs to the underlying branch toggle.
func (*TreeView) ContextMenuSupported() bool { return true }
