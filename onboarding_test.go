package main

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
)

func postAPI(t *testing.T, h *Hub, route, payload string, want int) Snapshot {
	t.Helper()
	r := httptest.NewRequest("POST", "http://localhost:8738/api/"+route, strings.NewReader(payload))
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.routes("").ServeHTTP(w, r)
	if w.Code != want {
		t.Fatalf("POST /api/%s got %d want %d: %s", route, w.Code, want, w.Body.String())
	}
	var snap Snapshot
	if want == 200 {
		if err := json.Unmarshal(w.Body.Bytes(), &snap); err != nil {
			t.Fatalf("decode snapshot: %v", err)
		}
	}
	return snap
}

func TestIdentifyLampRestoresState(t *testing.T) {
	oldStep := identifyStep
	identifyStep = 35 * time.Millisecond
	t.Cleanup(func() { identifyStep = oldStep })

	h, _, f := withLamp(t, ":memory:")

	// Validation: unknown lamp fails cleanly.
	postAPI(t, h, "identify", `{"id":"missing"}`, 400)

	// 1. Solid color lamp ON: flashes brightness and restores exact color & brightness without recording undo.
	snap := postAPI(t, h, "identify", `{"id":"lamp"}`, 200)
	if !snap.Lights[0].Identifying {
		t.Fatal("expected identifying=true immediately after POST /api/identify")
	}
	// Duplicate call while already identifying is an idempotent no-op.
	postAPI(t, h, "identify", `{"id":"lamp"}`, 200)
	eventually(t, "identify completes", func() bool { return !h.light("lamp").Identifying })
	v := f.view()
	if !v.on || v.brightness != 80 || v.color != (RGB{255, 0, 0}) {
		t.Fatalf("lamp not restored after identify: %+v", v)
	}
	if !slices.Contains(v.levels, 100) || !slices.Contains(v.levels, 10) {
		t.Fatalf("expected brightness pulse steps in %v", v.levels)
	}
	if h.snapshot().Undo != 0 {
		t.Fatalf("identify should not record undo history, got %d", h.snapshot().Undo)
	}

	// 2. Lamp OFF: pulses briefly and restores back to OFF.
	do(t, h, Look{Mode: "off"})
	postAPI(t, h, "identify", `{"id":"lamp"}`, 200)
	eventually(t, "off lamp identify completes", func() bool { return !h.light("lamp").Identifying })
	if v := f.view(); v.on {
		t.Fatalf("expected lamp back off after identify, got %+v", v)
	}

	// 3. Streaming animation lamp: pulses frames without disarming stream.
	do(t, h, Look{Mode: "on"})
	do(t, h, flow)
	eventually(t, "stream armed", func() bool { return f.view().armed })
	framesBefore := f.view().frames
	postAPI(t, h, "identify", `{"id":"lamp"}`, 200)
	eventually(t, "stream identify completes", func() bool { return !h.light("lamp").Identifying })
	if v := f.view(); !v.armed || v.frames <= framesBefore+2 || h.light("lamp").Mode != "animation" {
		t.Fatalf("expected animation stream preserved: view=%+v light=%+v", v, h.light("lamp"))
	}

	// 4. Interrupted by a user command: identify must NOT overwrite the new color.
	do(t, h, Look{Mode: "color", Color: "#ff0000", Brightness: 80})
	postAPI(t, h, "identify", `{"id":"lamp"}`, 200)
	time.Sleep(20 * time.Millisecond)
	do(t, h, Look{Mode: "color", Color: "#00ff00", Brightness: 65})
	eventually(t, "interrupted identify finishes", func() bool { return !h.light("lamp").Identifying })
	time.Sleep(80 * time.Millisecond)
	if v, l := f.view(), h.light("lamp"); v.color != (RGB{0, 255, 0}) || v.brightness != 65 || l.Color != "#00ff00" {
		t.Fatalf("interrupted identify overwrote user command: view=%+v light=%+v", v, l)
	}
}

func TestIdentifyDemoMode(t *testing.T) {
	oldStep := identifyStep
	identifyStep = 25 * time.Millisecond
	t.Cleanup(func() { identifyStep = oldStep })

	h := demo(t, ":memory:")
	defer h.shutdown()

	snap := postAPI(t, h, "identify", `{"id":"demo-1"}`, 200)
	var found bool
	for _, l := range snap.Lights {
		if l.ID == "demo-1" {
			found = true
			if !l.Identifying {
				t.Fatal("expected demo-1 identifying=true")
			}
		}
	}
	if !found {
		t.Fatal("demo-1 missing")
	}
	eventually(t, "demo identify clears", func() bool { return !h.light("demo-1").Identifying })
	if h.snapshot().Undo != 0 {
		t.Fatal("demo identify recorded undo")
	}
}

func TestWLEDRegistrationIdentifyAndPersistence(t *testing.T) {
	oldStep := identifyStep
	identifyStep = 25 * time.Millisecond
	t.Cleanup(func() { identifyStep = oldStep })

	path := filepath.Join(t.TempDir(), "wled.db")
	h, err := openHub(path, false, "")
	if err != nil {
		t.Fatal(err)
	}

	var mu sync.Mutex
	var posts []string
	reachable := true
	oldBridge := bridge
	t.Cleanup(func() { bridge = oldBridge })
	bridge = &http.Client{Transport: roundTrip(func(r *http.Request) (*http.Response, error) {
		mu.Lock()
		ok := reachable
		if r.Method == "POST" {
			raw, _ := io.ReadAll(r.Body)
			posts = append(posts, string(raw))
		}
		mu.Unlock()
		if !ok {
			return nil, errors.New("connection refused")
		}
		return &http.Response{
			StatusCode: 200,
			Body:       io.NopCloser(strings.NewReader(`{"on":true,"bri":180,"seg":[{"col":[[20,180,255,0]]}]}`)),
		}, nil
	})}

	// Reject loopback and public IPs.
	postAPI(t, h, "wled", `{"ip":"127.0.0.1"}`, 400)
	postAPI(t, h, "wled", `{"ip":"8.8.8.8"}`, 400)

	// Reject unreachable device without saving.
	mu.Lock()
	reachable = false
	mu.Unlock()
	postAPI(t, h, "wled", `{"ip":"192.168.1.90"}`, 400)
	if len(h.snapshot().Lights) != 0 {
		t.Fatal("unreachable WLED should not be registered")
	}

	// Register reachable WLED with name and room.
	mu.Lock()
	reachable = true
	mu.Unlock()
	snap := postAPI(t, h, "wled", `{"ip":"192.168.1.90","name":"Desk Strip","room":"Office"}`, 200)
	if len(snap.Lights) != 1 || snap.Lights[0].ID != "wled-192.168.1.90" || snap.Lights[0].Name != "Desk Strip" || snap.Lights[0].Room != "Office" || !snap.Lights[0].Online {
		t.Fatalf("unexpected WLED snapshot: %+v", snap.Lights)
	}
	if len(snap.Items) != 0 {
		t.Fatalf("internal wled/device items should be hidden from snapshot items: %+v", snap.Items)
	}

	// Blink-to-identify on WLED sends pulses and restores state.
	postAPI(t, h, "identify", `{"id":"wled-192.168.1.90"}`, 200)
	eventually(t, "wled identify clears", func() bool { return !h.light("wled-192.168.1.90").Identifying })
	mu.Lock()
	postCount := len(posts)
	mu.Unlock()
	if postCount < 5 {
		t.Fatalf("expected 4 pulse posts + 1 restore post, got %d", postCount)
	}

	// Restart hub and verify persisted WLED reloads automatically with saved name & room.
	h.shutdown()
	h, err = openHub(path, false, "")
	if err != nil {
		t.Fatal(err)
	}
	defer h.shutdown()
	h.loadWLED()
	reloaded := h.light("wled-192.168.1.90")
	if reloaded.ID != "wled-192.168.1.90" || reloaded.Name != "Desk Strip" || reloaded.Room != "Office" {
		t.Fatalf("persisted WLED did not reload cleanly: %+v", reloaded)
	}

	// Remove WLED via /api/remove and confirm cleanup.
	afterRemove := postAPI(t, h, "remove", `{"id":"wled-192.168.1.90"}`, 200)
	if len(afterRemove.Lights) != 0 {
		t.Fatalf("WLED should be removed from lights: %+v", afterRemove.Lights)
	}

	// Reject /api/wled in demo mode and when -only is set.
	demoHub := demo(t, ":memory:")
	defer demoHub.shutdown()
	postAPI(t, demoHub, "wled", `{"ip":"192.168.1.90"}`, 400)
	h.only = "SOME-ID"
	postAPI(t, h, "wled", `{"ip":"192.168.1.91"}`, 400)
}

func TestOnboardingStatePersistence(t *testing.T) {
	path := filepath.Join(t.TempDir(), "onboard.db")
	h, err := openHub(path, false, "")
	if err != nil {
		t.Fatal(err)
	}
	// Fresh database starts with onboarded=false.
	if h.snapshot().Onboarded {
		t.Fatal("fresh DB should start with onboarded=false")
	}

	// Complete onboarding and persist across restart.
	snap := postAPI(t, h, "onboarding", `{"complete":true}`, 200)
	if !snap.Onboarded || len(snap.Items) != 0 {
		t.Fatalf("expected onboarded=true and hidden item: %+v", snap)
	}
	h.shutdown()

	h, err = openHub(path, false, "")
	if err != nil {
		t.Fatal(err)
	}
	if !h.snapshot().Onboarded {
		t.Fatal("onboarded=true did not persist across restart")
	}

	// Allow re-opening onboarding explicitly.
	snap = postAPI(t, h, "onboarding", `{"complete":false}`, 200)
	if snap.Onboarded {
		t.Fatal("expected onboarded=false after reset")
	}
	h.shutdown()

	// Upgraded existing DB (saved device profile, no onboarding row) defaults to onboarded=true.
	existing := demo(t, ":memory:")
	defer existing.shutdown()
	postAPI(t, existing, "save", `{"id":"device-demo-1","kind":"device","name":"Desk","room":"Office"}`, 200)
	if !existing.snapshot().Onboarded {
		t.Fatal("existing configured DB should default to onboarded=true")
	}
}
