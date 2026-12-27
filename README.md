# DLight

A self-hosted lighting controller for your home network. Run one Go executable on Windows, macOS or Linux, then open the dashboard in a browser. The UI, fonts and illustrations are embedded. No Govee account or cloud key is required.

![DLight simulator showing the lamp and color controls beside the scene library](docs/controller.png)

[Mobile preview](docs/mobile.png) · [API and integrations](docs/API.md) · [Hardware](docs/Hardware.md) · [Contributing](CONTRIBUTING.md) · [Security](SECURITY.md) · [MIT license](LICENSE)

### Agent control

The same executable includes the CLI and an MCP server. Start the controller once, then use a second terminal for `dlight lights`, `dlight tools` or `dlight scene list`. Set `DLIGHT_URL` to the dashboard origin when connecting to an existing controller. The [agent guide](docs/Agents.md) includes an MCP configuration and a complete custom scene.

Press **New animation** beside the scenes to mix effects, choose which of the 12 zones each layer covers and add timed sequences. Scrub the preview without changing a lamp. Use **Edit** on the lamp preview to adjust playback started by an agent, or the pencil on a preset to make a copy. Saved scenes are shared by the dashboard, CLI, MCP and HTTP API.

## Start here

Download the archive for your computer from [Releases](https://github.com/Knuckles92/DLight/releases/latest), extract it and run the executable. The simulator is a safe first stop. It uses two sample lights, a separate database by default and no device or MQTT traffic.

| Target | Simulator command |
| --- | --- |
| Windows x64 | `.\dlight-windows-amd64.exe -demo` |
| Apple Silicon Mac | `./dlight-darwin-arm64 -demo` |
| Intel Mac | `./dlight-darwin-amd64 -demo` |
| Linux x64 | `./dlight-linux-amd64 -demo` |
| Linux ARM64 | `./dlight-linux-arm64 -demo` |

Open [127.0.0.1:8738](http://127.0.0.1:8738). On macOS and Linux, if needed run `chmod +x ./dlight-*` in the extracted directory. These builds are unsigned.

To use real lights, stop the simulator with Ctrl+C, enable **LAN Control** in Govee Home, then run the same executable without `-demo`. Keep it running. On first launch, guided setup walks through discovering Govee LAN lights, registering WLED controllers on private IPv4 addresses, blinking a light to identify it and organizing rooms; you can reopen it anytime from Settings. If using Windows, the included launchers open the browser and start the server. Closing the browser leaves animations and schedules running. Stop the server with Ctrl+C so it can release active streams.

Discovery sends multicast to 239.255.255.250 on UDP 4001. DLight binds UDP 4002 for discovery and replies, then sends unicast controls to UDP 4003. Keep the server and lights on the same LAN. Close other LAN controllers on that machine if the reply port is busy. A Windows installation can import names from the local Govee Desktop device cache. Otherwise rename a light from its **…** menu.

## What you can do

- Use guided setup to discover Govee LAN lights, add WLED controllers by private IPv4 address, blink a light to identify it physically and assign names and rooms.
- Adjust power, brightness, RGB or white temperature. Control one device, a room, a saved group or all lights. The group preview follows the first member.
- Paint 12 positions on an H1630, then press **Apply**. The layout approximates four heights with three positions each. Reassign positions in device settings.
- Choose a scene beside the lamp, filter by mood or search by name. Capture your own settings or create an animation. Combine up to four layers of moving gradients, orbit, pulse, fire and looping keyframes. The server streams at a target of 10 frames per second.
- Schedule actions by weekday and server time. A schedule stores its targets and settings when saved. It fires at the minute boundary while the server is running. If a light is offline, DLight keeps trying for 30 minutes unless something else changes that light first. Weekly runs missed while the server is down are skipped.
- Schedule around sunrise or sunset after saving a location in Settings, run something once with a countdown or date, or use the **Wake-up light** action to brighten slowly from dim and warm.
- Fade any change over up to an hour. A new command replaces a running fade. Firmware scenes and Stop act at once. The Fade menu starts on **Automatic**, which uses the soft start saved with each scene and makes other changes instantly. Any other choice, including **Instant**, applies to everything.
- **Wind down** and **Slow sunset** play once over 30 and 20 minutes, then hold a dim ending until you change the light. **Storm** includes brief lightning flashes.
- Press **Undo** to put back the lights affected by the last change, up to 20 steps.
- Install the dashboard on a phone or computer from Settings or the browser menu. This needs localhost or HTTPS.
- Use **Live sync** with a shared screen or microphone on the browser device. Only sampled colors are sent to the server. Keep the sync page open. You can switch to another tab. The server releases the lights when the page closes, and a different command to those lights ends the sync. Use localhost or HTTPS for browser capture.
- Connect Home Assistant via MQTT or bring your own integration through the [local API](docs/API.md).

### Natural scene trial

The [Natural scene pack](examples/natural-scenes.json) contains six original 12-zone animations for Wave, Fire, Cherry blossoms, Forest, Waterfall and Rainforest. These are local approximations. They use DLight’s regular animation engine and keep the selected brightness. The controller must stay running. No API key is required.

The six presets are listed with the **Nature & Sky** scenes and in `GET /api/presets`. No import is needed. To keep editable copies in Saved, send individual objects from the array to `POST /api/create`. Saving a scene does not start playback.

Two optional methods for testing the manufacturer’s scenes are disabled by default.

**Govee scene bridge.** Use `-only DEVICE_ID -scene-key-file PATH` with an H1630 and a private file containing one [Govee API key](https://developer.govee.com/reference/apply-you-govee-api-key). The controller queries the [dynamic scene API](https://developer.govee.com/reference/get-light-scene) on startup and shows recognized scenes under the **Govee** scene filter. If Govee cannot be reached, local control still starts and the scenes retry when selected. Selecting one sends its IDs and the selected device ID and model to Govee. Other controls remain local. Keep the key outside Git and accessible only to the service account. The bridge does not need Govee Desktop. For one-shot use without opening any server ports, add `-scene-action list` to list supported modes or `-scene-action natural_wave` to play Wave. The bridge requires an account that supports the device. Its live behavior needs confirmation on your setup.

**Experimental LAN test.** On the test H1630, these commands produced a steady red light instead of the expected Wave and Fire animations. For protocol testing only, download the model catalog once, then pass the local JSON file at startup.

```sh
curl --fail --header 'AppVersion: 7.1.0' 'https://app2.govee.com/appsku/v1/light-effect-libraries?sku=H1630' -o H1630.json
./dlight -natural H1630.json
```

The download sends the model number to Govee. Use a trusted, unmodified catalog. The controller reads it at startup and uses local UDP for playback. Keep the file outside source control. Reuse it after restarting if you have saved scenes or schedules referencing these modes. Other models and the existing built-in presets are unchanged. A successful send does not confirm the lamp rendered the scene.

### Hardware support

**Have a different light?** Open **Issues → New issue → Light report** with the brand, exact model and what happened. Even a light that never appeared is useful. No coding required. The [hardware guide](docs/Hardware.md) lists models awaiting tests, how to check one light and how to contribute support.

| Hardware | Controls |
| --- | --- |
| Govee H1630 | Power, brightness, RGB, 1000–10000 K, 12-position streaming, animations and five firmware scene commands |
| Other Govee LAN models | Basic controls where supported, 2000–9000 K for white. Model compatibility varies. |
| WLED | Private IPv4 registration (in setup or via `-wled`), power, brightness, first-segment solid RGB |

The H1630 hardware experiments confirmed both temperature endpoints, Rainbow and a visible response to all 12 streaming slots. A slot can control multiple diodes. The other firmware scene codes are experimental. The lamp reports its underlying color during some effects. Previews are estimates and native scenes have no reliable readback. Use **Stop** to end an effect. A crash or abrupt shutdown may leave the last color visible. DLight stores names, layouts, scenes, groups and schedules. After a restart it resumes a running animation if the lamp is still on and shows the same underlying color. It does not resume live sync or finish an interrupted fade.

## Run on a home server

DLight listens on loopback by default. For access from other computers, set `DLIGHT_PASSWORD` to a private value of at least 12 characters, then pass `-listen 0.0.0.0:8738`. The HTTP Basic username is `dlight`. Visit the server's LAN address on port 8738. Use HTTPS through a reverse proxy for credential protection and browser capture. Preserve the original Host and WebSocket upgrade headers. Plain HTTP does not encrypt traffic. Keep the server private and do not expose it directly to the Internet.

Use `-db PATH` to choose a writable SQLite file. The default is `DLight/lights.db` under the OS user configuration directory, or `demo.db` in simulation. Back up the database while the server is stopped. Entries that the current version or options cannot use are skipped with a log message and kept in the file. Versions before this one refuse to start on such entries, including a saved location, timers and sun schedules, so keep a backup before upgrading if you may roll back. The server uses the host time zone.

### Private HTTPS with Tailscale Serve

On a trusted, single-user host, keep DLight bound to loopback. Set `DLIGHT_TAILSCALE_LOGIN` to the exact permitted Tailscale login and leave `DLIGHT_PASSWORD` unset. Start DLight, then run `tailscale serve --bg --https=8738 http://127.0.0.1:8738`. Open the HTTPS address printed by Serve. Use the same origin for the API and WebSocket.

This mode requires the [identity header supplied by Tailscale Serve](https://tailscale.com/docs/features/tailscale-serve). Other local processes on the host can supply headers too, so use it only where all local users and processes are trusted. Do not put a generic forwarding proxy in front of this mode. Remove just this route with `tailscale serve --https=8738 off`.

### Linux Docker Compose

Set `DLIGHT_PASSWORD` and optionally `TZ` in the shell or a local, untracked `.env` file. The default container time zone is UTC. Then use `docker compose up -d --build`. The supplied configuration uses Linux host networking for multicast, a persistent volume and a restart policy. Native binaries are the simpler option on Windows and macOS.

## Build from source

Use a currently supported Go toolchain (minimum 1.25), Node.js 24 and npm. Build the UI first because Go embeds its output.

```sh
npm --prefix ui ci
npm --prefix ui run build
go test ./...
go vet ./...
go build -trimpath -o dlight .
./dlight -demo
```

On Windows use `go build -trimpath -o dlight.exe .` and `.\dlight.exe -demo`. For hot reload, keep the simulator on 8738 and run `npm --prefix ui run dev`. Rebuild the UI and Go executable for deployment. The server uses pure Go SQLite and supports cross-compiling with `CGO_ENABLED=0`, `GOOS` and `GOARCH`.

## Protocol references

DLight is an independent project. Govee and WLED are owned by their respective creators. The streaming and native scene transports are experimental and may change with firmware.

- [Govee LAN guide](https://app-h5.govee.com/user-manual/wlan-guide)
- [Model-specific scene protocol](https://github.com/Galorhallen/govee-local-api/issues/370) and [govee2mqtt packet format](https://github.com/wez/govee2mqtt/blob/main/src/ble.rs)
- [Community LAN streaming notes](https://github.com/damient/govee-toolkit/blob/main/docs/protocol/lan.md)
- [Govee Local API packet definitions](https://github.com/Galorhallen/govee-local-api/blob/develop/src/govee_local_api/message.py) and [firmware scene data](https://github.com/Galorhallen/govee-local-api/blob/develop/src/govee_local_api/data/model_scenes.json)
- [WLED JSON API](https://kno.wled.ge/interfaces/json-api/) and [Home Assistant MQTT lights](https://www.home-assistant.io/integrations/light.mqtt/)

DLight is released under the [MIT license](LICENSE). Bundled libraries and fonts retain their own [notices](NOTICE.txt).
