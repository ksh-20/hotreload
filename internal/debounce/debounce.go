package debounce

import (
	"sync"
	"time"
)


type Debouncer struct {
	delay    time.Duration
	callback func()

	mu      sync.Mutex
	timer   *time.Timer
	pending bool
}

func New(delayMs int, callback func()) *Debouncer {
	return &Debouncer{
		delay:    time.Duration(delayMs) * time.Millisecond,
		callback: callback,
	}
}

func (d *Debouncer) Signal() {
	d.mu.Lock()
	defer d.mu.Unlock()

	d.pending = true
	if d.timer != nil {
		d.timer.Stop()
	}
	d.timer = time.AfterFunc(d.delay, func() {
		d.mu.Lock()
		d.pending = false
		d.mu.Unlock()
		d.callback()
	})
}


func (d *Debouncer) Flush() {
	d.mu.Lock()
	defer d.mu.Unlock()

	if d.pending && d.timer != nil {
		d.timer.Stop()
		d.pending = false
		d.mu.Unlock()
		d.callback()
		return
	}
	d.mu.Unlock()
}