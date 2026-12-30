package goforms

import (
	"fmt"
	"strconv"
	"time"
)

// Use a typed link between a calendar and time.Time. Text round trips
// would discard the location of dates shown without a time or offset.
type boundCalendar interface {
	Value() time.Time
	SetValue(time.Time)
}

// simpleBinding ties one property of one control to one field of the
// current record.
type simpleBinding struct {
	member   string
	property string
	owner    *BindingSource
	stop     func()
	pushing  bool
	err      error
	get      func() string
	set      func(string)
	calendar boundCalendar
}

// Bind mirrors control.DataBindings.Add(property, bindingSource, member):
// the control's property shows the current record's field, and - for a
// control the user can change - writes it back when it changes.
//
// The properties that can be bound are Text (TextBox, MaskedTextBox,
// RichTextBox, Label, LinkLabel), Checked (CheckBox, RadioButton) and Value
// (NumericUpDown, TrackBar, ScrollBar, ProgressBar, DateTimePicker,
// MonthCalendar). MonthCalendar also accepts SelectionStart. Labels,
// RichTextBox and ProgressBar only display the field. Rebinding the same
// editor replaces its previous link. Call Unbind to detach an editor.
func (b *BindingSource) Bind(c Control, property, member string) error {
	if nilControl(c) {
		return fmt.Errorf("cannot bind %q on a nil control", property)
	}
	sb := &simpleBinding{member: member, property: property, owner: b}
	write := func() {
		if sb.pushing || sb.owner == nil || b.position < 0 {
			return
		}
		b.setField(b.position, member, sb.get(), sb)
	}
	onChange := func(e *Event[EventArgs]) {
		sb.stop = e.Subscribe(func(any, EventArgs) { write() })
	}
	parseBool := func(s string) bool { v, _ := strconv.ParseBool(s); return v }
	number := func(get func() float64, set func(float64), changed *Event[EventArgs]) {
		sb.get = func() string { return formatNumericValue(get()) }
		sb.set = func(s string) { v, _ := parseNumericValue(s, 64); set(v) }
		onChange(changed)
	}
	calendar := func(date boundCalendar, changed *Event[EventArgs]) {
		sb.calendar = date
		sb.get = func() string { return formatBindingTime(date.Value()) }
		onChange(changed)
	}

	switch property {
	case "Text":
		switch t := c.(type) {
		case *TextBox:
			sb.get, sb.set = t.Text, t.SetText
			onChange(&t.TextChanged)
		case *MaskedTextBox:
			sb.get, sb.set = t.Text, t.SetText
			onChange(&t.TextChanged)
		case *RichTextBox:
			sb.get, sb.set = t.Text, t.SetText
		case *Label:
			sb.get, sb.set = t.Text, t.SetText
		case *LinkLabel:
			sb.get, sb.set = t.Text, t.SetText
		}
	case "Checked":
		switch t := c.(type) {
		case *CheckBox:
			sb.get = func() string { return strconv.FormatBool(t.Checked()) }
			sb.set = func(s string) { t.SetChecked(parseBool(s)) }
			onChange(&t.CheckedChanged)
		case *RadioButton:
			sb.get = func() string { return strconv.FormatBool(t.Checked()) }
			sb.set = func(s string) { t.SetChecked(parseBool(s)) }
			onChange(&t.CheckedChanged)
		}
	case "Value":
		switch t := c.(type) {
		case *NumericUpDown:
			number(t.Value, t.SetValue, &t.ValueChanged)
		case *TrackBar:
			number(t.Value, t.SetValue, &t.ValueChanged)
		case *ScrollBar:
			number(t.Value, t.SetValue, &t.ValueChanged)
		case *ProgressBar:
			sb.get = func() string { return strconv.Itoa(t.Value()) }
			sb.set = func(s string) { v, _ := strconv.Atoi(s); t.SetValue(v) }
		case *DateTimePicker:
			calendar(t, &t.ValueChanged)
		case *MonthCalendar:
			calendar(t, &t.DateChanged)
		}
	case "SelectionStart":
		if t, ok := c.(*MonthCalendar); ok {
			calendar(t, &t.DateChanged)
		}
	}
	if sb.get == nil {
		return fmt.Errorf("%T has no bindable %q property", c, property)
	}
	// Each supported editor has a single bindable property. A later Bind
	// on that editor replaces the old link even across source instances.
	base := c.(baseProvider).controlBase()
	if old := base.simple; old != nil {
		old.owner.Unbind(c, old.property)
	}
	base.simple = sb
	b.bindings = append(b.bindings, sb)
	b.push(sb)
	return nil
}

// pushAll shows the current record in every bound control.
func (b *BindingSource) pushAll() {
	for _, sb := range b.bindings {
		b.push(sb)
	}
}

func (b *BindingSource) push(sb *simpleBinding) {
	if sb.owner != b || sb.pushing {
		return
	}
	sb.err = nil
	sb.pushing = true
	defer func() { sb.pushing = false }()
	if sb.calendar != nil {
		d := b.calendarValue(sb.member)
		if sb.calendar.Value() != d {
			sb.calendar.SetValue(d)
		}
		return
	}
	if b.position < 0 {
		sb.set("")
		return
	}
	value := b.Field(b.position, sb.member)
	if sb.get() != value {
		sb.set(value)
	}
}

// Unbind disconnects one property and leaves its displayed value intact.
// It returns false when the property does not belong to this source.
func (b *BindingSource) Unbind(c Control, property string) bool {
	target, ok := c.(baseProvider)
	if !ok || nilControl(c) {
		return false
	}
	base := target.controlBase()
	sb := base.simple
	if sb == nil || sb.owner != b || sb.property != property {
		return false
	}
	base.simple = nil
	sb.owner = nil
	if sb.stop != nil {
		sb.stop()
	}
	for i, binding := range b.bindings {
		if binding == sb {
			// pushAll may be inside a TextChanged handler that just unbound
			// another control. Leave its iteration snapshot intact.
			next := make([]*simpleBinding, 0, len(b.bindings)-1)
			next = append(next, b.bindings[:i]...)
			b.bindings = append(next, b.bindings[i+1:]...)
			break
		}
	}
	return true
}

// EndEdit reports the first outstanding conversion error in a bound
// editor. Valid text is written immediately. Invalid text remains editable
// and does not overwrite the record. Check EndEdit before saving or moving
// to another record. ResetCurrentItem discards unfinished input.
func (b *BindingSource) EndEdit() error {
	for _, sb := range b.bindings {
		if sb.err != nil {
			return fmt.Errorf("%s: %w", sb.member, sb.err)
		}
	}
	return nil
}
