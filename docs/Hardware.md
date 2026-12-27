# Help DLight support more lights

Open **Issues → New issue → Light report** for any brand. Search for your model first and add a comment if someone has already reported it. A link to a manufacturer's manual, a failed discovery attempt or a single successful brightness change can each answer a useful question. No code or camera required.

## Model evidence

This is a starting list for contributors. Each claim applies to the feature, connection and firmware tested. Editing this table has no effect on the controller.

| Brand and model | Connection | Evidence | What we know or want to check |
| --- | --- | --- | --- |
| Govee H1630 Lantern Floor Lamp | LAN, Wi-Fi firmware 1.01.14 | [Hardware tests](#h1630-test-notes) | All 12 streaming positions affected the lamp. Rainbow animated. White settings of 1000 K and 10000 K matched status replies. |
| Govee H6008 bulb | LAN | [Manufacturer listing](https://app-h5.govee.com/user-manual/wlan-guide) | Does DLight discover it and read back brightness and white temperature? |
| Govee H6061 Hexa panels | LAN | [Manufacturer listing](https://app-h5.govee.com/user-manual/wlan-guide) | Does one RGB command change the whole panel group? |
| Govee H607C Floor Lamp 2 | LAN | [Manufacturer listing](https://app-h5.govee.com/user-manual/wlan-guide) | Which parts of the lamp respond to a solid color? |
| Govee H61E0 M1 strip | LAN | [Manufacturer listing](https://app-h5.govee.com/user-manual/wlan-guide) | Does the whole strip respond to brightness and RGB? |
| WLED controllers | HTTP, manual registration | [Mock test](../transport_test.go) and [JSON API](https://kno.wled.ge/interfaces/json-api/) | DLight requests power, brightness and solid RGB on segment 0. Please report the controller and WLED version you tried. |

### H1630 test notes

On one lamp with BLE firmware 1.00.06, we changed each of 12 color entries from blue to red individually. A stationary camera detected a change for every entry. Four rows of three positions approximate the layout. The test didn't establish a physical LED count. Rainbow kept changing after a single scene request while status still showed the previous solid color. White temperature readings came from the lamp's reply, without a colorimeter.

## Check one light

1. Find the exact model including any suffix on the label or in the manufacturer's app. Note the firmware, connection, OS and DLight release or commit if known. If you only have a manual, share its public link and the feature you want. You can stop there.
2. For Govee, check for **LAN Control** in Govee Home, enable it and use the same local network. For WLED, register the controller with `-wled` and its private IPv4 address. Other brands may need a new integration.
3. Check the dashboard or run `dlight lights` against the running controller. Confirm the simulator is off. Record whether the device is missing, listed offline or online. Mention any discovery filter such as `-only` without sharing its value. A discovery report is enough.
4. Optional, if you can safely change the light, start with it on at a steady setting and note that setting. Select **one device** in the dashboard. Avoid rooms, groups and **All**. Try a modest brightness change, wait a few seconds and record both the displayed value and the visible change. If supported, try one solid color or a familiar white temperature. Restore the original setting when done.

**Example report** (fictional)

> ExampleCo L42, firmware 1.2, local Wi-Fi. DLight build abc1234 on Linux found the light online. I changed brightness from 60% to 30%. The dashboard still showed 30% after ten seconds and the light dimmed. I selected green. The dashboard showed green but the light stayed white. I didn't try effects.

Keep device and room names, IDs, serial numbers, IP and MAC addresses, accounts and keys private. Summarize results in your own words. Leave out raw CLI and API output, logs, captures and photos.

## Contribute a pull request

- **Research or observations** — Add a row above or update the existing one. Link the manufacturer's documentation or the relevant issue. Separate what the manufacturer lists, what software tests cover, what a device reported and what someone saw. Preserve failures and differing results across firmware versions. Leave untested features open.
- **Software tests** — Use fictional identifiers and only the fields needed to reproduce the behavior. [TestGenericGoveeLamp](../transport_test.go) shows how to use [withLampModel](../lamp_test.go) on loopback. The same test file shows how to mock WLED over HTTP. Run `go test -run 'TestGenericGoveeLamp|TestWLEDStateAndCommand' ./...` after the [UI build](../README.md#build-from-source).
- **New controls** — Check discovery and transport in [govee.go](../govee.go) or [integrations.go](../integrations.go). Keep the [agent capabilities](../studio.go) and [command validation](../command.go) in agreement. Test both a supported request and an unsupported one. Check the dashboard for model-specific assumptions. See [Contributing](../CONTRIBUTING.md) for the full checks.

DLight currently accepts five-character Govee model codes beginning with `H` during discovery. It offers generic controls for these lights based on that rule. A model listed by Govee or a mode returned by `dlight capabilities` still needs a physical test. Keep experimental commands scoped to the models tested. A similar product name alone cannot establish the correct zone count, order or timing.
