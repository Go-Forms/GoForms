package goforms

import "fyne.io/fyne/v2/widget"

// TrackBar mirrors System.Windows.Forms.TrackBar.
type TrackBar struct {
	ControlBase
	w            *widget.Slider
	ValueChanged Event[EventArgs]
}

// NewTrackBar mirrors `new TrackBar { Minimum = min, Maximum = max }`.
func NewTrackBar(min, max float64) *TrackBar {
	t := &TrackBar{}
	w := rangeSlider(min, max, widget.Horizontal)
	w.OnChanged = func(float64) {
		t.ValueChanged.Fire(t, EventArgs{})
	}
	t.w = w
	t.initInteractive(w, 0, 0)
	return t
}

// Value mirrors TrackBar.Value.
func (t *TrackBar) Value() float64 { return t.w.Value }

// SetValue mirrors TrackBar.Value's setter.
func (t *TrackBar) SetValue(value float64) {
	if finite(value) {
		t.w.SetValue(value)
	}
}

// Min mirrors TrackBar.Minimum.
func (t *TrackBar) Min() float64 { return t.w.Min }

// Max mirrors TrackBar.Maximum.
func (t *TrackBar) Max() float64 { return t.w.Max }

// SetRange mirrors setting TrackBar.Minimum and TrackBar.Maximum together.
func (t *TrackBar) SetRange(min, max float64) {
	setSliderRange(t.w, min, max)
}

// SetOrientation mirrors TrackBar.Orientation, toggling between a horizontal
// and vertical slider.
func (t *TrackBar) SetOrientation(vertical bool) {
	if vertical {
		t.w.Orientation = widget.Vertical
	} else {
		t.w.Orientation = widget.Horizontal
	}
	t.w.Refresh()
}

// Keep the initial value and subsequent range changes consistent, even
// when zero is outside the chosen interval.
func rangeSlider(lo, hi float64, orientation widget.Orientation) *widget.Slider {
	lo, hi = numberRange(lo, hi)
	return &widget.Slider{Min: lo, Max: hi, Value: clamp(0, lo, hi), Step: 1, Orientation: orientation}
}

func setSliderRange(s *widget.Slider, lo, hi float64) {
	lo, hi = numberRange(lo, hi)
	s.Min, s.Max = lo, hi
	next := clamp(s.Value, lo, hi)
	if next != s.Value {
		s.SetValue(next)
	} else {
		s.Refresh()
	}
}
