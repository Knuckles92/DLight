package main

import (
	"bytes"
	"context"
	"encoding/json"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func agentDemo(t *testing.T) *Hub {
	h := demo(t, ":memory:")
	srv := httptest.NewServer(h.routes("test password"))
	t.Cleanup(func() { srv.Close(); h.shutdown() })
	t.Setenv("DLIGHT_URL", srv.URL)
	t.Setenv("DLIGHT_PASSWORD", "test password")
	return h
}

func TestCommands(t *testing.T) {
	h := agentDemo(t)
	call := func(ok bool, args ...string) {
		t.Helper()
		var buf bytes.Buffer
		err := runClient(t.Context(), args, strings.NewReader(""), &buf)
		if ok != (err == nil) || ok && !json.Valid(buf.Bytes()) {
			t.Fatal(args, err, buf.String())
		}
	}
	call(true, "lights")
	call(true, "set", "Office", "--color", "#223344", "--brightness", "27")
	call(false, "set", "offi", "--brightness", "42")
	call(false, "set", "all", "--brightness", "0")
	call(false, "call", "save_scene", `{"id":"s","name":"Off","mode":"off","random":true}`)
	call(true, "call", "save_group", `{"id":"duo","name":"Pair","targets":["Office","demo-2"]}`)
	call(true, "call", "capture_scene", `{"id":"blue","name":"Blue","target":"Office lamp"}`)
	call(true, "off", "Pair", "--fade", "5")
	if f := h.devices["demo-1"].fade; f == nil || f.seconds != 5 {
		t.Fatal("no fade")
	}
	call(false, "off", "--fade", "5")
	call(false, "off", "Pair", "--fade", "4000")
	call(true, "undo")
	if h.devices["demo-1"].fade != nil || !h.devices["demo-1"].On {
		t.Fatal("undo")
	}
	call(true, "off", "Pair")
	call(true, "scene", "play", "Blue", "--target", "Living room")
	l := h.devices
	if l["demo-1"].On || !l["demo-2"].On || l["demo-2"].Color != "#223344" || l["demo-2"].Brightness != 27 {
		t.Fatal(l)
	}
	call(true, "scene", "play", "Aurora", "--target", "duo")
	call(true, "call", "batch", `{"commands":[{"targets":["Office"],"mode":"off"},{"targets":["Living room"],"mode":"white","kelvin":2300}]}`)
	l = h.devices
	if l["demo-1"].On || l["demo-2"].Kelvin != 2300 {
		t.Fatal(l)
	}
	call(true, "call", "edit_device", `{"target":"Office","room":"Studio"}`)
	call(true, "call", "save_schedule", `{"targets":["Studio"],"name":"Sleep","id":"sleep","days":[1],"enabled":true,"time":"22:00","mode":"off"}`)
	call(true, "call", "remove_item", `{"id":"sleep"}`)
	const dusk = `{"targets":["Studio"],"name":"Dusk","id":"dusk","days":[1],"enabled":true,"event":"sunset","mode":"wake"}`
	call(false, "call", "save_schedule", dusk)
	call(true, "call", "set_location", `{"latitude":40.7,"longitude":-74}`)
	call(true, "call", "save_schedule", dusk)
	call(true, "call", "save_schedule", `{"targets":["Studio"],"name":"Nap","id":"nap","enabled":true,"in":20,"mode":"off"}`)
	call(false, "call", "remove_item", `{"id":"device-demo-1"}`)
	t.Setenv("DLIGHT_PASSWORD", "bad")
	call(false, "status")
}

func TestMCP(t *testing.T) {
	h := agentDemo(t)
	a, err := newAgent()
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	s, c := mcp.NewInMemoryTransports()
	ss, err := a.server.Connect(ctx, s, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer ss.Close()
	client := mcp.NewClient(&mcp.Implementation{Name: "test", Version: "1"}, nil)
	cs, err := client.Connect(ctx, c, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer cs.Close()
	list, err := cs.ListTools(ctx, nil)
	if err != nil || len(list.Tools) != 17 {
		t.Fatal(list, err)
	}
	call := func(name, body string, ok bool) {
		t.Helper()
		out, err := cs.CallTool(ctx, &mcp.CallToolParams{Name: name, Arguments: json.RawMessage(body)})
		if err != nil || out.IsError == ok || len(out.Content) == 0 {
			t.Fatal(name, out, err)
		}
	}
	for _, name := range []string{"get_state", "capabilities", "list_scenes", "scan"} {
		call(name, "{}", true)
	}
	const scene = `{"id":"night","name":"Night","mode":"animation","layers":[{"mode":"sequence","opacity":100,"frames":[{"colors":["#001122"],"seconds":3},{"colors":["#ffffff"],"seconds":2}]}]}`
	call("save_scene", scene, true)
	call("save_scene", scene, false)
	if h.devices["demo-1"].Mode != "color" {
		t.Fatal("save triggered playback")
	}
	call("play_scene", `{"scene":"night","targets":["Office"]}`, true)
	if h.devices["demo-1"].Mode != "animation" {
		t.Fatal("play")
	}
	call("paint_zones", `{"targets":["Office"],"slots":{"3":"#ffffff"}}`, true)
	call("control", `{"targets":["Office"],"mode":"stop"}`, true)
	call("preview", `{"mode":"color","color":"#003355","times":[0]}`, true)
	call("control", `{"targets":["bad"],"mode":"on"}`, false)
}
