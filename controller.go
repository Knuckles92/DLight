package main

import (
	"bufio"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"math"
	_ "modernc.org/sqlite"
	"net"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

type Profile struct {
	Name  string `json:"name"`
	Room  string `json:"room"`
	Order []int  `json:"order,omitempty"`
}
type Light struct {
	ID          string   `json:"id"`
	Model       string   `json:"model"`
	Online      bool     `json:"online"`
	On          bool     `json:"on"`
	Identifying bool     `json:"identifying,omitempty"`
	Error       string   `json:"error,omitempty"`
	Frame       []string `json:"frame,omitempty"`
	Fade        *Fading  `json:"fade,omitempty"`
	Profile
	Look
}
type Item struct {
	ID   string `json:"id"`
	Kind string `json:"kind"`
	Profile
	Command
	Timing
	Enabled   bool    `json:"enabled"`
	Latitude  float64 `json:"latitude,omitempty"`
	Longitude float64 `json:"longitude,omitempty"`
}
type bulb struct {
	op sync.Mutex
	Light
	addr                   *net.UDPAddr
	inbox                  chan reply
	last, started, updated time.Time

	// These change only while op and Hub.mu are both held, so either lock is
	// enough to read them.
	armed  bool    // the lamp confirmed streaming mode
	hold   bool    // pause frames while the look is being replaced
	lost   bool    // a poll went unanswered since the stream was last confirmed
	fade   *fade   // transition in progress
	dim    int     // brightness to restore after a fade to off
	resume *active // look to pick up on the first reply after a restart
	saved  string  // last persisted active record
}
type Hub struct {
	sceneAPI   *sceneBridge
	scanMu     sync.Mutex
	mu         sync.Mutex
	devices    map[string]*bulb
	items      map[string]Item
	names      map[string]string
	db         *sql.DB
	conn       *net.UDPConn
	demo       bool
	only       string
	closing    bool
	stop       chan struct{}
	stopOnce   sync.Once
	identifyWG sync.WaitGroup
	mqtt       bool
	skipped    map[string]bool   // unusable library rows, left in the database
	active     map[string]active // persisted looks waiting for their lamp
	seq        map[string]uint64 // commands that reached each light
	retries    map[string]retry  // scheduled actions waiting for a light
	history    []*change         // recent states for undo
}
type Snapshot struct {
	Lights    []Light `json:"lights"`
	Items     []Item  `json:"items"`
	Demo      bool    `json:"demo"`
	MQTT      bool    `json:"mqtt"`
	Timezone  string  `json:"timezone"`
	Undo      int     `json:"undo"`
	Onboarded bool    `json:"onboarded"`
	Sun       *Sun    `json:"sun,omitempty"`
}

func openHub(path string, demo bool, only string) (*Hub, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	if _, err = db.Exec("CREATE TABLE IF NOT EXISTS library (id TEXT PRIMARY KEY, data TEXT NOT NULL)"); err != nil {
		return nil, err
	}
	h := &Hub{db: db, devices: map[string]*bulb{}, items: map[string]Item{}, demo: demo, only: only, names: map[string]string{},
		stop: make(chan struct{}), skipped: map[string]bool{}, active: map[string]active{}, seq: map[string]uint64{}, retries: map[string]retry{}}
	if err = h.loadActive(); err != nil {
		return nil, err
	}
	rows, err := db.Query("SELECT id, data FROM library")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var id, data string
		var i Item
		if err = rows.Scan(&id, &data); err != nil {
			return nil, err
		}
		// One unusable row must not keep every light offline. It stays in the
		// database, since a missing startup option can be the only reason.
		if json.Unmarshal([]byte(data), &i) != nil || i.ID != id || !i.valid() {
			log.Printf("skipped library entry %q: not usable with the current options", id)
			h.skipped[id] = true
			continue
		}
		h.items[i.ID] = i
	}
	if err = rows.Err(); err != nil {
		return nil, err
	}
	if demo {
		for j, name := range []string{"Office lamp", "Living room lamp"} {
			id := fmt.Sprintf("demo-%d", j+1)
			b := h.add(id, "H1630", name, nil)
			if b.Room == "" {
				b.Room = []string{"Office", "Living room"}[j]
			}
			b.On = true
			b.Online = true
			b.Look = Look{Mode: "color", Brightness: []int{78, 52}[j], Color: []string{"#ff9448", "#aa72ff"}[j]}
			if a := b.resume; a != nil {
				b.restore(*a, b.Look)
			}
		}
	}
	return h, nil
}

// Read only names and IDs from an optional Windows installation. Never copy its config.
func localNames() map[string]string {
	names := map[string]string{}
	home, err := os.UserHomeDir()
	if err != nil {
		return names
	}
	f, err := os.Open(filepath.Join(home, "AppData", "Local", "GoveeDesktop", "config", "device_info.ini"))
	if err != nil {
		return names
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 4096), 2<<20)
	for sc.Scan() {
		if body, ok := strings.CutPrefix(sc.Text(), "Device="); ok {
			var list []struct{ Name, DeviceId string }
			if json.Unmarshal([]byte(body), &list) == nil {
				for _, d := range list {
					if named(d.Name) {
						names[d.DeviceId] = d.Name
					}
				}
			}
		}
	}
	return names
}
func (h *Hub) add(id, model, name string, addr *net.UDPAddr) *bulb {
	if name == "" {
		name = model + " · " + id[max(0, len(id)-5):]
	}
	b := &bulb{Light: Light{ID: id, Model: model, Profile: Profile{Name: name}, Look: Look{Mode: "color", Color: "#ffffff", Brightness: 100}}, addr: addr, inbox: make(chan reply, 16)}
	if p, ok := h.items["device-"+id]; ok {
		b.Name = p.Name
		b.Room = p.Room
		b.Order = p.Order
	}
	if a, ok := h.active[id]; ok {
		b.resume = &a
	}
	h.devices[id] = b
	return b
}
func (h *Hub) snapshot() Snapshot {
	h.mu.Lock()
	defer h.mu.Unlock()
	now := time.Now()
	tz, _ := now.Zone()
	s := Snapshot{Lights: []Light{}, Items: []Item{}, Demo: h.demo, MQTT: h.mqtt, Timezone: tz, Undo: len(h.history), Sun: h.sun(now)}
	for _, b := range h.devices {
		l := b.Light
		if l.On && (l.Mode == "animation" || b.fade != nil && b.fade.blend) {
			for _, c := range b.colors(now) {
				l.Frame = append(l.Frame, c.Hex())
			}
		}
		if b.fade != nil {
			l.Fade = b.fade.status(now)
		}
		s.Lights = append(s.Lights, l)
	}
	for _, i := range h.items {
		if i.Kind != "device" && i.Kind != "location" && i.Kind != "wled" && i.Kind != "onboarding" {
			s.Items = append(s.Items, i)
		}
	}
	if o, ok := h.items["onboarding"]; ok {
		s.Onboarded = o.Enabled
	} else {
		for _, i := range h.items {
			if i.Kind == "device" || i.Kind == "scene" || i.Kind == "group" || i.Kind == "schedule" || i.Kind == "wled" {
				s.Onboarded = true
				break
			}
		}
	}
	sort.Slice(s.Lights, func(i, j int) bool { return s.Lights[i].Name < s.Lights[j].Name })
	sort.Slice(s.Items, func(i, j int) bool { return s.Items[i].Name < s.Items[j].Name })
	return s
}
func (i Item) valid() bool {
	if !named(i.Name) || !named(i.ID) || len(i.Room) > 96 || len(i.IDs) > 128 || !validOrder(i.Order) {
		return false
	}
	if i.Kind == "device" {
		return strings.HasPrefix(i.ID, "device-")
	}
	if strings.HasPrefix(i.ID, "device-") || (i.Kind == "location") != (i.ID == "location") || (i.Kind == "onboarding") != (i.ID == "onboarding") {
		return false
	}
	switch i.Kind {
	case "location":
		return math.Abs(i.Latitude) <= 90 && math.Abs(i.Longitude) <= 180
	case "onboarding":
		return true
	case "wled":
		ip, ok := strings.CutPrefix(i.ID, "wled-")
		host := net.ParseIP(ip)
		return ok && host != nil && host.To4() != nil && host.IsPrivate()
	case "scene":
		return i.Look.valid() == nil && i.Mode != "live"
	case "group":
		return len(i.IDs) > 0
	case "schedule":
		return i.Timing.valid() && len(i.IDs) > 0 && i.Look.valid() == nil && i.Mode != "live"
	}
	return false
}
func (h *Hub) setOnboarding(complete bool) error {
	return h.store(Item{
		ID:      "onboarding",
		Kind:    "onboarding",
		Profile: Profile{Name: "Onboarding"},
		Enabled: complete,
	}, false, false)
}
func (h *Hub) save(i Item, remove bool) error {
	return h.store(i, remove, false)
}
func (h *Hub) store(i Item, remove, create bool) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	if _, exists := h.items[i.ID]; create && (exists || h.skipped[i.ID]) {
		return errors.New("library ID already in use")
	}
	if remove {
		if i.ID == "" || strings.HasPrefix(i.ID, "device-") {
			return errors.New("invalid item")
		}
		if _, err := h.db.Exec("DELETE FROM library WHERE id=?", i.ID); err != nil {
			return err
		}
		wasWLED := h.items[i.ID].Kind == "wled" || strings.HasPrefix(i.ID, "wled-")
		delete(h.items, i.ID)
		delete(h.skipped, i.ID)
		if wasWLED {
			delete(h.devices, i.ID)
			profID := "device-" + i.ID
			_, _ = h.db.Exec("DELETE FROM library WHERE id=?", profID)
			delete(h.items, profID)
			delete(h.skipped, profID)
		}
		return nil
	}
	if !i.valid() {
		return errors.New("check name, targets, color and schedule")
	}
	if i.Kind == "schedule" {
		if err := h.prepare(&i, time.Now()); err != nil {
			return err
		}
	}
	body, _ := json.Marshal(i)
	if _, err := h.db.Exec("INSERT OR REPLACE INTO library VALUES (?,?)", i.ID, string(body)); err != nil {
		return err
	}
	h.items[i.ID] = i
	delete(h.skipped, i.ID)
	if i.Kind == "device" {
		if b := h.devices[strings.TrimPrefix(i.ID, "device-")]; b != nil {
			b.Name = i.Name
			b.Room = i.Room
			b.Order = i.Order
		}
	}
	return nil
}
