package goforms

import (
	"slices"
	"testing"
)

func TestEventSubscribeAndUnsubscribeDuringFire(t *testing.T) {
	var event Event[int]
	var calls []int
	var stop func()
	first := true
	event.Handle(func(_ any, v int) {
		calls = append(calls, v+1)
		if first {
			first = false
			stop()
			stop()
			event.Handle(func(_ any, v int) { calls = append(calls, v+3) })
			event.Fire(nil, 10)
		}
	})
	stop = event.Subscribe(func(_ any, v int) { calls = append(calls, v+2) })
	event.Fire(nil, 0)
	event.Fire(nil, 20)
	if !slices.Equal(calls, []int{1, 11, 13, 2, 21, 23}) {
		t.Fatalf("unexpected order %v", calls)
	}
}

func TestEventRegistrationIdentity(t *testing.T) {
	var event Event[EventArgs]
	var count int
	h := func(any, EventArgs) { count++ }
	first, second := event.Subscribe(h), event.Subscribe(h)
	event.Handle(h)
	second()
	second()
	event.Fire(nil, EventArgs{})
	if count != 2 {
		t.Fatalf("one subscription removed sibling registrations, count %d", count)
	}
	first()
	event.Fire(nil, EventArgs{})
	if count != 3 || len(event.handlers) != 1 {
		t.Fatalf("got %d calls, %d handlers", count, len(event.handlers))
	}
}

func BenchmarkEventFire(b *testing.B) {
	var event Event[EventArgs]
	for i := 0; i < 10; i++ {
		event.Handle(func(any, EventArgs) {})
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		event.Fire(nil, EventArgs{})
	}
}
