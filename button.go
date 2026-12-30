package goforms

import "fyne.io/fyne/v2/widget"

// Button mirrors System.Windows.Forms.Button.
//
// Click is not declared here: it comes from ControlBase's ControlEvents,
// like every other control's, and is raised by the interaction overlay (see
// interaction.go) with real MouseEventArgs. Declaring a second Click here
// would shadow that one and fire twice.
type Button struct {
	ControlBase
	w *widget.Button
}

// NewButton mirrors `new Button { Text = text }`.
func NewButton(text string) *Button {
	b := &Button{}
	b.w = &widget.Button{Text: text}
	b.initInteractive(b.w, 0, 0)
	b.overlay.activate = b.PerformClick
	return b
}

func (b *Button) Text() string        { return b.w.Text }
func (b *Button) SetText(text string) { b.w.SetText(text) }

// PerformClick mirrors Button.PerformClick(): raises Click as if the user
// had clicked, without needing a real UI event. The coordinates report the
// button's centre, since there was no actual pointer position.
func (b *Button) PerformClick() {
	if !b.acceptsInput() {
		return
	}
	bounds := b.Bounds()
	b.Click.Fire(b.self(), MouseEventArgs{
		X:      bounds.Width / 2,
		Y:      bounds.Height / 2,
		Button: MouseButtonLeft,
		Clicks: 1,
	})
}
