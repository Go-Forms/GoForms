package goforms

import (
	"unicode/utf8"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/widget"
)

// TextBox mirrors System.Windows.Forms.TextBox. Use NewMultilineTextBox
// for paragraphs and NewPasswordTextBox for concealed input.
type TextBox struct {
	ControlBase
	w           *widget.Entry
	TextChanged Event[EventArgs]
}

// NewTextBox mirrors `new TextBox()`.
func NewTextBox() *TextBox {
	return newTextBoxFrom(&widget.Entry{})
}

// NewMultilineTextBox mirrors `new TextBox { Multiline = true }`.
func NewMultilineTextBox() *TextBox {
	return newTextBoxFrom(&widget.Entry{MultiLine: true})
}

// NewPasswordTextBox mirrors `new TextBox { UseSystemPasswordChar = true }`.
func NewPasswordTextBox() *TextBox {
	return newTextBoxFrom(&widget.Entry{Password: true})
}

func newTextBoxFrom(w *widget.Entry) *TextBox {
	t := &TextBox{w: w}
	w.Wrapping = fyne.TextWrap(fyne.TextTruncateClip)
	w.OnChanged = func(s string) {
		t.TextChanged.Fire(t, EventArgs{})
	}
	t.initInteractive(w, 0, 0)
	return t
}

func (t *TextBox) Text() string        { return t.w.Text }
func (t *TextBox) SetText(text string) { t.w.SetText(text) }

// SetPlaceholder mirrors TextBox.PlaceholderText.
func (t *TextBox) SetPlaceholder(text string) {
	t.w.PlaceHolder = text
	t.w.Refresh()
}

// Clear removes all text, including a selection.
func (t *TextBox) Clear() { t.SetText("") }

// AppendText appends text without replacing the existing content.
func (t *TextBox) AppendText(text string) { t.w.Append(text) }

// TextLength counts Unicode code points, so Cyrillic letters count once.
func (t *TextBox) TextLength() int { return utf8.RuneCountInString(t.Text()) }

// SelectAll selects all text. Call Focus first when showing a selection.
func (t *TextBox) SelectAll() { t.w.TypedShortcut(&fyne.ShortcutSelectAll{}) }

// SelectedText returns the selected part of the text.
func (t *TextBox) SelectedText() string { return t.w.SelectedText() }

// Multiline reports whether this text box accepts line breaks.
func (t *TextBox) Multiline() bool { return t.w.MultiLine }

// ReadOnly reports whether the user may select but not edit the text.
func (t *TextBox) ReadOnly() bool { return t.overlay.readOnly }

// SetReadOnly keeps the control focusable and selectable. Application code
// can still use SetText, Clear and AppendText.
func (t *TextBox) SetReadOnly(readOnly bool) {
	t.overlay.readOnly = readOnly
}
