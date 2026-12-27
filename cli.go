package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const clientHelp = `DLight client  ·  set DLIGHT_URL to the dashboard origin (default http://127.0.0.1:8738)
Use DLIGHT_PASSWORD for HTTP Basic. All command results are JSON.

  dlight lights | status | capabilities | scan
  dlight on|off|stop TARGET [TARGET...] [--fade SECONDS]
  dlight undo
  dlight set TARGET --color '#ff8844' [--brightness 40] [--fade 600]
  dlight set TARGET --kelvin 2700 | --brightness 35 | --mode reading | --mode wake
  dlight scene list
  dlight scene create FILE
  dlight scene play NAME --target TARGET [--brightness 50] [--fade 5]
  dlight tools [TOOL]
  dlight call TOOL [JSON | @FILE | -]
  dlight mcp

Targets are exact IDs, names, rooms, groups or all. Quote names containing spaces.
Use dlight -h for controller startup options. Run without arguments to start it.
`

func runClient(ctx context.Context, args []string, stdin io.Reader, stdout io.Writer) error {
	if len(args) == 0 || args[0] == "help" {
		_, err := io.WriteString(stdout, clientHelp)
		return err
	}
	a, err := newAgent()
	if err != nil {
		return err
	}
	enc := json.NewEncoder(stdout)
	enc.SetIndent("", "  ")
	if args[0] == "tools" {
		if len(args) == 1 {
			return enc.Encode(a.descriptions)
		}
		if len(args) != 2 || a.calls[args[1]] == nil {
			return errors.New("specify one tool from dlight tools")
		}
		return enc.Encode(obj{"description": a.descriptions[args[1]], "inputSchema": a.schemas[args[1]]})
	}
	if args[0] == "mcp" && len(args) == 1 {
		return a.server.Run(ctx, &mcp.StdioTransport{})
	}
	name, raw, err := clientArgs(args, stdin)
	if err != nil {
		return err
	}
	call := a.calls[name]
	if call == nil {
		return fmt.Errorf("unknown tool %q, see dlight tools", name)
	}
	v, err := call(ctx, raw)
	if err != nil {
		return err
	}
	if args[0] == "lights" {
		v = v.(Snapshot).Lights
	}
	return enc.Encode(v)
}

func clientArgs(args []string, stdin io.Reader) (string, []byte, error) {
	bad := func() (string, []byte, error) {
		return "", nil, errors.New("invalid command or arguments, see dlight help")
	}
	input := func(arg string) ([]byte, error) {
		if arg == "-" {
			return io.ReadAll(io.LimitReader(stdin, 65537))
		}
		if file, ok := strings.CutPrefix(arg, "@"); ok {
			return os.ReadFile(file)
		}
		return []byte(arg), nil
	}
	name := args[0]
	var value any = empty{}
	rest := args[1:]
	flags := flag.NewFlagSet(name, flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	brightness := flags.Int("brightness", 0, "brightness percent")
	fade := flags.Float64("fade", 0, "transition seconds")
	switch name {
	case "call":
		if len(rest) < 1 || len(rest) > 2 {
			return bad()
		}
		name = rest[0]
		if len(rest) == 2 {
			raw, err := input(rest[1])
			return name, raw, err
		}
	case "lights", "status", "capabilities", "scan", "undo":
		if len(rest) > 0 {
			return bad()
		}
		if name == "status" || name == "lights" {
			name = "get_state"
		}
	case "on", "off", "stop":
		targets := rest
		if i := slices.IndexFunc(rest, func(s string) bool { return strings.HasPrefix(s, "-") }); i >= 0 {
			targets = rest[:i]
			if err := flags.Parse(rest[i:]); err != nil {
				return "", nil, err
			}
		}
		if len(targets) == 0 || flags.NArg() > 0 || *brightness != 0 {
			return bad()
		}
		value = targetLook{targets, Look{Mode: name, Transition: *fade}}
		name = "control"
	case "set":
		if len(rest) < 2 {
			return bad()
		}
		color := flags.String("color", "", "RGB")
		kelvin := flags.Int("kelvin", 0, "white")
		mode := flags.String("mode", "", "mode")
		if err := flags.Parse(rest[1:]); err != nil {
			return "", nil, err
		}
		if flags.NArg() > 0 {
			return bad()
		}
		count := 0
		flags.Visit(func(f *flag.Flag) {
			if f.Name != "brightness" && f.Name != "fade" {
				count++
			}
		})
		if count > 1 {
			return bad()
		}
		if *color != "" {
			*mode = "color"
		} else if *kelvin != 0 {
			*mode = "white"
		} else if *mode == "" && count == 0 {
			*mode = "brightness"
		}
		name = "control"
		value = targetLook{[]string{rest[0]}, Look{Mode: *mode, Color: *color, Kelvin: *kelvin, Brightness: *brightness, Transition: *fade}}
	case "scene":
		if len(rest) == 0 {
			return bad()
		}
		switch rest[0] {
		case "list":
			if len(rest) != 1 {
				return bad()
			}
			name = "list_scenes"
		case "create":
			if len(rest) != 2 {
				return bad()
			}
			file := rest[1]
			if file != "-" {
				file = "@" + file
			}
			raw, err := input(file)
			if err != nil {
				return "", nil, err
			}
			var scene map[string]json.RawMessage
			if err := json.Unmarshal(raw, &scene); err != nil {
				return "", nil, err
			}
			if kind, ok := scene["kind"]; ok && string(kind) != `"scene"` {
				return bad()
			}
			delete(scene, "kind")
			delete(scene, "replace")
			name = "save_scene"
			value = scene
		case "play":
			if len(rest) < 3 {
				return bad()
			}
			target := flags.String("target", "", "target")
			if err := flags.Parse(rest[2:]); err != nil {
				return "", nil, err
			}
			if flags.NArg() != 0 || *target == "" {
				return bad()
			}
			name = "play_scene"
			play := playScene{Scene: rest[1], Targets: []string{*target}, Brightness: *brightness}
			flags.Visit(func(f *flag.Flag) {
				if f.Name == "fade" {
					play.Transition = fade
				}
			})
			value = play
		default:
			return bad()
		}
	default:
		return bad()
	}
	var invalid bool
	flags.Visit(func(f *flag.Flag) {
		if f.Name == "brightness" && (*brightness < 1 || *brightness > 100) {
			invalid = true
		}
	})
	if invalid {
		return "", nil, errors.New("brightness must be 1-100, use off to turn off")
	}
	raw, err := json.Marshal(value)
	return name, raw, err
}
