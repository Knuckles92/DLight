package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/google/jsonschema-go/jsonschema"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// Both clients use the same authenticated HTTP boundary as the dashboard.
// Only the launcher chooses the endpoint. Tool arguments cannot change it.
type agent struct {
	base, password string
	client         *http.Client
	server         *mcp.Server
	calls          map[string]func(context.Context, []byte) (any, error)
	descriptions   map[string]string
	schemas        map[string]*jsonschema.Schema
}

func newAgent() (*agent, error) {
	base := strings.TrimRight(os.Getenv("DLIGHT_URL"), "/")
	if base == "" {
		base = "http://127.0.0.1:8738"
	}
	u, err := url.Parse(base)
	if err != nil || u.Hostname() == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" || (u.Scheme != "https" && u.Scheme != "http") {
		return nil, errors.New("set DLIGHT_URL to the dashboard HTTP(S) URL without credentials, query or fragment")
	}
	a := &agent{base: base, password: os.Getenv("DLIGHT_PASSWORD"), schemas: map[string]*jsonschema.Schema{},
		client: &http.Client{Timeout: 20 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }},
		calls:  map[string]func(context.Context, []byte) (any, error){}, descriptions: map[string]string{},
		server: mcp.NewServer(&mcp.Implementation{Name: "dlight", Version: "1.0.0"}, &mcp.ServerOptions{
			Instructions: "Use get_state and capabilities first. Targets accept exact device IDs, names, rooms, group names or all. Only act on requested lights. Preview before playback when useful. Saving does not play. Device changes can partially succeed, so check state after errors.",
		})}
	a.register()
	return a, nil
}

func (a *agent) request(ctx context.Context, op string, body, out any) error {
	method := http.MethodGet
	var r io.Reader
	if body != nil {
		method = http.MethodPost
		b, err := json.Marshal(body)
		if err != nil {
			return err
		}
		r = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, a.base+"/api/"+op, r)
	if err != nil {
		return err
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if a.password != "" {
		req.SetBasicAuth("dlight", a.password)
	}
	res, err := a.client.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		msg, _ := io.ReadAll(io.LimitReader(res.Body, 1024))
		return fmt.Errorf("%s: %s %s", op, res.Status, strings.TrimSpace(string(msg)))
	}
	return json.NewDecoder(res.Body).Decode(out)
}

func (a *agent) send(ctx context.Context, op string, body any) (any, error) {
	var v any
	err := a.request(ctx, op, body, &v)
	return v, err
}

func (a *agent) snapshot(ctx context.Context) (Snapshot, error) {
	var s Snapshot
	err := a.request(ctx, "state", nil, &s)
	return s, err
}

func (s Snapshot) resolve(targets []string) ([]string, error) {
	var ids []string
	for _, target := range targets {
		if strings.TrimSpace(target) == "" {
			return nil, errors.New("empty target")
		}
		match := func(v string) bool { return strings.EqualFold(v, target) }
		var matches [][]string
		var room []string
		for _, l := range s.Lights {
			if match("all") || match(l.Room) {
				room = append(room, l.ID)
			}
			if l.ID == target || match(l.Name) {
				matches = append(matches, []string{l.ID})
			}
		}
		if len(room) > 0 {
			matches = append(matches, room)
		}
		for _, g := range s.Items {
			if g.Kind == "group" && (g.ID == target || match(g.Name)) {
				matches = append(matches, g.IDs)
			}
		}
		if len(matches) == 0 {
			return nil, fmt.Errorf("unknown target %q", target)
		}
		for _, other := range matches[1:] {
			if !slices.Equal(other, matches[0]) {
				return nil, fmt.Errorf("ambiguous target %q, use an exact device ID", target)
			}
		}
		for _, id := range matches[0] {
			if !slices.ContainsFunc(s.Lights, func(l Light) bool { return l.ID == id }) {
				return nil, errors.New("group contains an undiscovered device")
			}
			if !slices.Contains(ids, id) {
				ids = append(ids, id)
			}
		}
	}
	if len(ids) == 0 {
		return nil, errors.New("at least one target required")
	}
	return ids, nil
}

type targetLook struct {
	Targets []string `json:"targets" jsonschema:"Exact device IDs, names, rooms, groups or all"`
	Look
}
type libraryName struct {
	ID      string `json:"id" jsonschema:"Unique library ID"`
	Name    string `json:"name"`
	Replace bool   `json:"replace,omitempty" jsonschema:"Explicitly replace a saved item with this ID"`
}
type saveScene struct {
	libraryName
	Look
}
type playScene struct {
	Scene      string   `json:"scene" jsonschema:"Saved ID, scene name or built-in name"`
	Targets    []string `json:"targets"`
	Brightness int      `json:"brightness,omitempty"`
	Transition *float64 `json:"transition,omitempty" jsonschema:"Fade in seconds, 0-3600. Overrides the scene."`
}
type location struct {
	Latitude  float64 `json:"latitude" jsonschema:"Degrees, north positive"`
	Longitude float64 `json:"longitude" jsonschema:"Degrees, east positive"`
}
type capture struct {
	libraryName
	Target string `json:"target"`
}
type painting struct {
	Targets    []string          `json:"targets"`
	Slots      map[string]string `json:"slots" jsonschema:"Map slot numbers 1-12 to #rrggbb"`
	Brightness int               `json:"brightness,omitempty"`
	Transition float64           `json:"transition,omitempty" jsonschema:"Fade in seconds, 0-3600"`
}
type schedule struct {
	libraryName
	targetLook
	Timing
	Enabled bool `json:"enabled"`
}
type group struct {
	libraryName
	Targets []string `json:"targets"`
}
type profile struct {
	Target string  `json:"target"`
	Name   *string `json:"name,omitempty"`
	Room   *string `json:"room,omitempty"`
	Order  []int   `json:"order,omitempty" jsonschema:"Physical to editor mapping, permutation of 1-12"`
}
type preview struct {
	Look
	Times []float64 `json:"times" jsonschema:"1-256 sample times in seconds"`
}
type batchInput struct {
	Commands []targetLook `json:"commands"`
}
type removeInput struct {
	ID string `json:"id"`
}
type empty struct{}

func tool[T any](a *agent, name, description string, read bool, fn func(context.Context, T) (any, error)) {
	schema, err := jsonschema.For[T](nil)
	if err != nil {
		panic(err)
	}
	resolved, err := schema.Resolve(nil)
	if err != nil {
		panic(err)
	}
	a.schemas[name] = schema
	a.descriptions[name] = description
	a.calls[name] = func(ctx context.Context, data []byte) (any, error) {
		var raw any
		if err := json.Unmarshal(data, &raw); err != nil {
			return nil, err
		}
		if err := resolved.Validate(raw); err != nil {
			return nil, err
		}
		var in T
		if err := json.Unmarshal(data, &in); err != nil {
			return nil, err
		}
		return fn(ctx, in)
	}
	mcp.AddTool(a.server, &mcp.Tool{Name: name, Description: description, InputSchema: schema, Annotations: &mcp.ToolAnnotations{ReadOnlyHint: read}},
		func(ctx context.Context, _ *mcp.CallToolRequest, in T) (*mcp.CallToolResult, any, error) {
			v, err := fn(ctx, in)
			if err != nil {
				return nil, nil, err
			}
			data, err := json.Marshal(v)
			return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: string(data)}}, StructuredContent: v}, nil, err
		})
}

func (a *agent) save(ctx context.Context, n libraryName, i Item) (any, error) {
	i.Name, i.ID = n.Name, n.ID
	if !n.Replace {
		return a.send(ctx, "create", i)
	}
	s, err := a.snapshot(ctx)
	if err != nil {
		return nil, err
	}
	for _, old := range s.Items {
		if old.ID == n.ID && old.Kind != i.Kind {
			return nil, errors.New("ID belongs to a different kind of item")
		}
	}
	return a.send(ctx, "save", i)
}

func (a *agent) register() {
	tool(a, "get_state", "List lights, active settings, saved items, times and device status.", true, func(ctx context.Context, _ empty) (any, error) { return a.snapshot(ctx) })
	tool(a, "capabilities", "Discover device modes, temperature ranges, zone mappings and animation limits.", true, func(ctx context.Context, _ empty) (any, error) { return a.send(ctx, "capabilities", nil) })
	tool(a, "scan", "Request asynchronous discovery within the controller's device filters.", false, func(ctx context.Context, _ empty) (any, error) { return a.send(ctx, "scan", empty{}) })
	tool(a, "list_scenes", "Get saved and built-in scenes with their editable settings.", true, func(ctx context.Context, _ empty) (any, error) {
		s, err := a.snapshot(ctx)
		if err != nil {
			return nil, err
		}
		saved := []Item{}
		for _, i := range s.Items {
			if i.Kind == "scene" {
				saved = append(saved, i)
			}
		}
		p, err := a.send(ctx, "presets", nil)
		return obj{"saved": saved, "presets": p}, err
	})
	tool(a, "preview", "Render 12 RGB slots per sample time without touching lights. Accepts color, animation, zones or live.", true, func(ctx context.Context, p preview) (any, error) { return a.send(ctx, "preview", p) })
	tool(a, "control", "Apply one look. Use #rrggbb, brightness 1-100, white kelvin, 12 zones, 1-4 animation layers or a firmware mode. Transition fades over that many seconds and returns at once. A new command replaces a running fade. Live needs repeated frames. Stop releases effects.", false, func(ctx context.Context, c targetLook) (any, error) {
		s, err := a.snapshot(ctx)
		if err != nil {
			return nil, err
		}
		ids, err := s.resolve(c.Targets)
		if err != nil {
			return nil, err
		}
		return a.send(ctx, "control", Command{ids, c.Look})
	})
	tool(a, "batch", "Apply different looks concurrently to disjoint targets.", false, func(ctx context.Context, b batchInput) (any, error) {
		s, err := a.snapshot(ctx)
		if err != nil {
			return nil, err
		}
		var commands []Command
		for _, c := range b.Commands {
			ids, err := s.resolve(c.Targets)
			if err != nil {
				return nil, err
			}
			commands = append(commands, Command{ids, c.Look})
		}
		return a.send(ctx, "batch", obj{"commands": commands})
	})
	tool(a, "paint_zones", "Change selected slots, freezing any active animation at its current frame. White and firmware effects use underlying RGB.", false, func(ctx context.Context, p painting) (any, error) {
		s, err := a.snapshot(ctx)
		if err != nil {
			return nil, err
		}
		ids, err := s.resolve(p.Targets)
		if err != nil {
			return nil, err
		}
		slots := map[int]string{}
		for k, c := range p.Slots {
			n, err := strconv.Atoi(k)
			if err != nil || strconv.Itoa(n) != k {
				return nil, errors.New("use slot keys 1-12")
			}
			slots[n] = c
		}
		return a.send(ctx, "paint", Paint{ids, slots, p.Brightness, p.Transition})
	})
	tool(a, "save_scene", "Create a named scene without playing. Use replace only for intended edits. Live is transient.", false, func(ctx context.Context, c saveScene) (any, error) {
		return a.save(ctx, c.libraryName, Item{Kind: "scene", Command: Command{Look: c.Look}})
	})
	tool(a, "capture_scene", "Save one light's current look, including layers and brightness. Live becomes a static frame.", false, func(ctx context.Context, c capture) (any, error) {
		l, err := a.single(ctx, c.Target)
		if err != nil {
			return nil, err
		}
		v := l.Look
		if v.Mode == "live" {
			v.Mode = "zones"
		}
		if !l.On {
			v = Look{Mode: "off"}
		}
		return a.save(ctx, c.libraryName, Item{Kind: "scene", Command: Command{Look: v}})
	})
	tool(a, "play_scene", "Play a saved or built-in scene. Optional brightness overrides the stored level.", false, a.play)
	tool(a, "undo", "Put back the lights affected by the most recent change. Repeat to go further back.", false, func(ctx context.Context, _ empty) (any, error) { return a.send(ctx, "undo", empty{}) })
	tool(a, "set_location", "Save the controller's location for sunrise and sunset schedules.", false, func(ctx context.Context, l location) (any, error) {
		return a.send(ctx, "save", Item{ID: "location", Kind: "location", Profile: Profile{Name: "Location"}, Latitude: l.Latitude, Longitude: l.Longitude})
	})
	tool(a, "save_group", "Save a named group of resolved devices.", false, func(ctx context.Context, g group) (any, error) {
		s, err := a.snapshot(ctx)
		if err != nil {
			return nil, err
		}
		ids, err := s.resolve(g.Targets)
		if err != nil {
			return nil, err
		}
		return a.save(ctx, g.libraryName, Item{Kind: "group", Command: Command{IDs: ids}})
	})
	tool(a, "save_schedule", "Save a schedule with a copy of the supplied look. Repeat weekly with days plus time or event (sunrise, sunset), or run once with at or in. Mode wake is a slow fade to bright white.", false, func(ctx context.Context, c schedule) (any, error) {
		s, err := a.snapshot(ctx)
		if err != nil {
			return nil, err
		}
		ids, err := s.resolve(c.Targets)
		if err != nil {
			return nil, err
		}
		return a.save(ctx, c.libraryName, Item{Kind: "schedule", Command: Command{ids, c.Look}, Timing: c.Timing, Enabled: c.Enabled})
	})
	tool(a, "edit_device", "Update a single device's name, room or calibration. Omitted settings are preserved.", false, func(ctx context.Context, p profile) (any, error) {
		l, err := a.single(ctx, p.Target)
		if err != nil {
			return nil, err
		}
		if p.Name != nil {
			l.Name = *p.Name
		}
		if p.Room != nil {
			l.Room = *p.Room
		}
		if p.Order != nil {
			if l.Model != "H1630" || len(p.Order) != 12 {
				return nil, errors.New("expected 12 H1630 positions")
			}
			l.Order = p.Order
		}
		return a.send(ctx, "save", Item{ID: "device-" + l.ID, Kind: "device", Profile: l.Profile})
	})
	tool(a, "remove_item", "Permanently delete a scene, group or schedule by exact ID.", false, func(ctx context.Context, i removeInput) (any, error) { return a.send(ctx, "remove", i) })
}

func (a *agent) single(ctx context.Context, target string) (Light, error) {
	s, err := a.snapshot(ctx)
	if err != nil {
		return Light{}, err
	}
	ids, err := s.resolve([]string{target})
	if err != nil {
		return Light{}, err
	}
	if len(ids) != 1 {
		return Light{}, errors.New("select exactly one light")
	}
	for _, l := range s.Lights {
		if l.ID == ids[0] {
			return l, nil
		}
	}
	return Light{}, errors.New("unknown light")
}

func (a *agent) play(ctx context.Context, p playScene) (any, error) {
	s, err := a.snapshot(ctx)
	if err != nil {
		return nil, err
	}
	ids, err := s.resolve(p.Targets)
	if err != nil {
		return nil, err
	}
	var matches []Look
	for _, i := range s.Items {
		if i.Kind != "scene" {
			continue
		}
		if p.Scene == i.ID {
			if p.Brightness == 0 {
				return a.send(ctx, "play", obj{"id": i.ID, "ids": ids, "transition": p.Transition})
			}
			i.Brightness = p.Brightness
			if p.Transition != nil {
				i.Transition = *p.Transition
			}
			return a.send(ctx, "control", Command{ids, i.Look})
		}
		if strings.EqualFold(i.Name, p.Scene) {
			matches = append(matches, i.Look)
		}
	}
	var builtins []preset
	if err := a.request(ctx, "presets", nil, &builtins); err != nil {
		return nil, err
	}
	for _, v := range builtins {
		if strings.EqualFold(v.Name, p.Scene) {
			matches = append(matches, v.Look)
		}
	}
	if len(matches) != 1 {
		return nil, errors.New("unknown or ambiguous scene, use list_scenes and choose an exact saved ID")
	}
	l := matches[0]
	if p.Brightness != 0 {
		l.Brightness = p.Brightness
	}
	if p.Transition != nil {
		l.Transition = *p.Transition
	}
	return a.send(ctx, "control", Command{ids, l})
}
