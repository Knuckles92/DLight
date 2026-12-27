package main

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

func demo(t *testing.T, path string) *Hub {
	t.Helper()
	h, err := openHub(path, true, "")
	if err != nil {
		t.Fatal(err)
	}
	return h
}
func TestFrames(t *testing.T) {
	for _, test := range []struct {
		s    string
		want []byte
	}{
		{streamSwitch(true), []byte{187, 0, 1, 177, 1, 10}},
		{streamSwitch(false), []byte{187, 0, 1, 177, 0, 11}},
		{nativePacket("rainbow"), append(append([]byte{51, 5, 4, 22}, make([]byte, 15)...), 36)},
	} {
		got, err := base64.StdEncoding.DecodeString(test.s)
		if err != nil || !bytes.Equal(got, test.want) {
			t.Fatalf("got %x want %x", got, test.want)
		}
	}
	var frame [12]RGB
	frame[0] = RGB{1, 2, 3}
	b, _ := base64.StdEncoding.DecodeString(packet(frame, []int{2, 1, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12}))
	if len(b) != 43 || !bytes.Equal(b[:12], []byte{187, 0, 38, 176, 0, 12, 0, 0, 0, 1, 2, 3}) {
		t.Errorf("invalid zone frame %x", b)
	}
}
func TestAnimation(t *testing.T) {
	l := Look{Mode: "animation", Layers: []Layer{{Mode: "gradient", Seconds: 2, Colors: []string{"#ff0000", "#0000ff"}, Opacity: 100}}}
	f := l.frame(0)
	if f[0].Hex() != "#ff0000" || f[3].Hex() != "#aa0055" || f[11].Hex() != "#0000ff" {
		t.Fatal(f)
	}
	l.Layers[0].Mode = "timeline"
	if l.frame(1)[0].Hex() != "#0000ff" || l.frame(0) != l.frame(2) {
		t.Fatal("timeline")
	}
	l.Layers = append(l.Layers, Layer{Mode: "pulse", Colors: []string{"#000000", "#000000"}, Seconds: 1, Opacity: 50})
	if l.frame(0)[0].Hex() != "#800000" {
		t.Fatal("layer blend")
	}
}
func TestRoutesAndPersistence(t *testing.T) {
	path := filepath.Join(t.TempDir(), "test.db")
	h := demo(t, path)
	call := func(route, payload string, want int) {
		r := httptest.NewRequest("POST", "http://localhost:8738/api/"+route, strings.NewReader(payload))
		r.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		h.routes("").ServeHTTP(w, r)
		if w.Code != want {
			t.Fatalf("%s %d %s", route, w.Code, w.Body.String())
		}
	}
	call("save", `{"id":"device-demo-1","name":"Desk","kind":"device","room":"Studio"}`, 200)
	call("save", `{"id":"a","kind":"scene","name":"Warm","mode":"white","kelvin":1000}`, 200)
	call("save", `{"id":"device-demo-2","name":"Other","kind":"device","order":[1,2]}`, 400)
	call("save", `{"id":"b","kind":"schedule","name":"Wake","mode":"on","enabled":true,"time":"08:15","days":[1],"ids":["demo-1"]}`, 200)
	call("control", `{"ids":["demo-1"],"mode":"color","color":"oops"}`, 400)
	call("control", `{"ids":["demo-1"],"mode":"zones","zones":["#ffffff"]}`, 400)
	call("control", `{"ids":["demo-1"],"mode":"color","color":"#ab12ff","ip":"other"}`, 400)
	call("play", `{"id":"a","ids":["demo-1"]}`, 200)
	if h.devices["demo-1"].Kelvin != 1000 || h.devices["demo-2"].Kelvin != 0 {
		t.Fatal("isolation")
	}
	call("control", `{"ids":["demo-1","demo-2"],"mode":"off"}`, 200)
	if h.devices["demo-1"].On || h.devices["demo-2"].On {
		t.Fatal("group control")
	}
	h.shutdown()
	h = demo(t, path)
	defer h.shutdown()
	if h.devices["demo-1"].Name != "Desk" || h.devices["demo-1"].Room != "Studio" {
		t.Fatal("profile")
	}
	when := time.Date(2026, 1, 5, 8, 15, 10, 0, time.UTC)
	if !scheduled(h.items["b"], when, nil) || scheduled(h.items["b"], when.Add(24*time.Hour), nil) {
		t.Fatal("weekly trigger")
	}
	call("remove", `{"id":"b"}`, 200)
}
func TestAccess(t *testing.T) {
	h := demo(t, ":memory:")
	defer h.shutdown()
	for _, c := range []struct {
		host, origin, pw string
		expected         int
	}{
		{"localhost:8738", "", "", 200}, {"another.invalid", "", "", 403}, {"localhost", "https://other.invalid", "", 403}, {"localhost", "", "password", 401},
	} {
		req := httptest.NewRequest("GET", "http://"+c.host+"/api/state", nil)
		req.Header.Set("Origin", c.origin)
		w := httptest.NewRecorder()
		h.routes(c.pw).ServeHTTP(w, req)
		if w.Code != c.expected {
			t.Error(c, w.Code)
		}
	}
}
func TestServeLogin(t *testing.T) {
	h := demo(t, ":memory:")
	defer h.shutdown()
	handler := h.routesForLogin("", "tester@example.invalid")
	for _, tc := range []struct {
		remote, login string
		want          int
	}{
		{"127.0.0.1:50000", "", 403},
		{"127.0.0.1:50000", "other@example.invalid", 403},
		{"192.0.2.10:50000", "tester@example.invalid", 403},
		{"127.0.0.1:50000", "tester@example.invalid", 200},
	} {
		r := httptest.NewRequest("GET", "https://example.invalid/api/state", nil)
		r.RemoteAddr = tc.remote
		if tc.login != "" {
			r.Header.Set("Tailscale-User-Login", tc.login)
		}
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, r)
		if w.Code != tc.want {
			t.Fatalf("got %d for %+v", w.Code, tc)
		}
	}
}

func TestOnlyAndWatchdog(t *testing.T) {
	h := demo(t, ":memory:")
	defer h.shutdown()
	h.only = "demo-1"
	var scan reply
	json.Unmarshal([]byte(`{"cmd":"scan","data":{"ip":"192.0.2.3","sku":"H1630","device":"other"}}`), &scan)
	h.accept(net.ParseIP("192.0.2.3"), scan)
	if h.devices["other"] != nil {
		t.Fatal("discovery filter")
	}
	b := h.devices["demo-1"]
	before := b.Look
	zones := make([]string, 12)
	for i := range zones {
		zones[i] = "#ffffff"
	}
	if err := h.apply(Command{[]string{b.ID}, Look{Mode: "live", Zones: zones}}); err != nil {
		t.Fatal(err)
	}
	b.updated = time.Now().Add(-5 * time.Second)
	h.tick(b)
	if !reflect.DeepEqual(before, b.Look) {
		t.Errorf("watchdog %+v", b.Look)
	}
}
func TestHTTPWLED(t *testing.T) {
	h := demo(t, ":memory:")
	defer h.shutdown()
	if h.addWLED("127.0.0.1") == nil || h.addWLED("10.1.2.3") != nil {
		t.Fatal("invalid address handling")
	}
	var _ http.Handler = h.routes("")
}
