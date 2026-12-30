package goforms

import (
	"testing"
	"time"
)

func TestTimerIgnoresInvalidInterval(t *testing.T) {
	for _, ms := range []int{0, -1} {
		timer := NewTimer(ms)
		timer.Start()
		if timer.Enabled() {
			timer.Stop()
			t.Errorf("started with %d ms", ms)
		}
	}
}

func TestTimerDoesNotDeliverStoppedOrReplacedTicks(t *testing.T) {
	queue := make(chan func(), 8)
	next := func() func() {
		t.Helper()
		select {
		case fn := <-queue:
			return fn
		case <-time.After(3 * time.Second):
			t.Fatal("timer failed to enqueue a callback")
			return nil
		}
	}
	timer := NewTimer(1)
	timer.post = func(fn func()) { queue <- fn }
	calls := 0
	timer.Tick.Handle(func(any, EventArgs) {
		calls++
		timer.Stop()
	})
	defer timer.Stop()
	timer.SetEnabled(true)
	stale := next()
	timer.SetEnabled(false)
	timer.Start()
	replaced := next()
	timer.SetInterval(2)
	current := next()
	stale()
	replaced()
	if calls != 0 || !timer.Enabled() {
		t.Fatalf("delivered a tick from an old run, calls = %d", calls)
	}
	current()
	if calls != 1 || timer.Enabled() {
		t.Fatalf("stopping from Tick failed, calls = %d", calls)
	}
	timer.Start()
	timer.SetInterval(0)
	if timer.Enabled() {
		t.Error("invalid interval did not stop timer")
	}
}

func TestTimerSamplesIntervalBeforeReturning(t *testing.T) {
	timer := NewTimer(1)
	timer.post = func(func()) {}
	timer.Start()
	// The background goroutine must not race with the next configuration.
	timer.Interval = 200
	timer.Stop()
}
