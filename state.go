// ┌──────────────────────────────────────────────────────────────────────┐
// │  state.go — Reactive State Management                              │
// │                                                                    │
// │  ImmyGo provides State[T], a generic thread-safe reactive value.  │
// │  When you call state.Set(v), the UI automatically re-renders on   │
// │  the next frame. Use state.Get() in your build function to read.  │
// │                                                                    │
// │  Key rules:                                                        │
// │  • State is goroutine-safe (uses sync.RWMutex internally).        │
// │  • Calling Set() bumps an internal version counter that ImmyGo    │
// │    uses to detect changes.                                         │
// │  • Update(fn) applies a transformation atomically.                │
// │                                                                    │
// │  For stateful Gio widgets (SideNav, Toggle, Clickable, Editor),   │
// │  you MUST store the widget in a package-level var so it persists  │
// │  across frames. Creating a new widget every frame destroys the    │
// │  click/press state and breaks interactivity.                       │
// └──────────────────────────────────────────────────────────────────────┘
package main

import (
	"gioui.org/layout"
	giowidget "gioui.org/widget"
	"strings"

	"github.com/amken3d/Pingo/pindata"
	"github.com/amken3d/immygo/ai"
	"github.com/amken3d/immygo/ui"
)

// ─── Reactive State Variables ─────────────────────────────────────────
//
// ui.NewState[T](initial) creates a reactive value of any type.
// Read with .Get(), write with .Set(v) or .Update(fn).

var (
	// boardChoice is the index into boardList of the selected board.
	// Changing this causes the entire UI to re-render with the
	// correct board specifications.
	boardChoice = ui.NewState(0)

	// activeFilter holds the current peripheral category filter
	// on the Selector page ("All", "SPI", "I2C", etc.).
	activeFilter = ui.NewState("All")

	// selections tracks which GPIO pins the user has selected
	// and what function they chose for each one.
	selections = ui.NewState(map[int]pindata.Function{})

	// customNames stores user-defined descriptive names for selected pins.
	customNames = ui.NewState(map[int]string{})

	// exportStatus holds a message shown after an export operation.
	exportStatus = ui.NewState("")

	// aiApplyStatus holds the result message from applying AI suggestions.
	aiApplyStatus = ui.NewState("")

	// selectedPeriphFunc holds the peripheral function being assigned
	// (e.g., "SPI0 RX"). Empty string means no function is active.
	selectedPeriphFunc = ui.NewState("")

	// pinHint explains why a pin click did not assign anything
	// (e.g. the pin needs a specific function chosen first).
	pinHint = ui.NewState("")

	// rightTab is the selected tab in the Pinout page's right panel
	// (0 = Assignments, 1 = AI Assistant).
	rightTab = ui.NewState(0)

	// AI settings state.
	aiProviderChoice = ui.NewState("auto")
	aiTemperature    = ui.NewState(float32(0.7))

	// aiStatus holds a human-readable status string for the AI engine.
	// Values: "loading", "ready: <provider>", "error: <message>"
	aiStatus = ui.NewState("loading")
)

// themeDropdown picks one of appThemes (tokens.go). Like every
// stateful widget it lives at package level.
var themeDropdown = ui.Dropdown(themeNames()...).
	SetSelected(0).
	DDWidth(180).
	OnSelect(func(i int, _ string) {
		themeRefVal.Set(appThemes[i].Build())
	})

// ─── Theme Reference ──────────────────────────────────────────────────
//
// ui.NewThemeRef(initial) creates a *ThemeRefValue that can be passed
// to ui.WithThemeRef(). Calling themeRefVal.Set(newTheme) swaps the
// theme at runtime — all widgets re-render with new colors instantly.

var themeRefVal = ui.NewThemeRef(workbenchDark())

// ─── Page routing ────────────────────────────────────────────────────
//
// currentPage is a plain int: it only changes in tap handlers, which run
// on the UI goroutine and are followed by a redraw anyway.

var currentPage int

// ─── AI Engine ────────────────────────────────────────────────────────
//
// ImmyGo's ai package supports multiple providers:
//   - Yzma  (local in-process LLM via GGUF models — most private)
//   - Ollama (local server, e.g. qwen2.5-coder)
//   - Anthropic Claude (cloud API via ANTHROPIC_API_KEY)
//   - MCP server (external tool integration)
//
// The engine auto-detects available providers at startup.
// ai.NewAssistant wraps an Engine with conversation history management.
// ai.NewChatPanel provides a ready-made chat UI widget.

var (
	engine    *ai.Engine
	assistant *ai.Assistant
	chatPanel *ai.ChatPanel
)

// pingoSystemPrompt builds the assistant's instructions. ImmyGo fixes the
// system prompt when the engine is created, so it carries the rules for
// every chip family; askAI tells the model which board is selected.
func pingoSystemPrompt() string {
	var rules []string
	for _, f := range pindata.AllFamilies() {
		rules = append(rules, f.Info().AIRules)
	}
	return `You are Pingo, an expert assistant for microcontroller hardware design.
You help users choose the right GPIO pins for Raspberry Pi Pico / RP2040 / RP2350,
PJRC Teensy and Espressif ESP32 boards. Each question starts with the selected board.
Keep answers concise and practical, and use the pin naming of the selected board.

` + strings.Join(rules, "\n\n") + `

IMPORTANT: When suggesting specific pin assignments, always include a structured
summary block at the end using this exact format (one per line), with the GPIO
number written the way the selected board names it:
PIN: GP0 -> SPI0 RX        (Raspberry Pi)
PIN: GPIO18 -> SPI3 SCK    (ESP32)
PIN: pin 11 -> SPI MOSI    (Teensy)
Use function names exactly as the app lists them (e.g. "UART1 TX", "I2C0 SDA", "LEDC CH0").
This allows the app to auto-apply your suggestions.`
}

func initAI() {
	cfg := ai.DefaultConfig()
	cfg.SystemPrompt = pingoSystemPrompt()

	// Apply saved settings to the initial AI config.
	cfg.Temperature = aiTemperature.Get()
	provider := aiProviderChoice.Get()
	if provider != "auto" {
		cfg.ProviderConfig.Provider = provider
	}

	engine = ai.NewEngine(cfg)
	assistant = ai.NewAssistant("Pingo", engine)
	chatPanel = ai.NewChatPanel(assistant)

	aiStatus.Set("loading")
	assistant.LoadAsync(func(err error) {
		if err != nil {
			aiStatus.Set("error: " + err.Error())
		} else {
			aiStatus.Set("ready: " + engine.ProviderName())
		}
	})
}

// ─── Per-Pin Name Editors ────────────────────────────────────────────
// Persistent Gio editors for inline custom name editing on My Pins page.
// One per possible GPIO (max 50 covers all board variants).

var pinNameEditors [50]giowidget.Editor

func init() {
	for i := range pinNameEditors {
		pinNameEditors[i].SingleLine = true
	}
}

// ─── Persistent Scroll Lists ─────────────────────────────────────────
// Must persist across frames so scroll position is retained.

var myPinsScrollList = func() *giowidget.List {
	l := &giowidget.List{}
	l.Axis = layout.Vertical
	return l
}()

var assignedPinsScrollList = func() *giowidget.List {
	l := &giowidget.List{}
	l.Axis = layout.Vertical
	return l
}()

var leftPanelScroll = func() *giowidget.List {
	l := &giowidget.List{}
	l.Axis = layout.Vertical
	return l
}()

var canvasScroll = func() *giowidget.List {
	l := &giowidget.List{}
	l.Axis = layout.Vertical
	return l
}()

var settingsScrollList = func() *giowidget.List {
	l := &giowidget.List{}
	l.Axis = layout.Vertical
	return l
}()

// ─── Board Selector Dropdown ─────────────────────────────────────────
// Persistent dropdown widget for selecting the board/chip variant.

// SetSelected(0) shows the default board instead of the placeholder;
// DDWidth fits the longest name ("ESP32-S3 DevKitC-1").
var boardDropdown = ui.Dropdown(boardNames()...).
	Placeholder("Board / Chip").
	SetSelected(0).
	DDWidth(210).
	OnSelect(func(i int, s string) {
		switchBoard(i)
	})

// ─── Helpers ──────────────────────────────────────────────────────────

// boardList is the dropdown order; boardChoice indexes into it.
var boardList = pindata.AllBoards()

func boardNames() []string {
	names := make([]string, len(boardList))
	for i, b := range boardList {
		names[i] = b.ShortName()
	}
	return names
}

func currentSpec() pindata.BoardSpec {
	idx := boardChoice.Get()
	if idx >= 0 && idx < len(boardList) {
		return pindata.GetSpec(boardList[idx])
	}
	return pindata.GetSpec(pindata.Pico)
}

func switchBoard(idx int) {
	if boardChoice.Get() != idx {
		boardChoice.Set(idx)
		currentHoverPin = nil // belongs to the previous board
		clearAllSelections()
		activeFilter.Set("All")
		selectedPeriphFunc.Set("")
		pinHint.Set("")
	}
}

// clearAllSelections resets selections, custom names, and editor state.
func clearAllSelections() {
	selections.Set(map[int]pindata.Function{})
	customNames.Set(map[int]string{})
	for i := range pinNameEditors {
		pinNameEditors[i].SetText("")
	}
	exportStatus.Set("")
}

// removePin removes a single pin from selections and custom names.
func removePin(gpio int) {
	sel := selections.Get()
	updated := make(map[int]pindata.Function, len(sel))
	for k, v := range sel {
		if k != gpio {
			updated[k] = v
		}
	}
	selections.Set(updated)

	names := customNames.Get()
	if _, ok := names[gpio]; ok {
		updatedNames := make(map[int]string, len(names))
		for k, v := range names {
			if k != gpio {
				updatedNames[k] = v
			}
		}
		customNames.Set(updatedNames)
	}

	pinNameEditors[gpio].SetText("")
}
