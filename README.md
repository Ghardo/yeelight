# yeelight

A simple, lightweight Go library to control Xiaomi / Yeelight smart devices directly over the local network via TCP (LAN control), without discovery overhead.

## Features

- **Direct TCP Control**: Connect directly by IP and port (`<ip>:55443`).
- **Timeouts & Errors**: Configurable connect and response timeouts; errors reported by the lamp are returned as Go errors.
- **Power Management**: Turn on, turn off, toggle, and check power state.
- **Color & Brightness**: Set hex RGB color, color temperature (1700K–6500K), and brightness (1–100) with smooth transition durations.
- **Color Flow Animations**: Multi-stage color/temperature flow sequences with repeat counts and end actions.
- **LED Matrix & Spot Matrix**: Create, manipulate, and rotate (in 90° steps) 5x5 dot matrix displays and spot lights.
- **Property Queries**: Read bulb properties such as `power`, `bright`, `rgb`, and `ct`.
- **Timers & Names**: Set sleep/off timers and custom device names.
- **Debug Logging**: Optional, off by default.

---

## Installation

```bash
# latest tagged release
go get github.com/Ghardo/yeelight

# current development version (documented here)
go get github.com/Ghardo/yeelight@main
```

This README describes the development version. The tagged release `v2.0.0` does not include everything described here, e.g. the debug logging.

---

## Quick Start

```go
package main

import (
	"fmt"
	"log"
	"time"

	"github.com/Ghardo/yeelight"
)

func main() {
	yl := yeelight.Yeelight{
		Address:         "192.168.1.100:55443",
		ConnectTimeout:  3 * time.Second,
		ResponseTimeout: 500 * time.Millisecond,
	}

	// Turn light on with a smooth transition (500 ms)
	if err := yl.SetOn(yeelight.Options{Smooth: 500}); err != nil {
		log.Fatalf("failed to turn on: %v", err)
	}

	// Set color using Hex
	if err := yl.SetHexColor("#f59542", yeelight.Options{Smooth: 300}); err != nil {
		log.Fatalf("failed to set color: %v", err)
	}

	// Set brightness (1-100)
	if err := yl.SetBright(80, yeelight.Options{Smooth: 300}); err != nil {
		log.Fatalf("failed to set brightness: %v", err)
	}

	// Check if light is currently on
	isOn, err := yl.IsOn()
	if err != nil {
		log.Fatalf("failed to check state: %v", err)
	}
	fmt.Printf("Light is on: %t\n", isOn)

	// Query multiple properties
	res, err := yl.GetProperties([]string{"rgb", "bright", "power", "ct"})
	if err != nil {
		log.Fatalf("failed to get properties: %v", err)
	}
	fmt.Printf("Properties: %+v\n", res.Result)
}
```

---

## Color Flow Animations

You can create dynamic flow animations using `StartCf` and `StopCf`.

```go
package main

import (
	"log"
	"time"

	"github.com/Ghardo/yeelight"
)

func main() {
	yl := yeelight.Yeelight{Address: "192.168.1.100:55443"}

	// Define flow stages: Red -> Green -> Blue -> 5000K Temp
	flow := []yeelight.FlowState{
		{Duration: 1000, Mode: yeelight.FlowModeColor, Value: 0xFF0000, Brightness: 100},
		{Duration: 1000, Mode: yeelight.FlowModeColor, Value: 0x00FF00, Brightness: 100},
		{Duration: 1000, Mode: yeelight.FlowModeColor, Value: 0x0000FF, Brightness: 100},
		{Duration: 1000, Mode: yeelight.FlowModeTemp, Value: 5000, Brightness: 80},
	}

	// Run until stopped (0 = infinite). To run all states twice, pass 2*len(flow).
	if err := yl.StartCf(0, yeelight.CfActionStay, flow); err != nil {
		log.Fatalf("failed to start color flow: %v", err)
	}

	time.Sleep(5 * time.Second)

	// Stop flow
	if err := yl.StopCf(); err != nil {
		log.Fatalf("failed to stop color flow: %v", err)
	}
}
```

`StartCf` expects the total number of state transitions, not the number of repetitions: with 4 states, `4` runs the flow once and `8` runs it twice. `StopCf` may return an error if no flow is running.

### Flow Modes & Actions

- **Flow Modes**:
  - `yeelight.FlowModeColor` (1): Color transition (Value = RGB integer, e.g. `0xFF0000`).
  - `yeelight.FlowModeTemp` (2): Color temperature transition (Value = 1700–6500 K).
  - `yeelight.FlowModeSleep` (7): Sleep state (stays in current state for Duration).
- **Flow Actions** (behavior after flow finishes):
  - `yeelight.CfActionRecover` (0): Revert back to the state before the flow.
  - `yeelight.CfActionStay` (1): Stay at the last state of the flow.
  - `yeelight.CfActionOff` (2): Turn the device off.

---

## LED Matrix & Spot Light

For lamps supporting dot matrices and spot lights (e.g. Yeelight Cube):

```go
package main

import (
	"log"

	"github.com/Ghardo/yeelight"
)

func main() {
	yl := yeelight.Yeelight{Address: "192.168.1.100:55443"}

	// Switch to direct matrix mode
	if err := yl.SetDirectMode(); err != nil {
		log.Fatal(err)
	}

	// Option A: Predefined 5x5 hex array
	colors1 := []string{
		"#FF0000", "#000000", "#000000", "#000000", "#FF0000",
		"#FF0000", "#FF0000", "#000000", "#FF0000", "#FF0000",
		"#FF0000", "#FF0000", "#FF0000", "#FF0000", "#FF0000",
		"#FF0000", "#FFFFFF", "#FF0000", "#FFFFFF", "#FF0000",
		"#000000", "#FF0000", "#FF0000", "#FF0000", "#000000",
	}
	matrix1 := yeelight.MakeFromHexColors(colors1)
	matrix1 = matrix1.Rotate(90.0) // Rotate matrix by 90 degrees

	// Option B: Fill matrix and modify individual pixels
	matrix2 := yeelight.MakeMatrix("#0000FF", 25)
	matrix2.SetHex(yeelight.Vector{Row: 1, Column: 2}, "#FF0000")

	// Spot light matrix
	spot := yeelight.MakeSpotMatrix("#FF9100")

	// Apply matrices
	if err := yl.SetMatrix([]yeelight.ColorMatrix{matrix1, spot}); err != nil {
		log.Fatal(err)
	}
}
```

> `Rotate` and `RotateAt` only support 25-element matrices. Use multiples of 90° around the center; other angles may panic.
>
> In direct mode a lamp may leave `update_leds` unanswered. `SetMatrix` and `SetASCII` then return a response timeout although the LEDs were updated.

---

## Connections & Timeouts

Every command opens its own TCP connection and waits for the response with the matching command id; notifications (`props`) received in between are skipped.

Exception: `set_scene` with `cf` is also confirmed by a `props` notification with `flowing: 1`, because a lamp occasionally plays the flow without ever sending the response. The returned `Response` then contains `["ok"]` as result.

| Field | Default | Description |
|---|---|---|
| `ConnectTimeout` | `3s` | Max time to establish the TCP connection. |
| `ResponseTimeout` | `500ms` | Max time to send the command and receive its response, measured after connecting. |
| `Persistent` | `false` | If `true`, the connection is not closed after a command. |

A `Yeelight` value keeps its current connection in `Conn`, so do not use the same value from multiple goroutines.

`Persistent: true` does **not** reuse the connection: the next command still opens a new one, and the library no longer closes the previous one. `Disconnect` closes only the most recent connection and panics if none was ever opened. Keep the default unless you need to access `Conn` yourself.

### Why no discovery?

Lamps are addressed by a fixed `host:port`; Yeelight's LAN discovery is deliberately not supported. Give each lamp a static DHCP lease based on its MAC address instead:

- Discovery uses UDP multicast (`239.255.255.250:1982`), which is unreliable over Wi-Fi and usually does not reach other subnets or a container in a Docker bridge network.
- An idle lamp may not answer, so lamps would randomly be missing.
- With changing IPs, every command would depend on an up-to-date lookup. With a fixed address, an unreachable lamp is really unreachable and has not just moved.

The lease takes some setup once per lamp. To find the address of a new lamp, check the lease list of your router.

### Errors

Commands return an error if

- the connection cannot be established,
- the lamp answers with an error (`<method>: lamp returned error: ...`),
- no matching response arrives in time (`response timeout after ...`),
- the lamp closes the connection without answering (`io.ErrUnexpectedEOF`),
- the response cannot be parsed.

After a response timeout the lamp may nevertheless have executed the command.

---

## Debug Logging

Off by default. When enabled, every command logs the connection setup, the sent command, every line received from the lamp and the elapsed time.

```sh
YEELIGHT_DEBUG=1 ./my-app
```

Any value that `strconv.ParseBool` accepts as true (`1`, `true`, ...) enables it; the log is written with the standard `log` package.

Or in code, with any printf-style function (set it before sending commands):

```go
yeelight.Logf = log.Printf
```

---

## API Reference

### Device Control

| Method | Parameters | Description |
|---|---|---|
| `SetOn(options Options)` | `Options{Smooth: ms}` | Turn on light with optional transition time. |
| `SetOff(options Options)` | `Options{Smooth: ms}` | Turn off light with optional transition time. |
| `Toggle()` | - | Toggle power state. |
| `IsOn()` | - | Returns `true` if light is on. |
| `SetBright(val int8, options Options)` | `val: 1..100`, `Options` | Set brightness level. |
| `GetBright()` | - | Query current brightness level. |
| `SetHexColor(hex string, options Options)` | `hex: "#RRGGBB"`, `Options` | Set RGB color from hex string. |
| `GetHexColor()` | - | Query current color as hex string without `#` (`"rrggbb"`). |
| `SetColorTemperature(val int16, options Options)` | `val: 1700..6500`, `Options` | Set color temperature in Kelvin. |
| `Sleep(minutes int8)` | `minutes` | Schedule device to turn off after minutes. |
| `SetName(name string)` | `name` | Set device name. |

### Color Flow

| Method | Parameters | Description |
|---|---|---|
| `StartCf(count int, action CfAction, flow []FlowState)` | total transitions (0=infinite), action, states | Start color flow animation. |
| `StopCf()` | - | Stop running flow animation. |

### LED Matrix

| Method | Parameters | Description |
|---|---|---|
| `SetDirectMode()` | - | Activate direct FX mode for matrix. |
| `SetMatrix(matrix []ColorMatrix)` | `[]ColorMatrix` | Update matrix LEDs. |
| `SetASCII(ascii string)` | `ascii` | Send raw base64-encoded ASCII LED data. |

### Matrix & Color Helpers

| Function | Description |
|---|---|
| `MakeMatrix(hex string, size int)` | Matrix with `size` LEDs in one color. |
| `MakeSpotMatrix(hex string)` | 5-LED matrix with only the first LED set. |
| `MakeFromHexColors(colors []string)` | Matrix from a list of hex colors. |
| `MakeColorHEX(hex string)` | Color from hex; an invalid value silently results in black. Use `Color.Hex` to get the error. |
| `MakeColorRGB(r, g, b int8)` | Color from components. Because of `int8`, only `0..127` per component works; use hex for brighter colors. |
| `ColorMatrix.SetHex` / `SetColor` / `SetRGB` / `GetColor` | Access a single LED by `Vector{Row, Column}` (5 columns). `SetRGB` has the same `int8` limit. |
| `ColorMatrix.ReplaceAllHex` / `ReplaceAllRGB` | Set all LEDs. `ReplaceAllRGB` has the same `int8` limit. |
| `ColorMatrix.Rotate(angle)` / `RotateAt(angle, center)` | Rotated copy of a 25-LED matrix. |
| `ColorMatrix.ToASCII()` / `Color.ToASCII()` | Encode for `SetASCII`. |
| `Color.ToHex()` / `Color.ToRGB()` | Convert a color. |

### Properties & Raw Commands

| Method | Parameters | Description |
|---|---|---|
| `GetProperty(name string)` | `name` | Query a single property (`"power"`, `"bright"`, etc.). |
| `GetProperties(names []string)` | `[]string` | Query multiple properties at once. |
| `SendCommand(c Command)` | `Command` | Send custom command (`Method`, `Params`); the id is generated if it is `0`. |
| `Connect()` / `Disconnect()` | - | Connect or close TCP socket. Not needed for normal use, see [Connections & Timeouts](#connections--timeouts). |
