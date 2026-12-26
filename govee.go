package main

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"golang.org/x/net/ipv4"
	"net"
	"strings"
	"sync"
	"time"
)

type obj map[string]any
type reply struct {
	Cmd  string
	Data struct {
		Device, SKU, IP, Pt string
		OnOff               *int
		Brightness          int
		Color               struct{ R, G, B byte }
		ColorTemInKelvin    int
	}
}

func message(cmd string, data obj) []byte {
	b, _ := json.Marshal(obj{"msg": obj{"cmd": cmd, "data": data}})
	return b
}
func (h *Hub) scan() {
	if h.demo {
		return
	}
	h.scanMu.Lock()
	defer h.scanMu.Unlock()
	dst := &net.UDPAddr{IP: net.IPv4(239, 255, 255, 250), Port: 4001}
	interfaces, _ := net.Interfaces()
	for _, nic := range interfaces {
		if nic.Flags&net.FlagUp == 0 || nic.Flags&net.FlagMulticast == 0 || nic.Flags&net.FlagLoopback != 0 {
			continue
		}
		p := ipv4.NewPacketConn(h.conn)
		if p.SetMulticastInterface(&nic) == nil {
			h.conn.WriteToUDP(message("scan", obj{"account_topic": "reserve"}), dst)
		}

	}
}
func (h *Hub) receive() {
	buf := make([]byte, 8192)
	for {
		n, src, err := h.conn.ReadFromUDP(buf)
		if err != nil {
			if errors.Is(err, net.ErrClosed) {
				return
			}
			time.Sleep(50 * time.Millisecond)
			continue
		}
		var env struct{ Msg reply }
		if json.Unmarshal(buf[:n], &env) != nil {
			continue
		}
		h.accept(src.IP, env.Msg)
	}
}
func (h *Hub) accept(ip net.IP, r reply) {
	h.mu.Lock()
	defer h.mu.Unlock()
	d := r.Data
	if h.closing && r.Cmd == "scan" {
		return
	}
	if r.Cmd == "scan" {
		if d.IP != ip.String() || !named(d.Device) || !strings.HasPrefix(d.SKU, "H") || len(d.SKU) != 5 || h.only != "" && d.Device != h.only {
			return
		}
		addr := &net.UDPAddr{IP: ip, Port: 4003}
		// Retire stale addresses before a DHCP reassignment can redirect a command.
		for _, other := range h.devices {
			if other.Model != "WLED" && other.ID != d.Device && other.addr != nil && other.addr.IP.Equal(ip) {
				other.Online = false
				other.addr = nil
			}
		}
		b := h.devices[d.Device]
		if b == nil {
			b = h.add(d.Device, d.SKU, h.names[d.Device], addr)
		}
		if b.Model != d.SKU {
			return
		}
		b.addr = addr
		if !b.Online {
			go h.poll(b)
		}
		return
	}
	for _, b := range h.devices {
		if b.addr == nil || !ip.Equal(b.addr.IP) || b.Model == "WLED" {
			continue
		}
		if r.Cmd == "devStatus" && d.OnOff != nil && d.Brightness >= 0 && d.Brightness <= 100 || r.Cmd == "status" && d.Pt != "" {
			select {
			case b.inbox <- r:
			default:
			}
		}
	}
}
func (h *Hub) send(b *bulb, cmd string, data obj) error {
	h.mu.Lock()
	addr := b.addr
	h.mu.Unlock()
	if addr == nil {
		return errors.New("device address changed")
	}
	_, err := h.conn.WriteToUDP(message(cmd, data), addr)
	return err
}
func (h *Hub) query(b *bulb, cmd string) (reply, bool) {
	for len(b.inbox) > 0 {
		<-b.inbox
	}
	if h.send(b, cmd, obj{}) != nil {
		return reply{}, false
	}
	timer := time.NewTimer(420 * time.Millisecond)
	defer timer.Stop()
	for {
		select {
		case <-timer.C:
			return reply{}, false
		case r := <-b.inbox:
			if r.Cmd == cmd {
				return r, true
			}
		}
	}
}
func baseLook(r reply) Look {
	d := r.Data
	c := d.Color
	l := Look{Mode: "color", Color: RGB{c.R, c.G, c.B}.Hex(), Brightness: max(1, d.Brightness)}
	if d.ColorTemInKelvin > 0 {
		l.Mode = "white"
		l.Color = "#ffffff"
		l.Kelvin = d.ColorTemInKelvin
	}
	return l
}
func (h *Hub) poll(b *bulb) {
	if !b.op.TryLock() {
		return
	}
	defer b.op.Unlock()
	if b.Model == "WLED" {
		h.wled(b, nil)
		return
	}
	r, ok := h.query(b, "devStatus")
	h.mu.Lock()
	defer h.mu.Unlock()
	if !ok {
		if time.Since(b.last) > 12*time.Second {
			b.Online = false
		}
		return
	}
	b.last = time.Now()
	b.Online = true
	b.On = *r.Data.OnOff == 1
	l := baseLook(r)
	if !b.On || (!b.Look.stream() && !b.native()) {
		b.Look = l
	} else {
		b.Brightness = l.Brightness
	}
}
func (h *Hub) setArmed(b *bulb, on bool) error {
	for range 3 {
		if err := h.send(b, "razer", obj{"pt": streamSwitch(on)}); err != nil {
			return err
		}
		time.Sleep(480 * time.Millisecond)
		r, ok := h.query(b, "status")
		if !ok {
			continue
		}
		raw, _ := base64.StdEncoding.DecodeString(r.Data.Pt)
		if len(raw) == 6 && raw[0] == 187 && raw[3] == 178 && raw[4] <= 1 && raw[5] == 8^raw[4] && (raw[4] == 1) == on {
			b.armed = on
			return nil
		}
	}
	return errors.New("lamp did not confirm streaming mode")
}
func (h *Hub) verified(b *bulb, l Look) error {
	cmd := "turn"
	data := obj{"value": 1}
	switch l.Mode {
	case "off":
		data["value"] = 0
	case "brightness":
		cmd = "brightness"
		data["value"] = l.Brightness
	case "color", "white":
		cmd = "colorwc"
		var c RGB
		var k int
		if l.Mode == "color" {
			c = rgb(l.Color)
		} else {
			k = l.Kelvin
		}
		data = obj{"color": obj{"r": c[0], "g": c[1], "b": c[2]}, "colorTemInKelvin": k}
	}
	for range 3 {
		if err := h.send(b, cmd, data); err != nil {
			return err
		}
		time.Sleep(300 * time.Millisecond)
		r, ok := h.query(b, "devStatus")
		if !ok {
			continue
		}
		s := baseLook(r)
		on := *r.Data.OnOff == 1
		if l.Mode == "off" && !on || on && (l.Mode == "on" || l.Mode == "brightness" && s.Brightness == l.Brightness || l.Mode == "white" && s.Kelvin == l.Kelvin || l.Mode == "color" && s.Kelvin == 0 && strings.EqualFold(s.Color, l.Color)) {
			return nil
		}
	}
	return errors.New("no matching lamp status after three attempts")
}
func (h *Hub) control(b *bulb, cur Light, l Look) error {
	if (b.armed || cur.Look.stream()) && !l.stream() && l.Mode != "brightness" && l.Mode != "on" {
		if err := h.setArmed(b, false); err != nil {
			return err
		}
	}
	if l.Mode == "off" || l.Mode == "brightness" {
		return h.verified(b, l)
	}
	if l.Mode == "on" && cur.On {
		return nil
	}
	if l.Mode == "on" {
		return h.verified(b, l)
	}
	if l.Mode == "stop" {
		if cur.native() {
			mode := "color"
			if cur.Kelvin != 0 {
				mode = "white"
			}
			return h.verified(b, Look{Mode: mode, Color: cur.Color, Kelvin: cur.Kelvin})
		}
		return nil
	}
	if !cur.On {
		if err := h.verified(b, Look{Mode: "on"}); err != nil {
			return err
		}
	}
	if l.Brightness > 0 && l.Brightness != cur.Brightness {
		if err := h.verified(b, Look{Mode: "brightness", Brightness: l.Brightness}); err != nil {
			return err
		}
	}
	if l.stream() {
		if !b.armed {
			if err := h.setArmed(b, true); err != nil {
				h.send(b, "razer", obj{"pt": streamSwitch(false)})
				return err
			}
		}
		return h.send(b, "razer", obj{"pt": packet(l.frame(0), cur.Order)})
	}
	if l.native() {
		if scene, ok := findNatural(l.Mode); ok {
			if scene.Cloud {
				if h.sceneAPI == nil {
					return errors.New("scene bridge unavailable")
				}
				return h.sceneAPI.play(cur, l.Mode)
			}
			for i, frame := range sceneCommands(l.Mode) {
				if i > 0 {
					time.Sleep(180 * time.Millisecond)
				}
				if err := h.send(b, "ptReal", obj{"command": []string{frame}}); err != nil {
					return err
				}
			}
			return nil
		}
		return h.send(b, "ptReal", obj{"command": sceneCommands(l.Mode)})
	}
	return h.verified(b, l)
}
func (h *Hub) list() []*bulb {
	h.mu.Lock()
	defer h.mu.Unlock()
	var all []*bulb
	for _, d := range h.devices {
		all = append(all, d)
	}
	return all
}
func (h *Hub) tick(b *bulb) {
	if !b.op.TryLock() {
		return
	}
	defer b.op.Unlock()
	h.mu.Lock()
	s := b.Light
	closed := h.closing
	h.mu.Unlock()
	if closed {
		return
	}
	if s.Mode == "live" && time.Since(b.updated) > 4*time.Second {
		if !h.demo && b.armed {
			if h.setArmed(b, false) != nil {
				return
			}
		}
		h.mu.Lock()
		b.Mode = "color"
		if b.Kelvin != 0 {
			b.Mode = "white"
		}
		b.Zones = nil
		h.mu.Unlock()
		return
	}
	if !h.demo && s.Look.stream() && s.Online && s.On && b.armed {
		h.send(b, "razer", obj{"pt": packet(s.frame(time.Since(b.started).Seconds()), s.Order)})
	} else if !h.demo && b.armed && (!s.On || !s.Look.stream()) {
		h.setArmed(b, false)
	}
}
func (h *Hub) run(done <-chan struct{}) {
	go h.clock(done)
	if !h.demo {
		go h.receive()
		h.scan()
		go func() {
			select {
			case <-done:
				return
			case <-time.After(1500 * time.Millisecond):
				h.scan()
			}
		}()
	}
	scan := time.NewTicker(15 * time.Second)
	poll := time.NewTicker(2500 * time.Millisecond)
	frame := time.NewTicker(100 * time.Millisecond)
	defer scan.Stop()
	defer poll.Stop()
	defer frame.Stop()
	for {
		select {
		case <-done:
			return
		case <-scan.C:
			h.scan()
		case <-poll.C:
			if !h.demo {
				for _, b := range h.list() {
					go h.poll(b)
				}
			}
		case <-frame.C:
			for _, b := range h.list() {
				go h.tick(b)
			}
		}
	}
}
func (h *Hub) shutdown() {
	h.mu.Lock()
	h.closing = true
	h.mu.Unlock()
	var wg sync.WaitGroup
	for _, b := range h.list() {
		wg.Add(1)
		go func() {
			defer wg.Done()
			b.op.Lock()
			defer b.op.Unlock()
			if b.armed {
				h.setArmed(b, false)
			}
		}()
	}
	wg.Wait()
	if h.conn != nil {
		h.conn.Close()
	}
	h.db.Close()
}
