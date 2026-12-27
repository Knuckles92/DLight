package main

import (
	"errors"
	"fmt"
	"time"
)

// identifyStep controls the duration of each pulse phase during blink-to-identify.
// Variable rather than constant so tests can verify the full sequence quickly.
var identifyStep = 300 * time.Millisecond

// identify flashes a single light twice so a user can tell which physical lamp
// matches a discovered ID, then restores its prior state without recording undo
// history or altering resume state.
func (h *Hub) identify(id string) error {
	if !named(id) {
		return errors.New("select a light")
	}
	h.mu.Lock()
	b := h.devices[id]
	if b == nil {
		h.mu.Unlock()
		return errors.New("device not discovered")
	}
	if !b.Online || h.closing {
		name := b.Name
		h.mu.Unlock()
		return fmt.Errorf("%s unavailable", name)
	}
	if b.Identifying {
		h.mu.Unlock()
		return nil
	}
	seq := h.seq[id]
	before := b.state()
	b.Identifying = true
	h.identifyWG.Add(1)
	h.mu.Unlock()

	go h.runIdentify(b, id, seq, before)
	return nil
}

func (h *Hub) runIdentify(b *bulb, id string, seq uint64, before state) {
	defer h.identifyWG.Done()
	defer func() {
		h.mu.Lock()
		b.Identifying = false
		b.hold = false
		h.mu.Unlock()
	}()

	interrupted := func() bool {
		h.mu.Lock()
		defer h.mu.Unlock()
		return h.closing || h.seq[id] != seq
	}
	wait := func(d time.Duration) bool {
		t := time.NewTimer(d)
		defer t.Stop()
		select {
		case <-h.stop:
			return false
		case <-t.C:
			return !interrupted()
		}
	}

	if h.demo {
		for range 4 {
			if !wait(identifyStep) {
				return
			}
		}
		return
	}

	if before.On && before.Look.stream() {
		h.mu.Lock()
		armed := b.armed
		order := b.Order
		if armed {
			b.hold = true
		}
		h.mu.Unlock()
		if armed {
			bright := packet(solid(RGB{255, 255, 255}), order)
			dim := packet(solid(RGB{12, 12, 16}), order)
			for _, pkt := range []string{bright, dim, bright, dim} {
				if interrupted() {
					return
				}
				_ = h.send(b, "razer", obj{"pt": pkt})
				if !wait(identifyStep) {
					return
				}
			}
			if !interrupted() {
				h.mu.Lock()
				frame := packet(b.colors(time.Now()), b.Order)
				b.hold = false
				h.mu.Unlock()
				_ = h.send(b, "razer", obj{"pt": frame})
			}
			return
		}
	}

	if b.Model == "WLED" {
		for _, bri := range []int{255, 25, 255, 25} {
			if interrupted() {
				return
			}
			b.op.Lock()
			if !interrupted() {
				_ = h.wledPulse(b, true, bri)
			}
			b.op.Unlock()
			if !wait(identifyStep) {
				return
			}
		}
		if interrupted() {
			return
		}
		b.op.Lock()
		defer b.op.Unlock()
		if interrupted() {
			return
		}
		restore := before.Look
		if !before.On {
			restore = Look{Mode: "off"}
		}
		restore.Transition = 0
		_ = h.wled(b, &restore)
		return
	}

	// Solid, white, native or off Govee lamp: pulse brightness over UDP, then restore.
	steps := []int{100, 10, 100, 10}
	for i, level := range steps {
		if interrupted() {
			return
		}
		b.op.Lock()
		if !interrupted() {
			if i == 0 && !before.On {
				_ = h.send(b, "turn", obj{"value": 1})
			}
			_ = h.send(b, "brightness", obj{"value": level})
		}
		b.op.Unlock()
		if !wait(identifyStep) {
			return
		}
	}
	if interrupted() {
		return
	}
	b.op.Lock()
	defer b.op.Unlock()
	if interrupted() {
		return
	}
	h.mu.Lock()
	lamp := b.Light
	h.mu.Unlock()
	lamp.On = true
	lamp.Brightness = 0 // force restore of original brightness
	restore := before.Look
	if !before.On {
		restore = Look{Mode: "off"}
	}
	restore.Transition = 0
	_ = h.control(b, lamp, restore)
}
