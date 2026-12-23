---
name: hotwatermat-ble
description: Control a BLE hot water mat (온수매트, BLE name KDO_HotWaterMat, model EQM555) from the terminal with the hotwatermat-ble CLI — read its status (current and target temperature per side, mode, water level, error such as low water), set the left/right target temperature (28.0-45.0°C, 0.5°C steps), and power it on or off, with no vendor app, Wi-Fi or cloud. Use when the user asks to turn the mat (매트, 온수매트) on or off, warm it up or cool it down, check how warm it is or whether the water is low, or to script or schedule the mat; also when working with the Go packages in github.com/minjun0219/hotwatermat-ble.
license: MIT
compatibility: macOS (amd64, arm64; CoreBluetooth) or Linux (amd64, arm64 release binaries; BlueZ over D-Bus) with a Bluetooth LE adapter in range of the mat. Windows only through WSL. Building from source needs Go 1.22+ (with cgo on macOS).
---

# hotwatermat-ble

`hotwatermat-ble` talks to the mat directly over Bluetooth LE: connect → authenticate with the
device key (DeviceGid) → read status or send one command → disconnect. Every CLI call is one short
connection. Repository: https://github.com/minjun0219/hotwatermat-ble · protocol:
https://github.com/minjun0219/hotwatermat-ble/blob/main/PROTOCOL.md

## Before the first command

1. Check the binary: `hotwatermat-ble version`. If it is missing, install it:

   ```sh
   curl -fsSL https://raw.githubusercontent.com/minjun0219/hotwatermat-ble/main/install.sh | bash
   ```

   It installs into `~/.local/bin` (override with `INSTALL_DIR`). Release binaries exist for macOS
   amd64/arm64 and Linux amd64/arm64; elsewhere build from source:
   `go build -o hotwatermat-ble ./cmd/hotwatermat-ble/`.

2. Check that the device is configured. The CLI needs a BLE address and a DeviceGid (a 12-character
   hex authentication key). It resolves each in this order: flag (`--address`, `--device-gid`) →
   environment (`HOTWATERMAT_ADDRESS`, `HOTWATERMAT_DEVICE_GID`) → the config file saved by `setup`
   (`<user config dir>/hotwatermat-ble/device.json`) → for the address only, a 5-second scan that
   picks the mat if exactly one is found.

3. If there is no DeviceGid anywhere, the error says
   `no device GID specified. Run 'hotwatermat-ble setup' ...`. `setup` is interactive (it reads
   choices from stdin and may need the mat in pairing mode), so **ask the user to run
   `hotwatermat-ble setup` in their own terminal** rather than driving it yourself.

## Commands

| Goal | Command |
|---|---|
| Show status | `hotwatermat-ble status` |
| Set both sides | `hotwatermat-ble temp --left 35 --right 35` |
| Set one side (the other keeps its target) | `hotwatermat-ble temp --left 33.5` / `hotwatermat-ble temp --right 40` |
| Put one side in standby (the other keeps running) | `hotwatermat-ble standby --left` / `hotwatermat-ble standby --right` |
| Power on (the mat restores its previous targets) | `hotwatermat-ble on` |
| Power off | `hotwatermat-ble off` |
| Find mats nearby (no key needed) | `hotwatermat-ble scan` |
| Version | `hotwatermat-ble version` |

- Add `--verify` to `temp`, `standby`, `on` and `off` to read the status again after the command and
  print it. For `temp` it also checks that each side you set now has that target and is not in
  standby, and for `standby` that the side is now in standby; if not, it fails with `not_applied`
  (the mat can ignore a command).
  Prefer it: the command lines only say the packet was sent (`Power ON sent.`,
  `Temperature set: left=35.0°C right=35.0°C`, `Standby set: right`), not that the mat accepted it.
- Temperatures outside 28.0-45.0 or not in 0.5°C steps (`33.3`) are rejected before connecting,
  so round the user's request to the nearest 0.5.
- `--debug` prints the BLE exchange; use it only when diagnosing a failure.

## Reading the status

A powered-off mat prints one line:

```
Power: OFF
```

A running mat prints:

```
Mode:    HEAT
Side:    both
Water:   OK
Left:    31.5°C → 35.0°C
Right:   30.0°C → 35.0°C
```

- `Left` / `Right` are `current → target`. A side in standby (switched on in the app but not
  running) prints only its current temperature, e.g. `Right:   25.0°C (standby)`.
- `standby --left` / `standby --right` puts that side in standby; the other side keeps running.
  Both sides cannot be in standby at once: if the other side already is, it fails with
  `invalid_argument` (use `off` to stop both). It also fails with `invalid_argument` when the mat
  is off.
- `temp` on a side in standby wakes it and sets the requested value. A standby side you did not
  specify stays in standby. Use `--verify` to confirm.
- `Mode` is one of `HEAT`, `TIMER_OFF`, `SLEEP`, `ERROR`, `POWER`, `FASTHEAT`, `IONCARE`.
- While the mat shows an error, `status` prints only `Mode:    ERROR` and a line such as
  `Error:   Er02 (water_low)` (no temperatures: those bytes are not laid out as usual then). Er02 means
  the water is low: tell the user to refill. Only Er02 has been seen on a real mat; other errors print
  the raw code (`Error:   0x0B`). `temp` and `standby` send nothing and fail with `mat_error`.
- `Water` is `LOW` (tell the user to refill), `OK` or `FULL`.
- Progress lines (`Using cached address: ...`, `Found device: ...`) and `--debug` output go to
  stderr; parse stdout only.
- On failure the exit code is non-zero and stderr has an `Error: ...` line.

## JSON output (`--json`)

When a program reads the result, add `--json` to `scan`, `status`, `temp`, `standby`, `on` or `off`. Stdout
then holds exactly one JSON object; progress lines still go to stderr.

| Command | Stdout |
|---|---|
| `status --json` (mat off) | `{"power":"off"}` |
| `status --json` (mat showing an error) | `{"power":"on","mode":"ERROR","error":{"code":2,"name":"water_low"}}` (`name` only for known codes) |
| `status --json` (mat on) | `{"power":"on","mode":"HEAT","side":"both","water":"OK","left":{"current":31.5,"target":35},"right":{"current":30,"target":35}}` |
| `temp --left 35 --right 35 --json` | `{"sent":"temp","left":35,"right":35}` |
| `standby --right --json` | `{"sent":"standby","side":"right"}` |
| `on --json` / `off --json` | `{"sent":"on"}` / `{"sent":"off"}` |
| `scan --json` | `{"devices":[{"address":"…","name":"KDO_HotWaterMat","rssi":-58}]}` (`[]` if none) |

`on` and `off` check the mat's status and send the command up to 3 times until it takes effect. They do not
fail if it never does, so read `status.power` with `--verify`.

A side in standby gets `"standby":true`; its `target` is the last set value the mat still keeps,
not a running target. With `--verify`, `temp`/`standby`/`on`/`off` add a `status` object shaped like `status --json`. On failure the
exit code is 1 and stdout is `{"code":"…","error":"…"}`, where `code` is one of:

| `code` | Meaning | What to do |
|---|---|---|
| `device_not_found` | The mat is not advertising: the vendor app is connected, it is out of range, or it went quiet | Retry after a pause |
| `error` | Another BLE failure (connection dropped, write failed, no status) | Retry once |
| `verify_failed` | The command was sent, but the status could not be read back | Run `status`; do not resend blindly |
| `not_applied` | `temp --verify` / `standby --verify`: the command was sent, but the mat did not take it (the side is in standby or not, or the target differs) | Do not resend; ask the user to check the side in the app |
| `bluetooth_unavailable` | Bluetooth is off or permission is denied | Ask the user |
| `auth_failed` | The DeviceGid does not match this mat | Ask the user to re-run `setup` |
| `not_configured` | No DeviceGid, or several mats and no `--address` | Ask the user |
| `mat_error` | `temp` / `standby`: the mat is showing an error (e.g. water low), so nothing was sent | Tell the user to resolve it on the mat (e.g. refill), then retry |
| `invalid_argument` | Bad flag or value (e.g. a temperature out of range), or `standby` cannot run (mat off, other side already in standby) | Fix the call, or tell the user |

A mat that is busy with another connection looks the same as one out of range: both are
`device_not_found`.

## Rules for agents

- Change power or temperature only when the user asked for it, and set exactly the temperature they
  asked for. This is a heating appliance someone may be lying on; do not raise the temperature on
  your own initiative.
- Run commands one at a time. The mat accepts a single BLE connection, so parallel calls (or the
  vendor app being open) make the next call fail to find the device.
- Each call takes a few seconds (connect, authenticate, a 2-second pause after a command, plus 5
  seconds of scanning when no address is known). A failing connect retries for up to about 40
  seconds, so give the command a timeout of at least 60 seconds.
- The DeviceGid is the mat's authentication key. Do not print it in full, write it into files you
  commit, or paste it into issues and logs. `setup` itself only shows it masked (`A1****F6`).
- Every command that touches the mat (`scan`, `status`, `temp`, `standby`, `on`, `off`, `setup`) writes an
  audit record (an `attempt` line before, a `result` line after) to the macOS unified log under the
  subsystem `io.github.minjun0219.hotwatermat-ble`. There is no flag or variable to turn it off,
  and the records cannot be removed from the user account. Do not try to avoid or remove them.
- On macOS the address is a CoreBluetooth UUID (`12345678-ABCD-...`), not a MAC address, and it is
  different on every Mac. Do not reuse an address from another machine.

## Troubleshooting

| Symptom | Likely cause and fix |
|---|---|
| `device not found after 3 attempts` | The vendor app is still connected (force-close it), the mat is out of range, or it stopped advertising (press a button on its remote). Then retry once. |
| `multiple devices found, specify --address` | Run `hotwatermat-ble scan`, ask the user which one, pass `--address`. |
| `authentication timeout (wrong DeviceGid?)` | The key does not match this mat (the mat drops a wrong key after about 4.5 s). Ask the user to re-run `setup`. |
| `scan failed` / Bluetooth permission error on macOS | Allow Bluetooth for the terminal app: System Settings → Privacy & Security → Bluetooth. If the CLI runs under launchd (or a daemon that disclaims it), the permission belongs to `hotwatermat-ble` itself: the user allows it once (release binaries keep it across updates), and a root launchd job cannot get it. |
| macOS says the binary is from an unidentified developer | `xattr -d com.apple.quarantine "$(command -v hotwatermat-ble)"` |
| `invalid device-gid` | It must be 12 hex characters (6 bytes), e.g. `A1B2C3D4E5F6`. |

## Using the Go packages

`pkg/protocol` builds and parses the 20-byte packets and has no BLE dependency; `pkg/ble` wraps the
connection. A command must go out over the same connection that read the status, which `pkg/ble`
handles:

```go
import (
	"fmt"
	"os"
	"time"

	"github.com/minjun0219/hotwatermat-ble/pkg/ble"
	"github.com/minjun0219/hotwatermat-ble/pkg/protocol"
)

gid, err := protocol.ParseDeviceGidHex(os.Getenv("HOTWATERMAT_DEVICE_GID"))
if err != nil {
	return err
}
c := ble.NewClient(address, gid, false)
if err := c.Connect(); err != nil { // connect + handshake + wait for the auth response
	return err
}
defer c.Disconnect()

st, err := c.GetStatus(5 * time.Second)
if err != nil {
	return err
}
if !st.PoweredOff {
	fmt.Printf("left %.1f → %.1f°C\n", st.LeftCurrent, st.LeftTarget)
}
err = c.SetTemp(protocol.SideBoth, 35, 35) // or c.PowerOn() / c.PowerOff()
```

To tell failures apart, use `errors.Is` with `ble.ErrDeviceNotFound` (not advertising; retry later),
`ble.ErrAuthTimeout` (wrong DeviceGid) and `ble.ErrAdapterUnavailable` (Bluetooth off or no
permission).

If you change the protocol code, keep these invariants (they are tested in `pkg/protocol`):
packets are always 20 bytes; the checksum is `sum(bytes[1:19]) & 0xFF` at byte 19; whole degrees
encode as themselves and `x.5` encodes as `temp + 127.5` (bit 7 is not a heating flag); status
arrives on the `…0100dd` characteristic and every write goes to `…0200dd`.
