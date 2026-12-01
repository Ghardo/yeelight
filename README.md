# yeelight

A simple, lightweight Go library to control Xiaomi / Yeelight smart devices directly over the local network via TCP (LAN control), without discovery overhead.

## Features

- **Direct TCP Control**: Connect directly by IP and port (`<ip>:55443`).
- **Connection Modes**: Supports both one-shot connections and persistent TCP connections with configurable timeouts.
- **Power Management**: Turn on, turn off, toggle, and check power state.
- **Color & Brightness**: Set hex RGB color, color temperature (1700K–6500K), and brightness (1–100) with smooth transition durations.
- **Color Flow Animations**: Multi-stage color/temperature flow sequences with repeat counts and end actions.
- **LED Matrix & Spot Matrix**: Create, manipulate, and rotate 5x5 dot matrix displays and spot lights.
- **Property Queries**: Read bulb properties such as `power`, `bright`, `rgb`, and `ct`.
- **Timers & Names**: Set sleep/off timers and custom device names.

---

## Installation

```bash
go get github.com/Ghardo/yeelight
```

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

	// Repeat 4 times (0 = loop indefinitely) and stay at the last state
	if err := yl.StartCf(4, yeelight.CfActionStay, flow); err != nil {
		log.Fatalf("failed to start color flow: %v", err)
	}

	time.Sleep(5 * time.Second)

	// Stop flow
	if err := yl.StopCf(); err != nil {
		log.Fatalf("failed to stop color flow: %v", err)
	}
}
```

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

For lamps supporting dot matrices and spot lights (e.g. Yeelight Candela, LED matrix desk lamps):

```go
package main

import (
	"log"

	"github.com/Ghardo/yeelight"
)

func main() {
	yl := yeelight.Yeelight{
		Address:    "192.168.1.100:55443",
		Persistent: true,
	}
	defer yl.Disconnect()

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

---

## Persistent Connections

By default (`Persistent: false`), the client opens and closes a TCP connection for each command. For interactive control or animations with high command frequency, set `Persistent: true`:

```go
yl := yeelight.Yeelight{
	Address:         "192.168.1.100:55443",
	Persistent:      true,
	ConnectTimeout:  3 * time.Second,
	ResponseTimeout: 500 * time.Millisecond,
}
defer yl.Disconnect()
```

---

## Debug Logging

Off by default. When enabled, every command logs the connection setup, the sent command, every line received from the lamp and the elapsed time.

```sh
YEELIGHT_DEBUG=1 ./my-app
```

Or in code, with any printf-style function (set it before sending commands):

```go
yeelight.Logf = log.Printf
```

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
| `GetHexColor()` | - | Query current color as hex string. |
| `SetColorTemperature(val int16, options Options)` | `val: 1700..6500`, `Options` | Set color temperature in Kelvin. |
| `Sleep(minutes int8)` | `minutes` | Schedule device to turn off after minutes. |
| `SetName(name string)` | `name` | Set device name. |

### Color Flow

| Method | Parameters | Description |
|---|---|---|
| `StartCf(count int, action CfAction, flow []FlowState)` | count (0=infinite), action, states | Start color flow animation. |
| `StopCf()` | - | Stop running flow animation. |

### LED Matrix

| Method | Parameters | Description |
|---|---|---|
| `SetDirectMode()` | - | Activate direct FX mode for matrix. |
| `SetMatrix(matrix []ColorMatrix)` | `[]ColorMatrix` | Update matrix LEDs. |
| `SetASCII(ascii string)` | `ascii` | Send raw base64-encoded ASCII LED data. |

### Properties & Raw Commands

| Method | Parameters | Description |
|---|---|---|
| `GetProperty(name string)` | `name` | Query a single property (`"power"`, `"bright"`, etc.). |
| `GetProperties(names []string)` | `[]string` | Query multiple properties at once. |
| `SendCommand(c Command)` | `Command` | Send custom JSON-RPC command. |
| `Connect()` / `Disconnect()` | - | Connect or close TCP socket. |
