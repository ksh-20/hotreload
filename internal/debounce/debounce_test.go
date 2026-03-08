package debounce

import (
	"sync/atomic"
	"testing"
	"time"
)

func TestDebounce_CoalescesRapidSignals(t *testing.T) {
	var count atomic.Int32
	d := New(50, func() { count.Add(1) })

	for i := 0; i < 10; i++ {
		d.Signal()
		time.Sleep(5 * time.Millisecond)
	}

	time.Sleep(200 * time.Millisecond)

	if count.Load() != 1 {
		t.Errorf("expected 1 callback, got %d", count.Load())
	}
}

func TestDebounce_FiresAfterQuietPeriod(t *testing.T) {
	var count atomic.Int32
	d := New(50, func() { count.Add(1) })

	d.Signal()
	time.Sleep(200 * time.Millisecond)

	if count.Load() != 1 {
		t.Errorf("expected 1 callback, got %d", count.Load())
	}
}

func TestDebounce_MultipleWaves(t *testing.T) {
	var count atomic.Int32
	d := New(50, func() { count.Add(1) })

	d.Signal()
	d.Signal()
	d.Signal()
	time.Sleep(200 * time.Millisecond)

	d.Signal()
	d.Signal()
	time.Sleep(200 * time.Millisecond)

	if count.Load() != 2 {
		t.Errorf("expected 2 callbacks, got %d", count.Load())
	}
}

func TestDebounce_ResetOnNewSignal(t *testing.T) {
	var count atomic.Int32
	d := New(100, func() { count.Add(1) })

	for i := 0; i < 5; i++ {
		d.Signal()
		time.Sleep(60 * time.Millisecond)
	}

	if count.Load() != 0 {
		t.Errorf("expected 0 callbacks during burst, got %d", count.Load())
	}

	time.Sleep(300 * time.Millisecond)

	if count.Load() != 1 {
		t.Errorf("expected 1 callback after quiet, got %d", count.Load())
	}
}