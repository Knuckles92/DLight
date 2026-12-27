package main

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"
)

// Exercise the generic Govee path with a fictional SKU. Check both what an
// agent sees and what the controller actually sends to the loopback lamp.
func TestGenericGoveeLamp(t *testing.T) {
	h, b, lamp := withLampModel(t, ":memory:", "H0000")
	rec := httptest.NewRecorder()
	h.routes("").ServeHTTP(rec, httptest.NewRequest("GET", "http://localhost/api/capabilities", nil))
	var result struct {
		Devices []struct {
			Model  string
			Modes  []string
			Kelvin []int
			Zones  int
		}
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &result); err != nil || len(result.Devices) != 1 {
		t.Fatalf("capabilities: %s (%v)", rec.Body.String(), err)
	}
	d := result.Devices[0]
	if d.Model != "H0000" || d.Zones != 0 || !slices.Equal(d.Kelvin, []int{2000, 9000}) {
		t.Fatalf("generic lamp limits: %+v", d)
	}
	for _, mode := range []string{"zones", "live", "animation", "rainbow"} {
		if slices.Contains(d.Modes, mode) {
			t.Errorf("unexpected mode %s", mode)
		}
	}
	send := func(l Look) error { return h.apply(Command{IDs: []string{b.ID}, Look: l}) }
	for _, l := range []Look{{Mode: "brightness", Brightness: 30}, {Mode: "white", Kelvin: 3000}} {
		if !slices.Contains(d.Modes, l.Mode) {
			t.Fatalf("missing mode %s", l.Mode)
		}
		if err := send(l); err != nil {
			t.Fatal(err)
		}
	}
	for _, l := range []Look{
		{Mode: "white", Kelvin: 1000},
		{Mode: "rainbow"},
		{Mode: "animation", Layers: []Layer{{Mode: "flow", Colors: []string{"#112233", "#445566"}, Seconds: 2, Opacity: 100}}},
	} {
		if err := send(l); !errors.Is(err, errUnsupported) {
			t.Fatalf("%s should be blocked, got %v", l.Mode, err)
		}
	}
	if got := lamp.view(); got.brightness != 30 || got.kelvin != 3000 || got.arms != 0 || got.frames != 0 {
		t.Fatalf("unexpected lamp state: %+v", got)
	}
}

func TestLocalLamp(t *testing.T) {
	loop := &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)}
	lamp, err := net.ListenUDP("udp4", loop)
	if err != nil {
		t.Fatal(err)
	}
	defer lamp.Close()
	h := demo(t, ":memory:")
	h.demo = false
	h.conn, err = net.ListenUDP("udp4", loop)
	if err != nil {
		t.Fatal(err)
	}
	defer h.shutdown()
	b := h.devices["demo-1"]
	b.addr = lamp.LocalAddr().(*net.UDPAddr)
	go h.receive()
	frames := make(chan int, 8)
	go func() {
		var armed byte
		kelvin := 3000
		for {
			buf := make([]byte, 4096)
			n, src, err := lamp.ReadFromUDP(buf)
			if err != nil {
				return
			}
			var env struct{ Msg reply }
			if json.Unmarshal(buf[:n], &env) != nil {
				return
			}
			r := env.Msg
			switch r.Cmd {
			case "colorwc":
				kelvin = r.Data.ColorTemInKelvin
			case "devStatus":
				lamp.WriteToUDP(message("devStatus", obj{"onOff": 1, "colorTemInKelvin": kelvin, "brightness": 78}), src)
			case "status":
				lamp.WriteToUDP(message("status", obj{"pt": encode([]byte{187, 0, 1, 178, armed})}), src)
			case "razer":
				pkt, _ := base64.StdEncoding.DecodeString(r.Data.Pt)
				if len(pkt) == 6 {
					armed = pkt[4]
				} else if armed == 1 {
					frames <- len(pkt)
				}
			}
		}
	}()
	send := func(l Look) {
		t.Helper()
		if err := h.apply(Command{IDs: []string{"demo-1"}, Look: l}); err != nil {
			t.Fatal(err)
		}
	}
	send(Look{Mode: "white", Kelvin: 1000})
	send(Look{Mode: "animation", Layers: []Layer{{Mode: "flow", Colors: []string{"#0000ff", "#00ff00"}, Seconds: 10, Opacity: 100}}})
	select {
	case n := <-frames:
		if n != 43 {
			t.Fatal(n)
		}
	case <-time.After(time.Second):
		t.Fatal("no stream")
	}
	send(Look{Mode: "stop"})
	if b.armed || b.Mode != "white" || b.Kelvin != 1000 {
		t.Fatal("did not restore base")
	}
}

type roundTrip func(*http.Request) (*http.Response, error)

func (f roundTrip) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
func TestWLEDStateAndCommand(t *testing.T) {
	h := demo(t, ":memory:")
	defer h.shutdown()
	if err := h.addWLED("192.168.1.80"); err != nil {
		t.Fatal(err)
	}
	b := h.devices["wled-192.168.1.80"]
	old := bridge
	defer func() { bridge = old }()
	bridge = &http.Client{Transport: roundTrip(func(r *http.Request) (*http.Response, error) {
		if r.URL.Path != "/json/state" {
			t.Error("wrong endpoint")
		}
		if r.Method == "POST" {
			body, _ := io.ReadAll(r.Body)
			if !strings.Contains(string(body), "[[1,2,3]]") {
				t.Error(string(body))
			}
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`{"on":true,"bri":128,"seg":[{"col":[[1,2,3,0]]}]}`))}, nil
	})}
	if err := h.wled(b, nil); err != nil || b.Color != "#010203" || b.Brightness != 50 {
		t.Fatal(err, b.Light)
	}
	if err := h.wled(b, &Look{Mode: "color", Color: "#010203"}); err != nil {
		t.Fatal(err)
	}
}
