package goforms

import (
	"slices"

	"fyne.io/fyne/v2"
)

// A form, a panel and a layout panel have the same child ownership rules.
// Only the arrangement and the cell metadata of TableLayoutPanel differ.
type childHost interface {
	arrangeHost
	AddControl(Control)
	RemoveControl(Control)
}

type childControls struct {
	inner         *fyne.Container
	children      []Control
	owner         childHost
	layout        *hostLayout
	tabOrderDirty bool
	hasTabOrder   bool
}

func (c *childControls) initChildren(owner childHost, inner *fyne.Container, onSize func(fyne.Size)) {
	c.owner, c.inner = owner, inner
	c.layout = newHostLayout(owner, onSize)
	inner.Layout = c.layout
	if b, ok := owner.(baseProvider); ok {
		b.controlBase().childHost = c
	}
}

func (c *childControls) childSurface() *fyne.Container { return c.inner }

func (c *childControls) arrangeControls() []Control { return c.children }

// Controls returns a snapshot in insertion order.
func (c *childControls) Controls() []Control {
	return slices.Clone(c.children)
}

// AddControl places a control in this container, in parent coordinates.
// A control already belonging to another GoForms parent is moved here.
func (c *childControls) AddControl(ctrl Control) {
	if c.adopt(ctrl) {
		c.addObject(ctrl)
	}
}

func (c *childControls) addObject(ctrl Control) {
	c.inner.Add(ctrl.Object())
	if c.hasTabOrder || tabIndexOf(ctrl) != 0 {
		c.orderTabs()
	}
	if target, ok := ctrl.(baseProvider); ok && !target.controlBase().Enabled() {
		target.controlBase().syncEnabled()
	}
}

// adopt updates ownership before adding the object triggers layout. A
// table also records the destination cell before the first layout pass.
func (c *childControls) adopt(ctrl Control) bool {
	if nilControl(ctrl) {
		return false
	}
	if item, ok := ctrl.(baseProvider); ok {
		base := item.controlBase()
		if base.parent == c || base.partOf != nil {
			return false
		}
		if owner, ok := c.owner.(baseProvider); ok {
			for ancestor := owner.controlBase(); ancestor != nil; ancestor = ancestor.parentControl() {
				if ancestor == base {
					return false // no cycles through panels, pages or split panes
				}
			}
		}
		if base.parent != nil {
			base.parent.owner.RemoveControl(ctrl)
		}
		base.parent = c
		base.baseGeom.valid = false
	}
	if sa, ok := ctrl.(selfAware); ok {
		sa.setSelf(ctrl)
	}
	c.children = append(c.children, ctrl)
	return true
}

// AddControls is the equivalent of Controls.AddRange. The children are
// added in argument order and arranged in a single pass.
func (c *childControls) AddControls(controls ...Control) {
	c.SuspendLayout()
	defer c.ResumeLayout()
	for _, ctrl := range controls {
		c.owner.AddControl(ctrl)
	}
}

// RemoveControl detaches a control without disposing it.
func (c *childControls) RemoveControl(ctrl Control) {
	for i, child := range c.children {
		if child != ctrl {
			continue
		}
		c.children = slices.Delete(c.children, i, i+1)
		if b, ok := ctrl.(baseProvider); ok {
			base := b.controlBase()
			wasEnabled := base.Enabled()
			base.resetSubtree()
			base.parent = nil
			if base.Enabled() != wasEnabled {
				base.syncEnabled()
			}
		}
		c.inner.Remove(ctrl.Object())
		return
	}
}

// SuspendLayout postpones layout for this parent only. Calls nest.
// Pair each call with ResumeLayout, normally using defer.
func (c *childControls) SuspendLayout() {
	c.layout.depth++
}

// ResumeLayout releases one suspension. The outermost call applies any
// pending changes. ResumeLayout(false) leaves them for PerformLayout or
// the next layout request.
func (c *childControls) ResumeLayout(performLayout ...bool) {
	if c.layout.depth == 0 {
		return
	}
	c.layout.depth--
	if c.layout.depth == 0 {
		c.applyTabOrder()
	}
	if c.layout.depth == 0 && c.layout.dirty && (len(performLayout) == 0 || performLayout[0]) {
		c.PerformLayout()
	}
}

// PerformLayout repositions the children using the current client area,
// even if neither the size nor the number of children has changed.
func (c *childControls) PerformLayout() {
	c.layout.dirty = true
	c.layout.Layout(c.inner.Objects, c.inner.Size())
}
