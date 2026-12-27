package main

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"slices"
	"time"

	"github.com/coder/websocket"
)

// liveSync feeds frames from one browser. The first frame takes the lights
// over. Later ones only replace the colors, which the frame clock sends.
type liveSync struct {
	ids  []string
	seqs map[string]uint64
}

type liveFrame struct {
	IDs   []string `json:"ids"`
	Zones []string `json:"zones"`
}

var errTakenOver = errors.New("another command took over")

func (h *Hub) liveFrame(s *liveSync, f liveFrame) error {
	l := Look{Mode: "live", Zones: f.Zones}
	if err := l.valid(); err != nil {
		return err
	}
	if s.ids == nil {
		s.ids = f.IDs
	} else if !slices.Equal(s.ids, f.IDs) {
		return errors.New("start a new connection for other lights")
	}
	h.mu.Lock()
	fresh := s.seqs == nil
	for _, id := range s.ids {
		b := h.devices[id]
		if b == nil {
			h.mu.Unlock()
			return errors.New("device not discovered")
		}
		if s.seqs != nil && h.seq[id] != s.seqs[id] {
			h.mu.Unlock()
			return errTakenOver
		}
		// Timed out, dropped off the network or switched off at the lamp.
		if b.Mode != "live" || !b.On || !b.Online {
			fresh = true
			continue
		}
		if !fresh {
			b.Zones = l.Zones
			b.updated = time.Now()
		}
	}
	h.mu.Unlock()
	if !fresh {
		return nil
	}
	if err := h.apply(Command{s.ids, l}); err != nil {
		return err
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	s.seqs = map[string]uint64{}
	for _, id := range s.ids {
		s.seqs[id] = h.seq[id]
	}
	return nil
}

// end releases the lights this session still controls.
func (h *Hub) endLive(s *liveSync) {
	var ids []string
	h.mu.Lock()
	for id, seq := range s.seqs {
		if h.seq[id] == seq && h.devices[id].Mode == "live" {
			ids = append(ids, id)
		}
	}
	h.mu.Unlock()
	if len(ids) > 0 {
		h.dispatch(request{Command: Command{ids, Look{Mode: "stop"}}, quiet: true})
	}
}

func (h *Hub) serveLive(w http.ResponseWriter, r *http.Request) {
	c, err := websocket.Accept(w, r, nil)
	if err != nil {
		return
	}
	defer c.CloseNow()
	c.SetReadLimit(16384)
	ctx, cancel := context.WithCancel(r.Context())
	defer cancel()
	// Taking over a lamp needs about a second. Keep only the newest frame so
	// that colors never lag behind.
	frames := make(chan liveFrame, 1)
	go func() {
		defer close(frames)
		for {
			read, done := context.WithTimeout(ctx, 15*time.Second)
			_, data, err := c.Read(read)
			done()
			var f liveFrame
			if err != nil || json.Unmarshal(data, &f) != nil {
				return
			}
			select {
			case <-frames:
			default:
			}
			frames <- f
		}
	}()
	var s liveSync
	defer h.endLive(&s)
	for f := range frames {
		if err := h.liveFrame(&s, f); err != nil {
			reason := err.Error()
			c.Close(websocket.StatusPolicyViolation, reason[:min(len(reason), 120)])
			return
		}
	}
}
