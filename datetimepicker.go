package goforms

import (
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/widget"
)

// dateTimePickerFormat is the display format used by the picker's button
// label, mirroring a DateTimePicker.Format of "yyyy-MM-dd".
const dateTimePickerFormat = "2006-01-02"

// DateTimePicker mirrors System.Windows.Forms.DateTimePicker. Fyne has no
// compact native date-picker in this version, only widget.Calendar (a full
// grid). This builds the compact WinForms look as a composite: a Button
// showing the currently selected date that, when clicked, opens a Calendar
// in a popup and closes it once a date is chosen.
type DateTimePicker struct {
	ControlBase
	btn   *widget.Button
	popup *widget.PopUp
	value time.Time

	ValueChanged Event[EventArgs]
}

// NewDateTimePicker mirrors `new DateTimePicker { Value = initial }`.
func NewDateTimePicker(initial time.Time) *DateTimePicker {
	d := &DateTimePicker{value: initial}
	d.btn = &widget.Button{Text: initial.Format(dateTimePickerFormat), OnTapped: d.togglePopup}
	d.initInteractive(d.btn, 0, 0)
	d.onInputReset(d.closePopup)
	return d
}

// togglePopup opens the calendar popup below the button, or closes it if it
// is currently on screen.
//
// "Is the calendar open?" is asked of the popup rather than of the field
// holding it, because Fyne dismisses a PopUp itself when the user taps
// outside it - it hides the widget and never tells the control. Treating a
// non-nil field as "open" made the click after such a dismissal close
// something that was already gone, so the calendar only came back on the
// second click.
func (d *DateTimePicker) togglePopup() {
	if d.popupOpen() || !d.acceptsInput() {
		d.closePopup()
		return
	}
	// Drop a popup Fyne has already hidden before building the next one.
	d.closePopup()

	canvas := fyne.CurrentApp().Driver().CanvasForObject(d.Object())
	if canvas == nil {
		return
	}

	cal := widget.NewCalendar(d.value, func(t time.Time) {
		d.closePopup()
		if d.acceptsInput() {
			d.setValue(t)
		}
	})

	popup := widget.NewPopUp(cal, canvas)
	d.popup = popup

	pos := fyne.CurrentApp().Driver().AbsolutePositionForObject(d.Object())
	pos = pos.Add(fyne.NewPos(0, d.btn.Size().Height))
	popup.ShowAtPosition(pos)
}

// popupOpen reports whether the calendar is actually on screen, which is not
// the same as this control still holding a reference to it (see togglePopup).
func (d *DateTimePicker) popupOpen() bool {
	return d.popup != nil && d.popup.Visible()
}

func (d *DateTimePicker) closePopup() {
	if d.popup == nil {
		return
	}
	d.popup.Hide()
	d.popup = nil
}

// DroppedDown mirrors DateTimePicker's "is the calendar showing" state. It is
// exported mostly so a test can ask without reaching into the struct.
func (d *DateTimePicker) DroppedDown() bool { return d.popupOpen() }

// setValue updates the stored value, the button label, and fires
// ValueChanged if the date actually changed.
func (d *DateTimePicker) setValue(t time.Time) {
	changed := !t.Equal(d.value)
	d.value = t
	d.btn.SetText(t.Format(dateTimePickerFormat))
	if changed {
		d.ValueChanged.Fire(d, EventArgs{})
	}
}

// Value mirrors DateTimePicker.Value.
func (d *DateTimePicker) Value() time.Time { return d.value }

// SetValue mirrors DateTimePicker.Value's setter.
func (d *DateTimePicker) SetValue(t time.Time) {
	d.setValue(t)
}
