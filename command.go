package main

import (
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"sync"
	"time"
)

var errUnsupported = errors.New("unsupported mode")

// request is a command plus where it came from.
type request struct {
	Command
	patch    map[int]string // paint these slots over the current frame
	schedule string         // name of the schedule, whose failures are retried
	until    time.Time      // when a schedule stops retrying
	retry    uint64         // for a repeat: run only if this is still the latest command
	repeat   bool
	quiet    bool      // leave out of the undo history
	started  time.Time // animation clock to continue
}

func (h *Hub) apply(c Command) error {
	return h.dispatch(request{Command: c})
}

// dispatch runs a command on all of its lights at once. Lights succeed or fail
// independently, and the error lists every failure.
func (h *Hub) dispatch(q request) error {
	if q.patch == nil {
		if err := q.Look.valid(); err != nil {
			return err
		}
	} else if q.Brightness < 0 || q.Brightness > 100 || !validTransition(q.Transition) {
		return errors.New("invalid brightness or transition")
	}
	if len(q.IDs) == 0 || len(q.IDs) > 128 {
		return errors.New("select lights")
	}
	var ids []string
	for _, id := range q.IDs {
		if !slices.Contains(ids, id) {
			ids = append(ids, id)
		}
	}
	entry := &change{mode: q.Mode, began: time.Now(), states: map[string]state{}}
	errs := make([]error, len(ids))
	var wg sync.WaitGroup
	for n, id := range ids {
		wg.Add(1)
		go func() {
			defer wg.Done()
			errs[n] = h.command(id, q, entry)
			if errs[n] != nil && q.schedule != "" && !errors.Is(errs[n], errUnsupported) {
				h.retryLater(id, q)
			}
		}()
	}
	wg.Wait()
	if !q.quiet {
		h.record(entry)
	}
	return errors.Join(errs...)
}

func (h *Hub) command(id string, q request, entry *change) error {
	h.mu.Lock()
	b := h.devices[id]
	h.mu.Unlock()
	if b == nil {
		return errors.New("device not discovered")
	}
	b.op.Lock()
	defer b.op.Unlock()
	h.mu.Lock()
	current, closed := b.Light, h.closing
	if q.repeat && h.seq[id] != q.retry {
		h.mu.Unlock()
		return nil // a newer command replaced this scheduled action
	}
	var painted []string
	if q.patch != nil {
		painted = current.zoneColors(0)
		if current.stream() {
			for i, c := range b.colors(time.Now()) {
				painted[i] = c.Hex()
			}
		}
	}
	h.mu.Unlock()
	if !current.Online || closed {
		return fmt.Errorf("%s unavailable", current.Name)
	}

	l := q.Look
	if q.patch != nil {
		for slot, color := range q.patch {
			painted[slot-1] = color
		}
		l.Zones = painted
		if err := l.valid(); err != nil {
			return err
		}
	}
	warm := l.Mode == "wake"
	if warm {
		l = l.wakeUp()
	}
	if !l.stream() {
		l.Layers = nil
		l.Zones = nil
	}
	if l.Mode == "color" {
		l.Kelvin = 0
	}
	if current.Model != "H1630" && (l.stream() || l.native() || (l.Mode == "white" && (l.Kelvin < 2000 || l.Kelvin > 9000 || current.Model == "WLED"))) {
		return fmt.Errorf("%w for %s", errUnsupported, current.Model)
	}

	// The command goes ahead, so it replaces any fade or waiting retry.
	h.mu.Lock()
	h.seq[id]++
	delete(h.retries, id)
	if b.fade != nil && b.fade.restore > 0 {
		b.dim = b.fade.restore
	}
	b.fade = nil
	current = b.Light
	before, dim := b.state(), b.dim
	h.mu.Unlock()
	if dim > 0 && l.Mode != "off" && l.Mode != "stop" && l.Brightness == 0 {
		l.Brightness = dim
	}

	var err error
	switch {
	case current.Model == "WLED":
		if !h.demo {
			err = h.wled(b, &l) // WLED fades by itself
		}
		l.Transition = 0
	case l.fades(current, dim):
		err = h.startFade(b, current, l, warm, q)
	default:
		l.Transition = 0
		if !h.demo {
			wire, lamp := l, current
			if dim > 0 {
				lamp.Brightness = 0 // the lamp is still at its faded level
				if l.Mode == "on" {
					wire.Mode = "brightness" // also switches the lamp on
				}
			}
			err = h.control(b, lamp, wire)
		}
	}

	h.mu.Lock()
	defer h.mu.Unlock()
	b.hold = false
	if err != nil {
		b.Error = err.Error()
		h.remember(b)
		return fmt.Errorf("%s: %w", b.Name, err)
	}
	b.Error = ""
	if b.fade == nil {
		b.commit(current, l)
		if l.Mode == "off" && dim > 0 {
			b.Brightness = dim
		} else {
			b.dim = 0
		}
		if !q.started.IsZero() {
			b.started = q.started
		}
	}
	b.updated = time.Now()
	h.remember(b)
	if before.Mode != "live" && (b.fade != nil || !reflect.DeepEqual(before.Look, b.Look) || before.On != b.On) {
		entry.add(id, before)
	}
	return nil
}

// commit records a look the light has accepted. The caller holds Hub.mu.
func (b *bulb) commit(current Light, l Look) {
	switch l.Mode {
	case "on":
		b.On = true
		if l.Brightness > 0 && b.dim > 0 {
			b.Brightness = l.Brightness
		}
	case "stop", "off":
		if l.Mode == "off" {
			b.On = false
		}
		if b.Look.stream() || b.native() {
			b.base()
		}
	case "brightness":
		b.On = true
		b.Brightness = l.Brightness
	default:
		if l.Brightness == 0 {
			l.Brightness = current.Brightness
		}
		if l.stream() || l.native() {
			l.Color = current.Color
			l.Kelvin = current.Kelvin
		}
		if l.Mode == "white" {
			l.Color = "#ffffff"
		}
		b.Look = l
		b.On = true
		b.started = time.Now()
	}
}

// base drops an effect and keeps the color underneath it.
func (b *bulb) base() {
	b.Mode = "color"
	if b.Kelvin != 0 {
		b.Mode = "white"
	}
	b.Zones = nil
	b.Layers = nil
}

// state is what undo needs to put a light back.
type state struct {
	On bool
	Look
	Started time.Time
}
type change struct {
	mu     sync.Mutex
	mode   string
	began  time.Time
	at     time.Time // when it finished
	states map[string]state
}

func (b *bulb) state() state { return state{b.On, b.Look, b.started} }
func (c *change) add(id string, s state) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.states[id] = s
}

const maxUndo = 20

// record keeps one entry per user action. A slider drag sends commands back to
// back, which count as a single change.
func (h *Hub) record(c *change) {
	if len(c.states) == 0 {
		return
	}
	c.at = time.Now()
	h.mu.Lock()
	defer h.mu.Unlock()
	if n := len(h.history); n > 0 {
		last := h.history[n-1]
		same := last.mode == c.mode && len(last.states) == len(c.states) && c.began.Sub(last.at) < 500*time.Millisecond
		for id := range c.states {
			_, ok := last.states[id]
			same = same && ok
		}
		if same && (c.mode == "color" || c.mode == "white" || c.mode == "brightness") {
			last.at = c.at
			return
		}
	}
	h.history = append(h.history, c)
	if len(h.history) > maxUndo {
		h.history = h.history[1:]
	}
}

func (h *Hub) undo() error {
	h.mu.Lock()
	if len(h.history) == 0 {
		h.mu.Unlock()
		return errors.New("nothing to undo")
	}
	last := h.history[len(h.history)-1]
	h.history = h.history[:len(h.history)-1]
	h.mu.Unlock()
	var wg sync.WaitGroup
	var mu sync.Mutex
	var failed []string
	for id, s := range last.states {
		wg.Add(1)
		go func() {
			defer wg.Done()
			l := s.Look
			if !s.On {
				l = Look{Mode: "off"}
			}
			if err := h.dispatch(request{Command: Command{[]string{id}, l}, quiet: true, started: s.Started}); err != nil {
				mu.Lock()
				defer mu.Unlock()
				failed = append(failed, err.Error())
			}
		}()
	}
	wg.Wait()
	if len(failed) > 0 {
		slices.Sort(failed)
		return errors.New(strings.Join(failed, "\n"))
	}
	return nil
}
