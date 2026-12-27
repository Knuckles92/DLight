# DLight HTTP API

See the [agent guide](Agents.md) for the CLI and stdio MCP tools. They resolve names to the device IDs used here.

Use the same origin as the dashboard. JSON requests must have `Content-Type: application/json`. If configured, authenticate using HTTP Basic with username `dlight` and the server password. WebSocket clients use the same credentials. Never embed passwords in URLs.

| Route | Behavior |
| --- | --- |
| GET /api/natural | List configured H1630 Natural scenes by name and mode. Cloud entries include `cloud: true`. Empty by default. |
| GET /api/state | Snapshot with lights, items, demo, mqtt, timezone, undo and onboarded |
| GET /api/capabilities | Supported modes and ranges by device, layer limits, timing and frame rate |
| GET /api/presets | Dashboard presets with names and editable look objects, most with a soft-start `transition`, including the six local Nature animations |
| GET /api/live | WebSocket for live frames. See Live frames. |
| GET /api/ws | WebSocket sending a snapshot on connect and when state changes |
| POST /api/scan | Request LAN discovery with `{}`. New devices arrive asynchronously. |
| POST /api/identify | Briefly flash a single light (`{"id":"..."}`) to identify it physically, then restore its prior state without recording undo history |
| POST /api/wled | Probe, register and persist a private IPv4 WLED controller (`{"ip":"192.168.1.80","name":"Desk Strip","room":"Office"}`; `name` and `room` are optional) |
| POST /api/onboarding | Mark first-run setup complete or reopen it with `{"complete":true}` or `{"complete":false}` |
| POST /api/control | Apply one setting to a list of discovered device IDs |
| POST /api/batch | Apply independent commands to disjoint device lists concurrently |
| POST /api/paint | Patch selected slots on a snapshot of each lamp and enter static zones mode |
| POST /api/preview | Render frames from a look at sample times without controlling devices |
| POST /api/play | Apply a saved scene by its id and a list of light ids, with an optional `transition` |
| POST /api/undo | Restore the lights affected by the last change with `{}`. `undo` in the snapshot counts the available steps. |
| POST /api/save | Insert or replace a device profile, scene, group or weekly schedule |
| POST /api/create | Insert only. Reject any existing library ID, including a different kind of item |
| POST /api/remove | Remove a scene, group, schedule or UI-registered WLED device using `{"id":"evening"}` |

Successful posts return the new snapshot except for preview, which returns frames. Requests are limited to 65,536 bytes. Validation and device failures return a plain-text message with HTTP 400. Group commands run independently and can partially succeed. Read the snapshot after errors. DLight reads back basic changes. Frame delivery and native scenes have no per-frame acknowledgment.

## Try in simulation

Start DLight with `-demo`. These example IDs exist only in the simulator. For real equipment copy the intended device's exact `id` from the snapshot. To isolate a single Govee light use `-only DEVICE_ID` on startup. Network discovery still uses multicast. The filter skips registration and control of other lights and disables WLED registration.

```sh
curl http://127.0.0.1:8738/api/state
curl -H 'Content-Type: application/json' -d '{"ids":["demo-1"],"mode":"color","color":"#ff8844","brightness":60}' http://127.0.0.1:8738/api/control
```

## Commands

Supply `ids` and one `mode` in the JSON object. For color, white, scene or animation requests, optional `brightness` is an integer from 1 through 100. Omit it to preserve the current level.

| Mode | Input |
| --- | --- |
| on, off, stop | No additional fields. Stop releases a DLight stream or replaces a native scene with its underlying color. |
| brightness | brightness in percent |
| color | color as a six-digit hex value with a leading # |
| white | kelvin as an integer |
| rainbow, night_light, white_light, work, reading | H1630 firmware scenes |
| natural_wave, natural_fire, natural_cherry_blossoms, natural_forest, natural_waterfall, natural_rainforest | Optional H1630 scene commands. Check `GET /api/natural` first. |
| wake | Slow fade to white. Optional kelvin (4000), brightness (100) and transition (1800). A light that is off starts dim and warm. Not available on WLED. |
| zones, live | zones as an array of exactly 12 hex colors. Send live updates continuously for capture. |
| animation | layers as an array in bottom-to-top order |

Use one to four layers. Each layer has opacity from 0 to 100 and an optional `mask` of unique one-based zone numbers. Omit the mask to cover the lamp. Unpainted slots start black. For flow, orbit, pulse, timeline, gradient and fire supply 2–12 hex colors and a cycle duration of 1–120 seconds. Timeline keyframes use equal spacing. Gradient ignores cycle duration.

```json
{
  "ids": ["demo-1"],
  "mode": "animation",
  "layers": [
    {"mode":"flow","colors":["#5721ff","#04baff","#34ffba"],"seconds":15,"opacity":100},
    {"mode":"pulse","colors":["#110638","#fa2192"],"seconds":6,"opacity":25}
  ]
}
```

### Fades

Add `transition` in seconds, from 0 to 3600, to any command, scene, schedule or paint request. The request returns when the fade starts. Follow it in the snapshot, where the light has a `fade` object with mode, seconds and remaining. A new command replaces the fade from its current color. Fading to off restores the previous brightness the next time the light is switched on. Firmware scenes, live and stop ignore the transition. WLED runs the fade itself.

### Sequences and preview

A `sequence` layer uses 2–128 frames in place of the layer palette and cycle. Give each frame one color for the whole lamp or exactly 12 for separate zones. The frame takes 0.1–86400 seconds to reach the next frame using `linear` (default), `smooth` or `hold` (cut at the boundary). Set `repeat` to 0 or omit it to loop. A count of 1–10000 holds the final frame after the last pass. The stream continues until stopped or replaced. Each layer has its own clock.

Send this to `POST /api/preview`. The response has a `frames` array of twelve-color arrays, one per requested time. The middle sample is purple on slots 1–3. The other nine slots remain black. Samples are RGB values before brightness and device calibration. Supply 1–256 times in seconds from 0 to 1,000,000,000. Preview accepts color, zones, live and animation.

```json
{
  "mode": "animation",
  "times": [0, 2, 4],
  "layers": [{
    "mode": "sequence", "mask": [1,2,3], "opacity": 100, "repeat": 1,
    "frames": [
      {"colors":["#ff0000"], "seconds":4, "ease":"smooth"},
      {"colors":["#0000ff"], "seconds":1, "ease":"hold"}
    ]
  }]
}
```

For playback, replace `times` with `ids` and post to `/api/control`. To save, replace `times` with `kind`, `name` and `id` and post to `/api/create`.

### Painting and orchestration

Send `{"ids":["demo-1"],"slots":{"1":"#ffaa00","12":"#0088ff"}}` to `POST /api/paint`. Optionally include brightness. Each lamp freezes its own current frame, then applies the new slots. For white or firmware effects the controller has only underlying RGB. Slot numbers are in editor order before hardware calibration.

Send the following to `POST /api/batch`. Every ID can appear once, with at most 128 devices total. The controller checks look syntax and duplicate targets before sending. Hardware timing and availability can differ between lights. Batches can partially succeed.

```json
{"commands":[
  {"ids":["demo-1"],"mode":"white","kelvin":2700,"brightness":25},
  {"ids":["demo-2"],"mode":"color","color":"#4400bb"}
]}
```

### Live frames

Connect to `/api/live` and send `{"ids":["demo-1"],"zones":[…12 colors…]}` as text messages, about ten per second. The first message takes over the lights and later ones must use the same ids. Closing the connection releases them. The server closes it with a reason if the frame is invalid or another command changes a light. `POST /api/control` with mode live still works for occasional frames.

## Library

Choose unique IDs and names for your entries. Each line is an independent request to `/api/save`. Device IDs in groups and schedules are materialized when saved. Weekday zero is Sunday. The order array maps physical positions to one-based editor slots.

```json
{"kind":"device","id":"device-demo-1","name":"Desk","room":"Studio","order":[1,2,3,4,5,6,7,8,9,10,11,12]}
{"kind":"scene","id":"evening","name":"Evening","mode":"white","kelvin":2700,"brightness":50}
{"kind":"group","id":"downstairs","name":"Downstairs","ids":["demo-1","demo-2"]}
{"kind":"schedule","id":"bedtime","name":"Bedtime","ids":["demo-1"],"enabled":true,"days":[1,2,3,4,5],"time":"22:30","mode":"off"}
```

A schedule uses one of these forms. Weekly forms need `days`.

| Fields | Runs |
| --- | --- |
| time, days | At HH:MM in the server's time zone |
| event, offset, days | At `sunrise` or `sunset` plus offset minutes, from -180 to 180. Save a location first. |
| at | Once, at a Unix time in seconds. The entry is then removed. |
| in | Once, 1–1440 minutes from now. Stored as `at`. |

```json
{"kind":"location","id":"location","name":"Location","latitude":40.71,"longitude":-74.01}
{"kind":"schedule","id":"dusk","name":"Dusk","ids":["demo-1"],"enabled":true,"days":[0,1,2,3,4,5,6],"event":"sunset","offset":-20,"mode":"white","kelvin":2700,"transition":600}
{"kind":"schedule","id":"wake","name":"Wake up","ids":["demo-1"],"enabled":true,"days":[1,2,3,4,5],"time":"06:30","mode":"wake","transition":1800}
{"kind":"schedule","id":"nap","name":"Nap","ids":["demo-1"],"enabled":true,"in":45,"mode":"off"}
```

The location is not listed in `items`. The snapshot has it under `sun` with today's times. If a light is offline or fails to confirm, its action is retried for 30 minutes unless another command reaches that light.

To run a saved scene send `{"id":"evening","ids":["demo-1"]}` to `/api/play`. To target a group, pass its members' IDs.

## Integrations

- Start with `-wled 192.168.1.80,192.168.1.81` to register WLED endpoints on private IPv4 addresses. The controller reads and writes /json/state over HTTP. Use stable DHCP leases.
- Set `DLIGHT_MQTT` to a broker URL such as `tcp://127.0.0.1:1883` and optionally set `DLIGHT_MQTT_USER` and `DLIGHT_MQTT_PASSWORD`. Use an authenticated broker on a trusted network. Set these variables on the DLight process, or pass them into the container.
- The bridge advertises RGB lights through Home Assistant discovery on `homeassistant/light/<node>/config`. It publishes `dlight/availability` and `dlight/<node>/state`. Publish non-retained JSON such as `{"state":"ON","brightness":60,"color":{"r":255,"g":128,"b":16}}` to `dlight/<node>/set`. An optional `transition` in seconds fades the change. Use one DLight instance per broker with the default client ID. The bridge reports the base RGB color during streaming.
- The simulator never connects to a broker or WLED devices.
