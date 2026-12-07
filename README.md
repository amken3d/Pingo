# Pingo

![Screenshot.png](assets/Screenshot.png)

A microcontroller pin selector for Raspberry Pi Pico, Teensy and ESP32 boards — a desktop application built with [ImmyGo](https://github.com/amken3d/immygo) — designed to showcase the framework's capabilities while being a genuinely useful hardware development tool.

## Features

- **Multiple Chip Families** — Raspberry Pi (Pico, Pico W, Pico 2, Pico 2 W and bare RP2040/RP2350A/RP2350B), PJRC Teensy 4.0, and Espressif ESP32-DevKitC, ESP32-S3-DevKitC-1, ESP32-C3-DevKitM-1 and ESP32-C6-DevKitC-1
- **Interactive Pinout Viewer** — The Pico uses its SVG artwork; every other dev board is drawn in code from its dimensions, with labels aligned to each pin
- **GPIO Matrix Aware** — On ESP32, UART/SPI/I2C/PWM/CAN can go on almost any pin: Pingo highlights the dedicated IO_MUX pin and marks the rest "via GPIO matrix"
- **Pin Cautions** — Strapping pins, input-only pins, flash/PSRAM pins, USB and console pins, and ADC2-vs-Wi-Fi are flagged in orange, explained on hover and listed on My Pins
- **Bare Chip Support** — Dynamic QFN package rendering for RP2040 (QFN-56), RP2350A (QFN-60), and RP2350B (QFN-80) with all physical pins visible
- **Pin Hover Details** — Hover over any pin (GPIO, power, ground, or special) to see its identity, assignment status, and available functions
- **Pin Selector** — Browse and assign GPIO functions with category filtering; each board shows only the categories it has (SPI, I2C, UART, PWM, ADC, plus PIO on RP chips and DAC, Touch and CAN on ESP32)
- **Design Checks** — Flags GPIOs claimed by two peripherals, RP2040/RP2350 pins that share a PWM slice and channel, and pin cautions
- **Custom Pin Names** — Name each assigned pin on My Pins; the names carry into every export
- **Board / Chip Switching** — Dropdown selector to switch between all 12 boards and chips instantly
- **Export** — C/C++ header, TinyGo, MicroPython, CSV and Arduino for every board, plus ESP-IDF for ESP32 boards
- **AI Assistant** — Built-in chat for pin selection advice, powered by multiple LLM backends (Yzma local GGUF, Ollama, Anthropic Claude)
- **Apply AI Suggestions** — The assistant ends its answers with `PIN: GP0 -> SPI0 RX` lines in the selected board's pin naming; one click assigns every suggestion that is valid for that board
- **Workbench UI** — Dark-first, EDA-style layout: peripheral picker, dotted canvas with pill pin labels, and a pin inspector next to Assignments and AI tabs
- **12 Themes** — Pingo's Workbench Dark/Light plus ImmyGo's Nord, Catppuccin, Solarized, Material and Fluent; every colour is derived from the active theme
- **Persistent Settings** — AI provider config saved to `~/.config/pingo/settings.json`

### Bare Chip QFN View

![RP2.png](assets/RP2.png)

Select a bare chip variant (RP2040, RP2350A, RP2350B) from the dropdown to see its QFN package rendered dynamically with all physical pins — GPIO, power, ground, and special pins like QSPI, USB, and SWD. Hover over any pin for details, click GPIO pins to assign peripheral functions.

### Supported Boards

| Family | Boards | Notes |
|---|---|---|
| Raspberry Pi | Pico, Pico W, Pico 2, Pico 2 W, RP2040, RP2350A, RP2350B | Fixed function per pin; PIO; PWM slice sharing |
| PJRC Teensy | Teensy 4.0 | Arduino pin numbers; bottom pads listed under the board |
| Espressif | ESP32-DevKitC V4, ESP32-S3-DevKitC-1, ESP32-C3-DevKitM-1, ESP32-C6-DevKitC-1 | GPIO matrix, IO_MUX, strapping/input-only/flash/USB caveats |

The ESP32 pin tables were entered by hand from Espressif's DevKit user guides and datasheets (`pindata/esp32.go`). Check the official pinout before committing to hardware.

## How ImmyGo Is Used

Pingo is structured as a learning guide for [ImmyGo](https://github.com/amken3d/immygo). Each source file demonstrates specific framework concepts, and every file includes detailed header comments explaining the patterns at play.

### Declarative UI with View Trees

ImmyGo apps return a `ui.View` tree from a build function. ImmyGo diffs the tree and only repaints what changed — you never manage draw calls yourself.

```go
ui.Run("Pingo", func() ui.View {
    return ui.VStack(
        topBar(t),
        ui.Flex(1, ui.HStack(navRail(t), ui.Flex(1, pageContent())).Spacing(0)),
    ).Spacing(0)
}, ui.Size(1440, 900), ui.WithThemeRef(themeRefVal))
```

Layout primitives like `VStack`, `HStack`, `Flex`, `Spacer`, and `Expanded` compose naturally. Modifier chaining via `ui.Style(view).Background(c).Padding(n).Rounded(r)` keeps styling inline.

### Reactive State with `State[T]`

`ui.NewState[T](initial)` creates a generic, thread-safe reactive value. Reading with `.Get()` in the build function and writing with `.Set(v)` automatically triggers a re-render.

```go
var boardChoice = ui.NewState(0)

// In a button handler:
ui.Button("Pico 2").OnClick(func() { boardChoice.Set(1) })

// In the build function — reads the value, ImmyGo tracks the dependency:
spec := currentSpec() // uses boardChoice.Get() internally
```

For map state (like pin selections), always replace the entire map — ImmyGo detects changes by reference, not deep comparison.

### Persistent Widgets

Stateful Gio widgets (`Dropdown`, `TabBar`, `Clickable`, `Editor`) track press/release events across frames. If you recreate them every frame, click state is lost. Store them in package-level variables:

```go
// Correct — persists across frames:
var themeDropdown = ui.Dropdown(themeNames()...).OnSelect(func(i int, _ string) { ... })

// Wrong — would break interactivity:
// dd := ui.Dropdown(...)  // inside a build function
```

This is the single most important rule for interactive ImmyGo apps. Pingo uses this for the board and theme dropdowns, the right-panel tab bar, pin clickables, editors, sliders and scroll lists. (`Style(...).OnTap` is the exception: since ImmyGo v0.1.7 it keeps its own state per call site, so the nav rail and list rows can be built inline.)

### Bridging Gio Widgets with `ViewFunc`

When you need a lower-level Gio widget that ImmyGo doesn't wrap declaratively, `ui.ViewFunc` bridges it into the View tree:

```go
diagram := ui.ViewFunc(func(gtx layout.Context, th *theme.Theme) layout.Dimensions {
    return layoutHeaderDiagram(gtx, th, spec)
})
```

Pingo uses this for the board and chip diagrams, the chat view, and small layout helpers. The reverse direction, laying out a declarative View from Gio code, is `ui.Layout(gtx, th, view)` (ImmyGo v0.1.7); `fillHeight`, `fillWidth` and `cell` in `layout.go` use it.

### Theme Switching

`ui.NewThemeRef()` creates a reactive theme reference. Pass it to `ui.WithThemeRef()` at startup, then swap themes at runtime with `.Set()`:

```go
var themeRefVal = ui.NewThemeRef(workbenchDark())

// The theme dropdown in the top bar:
themeRefVal.Set(appThemes[i].Build())
```

All widgets re-render with the new colors instantly. Pingo's own Workbench Dark/Light themes are built in `tokens.go`; the other ten come from ImmyGo's `theme` package.

### AI Integration

ImmyGo's `ai` package provides a full LLM integration stack. Set up an engine, wrap it in an assistant, and get a ready-made chat UI:

```go
engine = ai.NewEngine(cfg)
assistant = ai.NewAssistant("Pingo", engine)
chatPanel = ai.NewChatPanel(assistant)
```

AI calls block, so run them in goroutines. `chatPanel.SendMessage()` handles the conversation display automatically.

The system prompt (`pingoSystemPrompt` in `state.go`) is built from each chip family's rules and asks the model to finish with a structured block:

```
PIN: GP0 -> SPI0 RX        (Raspberry Pi)
PIN: GPIO18 -> SPI3 SCK    (ESP32)
PIN: pin 11 -> SPI MOSI    (Teensy)
```

`ai_suggest.go` parses those lines (falling back to looser phrasing such as "GP0 for SPI0 RX"), matches each function against what the pin actually offers on the selected board, and applies the valid ones when you press **Apply AI suggestions**.

## Lessons Learned

Building Pingo surfaced several practical insights for working with ImmyGo and Gio:

1. **Widget persistence is non-negotiable.** Any widget that tracks user interaction (clicks, toggles, scroll position) *must* live in a package-level variable. Recreating a `widget.Clickable` per frame causes the widget that received mouse-down to be garbage collected before mouse-up — clicks silently fail.

2. **Immutable map updates for state.** `State[T]` detects changes by comparing the value reference. Mutating a map in place won't trigger a re-render. Always create a new map, copy entries, modify, then `.Set()` the new map.

3. **SVG rendering requires a manual pipeline.** Gio has no built-in SVG support. We embed the SVG with `//go:embed`, parse it with `oksvg`, rasterize onto an `image.NRGBA` canvas with `rasterx`, and display it as a bitmap. Rasterizing once at startup at 6x scale keeps it crisp on HiDPI.

4. **Dynamic rendering beats static assets for variable content.** The QFN chip diagrams are drawn dynamically with Gio primitives (`clip.Rect`, `paint.ColorOp`, `op.Offset`) rather than pre-made SVGs. This lets pin colors update in real-time based on selection state and hover, and scales naturally to different pin counts (56/60/80).

5. **Hover with plain variables, not reactive state.** Using `ui.NewState[*Pin]` for hover caused infinite re-render loops — every frame created a new pointer, which ImmyGo saw as a state change. The fix: a plain `var currentHoverPin *Pin` set during diagram layout and read by a `ViewFunc` in the same frame. Gio's `Clickable.Hovered()` only returns true on the frame with the pointer event, so the value persists until the next hover.

6. **`Flex` is essential for scroll regions.** A `ui.Scroll` needs to know its available height. Wrapping the scrollable body in `ui.Flex(1, ...)` gives it "all remaining space" after fixed elements like the top bar, which enables proper scrolling.

7. **Separate domain logic from UI.** The `pindata/` package has zero UI imports. Board specs, pin definitions, and conflict detection are pure Go — testable and reusable independently of ImmyGo. Peripheral function mapping (SPI, I2C, UART, PWM, ADC) is computed algorithmically from GPIO numbers, matching the RP2040/RP2350 datasheets.

8. **AI calls must be async.** `assistant.Chat()` and `LoadAsync()` block the calling goroutine. Running them on the main thread freezes the UI. Always wrap in `go func() { ... }()`.

9. **Page routing is just a switch.** No router library needed. A package-level `currentPage int` and a `switch` statement in the build function is simple and effective. Each nav-rail item's `OnTap` updates the index.

10. **Settings persistence needs care with secrets.** Non-secret config (provider, model, temperature) is saved to `~/.config/pingo/settings.json`. API keys are *never* written to disk — they're held in memory for the session or read from environment variables.

11. **Reserve fixed space for dynamic content.** The pin inspector has a minimum height, so the tabs below it don't jump when hovering between pins with different amounts of information.

12. **Redraw on demand (ImmyGo v0.1.7+).** ImmyGo only draws a frame for input, `State` changes, `ui.Post` or an invalidate. Anything a goroutine changes in a plain variable needs `ui.Post`; a view that reads a value set later in the same frame (the hover panel) must request one more frame with `gtx.Execute(op.InvalidateCmd{})`.

13. **Model the hardware, not one board.** Supporting a second family forced a `pindata.Family` layer (GPIO naming, AI rules), a `Layout` + millimetre dimensions per board instead of constants measured from one SVG, and a `Routed` flag for functions that reach a pin through a GPIO matrix. Adding a board is now a pin table, not UI code.

14. **Design tokens, not colour literals.** `tokens.go` derives every colour (pin states, category accents, canvas) from the active `theme.Theme`, choosing brighter or deeper variants for dark and light backgrounds. That is what makes all 12 themes work without per-theme code.

15. **Know the layout defaults.** ImmyGo stacks add 8dp between children (use `.Spacing(0)` for panels that should touch), `Style(v).Width()` caps width rather than fixing it, and buttons draw at content size. `layout.go` has small `ViewFunc` helpers for exact widths and full-height panels.

## Getting Started

### Prerequisites

**Go 1.26+** is required (ImmyGo v0.1.7 needs it). Gio also needs platform libraries for window management, input, and GPU drawing.

#### Debian / Ubuntu

```bash
sudo apt install gcc pkg-config libwayland-dev libx11-dev libx11-xcb-dev \
  libxkbcommon-x11-dev libgles2-mesa-dev libegl1-mesa-dev libffi-dev \
  libxcursor-dev libvulkan-dev
```

#### Fedora

```bash
sudo dnf install gcc pkg-config wayland-devel libX11-devel libxkbcommon-x11-devel \
  mesa-libGLES-devel mesa-libEGL-devel libXcursor-devel vulkan-headers
```

#### Arch Linux

```bash
sudo pacman -S gcc pkg-config wayland libx11 libxkbcommon-x11 mesa libxcursor vulkan-headers
```

#### macOS

Xcode command line tools are required. No additional libraries are needed — Gio uses Metal natively.

```bash
xcode-select --install
```

#### Windows

A C compiler is required (e.g. [MSYS2](https://www.msys2.org/) with `mingw-w64-x86_64-gcc`). No additional libraries are needed — Gio uses Direct3D natively.

### Install

```bash
go install github.com/amken3d/Pingo@latest
```

### Run from source

```bash
go run .
```

### Build

```bash
go build .
```

### AI Setup (optional)

With the provider set to **auto** (the default), the assistant tries Yzma, then Ollama, then Anthropic:

- **Yzma** — Local GGUF model inference (no external service needed)
- **Ollama** — Have Ollama running locally (default `http://localhost:11434`)
- **Anthropic Claude** — Set the `ANTHROPIC_API_KEY` environment variable, or paste a key on the Settings page (kept in memory for the session only)

Pick a provider, model, Ollama host, temperature and token limit on the Settings page. Everything except the API key is saved to `~/.config/pingo/settings.json`.

## Project Structure

```
main.go              App entry point, ui.Run, theme, window options
state.go             Reactive state, AI engine, persistent widgets, board switching
tokens.go            Workbench themes, theme picker list, semantic colour tokens
layout.go            App shell: top bar, nav rail, page routing, layout helpers
page_pinout.go       Pinout workbench: peripheral picker, inspector, Assignments/AI tabs
ai_suggest.go        Parse "PIN: ..." lines from AI replies and apply them to the selection
pin_style.go         How a pin label looks in each state (one source for both diagrams)
board_render.go      Dotted canvas + any two-header dev board drawn from its dimensions
chip_render.go       Bare-chip QFN diagram
chat_view.go         Chat panel with selectable text
export.go            C, TinyGo, MicroPython, CSV, Arduino and ESP-IDF exports
page_mypins.go       Review, name, design checks and export
page_settings.go     AI provider & generation settings
svg.go               Embedding & rasterizing SVG assets
config.go            Settings persistence
pindata/
  pindata.go         Board registry, pin/board types, Pico header, conflict detection
  family.go          Chip families (GPIO naming, AI rules), header layouts, categories
  rp_chips.go        Full QFN pinouts for RP2040, RP2350A, RP2350B with algorithmic peripheral mapping
  teensy40.go        Teensy 4.0 pinout
  esp32.go           ESP32 / -S3 / -C3 / -C6 DevKits: GPIO matrix, IO_MUX, ADC/touch/DAC, caveats
assets/
  pico.svg           Pico/Pico 2 board SVG (from tinygo-org/playground)
  qfn56/60/80.svg    QFN package reference SVGs
  Screenshot.png     README screenshots
  RP2.png
cmd/
  imgtest/           Standalone check of the SVG rasterizing pipeline (oksvg + rasterx in a Gio window)
Amken_AI-Policy.md   Amken's AI usage policy
```

## License

See [LICENSE](LICENSE) for details.

## Development Notes
This project was built with significant AI assistance (primarily Claude by Anthropic) for code generation, documentation, and scaffolding. Architecture, design decisions, hardware domain knowledge, and review are my own. I’m a solo founder shipping across embedded hardware, firmware, and desktop software — AI-assisted development is core to how I work at that breadth. See [Amken_AI-Policy.md](Amken_AI-Policy.md) for the full policy.
