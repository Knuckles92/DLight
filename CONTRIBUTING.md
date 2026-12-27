# Contributing to DLight

## Report a light or contribute research

Use **Issues → New issue → Light report** for a new model, a successful test or a failure. If an issue already covers the model, add your results there. The [hardware guide](docs/Hardware.md) has a short test procedure and an example. A manufacturer link and the exact model are useful even without a device.

For a documentation-only PR, add or update a row in the [hardware table](docs/Hardware.md#model-evidence), cite the source or issue and check the links. No local build is needed. Keep camera frames, personal device IDs, IP addresses, account details and local databases out of commits and issues.

## Contribute code

Start with the simulator. Run the build and test commands in the README before opening a code pull request. Include screenshots from the simulator for visible changes, plus the operating systems and hardware you tested.

For new hardware, document the model, firmware, transport and the commands you verified. Separate status replies from visible behavior. Gate experimental commands by model. Include a packet or mock transport test that uses fictional device information. Never send a test command to every discovered device.

New files are ignored by default. Review the file for private information, then add its exact path to the appropriate section of `.gitignore`. Use `git status --short` and `git diff --cached` to check the proposed commit.

## Project map

- `main.go` embeds the UI, handles authentication, serves HTTP and WebSockets, and starts the server.
- `controller.go` holds device state and the SQLite library. The hub mutex protects snapshots. Each lamp serializes its own network operations.
- `command.go` applies commands to lights and records undo steps. `fade.go` runs transitions. `identify.go` handles blink-to-identify. `resume.go` restores effects after a restart.
- `schedule.go` handles weekly, sun and one-off schedules, and retries for offline lights. `live.go` serves live sync.
- `engine.go` blends layers, validates palettes and encodes lighting frames.
- `govee.go` discovers devices, verifies changes and drives the stream clock.
- `integrations.go` adapts WLED and MQTT.
- `cmd/mocklan` provides a local mock LAN responder for testing discovery and onboarding without physical hardware.
- `ui/src` holds the React interface, onboarding studio and browser capture code.

Format Go with `gofmt`. Frontend files use Prettier. A contribution is distributed under the project's MIT license.
