package main

import (
	"fmt"
	"math"
	"strings"
	"time"
)

const maxTransition = 3600.0 // seconds
const wakeSeconds = 1800.0

func validTransition(s float64) bool { return s >= 0 && s <= maxTransition }

// fade moves a light from one look to another. Effects are blended frame by
// frame. Plain colors, white and brightness use small unverified steps, and
// only the final value is confirmed with the lamp.
type fade struct {
	from, to    Look
	fromStarted time.Time // animation clock of from
	began       time.Time
	seconds     float64
	low, high   int  // brightness at each end
	blend       bool // mix stream frames
	restore     int  // brightness to bring back after a fade to off
	sent        time.Time
	last        string
	request     request
}
type Fading struct {
	Mode      string  `json:"mode"`
	Seconds   float64 `json:"seconds"`
	Remaining int     `json:"remaining"`
}

func (f *fade) progress(now time.Time) float64 {
	return max(0, min(1, now.Sub(f.began).Seconds()/f.seconds))
}
func (f *fade) status(now time.Time) *Fading {
	return &Fading{f.to.Mode, f.seconds, int(math.Ceil(f.seconds * (1 - f.progress(now))))}
}
func (f *fade) brightness(x float64) int {
	return max(1, int(math.Round(float64(f.low)+float64(f.high-f.low)*x)))
}

// look is the plain color or white between the two ends.
func (f *fade) look(x float64) Look {
	if f.from.Kelvin > 0 && f.to.Mode == "white" {
		// Equal steps in mired look even to the eye.
		k := 1 / ((1-x)/float64(f.from.Kelvin) + x/float64(f.to.Kelvin))
		return Look{Mode: "white", Color: "#ffffff", Kelvin: int(math.Round(k))}
	}
	return Look{Mode: "color", Color: mix(f.from.tint(), f.to.tint(), x).Hex()}
}

// tint is the RGB closest to a plain look.
func (l Look) tint() RGB {
	if l.Mode == "off" {
		return RGB{}
	}
	if l.Kelvin == 0 {
		return rgb(l.Color)
	}
	t := float64(l.Kelvin) / 100
	r, g, b := 255.0, 255.0, 255.0
	if t <= 66 {
		g = 99.4708*math.Log(t) - 161.1196
		b = 0
		if t > 19 {
			b = 138.5177*math.Log(t-10) - 305.0448
		}
	} else {
		r = 329.6987 * math.Pow(t-60, -0.1332)
		g = 288.1222 * math.Pow(t-60, -0.0755)
	}
	c := func(v float64) byte { return byte(max(0, min(255, math.Round(v)))) }
	return RGB{c(r), c(g), c(b)}
}
func solid(c RGB) (frame [12]RGB) {
	for i := range frame {
		frame[i] = c
	}
	return
}
func (l Look) colorsAt(started, now time.Time) [12]RGB {
	if l.stream() {
		return l.frame(now.Sub(started).Seconds())
	}
	return solid(l.tint())
}

// colors is the frame on the light right now. The caller holds Hub.mu.
func (b *bulb) colors(now time.Time) [12]RGB {
	frame := b.Look.colorsAt(b.started, now)
	f := b.fade
	if f == nil || !f.blend {
		return frame
	}
	x := f.progress(now)
	other := solid(f.to.tint())
	if f.to.stream() {
		other, x = f.from.colorsAt(f.fromStarted, now), 1-x
	}
	for i := range frame {
		frame[i] = mix(frame[i], other[i], x)
	}
	return frame
}

// wakeUp turns the wake shorthand into a slow fade to bright white.
func (l Look) wakeUp() Look {
	w := Look{Mode: "white", Kelvin: l.Kelvin, Brightness: l.Brightness, Transition: l.Transition}
	if w.Kelvin == 0 {
		w.Kelvin = 4000
	}
	if w.Brightness == 0 {
		w.Brightness = 100
	}
	if w.Transition == 0 {
		w.Transition = wakeSeconds
	}
	return w
}

// fades reports whether a transition would be visible. Firmware scenes, live
// frames and stop take effect at once.
func (l Look) fades(current Light, dim int) bool {
	switch {
	case l.Transition <= 0, l.native(), l.Mode == "live", l.Mode == "stop":
		return false
	case l.Mode == "off":
		return current.On
	case l.Mode == "on":
		return !current.On || dim > 0
	}
	return true
}

// startFade prepares the light and returns. The frame clock does the rest. The
// caller holds the light's operation lock.
func (h *Hub) startFade(b *bulb, current Light, l Look, warm bool, q request) error {
	streaming := current.On && current.stream()
	f := &fade{from: current.Look, to: l, seconds: l.Transition, low: current.Brightness, high: l.Brightness, fromStarted: b.started, request: q}
	f.to.Transition = 0
	if f.high == 0 {
		f.high = current.Brightness
	}
	plain := l.Mode == "color" || l.Mode == "white"
	switch {
	case l.Mode == "off" && streaming:
		f.high = f.low // frames go to black, so the brightness can stay
	case l.Mode == "off":
		f.high = 1
		f.restore = max(b.dim, current.Brightness)
	case !current.On:
		f.low = 1
	}
	f.blend = current.On && (streaming || l.stream()) && l.Mode != "brightness" && l.Mode != "on"
	if !current.On && plain {
		// Take the color while the light is barely visible, then only brighten.
		f.from = Look{Mode: l.Mode, Color: l.Color, Kelvin: l.Kelvin}
		if warm {
			f.from.Kelvin = 2000
			if current.Model == "H1630" {
				f.from.Kelvin = 1000
			}
		}
	}
	if !h.demo {
		if !current.On {
			// Brightness also switches the lamp on, without a bright flash.
			if err := h.verified(b, Look{Mode: "brightness", Brightness: 1}); err != nil {
				return err
			}
			if plain {
				if err := h.verified(b, f.from); err != nil {
					return err
				}
			}
		}
		if l.stream() && !b.armed {
			if err := h.setArmed(b, true); err != nil {
				h.send(b, "razer", obj{"pt": streamSwitch(false)})
				return err
			}
		}
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	f.began = time.Now()
	if f.blend && b.Mode == "live" {
		b.Mode = "zones" // hold the last frame instead of timing out
	}
	if l.stream() {
		b.Look = f.to
		b.Color, b.Kelvin = current.Color, current.Kelvin
		b.started = f.began
	} else if plain && !streaming {
		b.Look = f.look(0)
	}
	b.On = true
	b.Brightness = f.low
	b.dim = 0
	b.fade = f
	return nil
}

// advance sends the next step of a fade. It runs on the frame clock.
func (h *Hub) advance(b *bulb, now time.Time) {
	h.mu.Lock()
	f := b.fade
	if f == nil || h.closing || b.Identifying {
		h.mu.Unlock()
		return
	}
	x := f.progress(now)
	if x >= 1 {
		h.mu.Unlock()
		h.finishFade(b, f)
		return
	}
	if now.Sub(f.sent) < 180*time.Millisecond {
		h.mu.Unlock()
		return
	}
	f.sent = now
	bright, color := 0, Look{}
	if n := f.brightness(x); n != b.Brightness {
		b.Brightness, bright = n, n
	}
	if !f.blend && (f.to.Mode == "color" || f.to.Mode == "white") {
		if next := f.look(x); f.last != next.key() {
			f.last = next.key()
			next.Brightness = b.Brightness
			b.Look, color = next, next
		}
	}
	h.mu.Unlock()
	if h.demo {
		return
	}
	if bright > 0 {
		h.send(b, "brightness", obj{"value": bright})
	}
	if color.Mode != "" {
		h.send(b, "colorwc", color.colorData())
	}
}

func (h *Hub) finishFade(b *bulb, f *fade) {
	if !b.op.TryLock() {
		return // the next frame tries again
	}
	defer b.op.Unlock()
	h.mu.Lock()
	if b.fade != f || h.closing {
		h.mu.Unlock()
		return
	}
	current := b.Light
	b.hold = f.blend && !f.to.stream()
	h.mu.Unlock()
	var err error
	if !h.demo {
		err = h.land(b, current, f)
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	b.fade = nil
	b.hold = false
	b.updated = time.Now()
	defer h.remember(b)
	if err != nil {
		b.Error = "fade: " + err.Error()
		if f.request.schedule != "" {
			q := f.request
			q.Look = f.to
			if q.Mode != "off" {
				q.Brightness = f.high
			}
			h.waitForLight(b.ID, q)
		}
		return
	}
	b.Error = ""
	b.Brightness = f.high
	switch {
	case f.to.Mode == "off":
		b.commit(current, f.to)
		if f.restore > 1 {
			b.Brightness, b.dim = f.restore, f.restore
		}
	case f.to.Mode == "color", f.to.Mode == "white":
		to := f.to
		to.Brightness = f.high
		b.commit(current, to)
	}
}

// land confirms the end of a fade with the lamp.
func (h *Hub) land(b *bulb, current Light, f *fade) error {
	to := f.to
	current.Brightness = 0 // the steps were not verified, so always set the level
	switch {
	case to.stream(), to.Mode == "on", to.Mode == "brightness":
		if f.low == f.high {
			return nil
		}
		return h.verified(b, Look{Mode: "brightness", Brightness: f.high})
	case to.Mode != "off":
		to.Brightness = f.high
	}
	if current.stream() {
		// Leaving a stream shows the color underneath it, so follow the switch
		// with the final color at once and confirm both afterwards.
		h.send(b, "razer", obj{"pt": streamSwitch(false)})
		if to.Mode == "off" {
			h.send(b, "turn", obj{"value": 0})
		} else {
			h.send(b, "colorwc", to.colorData())
		}
	}
	return h.control(b, current, to)
}

func (l Look) colorData() obj {
	var c RGB
	k := 0
	if l.Mode == "white" {
		k = l.Kelvin
	} else {
		c = rgb(l.Color)
	}
	return obj{"color": obj{"r": c[0], "g": c[1], "b": c[2]}, "colorTemInKelvin": k}
}
func (l Look) sameBase(o Look) bool {
	return l.Kelvin == o.Kelvin && (l.Kelvin != 0 || strings.EqualFold(l.Color, o.Color))
}
func (l Look) key() string { return fmt.Sprint(l.Mode, l.Color, l.Kelvin) }
