package goforms

import (
	"errors"
	"slices"
	"time"
	"unicode"
	"unicode/utf8"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

// --- MaskedTextBox ------------------------------------------------------

// MaskedTextBox mirrors System.Windows.Forms.MaskedTextBox: a text box that
// only accepts input matching a mask.
//
// The mask uses WinForms' own placeholder characters:
//
//	0  a required digit
//	9  an optional digit
//	L  a required letter
//	?  an optional letter
//	A  a required letter or digit
//	a  an optional letter or digit
//	&  a required printable character
//	C  an optional printable character
//	#  an optional digit, space or sign
//
// Anything else in the mask is a literal the user cannot overwrite. Unlike
// WinForms this validates rather than auto-inserting literals as you type,
// because Fyne's Entry gives no hook to rewrite the caret mid-edit.
type MaskedTextBox struct {
	ControlBase
	w         *widget.Entry
	mask      string
	completed bool

	// TextChanged mirrors MaskedTextBox.TextChanged.
	TextChanged Event[EventArgs]
	// MaskCompleted fires when the text first satisfies the whole mask,
	// mirroring MaskedTextBox.MaskInputRejected's happier counterpart.
	MaskCompleted Event[EventArgs]
}

// NewMaskedTextBox mirrors `new MaskedTextBox { Mask = mask }`.
func NewMaskedTextBox(mask string) *MaskedTextBox {
	m := &MaskedTextBox{mask: mask}
	w := &widget.Entry{Wrapping: fyne.TextWrap(fyne.TextTruncateClip)}
	w.Validator = func(s string) error {
		if s == "" || matchesMask(s, m.mask) {
			return nil
		}
		return errors.New("does not match " + m.mask)
	}
	w.OnChanged = func(string) {
		m.TextChanged.Fire(m.self(), EventArgs{})
		m.updateCompletion()
	}
	m.w = w
	m.completed = m.IsMaskCompleted()
	m.initInteractive(w, 160, 30)
	return m
}

// Mask mirrors MaskedTextBox.Mask.
func (m *MaskedTextBox) Mask() string { return m.mask }

// SetMask mirrors MaskedTextBox.Mask = value and revalidates the text.
func (m *MaskedTextBox) SetMask(mask string) {
	m.mask = mask
	m.w.Validate()
	m.updateCompletion()
}

func (m *MaskedTextBox) Text() string { return m.w.Text }

func (m *MaskedTextBox) SetText(s string) { m.w.SetText(s) }

// SetPlaceholder mirrors the greyed-out prompt text.
func (m *MaskedTextBox) SetPlaceholder(s string) { m.w.SetPlaceHolder(s) }

// IsMaskCompleted mirrors MaskedTextBox.MaskCompleted: every required
// position is filled.
func (m *MaskedTextBox) IsMaskCompleted() bool {
	_, complete := maskState(m.w.Text, m.mask)
	return complete
}

// Update the flag before notifying listeners. A handler can itself update
// the mask or the text without firing completion for the same transition.
func (m *MaskedTextBox) updateCompletion() {
	was := m.completed
	m.completed = m.IsMaskCompleted()
	if m.completed && !was {
		m.MaskCompleted.Fire(m.self(), EventArgs{})
	}
}

func matchesMask(text, mask string) bool {
	valid, _ := maskState(text, mask)
	return valid
}

// Compare characters, not byte offsets. A space skips an optional position
// in the middle; optional positions at the end can be omitted entirely.
func maskState(text, mask string) (valid, complete bool) {
	if mask == "" {
		return true, true
	}
	for _, spec := range mask {
		if text == "" {
			switch spec {
			case '9', '?', 'a', '#', 'C':
				continue
			default:
				return true, false
			}
		}
		r, n := utf8.DecodeRuneInString(text)
		if !maskAccepts(spec, r) {
			return false, false
		}
		text = text[n:]
	}
	return text == "", text == ""
}

func maskAccepts(spec, r rune) bool {
	digit := r >= '0' && r <= '9'
	switch spec {
	case '0':
		return digit
	case '9':
		return digit || r == ' '
	case 'L':
		return unicode.IsLetter(r)
	case '?':
		return r == ' ' || unicode.IsLetter(r)
	case 'A', 'a':
		return digit || unicode.IsLetter(r) || (spec == 'a' && r == ' ')
	case '&', 'C':
		return unicode.IsPrint(r)
	case '#':
		return digit || r == ' ' || r == '+' || r == '-'
	default:
		return r == spec
	}
}

// --- RichTextBox --------------------------------------------------------

// RichTextBox mirrors System.Windows.Forms.RichTextBox in its read-mostly
// role: formatted, scrollable text.
//
// Formatting is expressed as Markdown rather than RTF, because that is what
// Fyne's widget.RichText parses. SetRtf is deliberately absent instead of
// present-but-broken.
type RichTextBox struct {
	ControlBase
	rich   *widget.RichText
	scroll *container.Scroll
	source string
}

// NewRichTextBox mirrors `new RichTextBox { Text = text }`, taking Markdown.
func NewRichTextBox(markdown string) *RichTextBox {
	rich := widget.NewRichTextFromMarkdown(markdown)
	rich.Wrapping = fyne.TextWrapWord
	scroll := container.NewScroll(rich)

	r := &RichTextBox{rich: rich, scroll: scroll, source: markdown}
	r.initBaseComposite(scroll, 300, 150)
	return r
}

// Text mirrors RichTextBox.Text: the Markdown source, not the rendered form.
func (r *RichTextBox) Text() string { return r.source }

// SetText replaces the content, re-parsing it as Markdown.
func (r *RichTextBox) SetText(markdown string) {
	r.source = markdown
	r.rich.ParseMarkdown(markdown)
}

// AppendText mirrors RichTextBox.AppendText.
func (r *RichTextBox) AppendText(markdown string) {
	r.SetText(r.source + markdown)
}

// SetWordWrap mirrors RichTextBox.WordWrap.
func (r *RichTextBox) SetWordWrap(on bool) {
	if on {
		r.rich.Wrapping = fyne.TextWrapWord
	} else {
		r.rich.Wrapping = fyne.TextWrapOff
	}
	r.rich.Refresh()
}

// ScrollToBottom mirrors scrolling a log-style RichTextBox to its end.
func (r *RichTextBox) ScrollToBottom() { r.scroll.ScrollToBottom() }

// --- CheckedListBox -----------------------------------------------------

// CheckedListBox mirrors System.Windows.Forms.CheckedListBox: a list whose
// items each carry a checkbox.
type CheckedListBox struct {
	ControlBase
	group  *widget.CheckGroup
	scroll *container.Scroll

	// ItemCheck mirrors CheckedListBox.ItemCheck.
	ItemCheck Event[EventArgs]
}

// NewCheckedListBox mirrors `new CheckedListBox { Items = { ... } }`.
func NewCheckedListBox(items ...string) *CheckedListBox {
	c := &CheckedListBox{}
	g := widget.NewCheckGroup(slices.Clone(items), func([]string) {
		c.ItemCheck.Fire(c.self(), EventArgs{})
	})
	scroll := container.NewScroll(g)

	c.group = g
	c.scroll = scroll
	c.initBaseComposite(scroll, 180, 140)
	c.ownWidgets(g)
	return c
}

// Items mirrors CheckedListBox.Items.
func (c *CheckedListBox) Items() []string { return slices.Clone(c.group.Options) }

// SetItems replaces the items and clears the checked state.
func (c *CheckedListBox) SetItems(items []string) {
	c.group.Options = slices.Clone(items)
	c.group.Selected = nil
	c.group.Refresh()
}

// CheckedItems mirrors CheckedListBox.CheckedItems.
func (c *CheckedListBox) CheckedItems() []string { return slices.Clone(c.group.Selected) }

// SetChecked ticks or unticks one item by value.
func (c *CheckedListBox) SetChecked(item string, checked bool) {
	if !slices.Contains(c.group.Options, item) || c.IsChecked(item) == checked {
		return
	}
	sel := make([]string, 0, len(c.group.Selected)+1)
	for _, s := range c.group.Selected {
		if s != item {
			sel = append(sel, s)
		}
	}
	if checked {
		sel = append(sel, item)
	}
	c.group.SetSelected(sel)
}

// IsChecked reports whether an item is ticked.
func (c *CheckedListBox) IsChecked(item string) bool {
	for _, s := range c.group.Selected {
		if s == item {
			return true
		}
	}
	return false
}

// --- MonthCalendar ------------------------------------------------------

// MonthCalendar mirrors System.Windows.Forms.MonthCalendar: a full month
// grid the user picks a date from, as opposed to DateTimePicker's dropdown.
type MonthCalendar struct {
	ControlBase
	cal      *widget.Calendar
	holder   *fyne.Container
	selected time.Time

	// DateChanged mirrors MonthCalendar.DateChanged.
	DateChanged Event[EventArgs]
}

// NewMonthCalendar mirrors `new MonthCalendar()` showing the given month.
func NewMonthCalendar(shown time.Time) *MonthCalendar {
	m := &MonthCalendar{selected: shown}
	// The grid lives inside a container the control owns, rather than being
	// the control's object itself: widget.Calendar takes its month in the
	// constructor and has no setter, so showing a different month means
	// building a new one - and whatever is parented into a form has to stay
	// the same object across that swap, or the form goes on drawing the grid
	// that was replaced. See SetValue.
	m.holder = container.NewStack(m.newGrid(shown))
	w, h := m.fitted(260, 240)
	m.initGuarded(m.holder, nil, w, h)
	return m
}

// newGrid builds a calendar for one month, wired to report picks.
func (m *MonthCalendar) newGrid(shown time.Time) *widget.Calendar {
	cal := widget.NewCalendar(shown, func(t time.Time) {
		if !m.acceptsInput() {
			return
		}
		m.selected = t
		m.DateChanged.Fire(m.self(), EventArgs{})
	})
	m.cal = cal
	return cal
}

// fitted raises a requested size to what one month grid actually needs.
//
// Fyne's Calendar reserves six week rows whatever month is shown, and simply
// draws itself clipped when given less room - there is no scrolling and no
// complaint, so the bottom row of days is on screen but outside the control
// and nothing there can be clicked. Since a MonthCalendar cannot usefully be
// smaller than one month either (WinForms will not resize it below one month
// block), the honest answer to "make it 240 tall" is to make it as tall as a
// month and let the layout deal with it.
func (m *MonthCalendar) fitted(w, h float32) (float32, float32) {
	if m.cal == nil {
		return w, h
	}
	min := m.cal.MinSize()
	if min.Width > w {
		w = min.Width
	}
	if min.Height > h {
		h = min.Height
	}
	return w, h
}

// MinimumSize reports the smallest size at which every day of the month is
// reachable - the floor SetBounds enforces.
func (m *MonthCalendar) MinimumSize() (width, height float32) {
	return m.fitted(0, 0)
}

// SetBounds shadows ControlBase.SetBounds to keep the control at least one
// month tall; see fitted.
func (m *MonthCalendar) SetBounds(x, y, w, h float32) {
	fw, fh := m.fitted(w, h)
	m.ControlBase.SetBounds(x, y, fw, fh)
}

func (m *MonthCalendar) SetSize(w, h float32) {
	m.SetBounds(m.Bounds().X, m.Bounds().Y, w, h)
}

// SelectionStart mirrors MonthCalendar.SelectionStart (single selection).
func (m *MonthCalendar) SelectionStart() time.Time { return m.selected }

// Value is an alias for SelectionStart, matching how most code reads it.
func (m *MonthCalendar) Value() time.Time { return m.selected }

// SetValue mirrors MonthCalendar.SetDate: it selects a date and shows the
// month it falls in. It does not fire DateChanged - like every other setter
// here, a value the program set is not a value the user picked.
func (m *MonthCalendar) SetValue(t time.Time) {
	m.selected = t
	if m.holder == nil {
		return
	}
	m.holder.Objects = []fyne.CanvasObject{m.newGrid(t)}
	m.holder.Refresh()
}

// SetSelectionStart is the WinForms spelling of SetValue.
func (m *MonthCalendar) SetSelectionStart(t time.Time) { m.SetValue(t) }

// --- DomainUpDown -------------------------------------------------------

// DomainUpDown mirrors System.Windows.Forms.DomainUpDown: a spinner that
// steps through a list of strings rather than numbers.
type DomainUpDown struct {
	ControlBase
	label *widget.Label
	items []string
	index int

	// SelectedItemChanged mirrors DomainUpDown.SelectedItemChanged.
	SelectedItemChanged Event[EventArgs]
}

// NewDomainUpDown mirrors `new DomainUpDown { Items = { ... } }`.
func NewDomainUpDown(items ...string) *DomainUpDown {
	d := &DomainUpDown{items: slices.Clone(items), index: -1}
	if len(items) > 0 {
		d.index = 0
	}

	d.label = widget.NewLabel(d.SelectedItem())
	up := widget.NewButton("▲", func() { d.step(-1) })
	down := widget.NewButton("▼", func() { d.step(1) })

	spin := container.NewVBox(up, down)
	row := container.NewBorder(nil, nil, nil, spin, d.label)

	d.initBaseComposite(row, 160, 48)
	d.ownWidgets(up, down)
	return d
}

func (d *DomainUpDown) step(by int) {
	if len(d.items) == 0 {
		return
	}
	// WinForms wraps at both ends when Wrap is on; wrapping unconditionally
	// keeps a small spinner usable without another flag to discover.
	d.SetSelectedIndex((d.index + by + len(d.items)) % len(d.items))
}

// Items mirrors DomainUpDown.Items.
func (d *DomainUpDown) Items() []string { return slices.Clone(d.items) }

// SetItems replaces the list and selects its first entry.
func (d *DomainUpDown) SetItems(items []string) {
	previous, value := d.index, d.SelectedItem()
	d.items = slices.Clone(items)
	d.index = -1
	if len(items) > 0 {
		d.index = 0
	}
	d.label.SetText(d.SelectedItem())
	if previous != d.index || value != d.SelectedItem() {
		d.SelectedItemChanged.Fire(d.self(), EventArgs{})
	}
}

// SelectedIndex mirrors DomainUpDown.SelectedIndex (-1 when empty).
func (d *DomainUpDown) SelectedIndex() int { return d.index }

// SetSelectedIndex mirrors DomainUpDown.SelectedIndex = value.
func (d *DomainUpDown) SetSelectedIndex(i int) {
	if i == d.index || i < 0 || i >= len(d.items) {
		return
	}
	d.index = i
	d.label.SetText(d.SelectedItem())
	d.SelectedItemChanged.Fire(d.self(), EventArgs{})
}

// SelectedItem mirrors DomainUpDown.SelectedItem ("" when empty).
func (d *DomainUpDown) SelectedItem() string {
	if d.index < 0 || d.index >= len(d.items) {
		return ""
	}
	return d.items[d.index]
}

// --- ScrollBar ----------------------------------------------------------

// ScrollBar mirrors System.Windows.Forms.HScrollBar / VScrollBar: a
// standalone scrollbar you drive yourself, for scrolling something GoForms
// isn't managing.
//
// It is built on widget.Slider, which is the closest thing Fyne offers; the
// visual is a slider rather than a classic scrollbar with arrow buttons.
type ScrollBar struct {
	ControlBase
	w *widget.Slider

	// ValueChanged mirrors ScrollBar.ValueChanged / Scroll.
	ValueChanged Event[EventArgs]
}

// NewHScrollBar mirrors `new HScrollBar { Minimum = min, Maximum = max }`.
func NewHScrollBar(min, max float64) *ScrollBar { return newScrollBar(min, max, widget.Horizontal) }

// NewVScrollBar mirrors `new VScrollBar { Minimum = min, Maximum = max }`.
func NewVScrollBar(min, max float64) *ScrollBar { return newScrollBar(min, max, widget.Vertical) }

func newScrollBar(min, max float64, orient widget.Orientation) *ScrollBar {
	s := &ScrollBar{}
	w := rangeSlider(min, max, orient)
	w.OnChanged = func(float64) {
		s.ValueChanged.Fire(s.self(), EventArgs{})
	}
	s.w = w
	if orient == widget.Vertical {
		s.initInteractive(w, 20, 150)
	} else {
		s.initInteractive(w, 150, 20)
	}
	return s
}

// Value mirrors ScrollBar.Value.
func (s *ScrollBar) Value() float64 { return s.w.Value }

// SetValue mirrors ScrollBar.Value = v.
func (s *ScrollBar) SetValue(v float64) {
	if finite(v) {
		s.w.SetValue(v)
	}
}

// SetRange mirrors setting Minimum and Maximum together.
func (s *ScrollBar) SetRange(min, max float64) {
	setSliderRange(s.w, min, max)
}

// SetSmallChange mirrors ScrollBar.SmallChange: the step per arrow/keypress.
func (s *ScrollBar) SetSmallChange(step float64) {
	if !finite(step) || step < 0 {
		return
	}
	s.w.Step = step
	s.w.Refresh()
}

// --- ToolTip ------------------------------------------------------------

// ToolTip mirrors System.Windows.Forms.ToolTip: hover text attached to
// controls.
//
// It uses MouseEnter and MouseLeave, so a composite that handles input
// entirely in its children may not receive hover events.
type ToolTip struct {
	texts   map[Control]string
	links   map[Control]subscriptions
	current Control
	popup   *widget.PopUp
}

// NewToolTip mirrors `new ToolTip()`.
func NewToolTip() *ToolTip {
	return &ToolTip{texts: map[Control]string{}, links: map[Control]subscriptions{}}
}

// GetToolTip returns the assigned text or an empty string.
func (t *ToolTip) GetToolTip(c Control) string { return t.texts[c] }

// RemoveAll clears the hints and detaches all event handlers.
func (t *ToolTip) RemoveAll() {
	for c := range t.links {
		t.SetToolTip(c, "")
	}
}

// SetToolTip changes a hint in place. Empty text hides the hint and
// releases both the stored control and its event subscriptions.
func (t *ToolTip) SetToolTip(c Control, text string) {
	if c == nil {
		return
	}
	if text == "" {
		if t.current == c {
			t.hide()
		}
		links := t.links[c]
		links.disconnect()
		delete(t.links, c)
		delete(t.texts, c)
		return
	}
	base, ok := c.(baseProvider)
	if !ok {
		return
	}
	t.texts[c] = text
	if _, wired := t.links[c]; wired {
		if t.current == c {
			t.show(c)
		}
		return
	}
	b := base.controlBase()
	hide := func(any, EventArgs) {
		if t.current == c {
			t.hide()
		}
	}
	t.links[c] = subscriptions{
		b.MouseEnter.Subscribe(func(any, EventArgs) { t.show(c) }),
		b.MouseLeave.Subscribe(hide),
		b.onInputReset(func() { hide(c, EventArgs{}) }),
	}
}

func (t *ToolTip) show(c Control) {
	text, ok := t.texts[c]
	if !ok || !c.(baseProvider).controlBase().acceptsInput() {
		return
	}
	canvas := fyne.CurrentApp().Driver().CanvasForObject(c.Object())
	if canvas == nil {
		return
	}
	t.hide()

	label := widget.NewLabel(text)
	t.popup = widget.NewPopUp(label, canvas)
	t.current = c
	t.popup.ShowAtRelativePosition(fyne.NewPos(0, c.Bounds().Height+4), c.Object())
}

func (t *ToolTip) hide() {
	if t.popup != nil {
		t.popup.Hide()
		t.popup = nil
		t.current = nil
	}
}

// --- ImageList ----------------------------------------------------------

// ImageList mirrors System.Windows.Forms.ImageList: a named set of images
// other controls draw from.
type ImageList struct {
	images map[string]fyne.Resource
	order  []string
}

// NewImageList mirrors `new ImageList()`.
func NewImageList() *ImageList {
	return &ImageList{images: map[string]fyne.Resource{}}
}

// Add mirrors imageList.Images.Add(key, image).
func (l *ImageList) Add(key string, res fyne.Resource) {
	if _, exists := l.images[key]; !exists {
		l.order = append(l.order, key)
	}
	l.images[key] = res
}

// Get returns the image for a key, or nil.
func (l *ImageList) Get(key string) fyne.Resource { return l.images[key] }

// Keys lists the keys in insertion order, mirroring ImageList.Images.Keys.
func (l *ImageList) Keys() []string {
	out := make([]string, len(l.order))
	copy(out, l.order)
	return out
}

// Count mirrors ImageList.Images.Count.
func (l *ImageList) Count() int { return len(l.images) }

// Remove mirrors imageList.Images.RemoveByKey(key).
func (l *ImageList) Remove(key string) {
	if _, ok := l.images[key]; !ok {
		return
	}
	delete(l.images, key)
	for i, k := range l.order {
		if k == key {
			l.order = append(l.order[:i], l.order[i+1:]...)
			break
		}
	}
}
