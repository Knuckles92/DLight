package main

import (
	"context"
	"encoding/json"
	"math"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"
)

func TestFadeColorAndBrightness(t *testing.T) {
	t.Parallel()
	h, b, f := withLamp(t, ":memory:")
	start := time.Now()
	do(t, h, Look{Mode: "color", Color: "#0000ff", Brightness: 20, Transition: 1.5})
	if time.Since(start) > time.Second {
		t.Fatal("the command waited for the fade")
	}
	eventually(t, "a color between the ends", func() bool { c := f.view().color; return c[0] > 40 && c[2] > 40 })
	h.poll(b) // must not replace the fade with a reported step
	if l := h.light("lamp"); l.Fade == nil || l.Fade.Mode != "color" || l.Brightness == 80 {
		t.Fatal(l)
	}
	eventually(t, "end of the fade", func() bool { return h.light("lamp").Fade == nil })
	if v, l := f.view(), h.light("lamp"); v.color != (RGB{0, 0, 255}) || v.brightness != 20 || l.Color != "#0000ff" || l.Brightness != 20 || l.Error != "" {
		t.Fatal(v, l)
	}
}

func TestFadeOffKeepsBrightness(t *testing.T) {
	t.Parallel()
	h, b, f := withLamp(t, ":memory:")
	do(t, h, Look{Mode: "off", Transition: 0.6})
	eventually(t, "off", func() bool { return !f.view().on })
	eventually(t, "recorded", func() bool { return h.light("lamp").Fade == nil })
	h.poll(b)
	if l := h.light("lamp"); l.On || l.Brightness != 80 {
		t.Fatal(l)
	}
	do(t, h, Look{Mode: "on"})
	if v := f.view(); !v.on || v.brightness != 80 {
		t.Fatal("came back dim", v)
	}
	// The same must hold when the wall switch or another app turns it on.
	do(t, h, Look{Mode: "off", Transition: 0.4})
	eventually(t, "off again", func() bool { return !f.view().on && h.light("lamp").Fade == nil })
	h.poll(b)
	f.set(func() { f.on = true })
	h.poll(b)
	if v, l := f.view(), h.light("lamp"); v.brightness != 80 || l.Brightness != 80 {
		t.Fatal(v, l)
	}
}

func TestInterruptedFade(t *testing.T) {
	t.Parallel()
	h, _, f := withLamp(t, ":memory:")
	do(t, h, Look{Mode: "off", Transition: 2})
	eventually(t, "dimming", func() bool { return f.view().brightness < 60 })
	do(t, h, Look{Mode: "color", Color: "#00ff00"})
	time.Sleep(300 * time.Millisecond)
	if v, l := f.view(), h.light("lamp"); !v.on || v.brightness != 80 || v.color != (RGB{0, 255, 0}) || l.Fade != nil {
		t.Fatal(v, l)
	}
}

func TestFadeThroughStreams(t *testing.T) {
	t.Parallel()
	h, _, f := withLamp(t, ":memory:")
	green := Look{Mode: "zones", Zones: strings.Split(strings.Repeat("#00ff00 ", 11)+"#00ff00", " "), Transition: 1}
	do(t, h, green)
	eventually(t, "blended frame", func() bool { c := f.view().first; return c[0] > 40 && c[1] > 40 })
	eventually(t, "zones", func() bool { return h.light("lamp").Fade == nil && f.view().first == RGB{0, 255, 0} })
	do(t, h, Look{Mode: "white", Kelvin: 3000, Transition: 1})
	eventually(t, "blend toward white", func() bool { c := f.view().first; return c[0] > 60 && c[1] < 250 })
	eventually(t, "white", func() bool { return h.light("lamp").Fade == nil })
	if v, l := f.view(), h.light("lamp"); v.armed || v.kelvin != 3000 || l.Mode != "white" || l.Error != "" {
		t.Fatal(v, l)
	}
}

func TestWakeUpLight(t *testing.T) {
	t.Parallel()
	h, b, f := withLamp(t, ":memory:")
	f.set(func() { f.on = false })
	h.poll(b)
	do(t, h, Look{Mode: "wake", Transition: 1.2, Kelvin: 4000})
	if v := f.view(); !v.on || v.levels[0] != 1 || v.kelvin != 1000 {
		t.Fatal("did not start dim and warm", v)
	}
	eventually(t, "bright", func() bool { return h.light("lamp").Fade == nil })
	if v := f.view(); v.brightness != 100 || v.kelvin != 4000 {
		t.Fatal(v)
	}
	if l := (Look{Mode: "wake"}).wakeUp(); l.Transition != 1800 || l.Brightness != 100 {
		t.Fatal(l)
	}
	if (Look{Mode: "on", Transition: 3601}).valid() == nil || (Look{Mode: "on", Transition: -1}).valid() == nil {
		t.Fatal("transition range")
	}
}

func TestResumeAfterRestart(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "test.db")
	h, b, f := withLamp(t, path)
	do(t, h, flow)
	h.mu.Lock()
	started := b.started
	h.mu.Unlock()
	stop(h)
	if f.view().armed {
		t.Fatal("shutdown left the stream open")
	}

	h, b = connect(t, path, f)
	shown := f.view().frames
	eventually(t, "resumed frames", func() bool { return f.view().frames > shown+3 })
	h.mu.Lock()
	if b.Mode != "animation" || len(b.Layers) != 1 || !b.started.Equal(started) {
		t.Fatal(b.Light, b.started, started)
	}
	h.mu.Unlock()
	stop(h)

	// A lamp that someone changed or switched off meanwhile is left alone.
	f.set(func() { f.color = RGB{9, 9, 9} })
	h, _ = connect(t, path, f)
	if l := h.light("lamp"); l.Mode != "color" || f.view().armed {
		t.Fatal(l)
	}
	do(t, h, flow)
	do(t, h, Look{Mode: "stop"})
	stop(h)
	h, _ = connect(t, path, f)
	if l := h.light("lamp"); l.Mode != "color" {
		t.Fatal("resumed a stopped animation")
	}
}

func TestUndo(t *testing.T) {
	h := demo(t, ":memory:")
	defer h.shutdown()
	both := []string{"demo-1", "demo-2"}
	run := func(ids []string, l Look) {
		t.Helper()
		if err := h.apply(Command{ids, l}); err != nil {
			t.Fatal(err)
		}
	}
	undo := func() {
		t.Helper()
		if err := h.undo(); err != nil {
			t.Fatal(err)
		}
	}
	first, second := h.light("demo-1"), h.light("demo-2")
	run(both, flow)
	started := h.devices["demo-1"].started
	run(both, Look{Mode: "off"})
	run(both, Look{Mode: "off"}) // no change, so nothing to undo
	undo()
	if l := h.light("demo-1"); !l.On || l.Mode != "animation" || !h.devices["demo-1"].started.Equal(started) {
		t.Fatal(l)
	}
	undo()
	if a, b := h.light("demo-1"), h.light("demo-2"); a.Color != first.Color || a.Brightness != first.Brightness || b.Color != second.Color || a.Mode != "color" {
		t.Fatal(a, b)
	}
	if h.undo() == nil {
		t.Fatal("undo past the start")
	}
	for i := range 5 { // one drag of a slider
		run(both[:1], Look{Mode: "brightness", Brightness: 10 + i})
	}
	undo()
	if l := h.light("demo-1"); l.Brightness != first.Brightness || h.snapshot().Undo != 0 {
		t.Fatal(l)
	}
	run(both, Look{Mode: "color", Color: "#ff0000"}) // two separate picks
	time.Sleep(600 * time.Millisecond)
	run(both, Look{Mode: "color", Color: "#0000ff"})
	undo()
	if l := h.light("demo-1"); l.Color != "#ff0000" {
		t.Fatal("undid two changes at once", l)
	}
}

func TestSunTimes(t *testing.T) {
	for _, c := range []struct {
		day       string
		lat, lon  float64
		rise, set string
	}{
		{"2026-06-21", 51.5074, -0.1278, "03:43", "20:21"},   // London
		{"2026-12-21", 40.7128, -74.0060, "12:17", "21:32"},  // New York
		{"2026-03-20", -33.8688, 151.2093, "19:59", "08:07"}, // Sydney
	} {
		day, _ := time.Parse("2006-01-02", c.day)
		rise, set, ok := sunTimes(day, c.lat, c.lon)
		near := func(got time.Time, want string) bool {
			w, _ := time.Parse("15:04", want)
			d := math.Abs(float64(got.UTC().Hour()*60 + got.UTC().Minute() - w.Hour()*60 - w.Minute()))
			return min(d, 1440-d) <= 4
		}
		if !ok || !near(rise, c.rise) || !near(set, c.set) || !set.After(rise) {
			t.Errorf("%s: %v %v", c.day, rise.UTC(), set.UTC())
		}
	}
	if _, _, ok := sunTimes(time.Date(2026, 6, 21, 0, 0, 0, 0, time.UTC), 78, 15); ok {
		t.Error("sunset during the midnight sun")
	}
}

func TestSunSchedule(t *testing.T) {
	h := demo(t, ":memory:")
	defer h.shutdown()
	i := Item{ID: "s", Kind: "schedule", Profile: Profile{Name: "Dusk"}, Timing: Timing{Event: "sunset", Offset: -30, Days: []int{1}}, Enabled: true, Command: Command{[]string{"demo-1"}, Look{Mode: "on"}}}
	if h.save(i, false) == nil {
		t.Fatal("accepted without a location")
	}
	place := Item{ID: "location", Kind: "location", Profile: Profile{Name: "Home"}, Latitude: 40.7128, Longitude: -74.006}
	if h.save(place, false) != nil || h.save(i, false) != nil {
		t.Fatal("save")
	}
	if s := h.snapshot(); s.Sun == nil || s.Sun.Sunset == "" || len(s.Items) != 1 {
		t.Fatal(s)
	}
	_, set, _ := sunTimes(time.Date(2026, 12, 21, 12, 0, 0, 0, time.UTC), place.Latitude, place.Longitude) // a Monday
	at := set.UTC().Add(-30 * time.Minute)
	if !scheduled(i, at, &place) || scheduled(i, at.Add(time.Minute), &place) || scheduled(i, at.AddDate(0, 0, 1), &place) {
		t.Fatal("sunset trigger")
	}
	// Two hours after a late sunset is already the next day.
	i.Offset = 180
	place.Longitude = -30
	_, set, _ = sunTimes(time.Date(2026, 6, 22, 12, 0, 0, 0, time.UTC), place.Latitude, place.Longitude)
	late := set.UTC().Add(3 * time.Hour)
	if late.Weekday() != time.Tuesday || !scheduled(i, late, &place) {
		t.Fatal("offset past midnight", late)
	}
}

func TestTimers(t *testing.T) {
	path := filepath.Join(t.TempDir(), "test.db")
	h := demo(t, path)
	item := func(id string, w Timing) Item {
		return Item{ID: id, Kind: "schedule", Profile: Profile{Name: id}, Timing: w, Enabled: true, Command: Command{[]string{"demo-1"}, Look{Mode: "off"}}}
	}
	if h.save(item("past", Timing{At: time.Now().Unix() - 5}), false) == nil || h.save(item("mixed", Timing{In: 5, Time: "10:00", Days: []int{1}}), false) == nil {
		t.Fatal("bad timer accepted")
	}
	if err := h.save(item("nap", Timing{In: 30}), false); err != nil {
		t.Fatal(err)
	}
	at := h.items["nap"].At
	if d := at - time.Now().Unix(); d < 1795 || d > 1800 || h.items["nap"].In != 0 {
		t.Fatal(d)
	}
	h.shutdown()
	h = demo(t, path)
	defer h.shutdown()
	h.timers(time.Unix(at-1, 0))
	if !h.light("demo-1").On || len(h.items) != 1 {
		t.Fatal("early")
	}
	h.timers(time.Unix(at, 0))
	eventually(t, "timer", func() bool { return !h.light("demo-1").On })
	var rows int
	if h.db.QueryRow("SELECT count(*) FROM library").Scan(&rows); rows != 0 || len(h.items) != 0 {
		t.Fatal("timer kept")
	}
	if err := h.save(item("late", Timing{In: 1}), false); err != nil {
		t.Fatal(err)
	}
	h.apply(Command{[]string{"demo-1"}, Look{Mode: "on"}})
	h.timers(time.Now().Add(2 * retryWindow))
	time.Sleep(50 * time.Millisecond)
	if !h.light("demo-1").On || len(h.items) != 0 {
		t.Fatal("ran a timer missed long ago")
	}
}

func TestLiveSocket(t *testing.T) {
	t.Parallel()
	h, _, f := withLamp(t, ":memory:")
	srv := httptest.NewServer(h.routes(""))
	defer srv.Close()
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
	defer cancel()
	open := func() *websocket.Conn {
		c, _, err := websocket.Dial(ctx, srv.URL+"/api/live", nil)
		if err != nil {
			t.Fatal(err)
		}
		return c
	}
	send := func(c *websocket.Conn, color string) {
		data, _ := json.Marshal(liveFrame{[]string{"lamp"}, strings.Split(strings.Repeat(color+" ", 11)+color, " ")})
		c.Write(ctx, websocket.MessageText, data)
	}
	c := open()
	send(c, "#102030")
	eventually(t, "first frame", func() bool { return f.view().first == RGB{16, 32, 48} })
	eventually(t, "live", func() bool { return h.light("lamp").Mode == "live" })
	time.Sleep(50 * time.Millisecond)
	start := time.Now()
	send(c, "#405060")
	eventually(t, "next frame", func() bool { return f.view().first == RGB{64, 80, 96} })
	if d := time.Since(start); d > 250*time.Millisecond {
		t.Fatal("slow frame", d)
	}
	// Closing the page releases the lamp without waiting for the timeout.
	c.CloseNow()
	eventually(t, "release", func() bool { return h.light("lamp").Mode == "color" && !f.view().armed })

	// A command from elsewhere ends the session and explains why.
	c = open()
	send(c, "#102030")
	eventually(t, "live again", func() bool { return h.light("lamp").Mode == "live" })
	time.Sleep(50 * time.Millisecond)
	do(t, h, Look{Mode: "white", Kelvin: 2700})
	send(c, "#405060")
	_, _, err := c.Read(ctx)
	if err == nil || !strings.Contains(err.Error(), "took over") {
		t.Fatal(err)
	}
	if l := h.light("lamp"); l.Mode != "white" {
		t.Fatal(l)
	}
}
