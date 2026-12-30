package goforms

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

// Fyne's list, tree and table delegate taps to their rows and have no
// Disable method. Keep the native renderer and its row interactions. Only
// a disabled control has a visible input blocker. The same guard excludes
// disabled and non-tab-stop controls from keyboard traversal.
type inputGuard struct {
	owner *ControlBase
	shade *modalShade
}

func (c *ControlBase) initGuarded(obj fyne.CanvasObject, guard *inputGuard, w, h float32) {
	c.initBaseComposite(obj, w, h)
	if guard == nil {
		guard = &inputGuard{}
		c.ownWidgets(guard)
	}
	guard.owner = c
	guard.shade = newModalShade()
	guard.shade.Hide()
	c.root = container.NewStack(obj, guard.shade)
	c.root.Resize(fyne.NewSize(w, h))
}

func (g *inputGuard) Enable()  { g.shade.Hide() }
func (g *inputGuard) Disable() { g.shade.Show() }
func (g *inputGuard) Disabled() bool {
	return g.owner != nil && (!g.owner.acceptsInput() || !g.owner.tabStop && !g.owner.requestingFocus)
}

// Extend before creating the first renderer so Fyne focuses the same
// object that owns the input guard.
type listBoxWidget struct {
	widget.List
	inputGuard
}
type listViewWidget struct {
	widget.Table
	inputGuard
}
type treeViewWidget struct {
	widget.Tree
	inputGuard
}

// The native selection widgets use TypedKey for navigation. Preserve that
// behavior after the form and control have had a chance to handle the key.
func (g *inputGuard) typedKey(w fyne.Focusable, e *fyne.KeyEvent) {
	if g.owner.dispatchKey(currentKeyArgs(e.Name, 0)) {
		return
	}
	if e.Name == fyne.KeyEscape {
		if f := g.owner.FindForm(); f != nil && f.dialogKey(e.Name) {
			return
		}
	}
	w.TypedKey(e)
}
func (g *inputGuard) typedRune(w fyne.Focusable, r rune) {
	if !g.owner.dispatchRune(r) {
		w.TypedRune(r)
	}
}

// desktop.Keyable: TypedKey already emits the down event.
func (g *inputGuard) KeyDown(*fyne.KeyEvent) {}
func (g *inputGuard) KeyUp(e *fyne.KeyEvent) {
	if g.owner.acceptsInput() {
		g.owner.KeyUp.Fire(g.owner.self(), currentKeyArgs(e.Name, 0))
	}
}

func (w *listBoxWidget) TypedKey(e *fyne.KeyEvent) { w.typedKey(&w.List, e) }
func (w *listBoxWidget) TypedRune(r rune)          { w.typedRune(&w.List, r) }
func (w *listBoxWidget) FocusGained()              { w.owner.focusGained(&w.List) }
func (w *listBoxWidget) FocusLost()                { w.owner.focusLost(&w.List) }

func (w *listViewWidget) TypedKey(e *fyne.KeyEvent) { w.typedKey(&w.Table, e) }
func (w *listViewWidget) TypedRune(r rune)          { w.typedRune(&w.Table, r) }
func (w *listViewWidget) FocusGained()              { w.owner.focusGained(&w.Table) }
func (w *listViewWidget) FocusLost()                { w.owner.focusLost(&w.Table) }

func (w *treeViewWidget) TypedKey(e *fyne.KeyEvent) { w.typedKey(&w.Tree, e) }
func (w *treeViewWidget) TypedRune(r rune)          { w.typedRune(&w.Tree, r) }
func (w *treeViewWidget) FocusGained()              { w.owner.focusGained(&w.Tree) }
func (w *treeViewWidget) FocusLost()                { w.owner.focusLost(&w.Tree) }
