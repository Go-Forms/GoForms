package goforms

import "fyne.io/fyne/v2/widget"

// ProgressBar mirrors System.Windows.Forms.ProgressBar (0-100 range by
// default, matching WinForms' default Minimum/Maximum).
type ProgressBar struct {
	ControlBase
	w     *widget.ProgressBar
	min   int
	max   int
	value int
	step  int
}

// NewProgressBar mirrors `new ProgressBar()`.
func NewProgressBar() *ProgressBar {
	w := widget.NewProgressBar()
	p := &ProgressBar{w: w, min: 0, max: 100, step: 10}
	p.initBase(w, 150, 20)
	return p
}

// SetRange mirrors setting ProgressBar.Minimum and ProgressBar.Maximum.
func (p *ProgressBar) SetRange(min, max int) {
	if max < min {
		max = min
	}
	p.min, p.max = min, max
	p.SetValue(p.value)
}

// Min and Max report the inclusive progress range.
func (p *ProgressBar) Min() int { return p.min }
func (p *ProgressBar) Max() int { return p.max }

// Value returns progress in the caller's units.
func (p *ProgressBar) Value() int { return p.value }

// SetValue clamps progress to the current range.
func (p *ProgressBar) SetValue(value int) {
	p.value = min(max(value, p.min), p.max)
	if p.min == p.max {
		p.w.SetValue(0)
		return
	}
	// Subtract in unsigned arithmetic to retain the full width of an int
	// range, including one that crosses zero.
	span := uint(p.max) - uint(p.min)
	done := uint(p.value) - uint(p.min)
	p.w.SetValue(float64(done) / float64(span))
}

// Increment moves progress up or down without overflowing the range.
func (p *ProgressBar) Increment(delta int) {
	next := p.value + delta
	if delta > 0 && next < p.value {
		next = p.max
	}
	if delta < 0 && next > p.value {
		next = p.min
	}
	p.SetValue(next)
}

// Step returns the amount added by PerformStep. The default is 10.
func (p *ProgressBar) Step() int { return p.step }

// SetStep sets the amount added by PerformStep.
func (p *ProgressBar) SetStep(step int) { p.step = step }

// PerformStep advances by Step without passing either end of the range.
func (p *ProgressBar) PerformStep() { p.Increment(p.step) }
