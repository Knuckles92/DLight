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
	if len(scenes) != 18 {
		t.Fatal("expected 12 built-in and 6 Nature presets")
	}
	for _, s := range scenes {
		if err := s.Look.valid(); err != nil {
			t.Fatal(s, err)
		}
	}
}
