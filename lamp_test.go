package main

import (
	"encoding/base64"
	"encoding/json"
	"net"
	"sync"
	"testing"
	"time"
)

// fakeLamp answers the LAN protocol like an H1630, including its habit of
// ignoring frames without complaint when it is not in streaming mode.
type fakeLamp struct {
	model      string
	mu         sync.Mutex
	conn       *net.UDPConn
	on, armed  bool
	mute       bool          // no power or no network
	delay      time.Duration // before each status reply
	brightness int
	color      RGB
	kelvin     int
	frames     []time.Time // frames actually shown
	last       []byte
	levels     []int
	arms       int
}

func (f *fakeLamp) serve() {
	buf := make([]byte, 4096)
	for {
		n, src, err := f.conn.ReadFromUDP(buf)
		if err != nil {
			return
		}
		var env struct {
			Msg struct {
				Cmd  string
				Data struct {
					Value            int
					Pt               string
					Color            struct{ R, G, B byte }
					ColorTemInKelvin int
				}
			}
		}
		if json.Unmarshal(buf[:n], &env) != nil {
			continue
		}
		d := env.Msg.Data
		f.mu.Lock()
		if f.mute {
			f.mu.Unlock()
			continue
		}
		var answer []byte
		switch env.Msg.Cmd {
		case "turn":
			f.on = d.Value == 1
		case "brightness":
			f.brightness, f.on = d.Value, true
			f.levels = append(f.levels, d.Value)
		case "colorwc":
			f.color, f.kelvin, f.on = RGB{d.Color.R, d.Color.G, d.Color.B}, d.ColorTemInKelvin, true
		case "devStatus":
			on := 0
			if f.on {
				on = 1
			}
			answer = message("devStatus", obj{"onOff": on, "brightness": f.brightness, "colorTemInKelvin": f.kelvin, "color": obj{"r": f.color[0], "g": f.color[1], "b": f.color[2]}})
		case "status":
			var armed byte
			if f.armed {
				armed = 1
			}
			answer = message("status", obj{"pt": encode([]byte{187, 0, 1, 178, armed})})
		case "razer":
			pkt, _ := base64.StdEncoding.DecodeString(d.Pt)
			if len(pkt) == 6 {
				f.armed = pkt[4] == 1
				if f.armed {
					f.arms++
				}
			} else if f.armed {
				f.frames = append(f.frames, time.Now())
				f.last = pkt
			}
		}
		delay := f.delay
		f.mu.Unlock()
		if answer != nil {
			time.AfterFunc(delay, func() { f.conn.WriteToUDP(answer, src) })
		}
	}
}
func (f *fakeLamp) set(fn func()) {
	f.mu.Lock()
	defer f.mu.Unlock()
	fn()
}

// view copies the visible state.
func (f *fakeLamp) view() (v struct {
	on, armed        bool
	brightness, arms int
	color            RGB
	kelvin, frames   int
	first            RGB
	levels           []int
}) {
	f.mu.Lock()
	defer f.mu.Unlock()
	v.on, v.armed, v.brightness, v.arms = f.on, f.armed, f.brightness, f.arms
	v.color, v.kelvin, v.frames = f.color, f.kelvin, len(f.frames)
	v.levels = append(v.levels, f.levels...)
	if len(f.last) > 9 {
		v.first = RGB(f.last[6:9])
	}
	return
}

// withLamp connects a hub to a fake lamp over loopback only.
func withLamp(t *testing.T, path string) (*Hub, *bulb, *fakeLamp) {
	t.Helper()
	return withLampModel(t, path, "H1630")
}

// The model selects DLight's control path. The fake only implements the
// replies in serve, so a passing test cannot establish hardware compatibility.
func withLampModel(t *testing.T, path, model string) (*Hub, *bulb, *fakeLamp) {
	t.Helper()
	loop := &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)}
	conn, err := net.ListenUDP("udp4", loop)
	if err != nil {
		t.Fatal(err)
	}
	f := &fakeLamp{model: model, conn: conn, on: true, brightness: 80, color: RGB{255, 0, 0}}
	go f.serve()
	t.Cleanup(func() { conn.Close() })
	h, b := connect(t, path, f)
	return h, b, f
}
func connect(t *testing.T, path string, f *fakeLamp) (*Hub, *bulb) {
	t.Helper()
	h, err := openHub(path, false, "")
	if err != nil {
		t.Fatal(err)
	}
	h.conn, err = net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		t.Fatal(err)
	}
	b := h.add("lamp", f.model, "Lamp", f.conn.LocalAddr().(*net.UDPAddr))
	go h.receive()
	done := make(chan struct{})
	stopped := make(chan struct{})
	h.poll(b)
	go func() {
		defer close(stopped)
		tick := time.NewTicker(25 * time.Millisecond)
		defer tick.Stop()
		for {
			select {
			case <-done:
				return
			case <-tick.C:
				go h.tick(b)
			}
		}
	}()
	var once sync.Once
	stop := func() { once.Do(func() { close(done); <-stopped; h.shutdown() }) }
	stopHub.Store(h, stop)
	t.Cleanup(stop)
	return h, b
}

var stopHub sync.Map // tests that restart a hub stop it early

func stop(h *Hub) {
	fn, _ := stopHub.Load(h)
	fn.(func())()
}

func (h *Hub) light(id string) Light {
	for _, l := range h.snapshot().Lights {
		if l.ID == id {
			return l
		}
	}
	return Light{}
}
func do(t *testing.T, h *Hub, l Look) {
	t.Helper()
	if err := h.apply(Command{[]string{"lamp"}, l}); err != nil {
		t.Fatal(err)
	}
}
func eventually(t *testing.T, what string, ok func() bool) {
	t.Helper()
	for end := time.Now().Add(6 * time.Second); time.Now().Before(end); time.Sleep(15 * time.Millisecond) {
		if ok() {
			return
		}
	}
	t.Fatal("timed out: " + what)
}

var flow = Look{Mode: "animation", Layers: []Layer{{Mode: "flow", Colors: []string{"#00ff00", "#0000ff"}, Seconds: 5, Opacity: 100}}}
