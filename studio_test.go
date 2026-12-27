package main

import (
	"net/http/httptest"
	"strings"
	"testing"
)

func TestSequence(t *testing.T) {
	a := Layer{Mode: "sequence", Mask: []int{1, 12}, Opacity: 100, Frames: []Keyframe{
		{Seconds: 2, Colors: []string{"#000000"}, Ease: "smooth"},
		{Seconds: 1, Colors: []string{"#ffffff"}, Ease: "hold"},
	}}
	l := Look{Mode: "animation", Layers: []Layer{a}}
	if err := l.valid(); err != nil {
		t.Fatal(err)
	}
	for sec, want := range map[float64]string{0: "#000000", 0.5: "#282828", 1: "#808080", 2.9: "#ffffff", 3: "#000000"} {
		f := l.frame(sec)
		if f[0].Hex() != want || f[11] != f[0] || f[1].Hex() != "#000000" {
			t.Fatal(sec, f)
		}
	}
	a.Repeat = 2
	a.Frames[1].Ease = "linear"
	if a.sequence(2.5)[0].Hex() != "#808080" || a.sequence(5.5)[0].Hex() != "#ffffff" || a.sequence(6)[0].Hex() != "#ffffff" {
		t.Fatal("repeat")
	}
	a.Mask = []int{1, 1}
	if a.validExtras() {
		t.Fatal("duplicate mask")
	}
	a.Mask = nil
	a.Frames[1].Seconds = 0
	if a.validExtras() {
		t.Fatal("zero duration")
	}
	a.Frames[1].Seconds = 1
	a.Frames[1].Colors = []string{"#777777", "#444444"}
	if a.validExtras() {
		t.Fatal("partial frame")
	}
}
func TestStudioAPI(t *testing.T) {
	h := demo(t, ":memory:")
	defer h.shutdown()
	api := h.routes("")
	post := func(name, body string, want int) string {
		t.Helper()
		r := httptest.NewRequest("POST", "http://localhost/api/"+name, strings.NewReader(body))
		r.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		api.ServeHTTP(w, r)
		if w.Code != want {
			t.Fatalf("%s: %d %s", name, w.Code, w.Body.String())
		}
		return w.Body.String()
	}
	const seq = `"mode":"animation","layers":[{"mode":"sequence","opacity":100,"frames":[{"colors":["#ff0000"],"seconds":2},{"colors":["#0000ff"],"seconds":2}]}]`
	before := h.devices["demo-1"].Color
	if !strings.Contains(post("preview", `{"times":[1],`+seq+`}`, 200), "#800080") {
		t.Fatal("preview")
	}
	post("preview", `{"times":[-1],`+seq+`}`, 400)
	post("create", `{"id":"blue","name":"Blue","kind":"scene",`+seq+`}`, 200)
	post("create", `{"id":"blue","name":"Collision","kind":"scene","mode":"off"}`, 400)
	post("batch", `{"commands":[{"ids":["demo-1"],"mode":"off"},{"ids":["demo-1"],"mode":"on"}]}`, 400)
	if l := h.devices["demo-1"]; l.Mode != "color" || l.Color != before || !l.On {
		t.Fatal("unexpected mutation")
	}
	post("play", `{"ids":["demo-1"],"id":"blue"}`, 200)
	if h.devices["demo-1"].Mode != "animation" {
		t.Fatal("scene replaced")
	}
	post("paint", `{"ids":["demo-1"],"slots":{"13":"#ffaaee"}}`, 400)
	post("paint", `{"ids":["demo-1","demo-2"],"slots":{"12":"#ffaaee"}}`, 200)
	lights := h.devices
	if lights["demo-1"].Zones[11] != "#ffaaee" || lights["demo-2"].Zones[0] != "#aa72ff" || lights["demo-1"].Zones[0] == lights["demo-2"].Zones[0] {
		t.Fatal(lights)
	}
	scenes := catalog()
	if len(scenes) != 48 {
		t.Fatal("expected 42 built-in and 6 Nature presets")
	}
	names := map[string]bool{}
	for _, s := range scenes {
		if err := s.Look.valid(); err != nil {
			t.Fatal(s, err)
		}
		if names[s.Name] {
			t.Fatalf("duplicate preset name %s", s.Name)
		}
		names[s.Name] = true
		if s.Collection == "" && s.Mood == "" {
			t.Fatalf("built-in preset %s missing mood", s.Name)
		}
	}
}

func TestPresetScenes(t *testing.T) {
	light := func(f [12]RGB) (sum float64) {
		for _, c := range f {
			sum += .2126*float64(c[0]) + .7152*float64(c[1]) + .0722*float64(c[2])
		}
		return sum / 12 / 255
	}
	for _, s := range catalog() {
		if !s.Look.native() && s.Look.Transition == 0 {
			t.Errorf("%s has no soft start", s.Name)
		}
		if s.Look.Mode != "animation" {
			continue
		}
		// Every animation must move, and none may flash more than three times
		// in a second, the usual limit for photosensitive viewers.
		moves := false
		var rises []float64
		low := light(s.Look.frame(0))
		up := false
		for i := 1; i < 3000; i++ {
			at := float64(i) / 10
			f := s.Look.frame(at)
			moves = moves || f != s.Look.frame(0)
			v := light(f)
			if v > low+.1 && !up {
				up = true
				rises = append(rises, at)
				if n := len(rises); n > 3 && at-rises[n-4] < 1 {
					t.Fatalf("%s flashes too fast at %.1fs", s.Name, at)
				}
			}
			if v < low+.05 {
				up = false
			}
			low = min(low+.002, v)
		}
		if !moves {
			t.Errorf("%s never moves", s.Name)
		}
		if s.Name == "Wind down" || s.Name == "Slow sunset" {
			end := s.Look.frame(1801)
			if end != s.Look.frame(90000) || light(end) > .15 || light(s.Look.frame(0)) < .5 {
				t.Errorf("%s must end dark and stay there", s.Name)
			}
		}
	}
}
