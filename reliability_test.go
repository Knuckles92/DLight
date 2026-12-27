package main

import (
	"errors"
	"io"
	"net/http"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// A saved scene that needs a startup option must not stop the server.
func TestUnusableLibraryRowIsSkipped(t *testing.T) {
	path := filepath.Join(t.TempDir(), "test.db")
	h := demo(t, path)
	for id, data := range map[string]string{
		"wave":   `{"id":"wave","kind":"scene","name":"Wave","mode":"natural_wave"}`,
		"broken": `{"id":`,
		"good":   `{"id":"good","kind":"scene","name":"Good","mode":"color","color":"#112233"}`,
	} {
		if _, err := h.db.Exec("INSERT INTO library VALUES (?,?)", id, data); err != nil {
			t.Fatal(err)
		}
	}
	h.shutdown()

	h = demo(t, path)
	if len(h.items) != 1 || h.items["good"].Name != "Good" {
		t.Fatal(h.items)
	}
	if h.store(Item{ID: "wave", Kind: "scene", Profile: Profile{Name: "New"}, Command: Command{Look: Look{Mode: "off"}}}, false, true) == nil {
		t.Fatal("create replaced a skipped entry")
	}
	h.shutdown()

	// The entry returns once its option is back.
	prev := naturalScenes
	defer func() { naturalScenes = prev }()
	naturalScenes = naturalChoices()
	h = demo(t, path)
	defer h.shutdown()
	if h.items["wave"].Mode != "natural_wave" {
		t.Fatal("skipped entry was lost")
	}
}

// Without internet access the scene bridge must leave local control running.
func TestSceneBridgeOutageAtStartup(t *testing.T) {
	online := false
	s := &sceneBridge{device: "office", key: "k", client: &http.Client{Transport: roundTrip(func(r *http.Request) (*http.Response, error) {
		if !online {
			return nil, errors.New("no route")
		}
		body := `{"code":200,"payload":{"device":"office","sku":"H1630","capabilities":[{"type":"devices.capabilities.dynamic_scene","instance":"lightScene","parameters":{"options":[{"name":"Wave","value":{"id":95,"paramId":42}}]}}]}}`
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body))}, nil
	})}}
	scenes := s.startup()
	if len(scenes) != 6 || !scenes[0].Cloud {
		t.Fatal(scenes)
	}
	lamp := Light{ID: "office", Model: "H1630"}
	if s.play(lamp, "natural_wave") == nil {
		t.Fatal("played without a connection")
	}
	online = true
	if err := s.play(lamp, "natural_wave"); err != nil {
		t.Fatal(err)
	}
	if s.play(lamp, "natural_fire") == nil {
		t.Fatal("played a scene the account does not have")
	}
}

// A lamp that lost power answers polls again but ignores frames.
func TestStreamRestartsAfterPowerCut(t *testing.T) {
	t.Parallel()
	h, b, f := withLamp(t, ":memory:")
	do(t, h, flow)
	h.poll(b)
	if v := f.view(); !v.armed || v.arms != 1 {
		t.Fatal("healthy stream was restarted", v)
	}
	f.set(func() { f.armed = false })
	before := f.view().frames
	time.Sleep(100 * time.Millisecond)
	if f.view().frames != before {
		t.Fatal("fake lamp showed frames while idle")
	}
	h.poll(b)
	eventually(t, "frames after a power cut", func() bool { return f.view().frames > before+3 })
	if h.light("lamp").Mode != "animation" {
		t.Fatal("animation lost")
	}
}

// Another app that ends the stream and picks a color wins.
func TestStreamYieldsToAnotherApp(t *testing.T) {
	t.Parallel()
	h, b, f := withLamp(t, ":memory:")
	do(t, h, flow)
	h.poll(b)
	f.set(func() { f.armed, f.color = false, RGB{1, 2, 3} })
	h.poll(b)
	if l := h.light("lamp"); l.Mode != "color" || l.Color != "#010203" || f.view().armed {
		t.Fatal(l)
	}
}

// Confirming a brightness change or waiting on a slow poll must not pause frames.
func TestAnimationKeepsMovingDuringOtherWork(t *testing.T) {
	t.Parallel()
	h, b, f := withLamp(t, ":memory:")
	do(t, h, flow)
	time.Sleep(100 * time.Millisecond)
	f.set(func() { f.frames, f.delay = nil, 150*time.Millisecond })
	do(t, h, Look{Mode: "brightness", Brightness: 40})
	h.poll(b)
	f.mu.Lock()
	defer f.mu.Unlock()
	if len(f.frames) < 10 || f.brightness != 40 {
		t.Fatalf("%d frames, brightness %d", len(f.frames), f.brightness)
	}
	for i := 1; i < len(f.frames); i++ {
		if gap := f.frames[i].Sub(f.frames[i-1]); gap > 200*time.Millisecond {
			t.Fatalf("animation froze for %v", gap)
		}
	}
}

// A schedule that fires while the lamp is offline runs when it returns.
func TestScheduleRetriesOfflineLamp(t *testing.T) {
	t.Parallel()
	h, b, f := withLamp(t, ":memory:")
	offline := func(off bool) {
		f.set(func() { f.mute = off })
		h.mu.Lock()
		b.Online = !off
		h.mu.Unlock()
	}
	waiting := func() int { h.mu.Lock(); defer h.mu.Unlock(); return len(h.retries) }
	when := time.Date(2026, 1, 5, 22, 0, 0, 0, time.Local)
	i := Item{ID: "s", Kind: "schedule", Profile: Profile{Name: "Night"}, Timing: Timing{Time: "22:00", Days: []int{1}}, Enabled: true, Command: Command{[]string{"lamp"}, Look{Mode: "color", Color: "#00ff00"}}}
	if err := h.save(i, false); err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	fire := func() {
		h.weekly(when)
		eventually(t, "retry queued", func() bool { return waiting() == 1 })
		// weekly used the test's clock, so set the deadline on the real one
		h.mu.Lock()
		r := h.retries["lamp"]
		r.until = now.Add(retryWindow)
		h.retries["lamp"] = r
		h.mu.Unlock()
	}

	offline(true)
	fire()
	h.retryDue(now.Add(time.Minute))
	if waiting() != 1 {
		t.Fatal("stopped waiting while the lamp was offline")
	}
	offline(false)
	h.retryDue(now.Add(time.Minute))
	eventually(t, "missed action", func() bool { return f.view().color == RGB{0, 255, 0} && waiting() == 0 })

	// Whatever someone does in the meantime wins over the late schedule.
	offline(true)
	fire()
	offline(false)
	do(t, h, Look{Mode: "color", Color: "#0000ff"})
	if waiting() != 0 {
		t.Fatal("late schedule would override a newer command")
	}

	offline(true)
	fire()
	h.retryDue(now.Add(retryWindow + time.Minute))
	if waiting() != 0 {
		t.Fatal("retried forever")
	}
}
