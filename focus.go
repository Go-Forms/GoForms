package goforms

import (
	"cmp"
	"slices"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/lang"
)

// An interactive leaf has exactly one Fyne focus target. Extending the
// native widget in place keeps its renderer, cursor and selection logic
// while routing native and keyboard events through the same GoForms control.
type interactiveWidget interface {
	fyne.Widget
	ExtendBaseWidget(fyne.Widget)
}

func (c *ControlBase) initInteractive(w interactiveWidget, width, height float32) {
	c.obj = w
	c.visible, c.enabled, c.tabStop = true, true, true
	c.anchor = AnchorDefault
	c.overlay = &interactionArea{Widget: w, content: w, owner: c}
	c.root = c.overlay
	// Extend before the first MinSize or Refresh creates a renderer.
	w.ExtendBaseWidget(c.overlay)
	if width <= 0 || height <= 0 {
		size := w.MinSize()
		width, height = size.Width, size.Height
	}
	c.bounds = Rect{Width: width, Height: height}
	c.root.Resize(fyne.NewSize(width, height))
}

func (c *ControlBase) parentControl() *ControlBase {
	if c.parent == nil {
		return c.partOf
	}
	if parent, ok := c.parent.owner.(baseProvider); ok {
		return parent.controlBase()
	}
	return nil
}

func (c *ControlBase) acceptsInput() bool {
	for node := c; node != nil; node = node.parentControl() {
		if node.parent != nil {
			if form, ok := node.parent.owner.(*Form); ok && (form.blockedBy != nil || form.closed || form.hidden) {
				return false
			}
		}
		if !node.enabled || !node.visible || (node.activePart != nil && !node.activePart()) {
			return false
		}
	}
	return true
}

func (c *ControlBase) resetInput() {
	if c.parts != nil {
		c.parts.reset.Fire(c.self(), EventArgs{})
	}
	if c.overlay != nil {
		c.overlay.lastTap = time.Time{}
		c.overlay.DragEnd()
	}
	if canvas, target := c.focusTarget(); canvas != nil && target != nil && canvas.Focused() == target {
		canvas.Unfocus()
	}
}

func (c *ControlBase) syncEnabled() {
	enabled := c.Enabled()
	if !enabled {
		c.resetInput()
	}
	if d, ok := c.obj.(disableableWidget); ok {
		enableWidget(d, enabled)
	}
	if c.parts != nil {
		for _, widget := range c.parts.widgets {
			enableWidget(widget, enabled)
		}
	}
	c.eachChild(func(child *ControlBase) {
		if child.enabled {
			child.syncEnabled()
		}
	})
	c.EnabledChanged.Fire(c.self(), EventArgs{})
}

func (c *ControlBase) focusTarget() (fyne.Canvas, fyne.Focusable) {
	var target fyne.Focusable
	if c.overlay != nil {
		target = c.overlay
	} else {
		target, _ = c.obj.(fyne.Focusable)
	}
	if target == nil || c.root == nil {
		return nil, nil
	}
	if form := c.FindForm(); form != nil {
		return form.window.Canvas(), target
	}
	a := fyne.CurrentApp()
	if a == nil || a.Driver() == nil {
		return nil, nil
	}
	return a.Driver().CanvasForObject(c.root), target
}

// Update the native state first. A GotFocus handler can immediately
// transfer focus or disable the control, which can run FocusLost in turn.
func (c *ControlBase) focusGained(w fyne.Focusable) {
	if !c.acceptsInput() {
		return
	}
	if w != nil {
		w.FocusGained()
	}
	c.GotFocus.Fire(c.self(), EventArgs{})
}

func (c *ControlBase) focusLost(w fyne.Focusable) {
	if w != nil {
		w.FocusLost()
	}
	c.LostFocus.Fire(c.self(), EventArgs{})
}

// Focus moves keyboard input to the control and reports whether it succeeded.
// A visible enabled control can be focused explicitly even if TabStop is false.
func (c *ControlBase) Focus() bool {
	if !c.acceptsInput() {
		return false
	}
	canvas, target := c.focusTarget()
	if canvas == nil {
		return false
	}
	c.requestingFocus = true
	defer func() { c.requestingFocus = false }()
	canvas.Focus(target)
	return canvas.Focused() == target
}

// Focused reports whether the control currently has keyboard focus.
func (c *ControlBase) Focused() bool {
	canvas, target := c.focusTarget()
	return canvas != nil && canvas.Focused() == target
}

// Fyne checks Disableable when walking the tab chain. Mouse and touch
// handlers check acceptsInput independently of TabStop.
func (a *interactionArea) Disabled() bool {
	return !a.owner.acceptsInput() || (!a.owner.tabStop && !a.owner.requestingFocus)
}
func (a *interactionArea) Enable()  { a.owner.SetEnabled(true) }
func (a *interactionArea) Disable() { a.owner.SetEnabled(false) }

// Keep multiline entry behaviour for Tab and preserve native clipboard,
// select-all and undo shortcuts on the extended widget.
func (a *interactionArea) AcceptsTab() bool {
	t, ok := a.content.(fyne.Tabbable)
	return ok && t.AcceptsTab()
}
func (a *interactionArea) TypedShortcut(s fyne.Shortcut) {
	if a.readOnly {
		switch s.(type) {
		case *fyne.ShortcutCopy, *fyne.ShortcutSelectAll:
		default:
			return
		}
	}
	if w, ok := a.content.(fyne.Shortcutable); ok && a.owner.acceptsInput() {
		w.TypedShortcut(s)
	}
}

func (a *interactionArea) showReadOnlyMenu(e *fyne.PointEvent) {
	menu := NewContextMenu(
		NewMenuItem(lang.L("Copy")).OnClick(func(any, EventArgs) {
			a.TypedShortcut(&fyne.ShortcutCopy{Clipboard: fyne.CurrentApp().Clipboard()})
		}),
		NewMenuItem(lang.L("Select all")).OnClick(func(any, EventArgs) {
			a.TypedShortcut(&fyne.ShortcutSelectAll{})
		}),
	)
	menu.showAt(a, e.AbsolutePosition)
}

func (a *interactionArea) AccessibilityLabel() string {
	if w, ok := a.content.(fyne.Accessible); ok {
		return w.AccessibilityLabel()
	}
	return a.owner.Name()
}
func (a *interactionArea) AccessibilityRole() fyne.AccessibleRole {
	if w, ok := a.content.(fyne.Accessible); ok {
		return w.AccessibilityRole()
	}
	return fyne.AccessibleRoleContainer
}

func tabIndexOf(ctrl Control) int {
	if t, ok := ctrl.(interface{ TabIndex() int }); ok {
		return t.TabIndex()
	}
	return 0
}

// Fyne traverses the canvas in object order. Keep layout and Controls() in
// insertion order, sorting just the child portion of the visual tree. The
// background, event surface and ties keep their original order.
func (c *childControls) orderTabs() {
	c.tabOrderDirty = true
	c.hasTabOrder = true
	if c.layout.depth == 0 {
		c.applyTabOrder()
	}
}

func (c *childControls) applyTabOrder() {
	if !c.tabOrderDirty {
		return
	}
	c.tabOrderDirty = false
	order := slices.Clone(c.children)
	slices.SortStableFunc(order, func(a, b Control) int { return cmp.Compare(tabIndexOf(a), tabIndexOf(b)) })
	start := len(c.inner.Objects) - len(order)
	for i, child := range order {
		c.inner.Objects[start+i] = child.Object()
	}
}
