package main

import (
	"bufio"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log"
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
	ID     string   `json:"id"`
	Model  string   `json:"model"`
	Online bool     `json:"online"`
	On     bool     `json:"on"`
	Error  string   `json:"error,omitempty"`
	Frame  []string `json:"frame,omitempty"`
	Profile
	Look
}
type Item struct {
	ID   string `json:"id"`
	Kind string `json:"kind"`
	Profile
	Command
	Time    string `json:"time,omitempty"`
	Days    []int  `json:"days,omitempty"`
	Enabled bool   `json:"enabled"`
}
type bulb struct {
	op sync.Mutex
	Light
	addr                   *net.UDPAddr
	inbox                  chan reply
	last, started, updated time.Time
	armed                  bool
}
type Hub struct {
	sceneAPI *sceneBridge
	scanMu   sync.Mutex
	mu       sync.Mutex
	devices  map[string]*bulb
	items    map[string]Item
	names    map[string]string
	db       *sql.DB
	conn     *net.UDPConn
	demo     bool
	only     string
	closing  bool
	mqtt     bool
}
type Snapshot struct {
	Lights   []Light `json:"lights"`
	Items    []Item  `json:"items"`
	Demo     bool    `json:"demo"`
	MQTT     bool    `json:"mqtt"`
	Timezone string  `json:"timezone"`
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
	h := &Hub{db: db, devices: map[string]*bulb{}, items: map[string]Item{}, demo: demo, only: only, names: map[string]string{}}
	rows, err := db.Query("SELECT data FROM library")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var data string
		var i Item
		if err = rows.Scan(&data); err != nil {
			return nil, err
		}
		if err = json.Unmarshal([]byte(data), &i); err != nil {
			return nil, err
		}
		if !i.valid() {
			return nil, fmt.Errorf("invalid library entry %s", i.ID)
		}
		h.items[i.ID] = i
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
		}
	}
	return h, rows.Err()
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
	h.devices[id] = b
	return b
}
func (h *Hub) snapshot() Snapshot {
	h.mu.Lock()
	defer h.mu.Unlock()
	tz, _ := time.Now().Zone()
	s := Snapshot{Lights: []Light{}, Items: []Item{}, Demo: h.demo, MQTT: h.mqtt, Timezone: tz}
	for _, b := range h.devices {
		l := b.Light
		if l.Mode == "animation" && l.On {
			for _, c := range l.frame(time.Since(b.started).Seconds()) {
				l.Frame = append(l.Frame, c.Hex())
			}
		}
		s.Lights = append(s.Lights, l)
	}
	for _, i := range h.items {
		if i.Kind != "device" {
			s.Items = append(s.Items, i)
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
	if strings.HasPrefix(i.ID, "device-") {
		return false
	}
	switch i.Kind {
	case "scene":
		return i.Look.valid() == nil && i.Mode != "live"
	case "group":
		return len(i.IDs) > 0
	case "schedule":
		_, err := time.Parse("15:04", i.Time)
		for _, d := range i.Days {
			if d < 0 || d > 6 {
				return false
			}
		}
		return err == nil && len(i.Time) == 5 && len(i.IDs) > 0 && len(i.Days) > 0 && i.Look.valid() == nil && i.Mode != "live"
	}
	return false
}
func (h *Hub) save(i Item, remove bool) error {
	return h.store(i, remove, false)
}
func (h *Hub) store(i Item, remove, create bool) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	if _, exists := h.items[i.ID]; create && exists {
		return errors.New("library ID already in use")
	}
	if remove {
		if i.ID == "" || strings.HasPrefix(i.ID, "device-") {
			return errors.New("invalid item")
		}
		if _, err := h.db.Exec("DELETE FROM library WHERE id=?", i.ID); err != nil {
			return err
		}
		delete(h.items, i.ID)
		return nil
	}
	if !i.valid() {
		return errors.New("check name, targets, color and schedule")
	}
	body, _ := json.Marshal(i)
	if _, err := h.db.Exec("INSERT OR REPLACE INTO library VALUES (?,?)", i.ID, string(body)); err != nil {
		return err
	}
	h.items[i.ID] = i
	if i.Kind == "device" {
		if b := h.devices[strings.TrimPrefix(i.ID, "device-")]; b != nil {
			b.Name = i.Name
			b.Room = i.Room
			b.Order = i.Order
		}
	}
	return nil
}
func scheduled(i Item, now time.Time) bool {
	if i.Kind != "schedule" || !i.Enabled || i.Time != now.Format("15:04") {
		return false
	}
	for _, d := range i.Days {
		if d == int(now.Weekday()) {
			return true
		}
	}
	return false
}
func (h *Hub) clock(done <-chan struct{}) {
	tick := time.NewTicker(time.Second)
	defer tick.Stop()
	prev := time.Now().Unix() / 60
	for {
		select {
		case <-done:
			return
		case now := <-tick.C:
			if now.Unix()/60 == prev {
				continue
			}
			prev = now.Unix() / 60
			for _, i := range h.snapshot().Items {
				if scheduled(i, now) {
					go func() {
						if err := h.apply(i.Command); err != nil {
							log.Printf("schedule %s: %v", i.Name, err)
						}
					}()
				}
			}
		}
	}
}
func (h *Hub) apply(c Command) error {
	return h.applyWithPatch(c, nil)
}
func (h *Hub) applyWithPatch(c Command, patch map[int]string) error {
	if patch == nil {
		if err := c.Look.valid(); err != nil {
			return err
		}
	} else if c.Brightness < 0 || c.Brightness > 100 {
		return errors.New("invalid brightness")
	}
	if len(c.IDs) == 0 || len(c.IDs) > 128 {
		return errors.New("select lights")
	}
	var wg sync.WaitGroup
	errs := make(chan error, len(c.IDs))
	seen := map[string]bool{}
	for _, id := range c.IDs {
		if seen[id] {
			continue
		}
		seen[id] = true
		h.mu.Lock()
		b := h.devices[id]
		h.mu.Unlock()
		if b == nil {
			errs <- errors.New("device not discovered")
			continue
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			b.op.Lock()
			defer b.op.Unlock()
			h.mu.Lock()
			current := b.Light
			closed := h.closing
			h.mu.Unlock()
			if !current.Online || closed {
				errs <- fmt.Errorf("%s unavailable", current.Name)
				return
			}
			l := c.Look
			if patch != nil {
				l.Zones = current.zoneColors(time.Since(b.started).Seconds())
				for slot, color := range patch {
					l.Zones[slot-1] = color
				}
				if err := l.valid(); err != nil {
					errs <- err
					return
				}
			}
			if !l.stream() {
				l.Layers = nil
				l.Zones = nil
			}
			if l.Mode == "color" {
				l.Kelvin = 0
			}
			if current.Model != "H1630" && (l.stream() || l.native() || (l.Mode == "white" && (l.Kelvin < 2000 || l.Kelvin > 9000 || current.Model == "WLED"))) {
				errs <- errors.New("unsupported mode for " + current.Model)
				return
			}
			var err error
			if !h.demo {
				if current.Model == "WLED" {
					err = h.wled(b, &l)
				} else {
					err = h.control(b, current, l)
				}
			}
			h.mu.Lock()
			defer h.mu.Unlock()
			if err != nil {
				b.Error = err.Error()
				errs <- fmt.Errorf("%s: %w", b.Name, err)
				return
			}
			b.Error = ""
			switch l.Mode {
			case "on":
				b.On = true
			case "stop", "off":
				if l.Mode == "off" {
					b.On = false
				}
				if b.Look.stream() || b.native() {
					b.Mode = "color"
					if b.Kelvin != 0 {
						b.Mode = "white"
					}
					b.Zones = nil
					b.Layers = nil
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
			b.updated = time.Now()
		}()
	}
	wg.Wait()
	close(errs)
	var all []error
	for err := range errs {
		all = append(all, err)
	}
	return errors.Join(all...)
}
