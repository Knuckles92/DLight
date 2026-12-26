# DLight

A self-hosted lighting controller for your home network. Run one Go executable on Windows, macOS or Linux, then open the dashboard in a browser. The UI, fonts and illustrations are embedded. No Govee account or cloud key is required.

![DLight simulator showing the controller, color picker and quick scenes](docs/controller.png)

[Mobile preview](docs/mobile.png) · [API and integrations](docs/API.md) · [Contributing](CONTRIBUTING.md) · [MIT license](LICENSE)

## Start here

Download the archive for your computer, extract it and run the executable. The simulator is a safe first stop. It uses two sample lights, a separate database by default and no device or MQTT traffic.

| Target | Simulator command |
| --- | --- |
| Windows x64 | `.\dlight-windows-amd64.exe -demo` |
| Intel Mac | `./dlight-darwin-amd64 -demo` |
| Linux x64 | `./dlight-linux-amd64 -demo` |

Open [127.0.0.1:8738](http://127.0.0.1:8738). On macOS and Linux, if needed run `chmod +x ./dlight-*-amd64` in the extracted directory. These preview builds are unsigned.

To use real lights, stop the simulator with Ctrl+C, enable **LAN Control** in Govee Home, then run the same executable without `-demo`. Keep it running. If using Windows, the included launchers open the browser and start the server. Closing the browser leaves animations and schedules running. Stop the server with Ctrl+C so it can release active streams.

Discovery sends multicast to 239.255.255.250 on UDP 4001. DLight binds UDP 4002 for discovery and replies, then sends unicast controls to UDP 4003. Keep the server and lights on the same LAN. Close other LAN controllers on that machine if the reply port is busy. A Windows installation can import names from the local Govee Desktop device cache. Otherwise rename a light from its **…** menu.

## What you can do

- Adjust power, brightness, RGB or white temperature. Control one device, a room, a saved group or all lights. The group preview follows the first member.
- Paint 12 positions on an H1630, then press **Apply**. The layout approximates four heights with three positions each. Reassign positions in device settings.
- Choose a scene, capture your own settings or create an animation. Combine up to four layers of moving gradients, orbit, pulse, fire and looping keyframes. The server streams at a target of 10 frames per second.
- Schedule actions by weekday and server time. A schedule stores its targets and settings when saved. It fires at the minute boundary while the server is running. Missed runs are skipped.
- Use **Live sync** with a shared screen or microphone on the browser device. Only sampled colors are sent to the server. Stay on the sync page. The server stops a stale live stream after about four seconds. Use localhost or HTTPS for browser capture.
- Connect Home Assistant via MQTT or bring your own integration through the [local API](docs/API.md).

### Hardware support

| Hardware | Controls |
| --- | --- |
| Govee H1630 | Power, brightness, RGB, 1000–10000 K, 12-position streaming, animations and five firmware scene commands |
| Other Govee LAN models | Basic controls where supported, 2000–9000 K for white. Model compatibility varies. |
| WLED | Optional manual IPv4 registration, power, brightness, first-segment solid RGB |

The H1630 hardware experiments confirmed both temperature endpoints, Rainbow and a visible response to all 12 streaming slots. A slot can control multiple diodes. The other firmware scene codes are experimental. The lamp reports its underlying color during some effects. Previews are estimates and native scenes have no reliable readback. Use **Stop** to end an effect. A crash or abrupt shutdown may leave the last color visible. DLight stores names, layouts, scenes, groups and schedules. It does not automatically restore active animations after restart.

## Run on a home server

DLight listens on loopback by default. For access from other computers, set `DLIGHT_PASSWORD` to a private value of at least 12 characters, then pass `-listen 0.0.0.0:8738`. The HTTP Basic username is `dlight`. Visit the server's LAN address on port 8738. Use HTTPS through a reverse proxy for credential protection and browser capture. Preserve the original Host and WebSocket upgrade headers. Plain HTTP does not encrypt traffic. Keep the server private and do not expose it directly to the Internet.

Use `-db PATH` to choose a writable SQLite file. The default is `DLight/lights.db` under the OS user configuration directory, or `demo.db` in simulation. Back up the database while the server is stopped. The server uses the host time zone.

### Private HTTPS with Tailscale Serve

On a trusted, single-user host, keep DLight bound to loopback. Set `DLIGHT_TAILSCALE_LOGIN` to the exact permitted Tailscale login and leave `DLIGHT_PASSWORD` unset. Start DLight, then run `tailscale serve --bg --https=8738 http://127.0.0.1:8738`. Open the HTTPS address printed by Serve. Use the same origin for the API and WebSocket.

This mode requires the [identity header supplied by Tailscale Serve](https://tailscale.com/docs/features/tailscale-serve). Other local processes on the host can supply headers too, so use it only where all local users and processes are trusted. Do not put a generic forwarding proxy in front of this mode. Remove just this route with `tailscale serve --https=8738 off`.

### Linux Docker Compose

Set `DLIGHT_PASSWORD` and optionally `TZ` in the shell or a local, untracked `.env` file. The default container time zone is UTC. Then use `docker compose up -d --build`. The supplied configuration uses Linux host networking for multicast, a persistent volume and a restart policy. Native binaries are the simpler option on Windows and macOS.

## Build from source

Use a currently supported Go toolchain (minimum 1.24), Node.js 24 and npm. Build the UI first because Go embeds its output.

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
- [Community LAN streaming notes](https://github.com/damient/govee-toolkit/blob/main/docs/protocol/lan.md)
- [Govee Local API packet definitions](https://github.com/Galorhallen/govee-local-api/blob/develop/src/govee_local_api/message.py) and [firmware scene data](https://github.com/Galorhallen/govee-local-api/blob/develop/src/govee_local_api/data/model_scenes.json)
- [WLED JSON API](https://kno.wled.ge/interfaces/json-api/) and [Home Assistant MQTT lights](https://www.home-assistant.io/integrations/light.mqtt/)

DLight is released under the [MIT license](LICENSE). Bundled libraries and fonts retain their own [notices](NOTICE.txt).
