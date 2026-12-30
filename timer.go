package goforms

import (
	"sync"
	"sync/atomic"
	"time"

	"fyne.io/fyne/v2"
)

// Timer mirrors System.Windows.Forms.Timer: fires Tick repeatedly on the UI
// thread every Interval milliseconds while Enabled/running.
type Timer struct {
	// Interval is sampled at Start. Use SetInterval to change a running timer.
	Interval int
	Tick     Event[EventArgs]

	mu   sync.Mutex
	stop chan struct{}

	// post hands a tick to the UI goroutine. It is a field so tests can
	// stand in for the UI thread; nil means fyne.Do.
	post func(func())
}

// NewTimer mirrors `new Timer { Interval = intervalMs }`.
func NewTimer(intervalMs int) *Timer {
	return &Timer{Interval: intervalMs}
}

// Start mirrors Timer.Start() / Timer.Enabled = true. Invalid intervals
// (zero, negative or exceeding time.Duration) leave a stopped timer off.
//
// Ticks are *coalesced*: if the previous tick is still waiting to run on the
// UI goroutine, this one is dropped rather than queued behind it. That
// mirrors WM_TIMER, which WinForms' Timer is built on - Windows posts at most
// one pending timer message per timer, so a handler slower than the interval
// simply runs less often.
//
// Without that, a handler that takes longer than Interval (anything that
// repaints a busy form easily does) queues work faster than the UI goroutine
// can drain it. The backlog only grows, every later tick waits behind it, and
// so does every mouse click and keystroke - so the app starts responsive and
// degrades within seconds, never recovering. Dropping the tick keeps the
// queue bounded at one.
func (t *Timer) Start() {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.startLocked()
}

func (t *Timer) startLocked() {
	const maxMS = int64((1<<63 - 1) / time.Millisecond)
	if t.stop != nil || t.Interval <= 0 || int64(t.Interval) > maxMS {
		return
	}
	interval := time.Duration(t.Interval) * time.Millisecond
	stop := make(chan struct{})
	t.stop = stop
	post := t.post
	if post == nil {
		post = fyne.Do
	}
	go t.run(interval, stop, post)
}

func (t *Timer) run(interval time.Duration, stop <-chan struct{}, post func(func())) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	// Each Start has its own queue slot. An old callback cannot clear the
	// slot for a new run, or fire after Stop followed by another Start.
	var pending atomic.Bool
	dispatch := func() {
		defer pending.Store(false)
		select {
		case <-stop:
			return
		default:
			t.Tick.Fire(t, EventArgs{})
		}
	}
	for {
		select {
		case <-stop:
			return
		case <-ticker.C:
			if pending.CompareAndSwap(false, true) {
				post(dispatch)
			}
		}
	}
}

// Stop cancels future ticks, including one queued but not yet dispatched.
// It is safe to call from a Tick handler.
func (t *Timer) Stop() {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.stop != nil {
		close(t.stop)
		t.stop = nil
	}
}

// SetInterval sets the delay in milliseconds. A running timer restarts
// with the new interval. An invalid interval stops it.
func (t *Timer) SetInterval(ms int) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.Interval == ms {
		return
	}
	t.Interval = ms
	if t.stop != nil {
		close(t.stop)
		t.stop = nil
		t.startLocked()
	}
}

// SetEnabled starts or stops the timer.
func (t *Timer) SetEnabled(enabled bool) {
	if enabled {
		t.Start()
	} else {
		t.Stop()
	}
}

// Enabled mirrors Timer.Enabled.
func (t *Timer) Enabled() bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.stop != nil
}
