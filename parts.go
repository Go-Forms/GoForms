package goforms

// A split pane or tab page is a permanent part of a composite. It has a
// parent for focus, input and enabled state, but it does not participate in
// the AddControl / RemoveControl layout of an ordinary child collection.
type compositeParts struct {
	controls []*ControlBase
	widgets  []disableableWidget
	reset    Event[EventArgs]
}

func (c *ControlBase) ensureParts() *compositeParts {
	if c.parts == nil {
		c.parts = &compositeParts{}
	}
	return c.parts
}

// Overlays live on the canvas, outside their control's subtree. Popups
// need explicit dismissal when an ancestor hides or leaves the active tab.
func (c *ControlBase) onInputReset(fn func()) func() {
	return c.ensureParts().reset.Subscribe(func(any, EventArgs) { fn() })
}

func (c *ControlBase) ownPart(part baseProvider, active func() bool) {
	parts := c.ensureParts()
	child := part.controlBase()
	child.partOf, child.activePart = c, active
	parts.controls = append(parts.controls, child)
}

func (c *ControlBase) ownWidgets(widgets ...disableableWidget) {
	parts := c.ensureParts()
	parts.widgets = append(parts.widgets, widgets...)
	if !c.Enabled() {
		for _, w := range widgets {
			w.Disable()
		}
	}
}

func enableWidget(w disableableWidget, enabled bool) {
	if enabled {
		w.Enable()
	} else {
		w.Disable()
	}
}

func (c *ControlBase) eachChild(fn func(*ControlBase)) {
	if c.childHost != nil {
		for _, child := range c.childHost.children {
			if p, ok := child.(baseProvider); ok {
				fn(p.controlBase())
			}
		}
	}
	if c.parts != nil {
		for _, part := range c.parts.controls {
			fn(part)
		}
	}
}

func (c *ControlBase) resetSubtree() {
	c.resetInput()
	c.eachChild((*ControlBase).resetSubtree)
}
