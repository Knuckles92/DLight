package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"strings"
	"time"

	mqtt "github.com/eclipse/paho.mqtt.golang"
)

var bridge = &http.Client{Timeout: 2500 * time.Millisecond, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}

func (h *Hub) addWLED(ip string) error {
	host := net.ParseIP(ip)
	if host == nil || host.To4() == nil || !host.IsPrivate() {
		return errors.New("WLED requires a private IPv4 address")
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if _, exists := h.devices["wled-"+ip]; !exists {
		h.add("wled-"+ip, "WLED", "WLED · "+ip, &net.UDPAddr{IP: host})
	}
	return nil
}

// loadWLED registers any WLED devices previously saved via the API.
func (h *Hub) loadWLED() {
	h.mu.Lock()
	var ips []string
	for _, item := range h.items {
		if item.Kind == "wled" {
			if ip, ok := strings.CutPrefix(item.ID, "wled-"); ok {
				ips = append(ips, ip)
			}
		}
	}
	h.mu.Unlock()
	for _, ip := range ips {
		_ = h.addWLED(ip)
	}
}

// registerWLED validates, probes, persists and registers a WLED device from the UI/API.
func (h *Hub) registerWLED(ip, name, room string) error {
	if h.demo {
		return errors.New("WLED unavailable in simulator")
	}
	if h.only != "" {
		return errors.New("WLED disabled when -only is set")
	}
	ip = strings.TrimSpace(ip)
	host := net.ParseIP(ip)
	if host == nil || host.To4() == nil || !host.IsPrivate() {
		return errors.New("WLED requires a private IPv4 address")
	}
	if len(room) > 96 {
		return errors.New("room name too long")
	}
	name = strings.TrimSpace(name)
	room = strings.TrimSpace(room)
	if name != "" && !named(name) {
		return errors.New("invalid device name")
	}
	id := "wled-" + ip
	probe := &bulb{Light: Light{ID: id, Model: "WLED"}, addr: &net.UDPAddr{IP: host}}
	if err := h.wled(probe, nil); err != nil {
		return fmt.Errorf("could not reach WLED at %s: %w", ip, err)
	}
	if err := h.store(Item{ID: id, Kind: "wled", Profile: Profile{Name: "WLED · " + ip}}, false, false); err != nil {
		return err
	}
	h.mu.Lock()
	b := h.devices[id]
	if b == nil {
		b = h.add(id, "WLED", "WLED · "+ip, &net.UDPAddr{IP: host})
	}
	b.Online = true
	b.On = probe.On
	b.Mode = probe.Mode
	b.Brightness = probe.Brightness
	b.Color = probe.Color
	defName := b.Name
	h.mu.Unlock()
	if name != "" || room != "" {
		if name == "" {
			name = defName
		}
		if err := h.store(Item{ID: "device-" + id, Kind: "device", Profile: Profile{Name: name, Room: room}}, false, false); err != nil {
			return err
		}
	}
	return nil
}

// wledPulse sends a temporary brightness flash to a WLED device without mutating Hub state.
func (h *Hub) wledPulse(b *bulb, on bool, bri int) error {
	raw, _ := json.Marshal(obj{"on": on, "bri": bri, "tt": 0})
	res, err := bridge.Post("http://"+b.addr.IP.String()+"/json/state", "application/json", bytes.NewReader(raw))
	if err != nil {
		return err
	}
	defer res.Body.Close()
	_, _ = io.Copy(io.Discard, io.LimitReader(res.Body, 65536))
	return nil
}

func (h *Hub) wled(b *bulb, l *Look) error {
	url := "http://" + b.addr.IP.String() + "/json/state"
	var res *http.Response
	var err error
	if l != nil {
		body := obj{"on": l.Mode != "off", "v": true}
		if l.Transition > 0 {
			body["tt"] = int(l.Transition * 10) // tenths of a second, this call only
		}
		if l.Brightness > 0 {
			body["bri"] = (l.Brightness*255 + 50) / 100
		}
		if l.Mode == "color" {
			body["seg"] = []obj{{"id": 0, "fx": 0, "col": []RGB{rgb(l.Color)}}}
		}
		raw, _ := json.Marshal(body)
		res, err = bridge.Post(url, "application/json", bytes.NewReader(raw))
	} else {
		res, err = bridge.Get(url)
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if err != nil {
		b.Online = false
		return err
	}
	defer res.Body.Close()
	var state struct {
		On  bool
		Bri int
		Seg []struct{ Col [][]byte }
	}
	if res.StatusCode != 200 || json.NewDecoder(io.LimitReader(res.Body, 1<<20)).Decode(&state) != nil || len(state.Seg) == 0 {
		b.Online = false
		return errors.New("invalid WLED response")
	}
	b.Online = true
	b.On = state.On
	b.Mode = "color"
	b.Brightness = max(1, (state.Bri*100+127)/255)
	if c := state.Seg[0].Col; len(c) > 0 && len(c[0]) >= 3 {
		b.Color = RGB(c[0][:3]).Hex()
	}
	return nil
}
func mqttID(id string) string { return fmt.Sprintf("dlight_%x", sha256.Sum256([]byte(id)))[:19] }
func (h *Hub) mqttCommand(_ mqtt.Client, m mqtt.Message) {
	if m.Retained() || len(m.Payload()) > 4096 {
		return
	}
	var p struct {
		State      string
		Brightness int
		Color      *struct{ R, G, B byte }
		Transition float64
	}
	if json.Unmarshal(m.Payload(), &p) != nil {
		return
	}
	var l Look
	switch {
	case p.State == "OFF":
		l.Mode = "off"
	case p.Color != nil:
		l = Look{Mode: "color", Color: RGB{p.Color.R, p.Color.G, p.Color.B}.Hex(), Brightness: p.Brightness}
	case p.Brightness > 0:
		l = Look{Mode: "brightness", Brightness: p.Brightness}
	case p.State == "ON":
		l.Mode = "on"
	default:
		return
	}
	l.Transition = min(p.Transition, maxTransition)
	for _, s := range h.snapshot().Lights {
		if m.Topic() == "dlight/"+mqttID(s.ID)+"/set" {
			go h.apply(Command{[]string{s.ID}, l})
			return
		}
	}
}
func (h *Hub) connectMQTT(broker string, done <-chan struct{}) {
	cfg := mqtt.NewClientOptions().AddBroker(broker).SetClientID("dlight-controller").SetConnectRetry(true)
	cfg.SetUsername(os.Getenv("DLIGHT_MQTT_USER")).SetPassword(os.Getenv("DLIGHT_MQTT_PASSWORD"))
	cfg.SetWill("dlight/availability", "offline", 1, true)
	ready := make(chan struct{}, 1)
	cfg.SetOnConnectHandler(func(c mqtt.Client) {
		c.Subscribe("dlight/+/set", 1, h.mqttCommand)
		c.Publish("dlight/availability", 1, true, "online")
		select {
		case ready <- struct{}{}:
		default:
		}
	})
	client := mqtt.NewClient(cfg)
	client.Connect()
	last := map[string]string{}
	tick := time.NewTicker(2 * time.Second)
	defer tick.Stop()
	for {
		select {
		case <-done:
			if client.IsConnectionOpen() {
				client.Publish("dlight/availability", 1, true, "offline").WaitTimeout(time.Second)
			}
			client.Disconnect(250)
			return
		case <-ready:
			clear(last)
		case <-tick.C:
		}
		connected := client.IsConnectionOpen()
		h.mu.Lock()
		h.mqtt = connected
		h.mu.Unlock()
		if !connected {
			continue
		}
		publish := func(topic string, v any) {
			raw, _ := json.Marshal(v)
			if last[topic] != string(raw) {
				client.Publish(topic, 1, true, raw)
				last[topic] = string(raw)
			}
		}
		for _, s := range h.snapshot().Lights {
			id := mqttID(s.ID)
			base := "dlight/" + id
			publish("homeassistant/light/"+id+"/config", obj{"name": s.Name, "unique_id": id, "schema": "json", "command_topic": base + "/set", "state_topic": base + "/state", "availability_topic": "dlight/availability", "brightness": true, "brightness_scale": 100, "supported_color_modes": []string{"rgb"}})
			c := rgb(s.Color)
			state := "OFF"
			if s.On && s.Online {
				state = "ON"
			}
			publish(base+"/state", obj{"state": state, "brightness": s.Brightness, "color_mode": "rgb", "color": obj{"r": c[0], "g": c[1], "b": c[2]}, "effect": strings.ToLower(s.Mode)})
		}
	}
}
