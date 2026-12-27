package main

import (
	_ "embed"
	"encoding/json"
	"errors"
	"math"
	"net/http"
	"sync"
)

//go:embed ui/src/presets.json
var presets []byte

//go:embed examples/natural-scenes.json
var naturePack []byte

type preset struct {
	Name       string `json:"name"`
	Mood       string `json:"mood,omitempty"`
	Look       Look   `json:"look"`
	Art        int    `json:"art"`
	Collection string `json:"collection,omitempty"`
}

func catalog() []preset {
	var scenes []preset
	var pack []Item
	if json.Unmarshal(presets, &scenes) != nil || json.Unmarshal(naturePack, &pack) != nil {
		panic("invalid embedded scenes")
	}
	art := []int{2, 3, 4, 5, 2, 5}
	for i, item := range pack {
		scenes = append(scenes, preset{item.Name, "", item.Look, art[i%len(art)], "nature"})
	}
	return scenes
}

type Keyframe struct {
	Colors  []string `json:"colors"`
	Seconds float64  `json:"seconds"`
	Ease    string   `json:"ease,omitempty"`
}

func (a Layer) validExtras() bool {
	seen := [13]bool{}
	for _, n := range a.Mask {
		if n < 1 || n > 12 || seen[n] {
			return false
		}
		seen[n] = true
	}
	if a.Mode != "sequence" {
		return len(a.Frames) == 0 && a.Repeat == 0
	}
	if a.Opacity < 0 || a.Opacity > 100 || a.Repeat < 0 || a.Repeat > 10000 ||
		len(a.Frames) < 2 || len(a.Frames) > 128 || len(a.Colors) != 0 || a.Seconds != 0 {
		return false
	}
	for _, f := range a.Frames {
		if f.Seconds < 0.1 || f.Seconds > 86400 || (len(f.Colors) != 1 && len(f.Colors) != 12) {
			return false
		}
		switch f.Ease {
		case "", "linear", "smooth", "hold":
		default:
			return false
		}
		for _, c := range f.Colors {
			if !validHex(c) {
				return false
			}
		}
	}
	return true
}

// Each frame specifies how long it takes to reach the next one. On the
// last finite pass the final frame holds instead of wrapping to the first.
func (a Layer) sequence(t float64) [12]RGB {
	duration := 0.0
	for _, f := range a.Frames {
		duration += f.Seconds
	}
	elapsed := math.Mod(t, duration)
	last := len(a.Frames) - 1
	i := 0
	for i < last && elapsed >= a.Frames[i].Seconds {
		elapsed -= a.Frames[i].Seconds
		i++
	}
	if a.Repeat > 0 && t >= float64(a.Repeat)*duration {
		i = last
	}
	f, next := a.Frames[i], a.Frames[(i+1)%len(a.Frames)]
	if i == last && a.Repeat > 0 && t >= float64(a.Repeat-1)*duration {
		next = f
	}
	x := min(1.0, elapsed/f.Seconds)
	switch f.Ease {
	case "hold":
		x = 0
	case "smooth":
		x = x * x * (3 - 2*x)
	}
	var colors [12]RGB
	for j := range colors {
		colors[j] = mix(rgb(f.Colors[j%len(f.Colors)]), rgb(next.Colors[j%len(next.Colors)]), x)
	}
	return colors
}

func (l Look) zoneColors(t float64) []string {
	colors := make([]string, 12)
	if l.stream() {
		for i, c := range l.frame(t) {
			colors[i] = c.Hex()
		}
	} else {
		for i := range colors {
			colors[i] = l.Color
		}
	}
	return colors
}

type Paint struct {
	IDs        []string       `json:"ids"`
	Slots      map[int]string `json:"slots"`
	Brightness int            `json:"brightness,omitempty"`
	Transition float64        `json:"transition,omitempty"`
}

func (h *Hub) paint(p Paint) error {
	if len(p.Slots) == 0 {
		return errors.New("supply slots 1-12")
	}
	for n, c := range p.Slots {
		if n < 1 || n > 12 || !validHex(c) {
			return errors.New("use slots 1-12 with #rrggbb colors")
		}
	}
	// The command takes the current frame under each device's operation lock.
	return h.dispatch(request{Command: Command{p.IDs, Look{Mode: "zones", Brightness: p.Brightness, Transition: p.Transition}}, patch: p.Slots})
}

func (h *Hub) batch(commands []Command) error {
	if len(commands) == 0 || len(commands) > 128 {
		return errors.New("supply 1-128 commands")
	}
	seen := map[string]bool{}
	for _, c := range commands {
		if err := c.Look.valid(); err != nil {
			return err
		}
		if len(c.IDs) == 0 {
			return errors.New("missing targets")
		}
		for _, id := range c.IDs {
			if id == "" || seen[id] || len(seen) >= 128 {
				return errors.New("use 1-128 unique targets across commands")
			}
			seen[id] = true
		}
	}
	var wg sync.WaitGroup
	errs := make([]error, len(commands))
	for i, c := range commands {
		wg.Add(1)
		go func() { defer wg.Done(); errs[i] = h.apply(c) }()
	}
	wg.Wait()
	return errors.Join(errs...)
}

func (h *Hub) studioRoutes(mux *http.ServeMux) {
	scenes := catalog()
	mux.HandleFunc("GET /api/presets", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(scenes)
	})
	mux.HandleFunc("GET /api/capabilities", func(w http.ResponseWriter, r *http.Request) {
		devices := []obj{}
		for _, l := range h.snapshot().Lights {
			modes := []string{"on", "off", "brightness", "color", "stop"}
			d := obj{"id": l.ID, "model": l.Model, "name": l.Name, "brightness": []int{1, 100}}
			if l.Model != "WLED" {
				modes = append(modes, "white", "wake")
				d["kelvin"] = []int{2000, 9000}
			}
			if l.Model == "H1630" {
				d["kelvin"] = []int{1000, 10000}
				d["zones"] = 12
				d["order"] = l.Order
				modes = append(modes, "animation", "zones", "live", "rainbow", "night_light", "white_light", "work", "reading")
				for _, s := range naturalScenes {
					modes = append(modes, s.Mode)
				}
			}
			d["modes"] = modes
			devices = append(devices, d)
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(obj{"devices": devices, "layerModes": []string{"gradient", "flow", "orbit", "pulse", "fire", "timeline", "sequence"},
			"maxLayers": 4, "targetFPS": 10, "maxFrames": 128, "maxRequestBytes": 65536, "easing": []string{"linear", "smooth", "hold"}, "maxFrameSeconds": 86400, "minFrameSeconds": 0.1, "maxTransitionSeconds": maxTransition})
	})
	mux.HandleFunc("POST /api/preview", func(w http.ResponseWriter, r *http.Request) {
		var req preview
		if err := decode(w, r, &req); err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		if req.valid() != nil || (!req.stream() && req.Mode != "color") || len(req.Times) < 1 || len(req.Times) > 256 {
			http.Error(w, "supply a valid animation, zones, live or color and 1-256 sample times", 400)
			return
		}
		frames := make([][]string, len(req.Times))
		for i, t := range req.Times {
			if t < 0 || t > 1e9 {
				http.Error(w, "invalid sample time", 400)
				return
			}
			frames[i] = req.zoneColors(t)
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(obj{"frames": frames})
	})
}
