# Contributing to DLight

Start with the simulator. Run the build and test commands in the README before opening a pull request. Include screenshots from the simulator for visible changes, plus the operating systems and hardware you tested. Keep camera frames, personal device IDs, IP addresses, account details and local databases out of commits and issues.

For new hardware, document the model, firmware, transport and the commands you verified. Separate status replies from visible behavior. Gate experimental commands by model. Include a packet or mock transport test that uses fictional device information. Never send a test command to every discovered device.

New files are ignored by default. Review the file for private information, then add its exact path to the appropriate section of `.gitignore`. Use `git status --short` and `git diff --cached` to check the proposed commit.

## Project map

- `main.go` embeds the UI, handles authentication, serves HTTP and WebSockets, and starts the server.
- `controller.go` holds device state and the SQLite library. The hub mutex protects snapshots. Each lamp serializes its own network operations.
- `command.go` applies commands to lights and records undo steps. `fade.go` runs transitions. `resume.go` restores effects after a restart.
- `schedule.go` handles weekly, sun and one-off schedules, and retries for offline lights. `live.go` serves live sync.
- `engine.go` blends layers, validates palettes and encodes lighting frames.
- `govee.go` discovers devices, verifies changes and drives the stream clock.
- `integrations.go` adapts WLED and MQTT.
- `ui/src` holds the React interface and browser capture code.

Format Go with `gofmt`. Frontend files use Prettier. A contribution is distributed under the project's MIT license.
