// Command mocklan emulates a small home network of Govee LAN UDP lights on
// loopback addresses for testing DLight discovery, onboarding and controls
// without physical hardware.
package main

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
)

type obj map[string]any

type mockLight struct {
	mu         sync.Mutex
	idx        int
	ip         string
	deviceID   string
	sku        string
	label      string
	on         bool
	brightness int
	rgb        [3]byte
	kelvin     int
	enabled    bool
	armed      bool
	frames     int
	conn       *net.UDPConn
}

type lightView struct {
	Idx        int     `json:"idx"`
	IP         string  `json:"ip"`
	DeviceID   string  `json:"device_id"`
	SKU        string  `json:"sku"`
	Label      string  `json:"label"`
	Enabled    bool    `json:"enabled"`
	On         bool    `json:"on"`
	Brightness int     `json:"brightness"`
	RGB        [3]byte `json:"rgb"`
	Kelvin     int     `json:"kelvin"`
	Armed      bool    `json:"armed"`
	Frames     int     `json:"frames"`
}

func msgBytes(cmd string, data obj) []byte {
	b, _ := json.Marshal(obj{"msg": obj{"cmd": cmd, "data": data}})
	return b
}

func encodePacket(raw []byte) string {
	var chk byte
	for _, b := range raw {
		chk ^= b
	}
	return base64.StdEncoding.EncodeToString(append(append([]byte{}, raw...), chk))
}

func newMockLight(idx int, ip, deviceID, sku, label string, on bool, brightness int, rgb [3]byte, kelvin int, enabled bool) (*mockLight, error) {
	conn, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.ParseIP(ip), Port: 4003})
	if err != nil {
		return nil, err
	}
	return &mockLight{
		idx: idx, ip: ip, deviceID: deviceID, sku: sku, label: label,
		on: on, brightness: brightness, rgb: rgb, kelvin: kelvin, enabled: enabled, conn: conn,
	}, nil
}

func (l *mockLight) announce(replyAddr *net.UDPAddr) {
	l.mu.Lock()
	enabled := l.enabled
	payload := msgBytes("scan", obj{
		"ip":              l.ip,
		"device":          l.deviceID,
		"sku":             l.sku,
		"bleVersionHard":  "3.01.01",
		"bleVersionSoft":  "1.03.01",
		"wifiVersionHard": "1.00.10",
		"wifiVersionSoft": "1.02.03",
	})
	l.mu.Unlock()
	if !enabled {
		return
	}
	_, _ = l.conn.WriteToUDP(payload, replyAddr)
}

func (l *mockLight) serve() {
	buf := make([]byte, 4096)
	for {
		n, src, err := l.conn.ReadFromUDP(buf)
		if err != nil {
			return
		}
		var env struct {
			Msg struct {
				Cmd  string `json:"cmd"`
				Data struct {
					Value            int                    `json:"value"`
					Pt               string                 `json:"pt"`
					Color            struct{ R, G, B byte } `json:"color"`
					ColorTemInKelvin int                    `json:"colorTemInKelvin"`
				} `json:"data"`
			} `json:"msg"`
		}
		if json.Unmarshal(buf[:n], &env) != nil {
			continue
		}
		d := env.Msg.Data
		l.mu.Lock()
		if !l.enabled {
			l.mu.Unlock()
			continue
		}
		var reply []byte
		switch env.Msg.Cmd {
		case "turn":
			l.on = d.Value == 1
		case "brightness":
			l.brightness, l.on = d.Value, true
		case "colorwc":
			l.rgb = [3]byte{d.Color.R, d.Color.G, d.Color.B}
			l.kelvin = d.ColorTemInKelvin
			l.on = true
		case "devStatus":
			on := 0
			if l.on {
				on = 1
			}
			reply = msgBytes("devStatus", obj{
				"onOff":            on,
				"brightness":       l.brightness,
				"colorTemInKelvin": l.kelvin,
				"color":            obj{"r": l.rgb[0], "g": l.rgb[1], "b": l.rgb[2]},
			})
		case "status":
			var armed byte
			if l.armed {
				armed = 1
			}
			reply = msgBytes("status", obj{"pt": encodePacket([]byte{187, 0, 1, 178, armed})})
		case "razer":
			pkt, _ := base64.StdEncoding.DecodeString(d.Pt)
			if len(pkt) == 6 {
				l.armed = pkt[4] == 1
			} else if l.armed {
				l.frames++
			}
		case "ptReal":
			l.on = true
		}
		l.mu.Unlock()
		if reply != nil {
			_, _ = l.conn.WriteToUDP(reply, src)
		}
	}
}

func (l *mockLight) view() lightView {
	l.mu.Lock()
	defer l.mu.Unlock()
	return lightView{
		Idx: l.idx, IP: l.ip, DeviceID: l.deviceID, SKU: l.sku, Label: l.label,
		Enabled: l.enabled, On: l.on, Brightness: l.brightness, RGB: l.rgb,
		Kelvin: l.kelvin, Armed: l.armed, Frames: l.frames,
	}
}

func main() {
	startEnabled := flag.Bool("start-enabled", false, "start with all simulated lights answering discovery")
	control := flag.String("control", "127.0.0.1:8739", "HTTP control plane address")
	target := flag.String("target", "127.0.0.1:4002", "DLight UDP discovery reply address")
	flag.Parse()

	replyAddr, err := net.ResolveUDPAddr("udp4", *target)
	if err != nil {
		log.Fatal(err)
	}

	specs := []struct {
		ip, id, sku, label string
		brightness, kelvin int
		rgb                [3]byte
	}{
		{"127.0.0.11", "A4:C1:38:7E:4F:8A", "H1630", "Floor Lamp (Living Room)", 78, 0, [3]byte{255, 148, 72}},
		{"127.0.0.12", "A4:C1:38:91:9C:2E", "H61A0", "Neon Rope (Desk)", 64, 0, [3]byte{168, 108, 255}},
		{"127.0.0.13", "A4:C1:38:55:7B:3D", "H6008", "Warm Bulb (Bedroom)", 85, 2700, [3]byte{255, 255, 255}},
		{"127.0.0.14", "A4:C1:38:C2:1E:5F", "H1630", "Floor Lamp (Studio)", 60, 0, [3]byte{40, 212, 212}},
	}

	lights := make([]*mockLight, 0, len(specs))
	for i, s := range specs {
		l, err := newMockLight(i, s.ip, s.id, s.sku, s.label, true, s.brightness, s.rgb, s.kelvin, *startEnabled)
		if err != nil {
			log.Fatalf("bind %s:4003: %v", s.ip, err)
		}
		go l.serve()
		lights = append(lights, l)
	}
	defer func() {
		for _, l := range lights {
			_ = l.conn.Close()
		}
	}()

	var scans atomic.Int64
	mcast, err := net.ListenMulticastUDP("udp4", nil, &net.UDPAddr{IP: net.IPv4(239, 255, 255, 250), Port: 4001})
	if err != nil {
		log.Printf("multicast listener unavailable (%v); use HTTP /enable or /stagger to announce lights", err)
	} else {
		defer mcast.Close()
		go func() {
			buf := make([]byte, 4096)
			for {
				n, _, err := mcast.ReadFromUDP(buf)
				if err != nil {
					return
				}
				var env struct {
					Msg struct {
						Cmd string `json:"cmd"`
					} `json:"msg"`
				}
				if json.Unmarshal(buf[:n], &env) == nil && env.Msg.Cmd == "scan" {
					scans.Add(1)
					for i, l := range lights {
						time.AfterFunc(time.Duration(i+1)*120*time.Millisecond, func() { l.announce(replyAddr) })
					}
				}
			}
		}()
	}

	selectLights := func(r *http.Request) []*mockLight {
		raw := r.URL.Query()["idx"]
		if len(raw) == 0 {
			return lights
		}
		var out []*mockLight
		for _, s := range raw {
			if idx, err := strconv.Atoi(s); err == nil && idx >= 0 && idx < len(lights) {
				out = append(out, lights[idx])
			}
		}
		return out
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /status", func(w http.ResponseWriter, r *http.Request) {
		views := make([]lightView, len(lights))
		for i, l := range lights {
			views[i] = l.view()
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(obj{"scans_received": scans.Load(), "lights": views})
	})
	mux.HandleFunc("POST /enable", func(w http.ResponseWriter, r *http.Request) {
		for _, l := range selectLights(r) {
			l.mu.Lock()
			l.enabled = true
			l.mu.Unlock()
			l.announce(replyAddr)
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(obj{"ok": true})
	})
	mux.HandleFunc("POST /disable", func(w http.ResponseWriter, r *http.Request) {
		for _, l := range selectLights(r) {
			l.mu.Lock()
			l.enabled = false
			l.mu.Unlock()
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(obj{"ok": true})
	})
	mux.HandleFunc("POST /stagger", func(w http.ResponseWriter, r *http.Request) {
		delay := 1200 * time.Millisecond
		if s := r.URL.Query().Get("delay"); s != "" {
			if sec, err := strconv.ParseFloat(s, 64); err == nil && sec > 0 && sec <= 30 {
				delay = time.Duration(sec * float64(time.Second))
			}
		}
		for i, l := range lights {
			lamp := l
			time.AfterFunc(time.Duration(i+1)*delay, func() {
				lamp.mu.Lock()
				lamp.enabled = true
				lamp.mu.Unlock()
				lamp.announce(replyAddr)
			})
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(obj{"ok": true, "count": len(lights)})
	})
	mux.HandleFunc("POST /reset", func(w http.ResponseWriter, r *http.Request) {
		for _, l := range lights {
			l.mu.Lock()
			l.enabled = false
			l.mu.Unlock()
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(obj{"ok": true})
	})

	srv := &http.Server{Addr: *control, Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	go func() {
		<-ctx.Done()
		_ = srv.Close()
	}()
	fmt.Printf("Mock Govee LAN environment ready on http://%s (%d lights, start_enabled=%v)\n", *control, len(lights), *startEnabled)
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatal(err)
	}
}
