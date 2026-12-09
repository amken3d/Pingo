# Pingo

![Screenshot.png](assets/Screenshot.png)

A desktop pin selector for Raspberry Pi Pico, Teensy and ESP32 boards. Pick peripherals, assign them to pins, spot hardware gotchas, then export the result as code. Built with [ImmyGo](https://github.com/amken3d/immygo).

▶ **[Watch the 3-minute walkthrough](https://youtu.be/jreh4Rqob3M)**: planning the pins for a Pico 2 robot, from the first pin to exported TinyGo and MicroPython code.

## Supported Boards

| Family | Boards | Notes |
|---|---|---|
| Raspberry Pi | Pico, Pico W, Pico 2, Pico 2 W, bare RP2040 / RP2350A / RP2350B | Fixed function per pin; PIO; PWM slice sharing |
| PJRC Teensy | Teensy 4.0 | Arduino pin numbers; bottom pads listed under the board |
| Espressif | ESP32-DevKitC V4, ESP32-S3-DevKitC-1, ESP32-C3-DevKitM-1, ESP32-C6-DevKitC-1 | GPIO matrix, IO_MUX, strapping/input-only/flash/USB caveats |

The ESP32 pin tables were entered by hand from Espressif's DevKit user guides and datasheets (`pindata/esp32.go`). Check the official pinout before committing to hardware.

## Features

- **Interactive pinout** — Hover any pin for its functions and status; click a GPIO to assign a peripheral. Filter by category (SPI, I2C, UART, PWM, ADC, plus PIO on RP chips and DAC, Touch and CAN on ESP32).
- **Bare chip view** — RP2040 (QFN-56), RP2350A (QFN-60) and RP2350B (QFN-80) drawn with every physical pin, including power, QSPI, USB and SWD.
- **GPIO matrix aware** — On ESP32, routable peripherals show the dedicated IO_MUX pin and mark the rest "via GPIO matrix".
- **One function per pin** — Each GPIO takes one function and each function goes on one pin, so a pin can't be double-booked. Selecting a function highlights every pin that offers it, such as the other GPIO on the same RP PWM slice and channel.
- **ESP32 cautions** — Strapping, input-only, flash/PSRAM, USB/console and ADC2-vs-Wi-Fi pins are outlined on the board, explained in the inspector, and listed under Design checks on My Pins for the pins you use.
- **Custom pin names** — Name each assigned pin on My Pins; the names carry into every export.
- **Export** — C/C++ header, TinyGo, MicroPython, CSV and Arduino for every board, plus ESP-IDF for ESP32.
- **AI assistant** — Ask for pin advice via Yzma (local GGUF), Ollama or Anthropic Claude, then click **Apply AI suggestions** to assign the pins it recommends.
- **12 themes** — Dark-first Workbench theme plus Nord, Catppuccin, Solarized, Material and Fluent, light and dark.

![RP2.png](assets/RP2.png)

## Getting Started

### Download

To try it without installing anything, open **[pin-go.app/app](https://pin-go.app/app/)** in a desktop browser. Everything except the AI assistant works there.

Get the build for your system from the [latest release](https://github.com/amken3d/Pingo/releases/latest):

| System | File |
|---|---|
| Windows (Intel/AMD) | [pingo-windows-amd64.zip](https://github.com/amken3d/Pingo/releases/latest/download/pingo-windows-amd64.zip) |
| Windows (ARM) | [pingo-windows-arm64.zip](https://github.com/amken3d/Pingo/releases/latest/download/pingo-windows-arm64.zip) |
| macOS (Apple silicon and Intel) | [pingo-macos-universal.zip](https://github.com/amken3d/Pingo/releases/latest/download/pingo-macos-universal.zip) |
| Linux (x86-64) | [pingo-linux-amd64.tar.gz](https://github.com/amken3d/Pingo/releases/latest/download/pingo-linux-amd64.tar.gz) |
| Linux (ARM64, e.g. Raspberry Pi 4/5) | [pingo-linux-arm64.tar.gz](https://github.com/amken3d/Pingo/releases/latest/download/pingo-linux-arm64.tar.gz) |

The builds are not signed with a paid certificate, so the first launch asks for confirmation:

- **Windows:** if SmartScreen says "Windows protected your PC", click **More info**, then **Run anyway**.
- **macOS:** unzip, move **Pingo.app** to Applications, then right-click it and choose **Open** (on macOS 15, allow it under System Settings → Privacy & Security).
- **Linux:** needs glibc 2.35+ (Ubuntu 22.04, Debian 12, Fedora 36 or newer) and a desktop with Wayland or X11. Run `./pingo` from the unpacked folder.

`SHA256SUMS.txt` on the release page lists the checksums. Each download also carries a signed [build provenance](https://docs.github.com/en/actions/security-for-github-actions/using-artifact-attestations/using-artifact-attestations-to-establish-provenance-for-builds) record, which proves it was built by this repository's release workflow and not altered since. To check one with the [GitHub CLI](https://cli.github.com/):

```bash
gh attestation verify pingo-linux-amd64.tar.gz --repo amken3d/Pingo
```

### Build from source

Requires **Go 1.26+**. Gio also needs a C compiler and, on Linux, a few system libraries:

```bash
# Debian / Ubuntu
sudo apt install gcc pkg-config libwayland-dev libx11-dev libx11-xcb-dev \
  libxkbcommon-x11-dev libgles2-mesa-dev libegl1-mesa-dev libffi-dev \
  libxcursor-dev libvulkan-dev

# Fedora
sudo dnf install gcc pkg-config wayland-devel libX11-devel libxkbcommon-x11-devel \
  mesa-libGLES-devel mesa-libEGL-devel libXcursor-devel vulkan-headers

# Arch Linux
sudo pacman -S gcc pkg-config wayland libx11 libxkbcommon-x11 mesa libxcursor vulkan-headers
```

On macOS run `xcode-select --install`. On Windows install a C compiler such as [MSYS2](https://www.msys2.org/) with `mingw-w64-x86_64-gcc`.

```bash
go install github.com/amken3d/Pingo@latest   # install
go run .                                     # or run from a clone
go build .                                   # or build a binary
```

The browser copy is the same code compiled to WebAssembly. `scripts/build-web.sh` builds it into `site/app/`; serve `site/` with any static web server (for example `python3 -m http.server -d site`) and open `/app/`.

### AI Setup (optional)

With the provider set to **auto** (the default), Pingo tries Yzma, then Ollama (`http://localhost:11434`), then Anthropic (`ANTHROPIC_API_KEY`). Choose a provider, model and generation settings on the Settings page; they are saved to `~/.config/pingo/settings.json`. API keys are never written to disk.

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

## Development notes
This project was built with significant AI assistance (primarily Claude Code by Anthropic) for code generation, documentation, and scaffolding. ImmyGo itself is designed to be AI-first, so this is consistent with the project's own philosophy rather than something to hide.
