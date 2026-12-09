// ┌──────────────────────────────────────────────────────────────────────┐
// │  Pingo — Microcontroller Pin Selector                                │
// │  A demo application showcasing the ImmyGo UI framework.              │
// │                                                                      │
// │  This project is structured as a learning guide for building         │
// │  desktop apps with ImmyGo. Each file covers a specific concept:      │
// │                                                                      │
// │  main.go          → App entry point, ui.Run, theme, window options   │
// │  state.go         → Reactive state, AI engine, persistent widgets    │
// │  tokens.go        → Workbench themes, theme list, colour tokens      │
// │  layout.go        → Top bar, nav rail, page routing, layout helpers  │
// │  page_pinout.go   → Pinout workbench: picker, inspector, AI tabs     │
// │  ai_suggest.go    → Parse & apply AI pin suggestions                 │
// │  pin_style.go     → How a pin label looks in each state              │
// │  board_render.go  → Dev boards drawn from their dimensions           │
// │  chip_render.go   → Bare-chip QFN diagram                            │
// │  chat_view.go     → Chat panel with selectable text                  │
// │  page_mypins.go   → Review, name, design checks & export             │
// │  export.go        → C, TinyGo, MicroPython, CSV, Arduino, ESP-IDF    │
// │  export_web.go    → Browser build: downloads instead of a dialog     │
// │  page_settings.go → AI provider & generation settings                │
// │  config.go        → Settings persistence (no secrets on disk)        │
// │  svg.go           → Embedding & rasterising SVG assets               │
// │  pindata/         → Domain model (no UI dependency)                  │
// └──────────────────────────────────────────────────────────────────────┘
//
// # How ImmyGo Apps Work
//
//  1. Call ui.Run() with a title, a build function, and options.
//  2. The build function returns a ui.View tree each time ImmyGo
//     redraws (on input, State changes, ui.Post or an invalidate).
//  3. ImmyGo handles Gio's layout.Context/Dimensions internally.
//  4. Use State[T] for reactive values that trigger re-renders.
//  5. Stateful widgets (Dropdown, TabBar, Clickable, Editor) must
//     persist across frames — store them in package-level variables.
//
// # Running
//
//	go run .
//
// Requires Go 1.26+ and, on Linux, Gio's system libraries. See the
// README for the package list for each distribution.
package main

import (
	"github.com/amken3d/immygo/ui"
)

func main() {
	// Load all embedded SVGs (board + chip) into raster images.
	// See svg.go for how embed + oksvg/rasterx work together.
	loadAllSVGs()

	// Load persisted settings into UI widgets before AI init.
	loadSettingsIntoUI()

	// Initialise the AI engine. See state.go for engine/assistant setup.
	// The browser build has no local model and no environment for an API
	// key, so the assistant is desktop-only (webBuild, export_web.go).
	if !webBuild {
		initAI()
	}

	// ── ui.Run ──────────────────────────────────────────────────────
	// This is the entry point for every ImmyGo app.
	//
	// Arguments:
	//   1. Window title (string)
	//   2. Build function — called every frame, returns the View tree
	//   3. Options — ui.Size, ui.Dark, ui.WithThemeRef, ui.OnInit, etc.
	//
	// The build function is pure: it reads state and returns Views.
	// ImmyGo diffs the tree and only repaints what changed.
	ui.Run("Pingo — Pin Selector", func() ui.View {
		return buildApp()
	},
		// Set the initial window size to 1280×800.
		ui.Size(1440, 900),

		// WithThemeRef allows runtime theme switching.
		// We pass a *ThemeRefValue created in state.go; calling
		// themeRefVal.Set(newTheme) swaps the theme live.
		ui.WithThemeRef(themeRefVal),
	)
}
