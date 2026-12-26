# DLight HTTP API

Use the same origin as the dashboard. JSON requests must have `Content-Type: application/json`. If configured, authenticate using HTTP Basic with username `dlight` and the server password. WebSocket clients use the same credentials. Never embed passwords in URLs.

| Route | Behavior |
| --- | --- |
| GET /api/state | Snapshot with lights, items, demo, mqtt and timezone |
| GET /api/ws | WebSocket sending a snapshot on connect and when state changes |
| POST /api/scan | Request LAN discovery with `{}`. New devices arrive asynchronously. |
| POST /api/control | Apply one setting to a list of discovered device IDs |
| POST /api/play | Apply a saved scene by its id and a list of light ids |
| POST /api/save | Insert or replace a device profile, scene, group or weekly schedule |
| POST /api/remove | Remove a scene, group or schedule using `{"id":"evening"}` |

Successful posts return the new snapshot. Validation and device failures return a plain-text message with HTTP 400. Group commands run independently and can partially succeed. Read the snapshot after errors. DLight reads back basic changes. Frame delivery and native scenes have no per-frame acknowledgment.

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
| zones, live | zones as an array of exactly 12 hex colors. Send live updates continuously for capture. |
| animation | layers as an array in bottom-to-top order |

An animation layer accepts a mode (flow, orbit, pulse, timeline, gradient or fire), 2–12 hex colors, a cycle duration of 1–120 seconds and opacity from 0 to 100. Timeline keyframes use equal spacing. Gradient ignores cycle duration.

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

## Library

Choose unique IDs and names for your entries. Each line is an independent request to `/api/save`. Device IDs in groups and schedules are materialized when saved. Weekday zero is Sunday. The order array maps physical positions to one-based editor slots.

```json
{"kind":"device","id":"device-demo-1","name":"Desk","room":"Studio","order":[1,2,3,4,5,6,7,8,9,10,11,12]}
{"kind":"scene","id":"evening","name":"Evening","mode":"white","kelvin":2700,"brightness":50}
{"kind":"group","id":"downstairs","name":"Downstairs","ids":["demo-1","demo-2"]}
{"kind":"schedule","id":"bedtime","name":"Bedtime","ids":["demo-1"],"enabled":true,"days":[1,2,3,4,5],"time":"22:30","mode":"off"}
```

To run a saved scene send `{"id":"evening","ids":["demo-1"]}` to `/api/play`. To target a group, pass its members' IDs.

## Integrations

- Start with `-wled 192.168.1.80,192.168.1.81` to register WLED endpoints on private IPv4 addresses. The controller reads and writes /json/state over HTTP. Use stable DHCP leases.
- Set `DLIGHT_MQTT` to a broker URL such as `tcp://127.0.0.1:1883` and optionally set `DLIGHT_MQTT_USER` and `DLIGHT_MQTT_PASSWORD`. Use an authenticated broker on a trusted network. Set these variables on the DLight process, or pass them into the container.
- The bridge advertises RGB lights through Home Assistant discovery on `homeassistant/light/<node>/config`. It publishes `dlight/availability` and `dlight/<node>/state`. Publish non-retained JSON such as `{"state":"ON","brightness":60,"color":{"r":255,"g":128,"b":16}}` to `dlight/<node>/set`. Use one DLight instance per broker with the default client ID. The bridge reports the base RGB color during streaming.
- The simulator never connects to a broker or WLED devices.
