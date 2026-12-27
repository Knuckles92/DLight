package main

import (
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"math"
	"slices"
	"strings"
)

type RGB [3]byte
type Layer struct {
	Mode    string     `json:"mode" jsonschema:"flow, orbit, pulse, fire, gradient, timeline or sequence"`
	Colors  []string   `json:"colors,omitempty" jsonschema:"2-12 hex colors except for sequence"`
	Seconds float64    `json:"seconds,omitempty" jsonschema:"1-120 seconds except for sequence"`
	Opacity int        `json:"opacity" jsonschema:"0-100. Use 100 for the base."`
	Mask    []int      `json:"mask,omitempty" jsonschema:"Optional subset of slots 1-12"`
	Frames  []Keyframe `json:"frames,omitempty" jsonschema:"Sequence only. 2-128 frames with 1 or 12 colors each, 0.1-86400 seconds and linear, smooth or hold easing."`
	Repeat  int        `json:"repeat,omitempty" jsonschema:"Sequence plays, 0 loops forever, positive holds last frame at end"`
}
type Look struct {
	Mode       string   `json:"mode" jsonschema:"on, off, stop, brightness, color, white, wake, zones, live, animation or a supported firmware mode"`
	Brightness int      `json:"brightness,omitempty"`
	Color      string   `json:"color,omitempty"`
	Kelvin     int      `json:"kelvin,omitempty"`
	Zones      []string `json:"zones,omitempty"`
	Layers     []Layer  `json:"layers,omitempty"`
	Transition float64  `json:"transition,omitempty" jsonschema:"Seconds to fade from the current look, 0-3600"`
}
type Command struct {
	IDs []string `json:"ids"`
	Look
}

func validHex(s string) bool {
	if len(s) != 7 || s[0] != '#' {
		return false
	}
	_, err := hex.DecodeString(s[1:])
	return err == nil
}
func rgb(s string) RGB {
	var c RGB
	if validHex(s) {
		hex.Decode(c[:], []byte(s[1:]))
	}
	return c
}
func (c RGB) Hex() string { return fmt.Sprintf("#%02x%02x%02x", c[0], c[1], c[2]) }
func (l Look) valid() error {
	ok := l.Brightness >= 0 && l.Brightness <= 100 && validTransition(l.Transition)
	switch l.Mode {
	case "on", "off", "stop", "rainbow", "night_light", "white_light", "work", "reading":
	case "brightness":
		ok = ok && l.Brightness > 0
	case "color":
		ok = ok && validHex(l.Color)
	case "wake":
		ok = ok && (l.Kelvin == 0 || l.Kelvin >= 1000 && l.Kelvin <= 10000)
	case "white":
		ok = ok && l.Kelvin >= 1000 && l.Kelvin <= 10000
	case "zones", "live":
		ok = ok && len(l.Zones) == 12
		for _, c := range l.Zones {
			ok = ok && validHex(c)
		}
	case "animation":
		ok = ok && len(l.Layers) >= 1 && len(l.Layers) <= 4
		for _, a := range l.Layers {
			if !a.validExtras() {
				return errors.New("check layer mask, sequence frames and repeat count")
			}
			if a.Mode == "sequence" {
				continue
			}
			ok = ok && a.Opacity >= 0 && a.Opacity <= 100 && a.Seconds >= 1 && a.Seconds <= 120 && len(a.Colors) >= 2 && len(a.Colors) <= 12
			for _, c := range a.Colors {
				ok = ok && validHex(c)
			}
			switch a.Mode {
			case "flow", "orbit", "pulse", "fire", "timeline", "gradient":
			default:
				ok = false
			}
		}
	default:
		_, found := findNatural(l.Mode)
		ok = ok && found
	}
	if !ok {
		return errors.New("invalid light setting or palette")
	}
	return nil
}
func (l Look) stream() bool { return l.Mode == "animation" || l.Mode == "zones" || l.Mode == "live" }
func mix(a, b RGB, t float64) RGB {
	var out RGB
	for i := range out {
		out[i] = byte(math.Round(float64(a[i])*(1-t) + float64(b[i])*t))
	}
	return out
}

// The H1630 is best approximated by four heights and three radial positions.
func (l Look) frame(seconds float64) [12]RGB {
	var frame [12]RGB
	if l.Mode != "animation" {
		for i := range frame {
			frame[i] = rgb(l.Zones[i])
		}
		return frame
	}
	for _, layer := range l.Layers {
		var sequence [12]RGB
		if layer.Mode == "sequence" {
			sequence = layer.sequence(seconds)
		}
		for i := range frame {
			if len(layer.Mask) > 0 && !slices.Contains(layer.Mask, i+1) {
				continue
			}
			if layer.Mode == "sequence" {
				frame[i] = mix(frame[i], sequence[i], float64(layer.Opacity)/100)
				continue
			}
			y, x := float64(i/3)/3, float64(i%3)/3
			t := seconds / layer.Seconds
			pos := t
			loop := true
			switch layer.Mode {
			case "gradient":
				pos = y
				loop = false
			case "flow":
				pos = t - y*.6 + x*.1
			case "orbit":
				pos = t + x + y*.12
			case "pulse":
				pos = .5 - .5*math.Cos(2*math.Pi*t)
				loop = false
			case "fire":
				pos = .28 + .42*y + .18*math.Sin(t*37+y*4+x*6) + .09*math.Sin(t*81+x*13-y*3)
				loop = false
			}
			n := len(layer.Colors)
			if loop {
				pos = (pos - math.Floor(pos)) * float64(n)
			} else {
				pos *= float64(n - 1)
			}
			k := int(pos)
			col := mix(rgb(layer.Colors[k%n]), rgb(layer.Colors[(k+1)%n]), pos-float64(k))
			frame[i] = mix(frame[i], col, float64(layer.Opacity)/100)
		}
	}
	return frame
}
func encode(b []byte) string {
	var sum byte
	for _, x := range b {
		sum ^= x
	}
	return base64.StdEncoding.EncodeToString(append(b, sum))
}
func streamSwitch(on bool) string {
	var n byte
	if on {
		n = 1
	}
	return encode([]byte{0xbb, 0, 1, 0xb1, n})
}
func packet(frame [12]RGB, order []int) string {
	b := []byte{0xbb, 0, 38, 0xb0, 0, 12}
	for i := range frame {
		j := i
		if len(order) == 12 {
			j = order[i] - 1
		}
		b = append(b, frame[j][:]...)
	}
	return encode(b)
}

var firmware = map[string]byte{"rainbow": 22, "night_light": 52, "white_light": 99, "work": 50, "reading": 51}

func (l Look) native() bool { _, found := findNatural(l.Mode); return firmware[l.Mode] != 0 || found }
func nativePacket(mode string) string {
	b := make([]byte, 19)
	copy(b, []byte{0x33, 5, 4, firmware[mode]})
	return encode(b)
}
func validOrder(a []int) bool {
	if len(a) == 0 {
		return true
	}
	used := map[int]bool{}
	for _, n := range a {
		if n < 1 || n > 12 || used[n] {
			return false
		}
		used[n] = true
	}
	return len(used) == 12
}
func named(s string) bool { return strings.TrimSpace(s) != "" && len(s) <= 96 }
