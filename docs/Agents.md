# DLight for agents

Start the controller once. The CLI and MCP client commands use its authenticated HTTP API, including the same database, schedules, hardware filters and calibration as the dashboard. No second UDP listener is needed.

For a sandbox, start `./dlight -demo -listen 127.0.0.1:18738 -db :memory:` and use `DLIGHT_URL=http://127.0.0.1:18738` in the client environment. The examples below assume this simulator. Check `demo` in `dlight status` before trying them.

## Connection

Set `DLIGHT_URL` to the dashboard origin. The default is `http://127.0.0.1:8738`. For Tailscale Serve use its private HTTPS URL even when the agent runs on the server. Keep `DLIGHT_PASSWORD` unset in this mode. For Basic auth, provide the password via `DLIGHT_PASSWORD` in the client process environment. Keep credentials out of URLs, prompts and shared configuration.

### MCP

Use the absolute executable path and the single argument `mcp`. The client starts a stdio server on demand. No additional port or service is required. Example configuration for the simulator follows.

```json
{
  "mcpServers": {
    "dlight": {
      "command": "/absolute/path/to/dlight",
      "args": ["mcp"],
      "env": {"DLIGHT_URL": "http://127.0.0.1:18738"}
    }
  }
}
```

For a real server use its private dashboard origin. Restart the MCP client after upgrading the executable. Check tool discovery, then call `get_state`, `capabilities`, `list_scenes` and `preview` for a read-only smoke test. The server has the same lighting and library privileges as its configured identity. Restrict access in the MCP host if an agent should only observe. Tool calls cannot change the endpoint, execute shell commands or send arbitrary device packets.

## CLI

Run `dlight help` for command syntax, `dlight tools` to list tools and `dlight tools save_scene` for an input schema. Every MCP tool is available as `dlight call TOOL` with one JSON argument, `@filename` or `-` for stdin. Commands print JSON on stdout and return a nonzero exit status on failure.

```sh
export DLIGHT_URL=http://127.0.0.1:18738
dlight status
dlight lights
dlight capabilities
dlight set Office --color '#ff8844' --brightness 40
dlight set 'Living room' --kelvin 2800 --fade 600
dlight scene list
dlight scene play 'Natural · Wave' --target Office
dlight call paint_zones '{"targets":["Office"],"slots":{"1":"#11cc77","12":"#7711ff"}}'
dlight off Office --fade 30
dlight undo
dlight stop Office
```

Use exact IDs or case-insensitive names, rooms, saved group names or group IDs. `all` explicitly includes all discovered devices. Ambiguous names fail. For groups the controller can partially succeed, so read the state again if a command fails. Use one command for matching looks, or `batch` to run different looks concurrently.

## Create and play a custom scene

For a request like “Save a slow blue tide with warm light at the top, then play it in the office,” use `save_scene` with this JSON. The same object works as a file for `dlight scene create tide.json`. The upper row changes over 18 seconds independently of the moving base.

```json
{
  "id": "tide",
  "name": "Evening tide",
  "mode": "animation",
  "brightness": 35,
  "layers": [
    {"mode":"flow","colors":["#072051","#1357aa","#0abaaf"],"seconds":24,"opacity":100},
    {"mode":"sequence","opacity":65,"mask":[1,2,3],"frames":[
      {"colors":["#442166"],"seconds":12,"ease":"smooth"},
      {"colors":["#ff973b"],"seconds":6,"ease":"linear"}
    ]}
  ]
}
```

To preview, omit `name` and `id`, add `"times":[0,6,12,18]` and call `preview`. Saving alone leaves the lamps unchanged. To play, call `play_scene` with `{"scene":"tide","targets":["Office"]}` or run `dlight scene play tide --target Office`. Use the saved ID if names collide. The controller keeps streaming after the agent exits. Active effects resume after a controller restart if the lamp was not changed meanwhile. Saved scenes persist in a file-backed database.

## Tool reference

| Tool | Input and effect |
| --- | --- |
| `get_state` | Empty object. Read devices, active looks, saved items, timezone and simulator status. |
| `capabilities` | Empty object. Check supported modes and limits for each device before sending commands. |
| `list_scenes` | Empty object. Returns both saved entries and built-in presets with settings. |
| `preview` | Look plus sample times. Returns raw zone colors without writes. |
| `scan` | Empty object. Request asynchronous LAN discovery. |
| `control` | Targets plus one look, including on, off, stop, brightness, color, white, wake, firmware modes, zones, animation or live. |
| `paint_zones` | Targets and a slots object. Freeze the current frame and change selected slots. |
| `batch` | Commands array of control inputs with disjoint targets. |
| `save_scene` | ID, name and a look. Use `replace:true` for an intentional update. |
| `capture_scene` | ID, name and one target. Saves off, current look or a static copy of a live frame. |
| `play_scene` | Scene ID or name, targets and optional brightness and transition overrides. |
| `save_group` | ID, name and targets. Stores the resolved membership. |
| `save_schedule` | ID, name, targets, enabled and a look, plus days with time or event, or one of at and in. Stores a copy. Sunday is 0. |
| `set_location` | Latitude and longitude for sunrise and sunset schedules. |
| `undo` | Empty object. Restore the lights affected by the last change. Repeat to go further back. |
| `edit_device` | One target and any of name, room, order. Preserve calibration unless remapping is requested. |
| `remove_item` | Exact ID. Permanently removes the library entry. |

Creation tools reject an existing ID unless `replace:true` is supplied. For continuous external animation at the device frame rate, use the [HTTP API](API.md) with repeated live frames. For autonomous playback use animation layers. The user can inspect and edit active animations under **Scenes → Edit current animation**. Native effect readback is limited and preview colors are estimates.
