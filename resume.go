package main

import (
	"encoding/json"
	"log"
	"time"
)

// active is what a restart would otherwise lose: a running effect with its
// clock, and the brightness hidden behind a fade to off.
type active struct {
	Look    *Look     `json:"look,omitempty"`
	Started time.Time `json:"started,omitzero"`
	Dim     int       `json:"dim,omitempty"`
}

func (h *Hub) loadActive() error {
	if _, err := h.db.Exec("CREATE TABLE IF NOT EXISTS active (id TEXT PRIMARY KEY, data TEXT NOT NULL)"); err != nil {
		return err
	}
	rows, err := h.db.Query("SELECT id, data FROM active")
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var id, data string
		if err := rows.Scan(&id, &data); err != nil {
			return err
		}
		var a active
		if json.Unmarshal([]byte(data), &a) == nil {
			h.active[id] = a
		}
	}
	return rows.Err()
}

// remember saves the running effect. Live frames come from a browser, so they
// are never resumed. The caller holds Hub.mu.
func (h *Hub) remember(b *bulb) {
	if h.closing {
		return
	}
	a := active{Dim: b.dim}
	leaving := b.fade != nil && b.fade.blend && !b.fade.to.stream()
	if b.On && !leaving && (b.Mode == "animation" || b.Mode == "zones" || b.native()) {
		l := b.Look
		a.Look, a.Started = &l, b.started
	}
	data := ""
	if a.Look != nil || a.Dim > 0 {
		raw, _ := json.Marshal(a)
		data = string(raw)
	}
	if data == b.saved {
		return
	}
	var err error
	if data == "" {
		_, err = h.db.Exec("DELETE FROM active WHERE id=?", b.ID)
	} else {
		_, err = h.db.Exec("INSERT OR REPLACE INTO active VALUES (?,?)", b.ID, data)
	}
	if err != nil {
		log.Printf("saving the active look: %v", err)
		return
	}
	b.saved = data
}

// restore picks up a saved effect if the light still shows the color that was
// underneath it. A light switched off or changed elsewhere is left alone.
// Streaming restarts through the same check that revives a lost stream.
func (b *bulb) restore(a active, base Look) {
	b.resume = nil
	b.dim = a.Dim
	b.saved = "?" // write or clear the record on the next change
	if a.Look == nil || !b.On || b.Model != "H1630" || a.Look.valid() != nil || !a.Look.sameBase(base) {
		return
	}
	l := *a.Look
	l.Brightness = base.Brightness
	b.Look = l
	b.started = a.Started
	b.lost = true
}
