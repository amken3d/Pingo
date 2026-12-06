// ┌──────────────────────────────────────────────────────────────────────┐
// │  page_pinout.go — Interactive Pinout & Pin Selector (CubeMX-style) │
// │                                                                    │
// │  The pinout page is the primary pin selection interface:            │
// │  1. Select a peripheral category (SPI, I2C, UART, etc.)           │
// │  2. Pick a specific function (e.g., SPI0 RX)                      │
// │  3. Click an eligible pin on the diagram to assign it              │
// │  4. Click an assigned pin to deassign it                           │
// │                                                                    │
// │  Eligible pins highlight in cyan, assigned pins show their         │
// │  function in the peripheral's category color.                      │
// └──────────────────────────────────────────────────────────────────────┘
package main

import (
	"fmt"
	"image"
	"image/color"
	"sort"
	"strings"

	"gioui.org/font"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/text"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"

	"github.com/amken3d/Pingo/pindata"
	"github.com/amken3d/immygo/theme"
	"github.com/amken3d/immygo/ui"
)

// Persistent click state for physical pins.
// 80 covers the largest variant (RP2350B QFN-80).
var pinClickables [80]widget.Clickable

// currentHoverPin holds the pin currently under the cursor.
// Plain variable (not reactive state) to avoid infinite re-render loops.
// Set during diagram layout, read by pinHoverDetail's ViewFunc in the same frame.
var currentHoverPin *pindata.Pin

func pinoutPage() ui.View {
	spec := currentSpec()

	var pinDiagram ui.View

	if spec.Layout == pindata.LayoutQFN {
		allPins := spec.Pins
		pinDiagram = ui.ViewFunc(func(gtx layout.Context, th *theme.Theme) layout.Dimensions {
			return layoutChipDiagram(gtx, th, allPins)
		})
	} else {
		// Any two-header dev board: see board_render.go.
		pinDiagram = ui.ViewFunc(func(gtx layout.Context, th *theme.Theme) layout.Dimensions {
			return layoutHeaderDiagram(gtx, th, spec)
		})
	}

	var specLine string
	if spec.FlashKB > 0 {
		specLine = fmt.Sprintf("%s — %s, %s @ %d MHz, %d KB RAM, %d KB Flash",
			spec.Chip, spec.CPUArch, coreCount(spec.CPUCores), spec.MaxClockMHz, spec.RAMKB, spec.FlashKB)
	} else {
		specLine = fmt.Sprintf("%s — %s, %s @ %d MHz, %d KB SRAM, external flash",
			spec.Chip, spec.CPUArch, coreCount(spec.CPUCores), spec.MaxClockMHz, spec.RAMKB)
	}
	var counts []string
	for _, cat := range spec.Categories() {
		counts = append(counts, fmt.Sprintf("%s: %d", cat, len(pindata.PinsForCategory(spec, cat))))
	}
	periphLine := "Pins per peripheral — " + strings.Join(counts, "  |  ")

	infoLines := []ui.View{
		ui.Text(specLine).Caption().Center(),
		ui.Text(spec.SpecLine).Caption().Center(),
		ui.Text(periphLine).Caption().Center(),
	}
	if spec.Wireless != "" {
		infoLines = append(infoLines, ui.Text("Wireless: "+spec.Wireless).Caption().Center())
	}
	if spec.DataNote != "" {
		infoLines = append(infoLines, ui.Text(spec.DataNote).Caption().Center().Color(cautionColor))
	}

	// ── Left column: header info (rigid) + pin diagram (fills remaining) ──
	leftCol := ui.VStack(
		ui.Text(spec.Name).Headline().Center(),
		ui.VStack(infoLines...),
		ui.Divider(),
		peripheralSelector(spec),
		ui.Text("Select a peripheral, pick a function, then click an eligible pin. Click an assigned pin to remove it. Orange pins have caveats: hover for details.").Caption(),
		ui.Divider(),
		pinHoverDetail(),
		ui.Flex(1, ui.Scroll(pinDiagram)),
	).Spacing(4)

	// ── Right column: assigned pins (top 60%) + AI assistant (bottom 40%) ──
	sel := selections.Get()
	var selCtx string
	if len(sel) > 0 {
		parts := make([]string, 0, len(sel))
		for gp, fn := range sel {
			part := fmt.Sprintf("%s->%s", spec.GPIOName(gp), fn.Name)
			if p, ok := spec.PinForGPIO(gp); ok {
				if c := p.CautionsFor(fn); len(c) > 0 {
					part += " (app caveat: " + strings.Join(c, " ") + ")"
				}
			}
			parts = append(parts, part)
		}
		selCtx = "Currently selected: " + strings.Join(parts, ", ")
	} else {
		selCtx = "No pins selected yet."
	}
	selectionContext := selCtx

	// Assigned pins (scrollable, capped so it doesn't push AI off screen).
	rightTop := ui.Style(
		ui.ScrollPersistent(assignedPinsScrollList,
			ui.Style(selectionTable()).Padding(8),
		),
	).MaxHeight(300)

	// AI assistant section.
	status := aiStatus.Get()
	var statusView ui.View
	switch {
	case strings.HasPrefix(status, "ready:"):
		provider := strings.TrimPrefix(status, "ready: ")
		statusView = ui.Text("Connected: " + provider).Caption().Color(color.NRGBA{R: 50, G: 180, B: 50, A: 255})
	case strings.HasPrefix(status, "error:"):
		errMsg := strings.TrimPrefix(status, "error: ")
		statusView = ui.Text("Error: " + errMsg).Caption().Color(color.NRGBA{R: 220, G: 50, B: 50, A: 255})
	default:
		statusView = ui.Text("Loading AI engine...").Caption().Color(color.NRGBA{R: 180, G: 150, B: 50, A: 255})
	}

	var aiHint ui.View
	if len(sel) == 0 {
		aiHint = ui.Text("Tip: Select pins first, or ask about pin assignments.").Caption().Color(color.NRGBA{R: 180, G: 150, B: 50, A: 255})
	} else {
		aiHint = ui.Text(fmt.Sprintf("Context: %d pins selected.", len(sel))).Caption()
	}

	applyResult := aiApplyStatus.Get()
	var applyStatusView ui.View
	if applyResult != "" {
		applyStatusView = ui.Text(applyResult).Caption()
	} else {
		applyStatusView = ui.Text("").Caption()
	}

	// Quick action buttons — stacked in two rows to avoid overflow.
	quickActions := ui.VStack(
		ui.HStack(
			ui.Button("I2C pins?").OnClick(func() {
				askAI("What are the best GPIO pins to use for I2C on this board? " + selectionContext)
			}),
			ui.Button("SPI setup?").OnClick(func() {
				askAI("Recommend a good SPI pin configuration. " + selectionContext)
			}),
		).Spacing(4),
		ui.HStack(
			ui.Button("Check pins").OnClick(func() {
				askAI("Review my pin selections for conflicts or issues: " + selectionContext)
			}),
			ui.Button("Apply AI").OnClick(func() {
				result := applySuggestions()
				aiApplyStatus.Set(result)
			}),
		).Spacing(4),
		applyStatusView,
	).Spacing(2)

	rightBottom := ui.VStack(
		ui.Divider(),
		ui.HStack(
			ui.Text("AI Assistant").Title(),
			ui.Spacer(),
			statusView,
		),
		aiHint,
		quickActions,
		ui.Flex(1, selectableChatView()),
	).Spacing(4)

	rightCol := ui.VStack(
		rightTop,
		ui.Flex(1, rightBottom),
	)

	// ── Two-column layout: 70/30 split ──
	return ui.HStack(
		ui.Flex(7, ui.Style(leftCol).Padding(8)),
		ui.Flex(3, ui.Style(rightCol).Padding(8)),
	)
}

// peripheralSelector builds the category + function picker.
// Row 1: peripheral category buttons (toggle on/off).
// Row 2: specific function buttons for the active category.
func peripheralSelector(spec pindata.BoardSpec) ui.View {
	filter := activeFilter.Get()
	activeFn := selectedPeriphFunc.Get()

	categories := spec.Categories()
	var catBtns []ui.View
	for _, cat := range categories {
		c := cat
		btn := ui.Button(c).OnClick(func() {
			if activeFilter.Get() == c {
				activeFilter.Set("")
				selectedPeriphFunc.Set("")
			} else {
				activeFilter.Set(c)
				selectedPeriphFunc.Set("")
			}
		})
		if c == filter {
			catBtns = append(catBtns, ui.Style(btn).Background(categoryToColor(c)))
		} else {
			catBtns = append(catBtns, btn)
		}
	}

	views := []ui.View{
		ui.HStack(catBtns...).Spacing(4),
	}

	if filter != "" {
		funcs := functionsForCategory(spec, filter)
		var funcBtns []ui.View
		for _, fn := range funcs {
			f := fn
			btn := ui.Button(f).OnClick(func() {
				if selectedPeriphFunc.Get() == f {
					selectedPeriphFunc.Set("")
				} else {
					selectedPeriphFunc.Set(f)
				}
			})
			if f == activeFn {
				funcBtns = append(funcBtns, ui.Style(btn).Background(categoryToColor(filter)))
			} else {
				funcBtns = append(funcBtns, btn.Outline())
			}
		}
		// Some families have many functions per category (ESP32: 16 LEDC
		// channels), and ImmyGo stacks don't wrap, so split into rows.
		const perRow = 6
		for i := 0; i < len(funcBtns); i += perRow {
			views = append(views, ui.HStack(funcBtns[i:min(i+perRow, len(funcBtns))]...).Spacing(4))
		}
	}

	return ui.VStack(views...).Spacing(4)
}

// selectionTable shows assigned pins in a table on the right side of the diagram.
func selectionTable() ui.View {
	sel := selections.Get()
	if len(sel) == 0 {
		return ui.Centered(
			ui.VStack(
				ui.Text("Assigned Pins").Title(),
				ui.Text("No pins assigned yet.").Caption(),
			).Spacing(4),
		)
	}

	// Sort by GPIO number for stable row order across frames.
	gpios := make([]int, 0, len(sel))
	for gp := range sel {
		gpios = append(gpios, gp)
	}
	sort.Ints(gpios)

	spec := currentSpec()
	names := customNames.Get()
	rows := make([]ui.View, 0, len(gpios))
	for _, gp := range gpios {
		fn := sel[gp]
		label := spec.GPIOName(gp)
		if name, ok := names[gp]; ok && name != "" {
			label = fmt.Sprintf("%s (%s)", spec.GPIOName(gp), name)
		}
		rows = append(rows,
			ui.HStack(
				ui.Badge(fn.Category),
				ui.Text(label).Bold(),
				ui.Text(fn.Name).Caption(),
			).Spacing(8),
		)
	}

	items := []ui.View{
		ui.Text(fmt.Sprintf("Assigned Pins (%d)", len(sel))).Title(),
		ui.Divider(),
	}
	items = append(items, rows...)
	items = append(items,
		ui.Divider(),
		ui.Button("Clear All").OnClick(func() {
			clearAllSelections()
		}),
	)

	return ui.Style(ui.VStack(items...).Spacing(4)).Padding(8)
}

// functionsForCategory returns sorted unique function names for a category.
func functionsForCategory(spec pindata.BoardSpec, category string) []string {
	seen := map[string]bool{}
	var names []string
	for _, p := range spec.Pins {
		if !p.IsGPIO {
			continue
		}
		for _, f := range p.Functions {
			if f.Category == category && !seen[f.Name] {
				seen[f.Name] = true
				names = append(names, f.Name)
			}
		}
	}
	sort.Strings(names)
	return names
}

// handlePinClick processes a click on a GPIO pin.
// If the pin is already assigned, it deassigns it.
// If a peripheral function is active and the pin supports it, it assigns.
func handlePinClick(p pindata.Pin) {
	sel := selections.Get()
	activeFn := selectedPeriphFunc.Get()

	// Already assigned → deassign (toggle off).
	if _, ok := sel[p.GPIO]; ok {
		removePin(p.GPIO)
		return
	}

	if activeFn == "" {
		return
	}

	// Assign if pin supports the active function.
	// Only one pin can hold a given function — remove any existing assignment.
	for _, f := range p.Functions {
		if f.Name == activeFn {
			updated := make(map[int]pindata.Function, len(sel)+1)
			for k, v := range sel {
				if v.Name != activeFn {
					updated[k] = v
				}
			}
			updated[p.GPIO] = f
			selections.Set(updated)
			return
		}
	}
}

// makePinLabel creates a styled material label for a pin.
func makePinLabel(matTh *material.Theme, labelText string, align text.Alignment, c color.NRGBA) material.LabelStyle {
	lbl := material.Body2(matTh, labelText)
	lbl.Font.Weight = font.Bold
	lbl.Alignment = align
	lbl.MaxLines = 1
	lbl.Color = c
	return lbl
}

// interactivePinText returns the label text for a GPIO pin, reflecting
// assignments and, while a function is being placed, how the pin offers it.
func interactivePinText(p pindata.Pin) string {
	sel := selections.Get()
	if fn, ok := sel[p.GPIO]; ok {
		return fmt.Sprintf("%s > %s", pinName(p), fn.Name)
	}
	if activeFn := selectedPeriphFunc.Get(); activeFn != "" {
		if f, ok := pinFunction(p, activeFn); ok {
			if f.Routed {
				return pinName(p) + " (via GPIO matrix)"
			}
			if currentSpec().Family == pindata.FamilyESP32 && f.Category != "ADC" && f.Category != "DAC" && f.Category != "Touch" {
				return fmt.Sprintf("%s (%s, IO_MUX)", pinName(p), f.Name)
			}
			return fmt.Sprintf("%s (%s)", pinName(p), f.Name)
		}
		return pinName(p)
	}
	return formatPinLabel(p)
}

// pinFunction looks up a function by name on a pin.
func pinFunction(p pindata.Pin, name string) (pindata.Function, bool) {
	for _, f := range p.Functions {
		if f.Name == name {
			return f, true
		}
	}
	return pindata.Function{}, false
}

var (
	eligibleColor = color.NRGBA{R: 0, G: 200, B: 240, A: 255}   // dedicated pin for the function
	routedColor   = color.NRGBA{R: 110, G: 150, B: 255, A: 255} // reachable through the GPIO matrix
	cautionColor  = color.NRGBA{R: 225, G: 115, B: 0, A: 255}   // pin has warnings
	dimmedColor   = color.NRGBA{R: 120, G: 120, B: 120, A: 100}
)

// interactivePinColor returns the label color for a GPIO pin based on
// selection state and the active peripheral function.
func interactivePinColor(p pindata.Pin) color.NRGBA {
	// Assigned: use category color.
	if fn, ok := selections.Get()[p.GPIO]; ok {
		return categoryToColor(fn.Category)
	}

	// Selection mode: highlight eligible pins, dim the rest.
	if activeFn := selectedPeriphFunc.Get(); activeFn != "" {
		f, ok := pinFunction(p, activeFn)
		switch {
		case !ok:
			return dimmedColor
		case f.Routed:
			return routedColor
		default:
			return eligibleColor
		}
	}

	if len(p.Warnings) > 0 {
		return cautionColor
	}
	return colorForPin(p)
}

// drawHLine draws a 1px horizontal line.
func drawHLine(ops *op.Ops, x1, y, x2 int, c color.NRGBA) {
	stack := clip.Rect(image.Rect(x1, y, x2, y+1)).Push(ops)
	paint.ColorOp{Color: c}.Add(ops)
	paint.PaintOp{}.Add(ops)
	stack.Pop()
}

// colorForPin returns a label color based on pin type (non-interactive).
func colorForPin(p pindata.Pin) color.NRGBA {
	switch {
	case p.IsGround:
		return color.NRGBA{R: 128, G: 128, B: 128, A: 255}
	case p.IsPower:
		return color.NRGBA{R: 220, G: 50, B: 50, A: 255}
	case p.IsSpecial:
		return color.NRGBA{R: 200, G: 150, B: 0, A: 255}
	default:
		return color.NRGBA{R: 50, G: 150, B: 50, A: 255}
	}
}

func coreCount(n int) string {
	if n == 1 {
		return "1 core"
	}
	return fmt.Sprintf("%d cores", n)
}

// pinName is the pin's silkscreen label, with the GPIO number added when
// the silkscreen doesn't show it (ESP32 "TX" → "TX/1", "SVP" → "SVP/36").
func pinName(p pindata.Pin) string {
	n := fmt.Sprintf("%d", p.GPIO)
	if !p.IsGPIO || strings.HasSuffix(p.Label, n) {
		return p.Label
	}
	return p.Label + "/" + n
}

// formatPinLabel creates a concise label for a pin (non-GPIO or default).
// Only functions wired to this pin are listed; matrix-routed functions
// (ESP32) are available on nearly every pin, so listing them adds noise.
func formatPinLabel(p pindata.Pin) string {
	if p.IsGround {
		return "GND"
	}
	if p.IsPower || p.IsSpecial || !p.IsGPIO {
		return p.Label
	}
	var funcs []string
	for _, f := range p.Functions {
		if f.Category != "GPIO" && f.Category != "PIO" && !f.Routed {
			funcs = append(funcs, f.Name)
		}
	}
	if len(funcs) > 3 {
		funcs = funcs[:3]
	}
	if len(funcs) > 0 {
		return fmt.Sprintf("%s (%s)", pinName(p), strings.Join(funcs, ", "))
	}
	return pinName(p)
}

// askAI sends a question through the chat panel so the user sees both the
// question and the response (or error) in the conversation history.
func askAI(question string) {
	spec := currentSpec()
	fullQ := fmt.Sprintf("[Board: %s] %s", spec.Name, question)
	chatPanel.SendMessage(fullQ)
}

// categoryToColor converts a peripheral category name to a color.
func categoryToColor(cat string) color.NRGBA {
	hex := pindata.CategoryColor(cat)
	return color.NRGBA{
		R: uint8((hex >> 16) & 0xFF),
		G: uint8((hex >> 8) & 0xFF),
		B: uint8(hex & 0xFF),
		A: 255,
	}
}

// pinHoverDetail shows information about the pin currently under the cursor.
// Uses ViewFunc so it reads currentHoverPin during layout (after diagram sets it).
func pinHoverDetail() ui.View {
	return ui.ViewFunc(func(gtx layout.Context, th *theme.Theme) layout.Dimensions {
		hp := currentHoverPin
		matTh := materialTheme(th)
		fg := th.Palette.OnBackground

		// Always render exactly 3 lines to avoid layout jumps.
		line1 := "Hover over a pin to see details."
		line2 := " " // non-empty placeholders reserve the height
		line3 := " "
		line3Color := fg

		if hp != nil {
			p := *hp
			spec := currentSpec()
			sel := selections.Get()

			// Line 1: pin identity + status
			label := p.Label
			if p.IsGPIO {
				label = fmt.Sprintf("%s — %s (pin %d)", spec.GPIOName(p.GPIO), p.Label, p.PhysicalPin)
			}
			var status string
			if !p.IsGPIO {
				switch {
				case p.IsPower:
					status = "Power pin"
				case p.IsGround:
					status = "Ground pin"
				default:
					status = "Special pin (not user-selectable)"
				}
			} else if fn, ok := sel[p.GPIO]; ok {
				status = fmt.Sprintf("Assigned: %s (%s)", fn.Name, fn.Category)
			} else {
				status = "Available — select a peripheral function, then click to assign"
			}
			line1 = label + " — " + status

			// Line 2: functions wired to this pin, then what the GPIO
			// matrix can route here (summarised by category).
			var fixed, routedCats []string
			seenCat := map[string]bool{}
			for _, f := range p.Functions {
				if f.Routed {
					if !seenCat[f.Category] {
						seenCat[f.Category] = true
						routedCats = append(routedCats, f.Category)
					}
				} else if f.Category != "GPIO" {
					fixed = append(fixed, f.Name)
				}
			}
			var parts []string
			if len(fixed) > 0 {
				parts = append(parts, "Functions: "+strings.Join(fixed, ", "))
			}
			if len(routedCats) > 0 {
				parts = append(parts, "Via GPIO matrix: "+strings.Join(routedCats, ", "))
			}
			if len(parts) > 0 {
				line2 = strings.Join(parts, "   ·   ")
			}

			// Line 3: warnings first (in the caution colour), then
			// ADC-only caveats, else notes.
			switch {
			case len(p.Warnings) > 0:
				line3 = "Caution: " + strings.Join(append(append([]string{}, p.Warnings...), p.ADCWarnings...), "  ")
				line3Color = cautionColor
			case len(p.ADCWarnings) > 0:
				line3 = "If used for ADC: " + strings.Join(p.ADCWarnings, "  ")
				line3Color = cautionColor
			case len(p.Notes) > 0:
				line3 = strings.Join(p.Notes, "  ")
			}
		}

		caption := func(s string, c color.NRGBA) layout.Widget {
			return func(gtx layout.Context) layout.Dimensions {
				lbl := material.Caption(matTh, s)
				lbl.Color = c
				lbl.MaxLines = 2
				return lbl.Layout(gtx)
			}
		}
		// Reserve a fixed height (title + up to 3 caption lines) so the
		// diagram below doesn't jump when a long warning wraps.
		dims := layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				lbl := material.Body2(matTh, line1)
				lbl.Font.Weight = font.Bold
				lbl.Color = fg
				lbl.MaxLines = 1
				return lbl.Layout(gtx)
			}),
			layout.Rigid(caption(line2, fg)),
			layout.Rigid(caption(line3, line3Color)),
		)
		dims.Size.Y = max(dims.Size.Y, gtx.Dp(66))
		return dims
	})
}

// legendView shows the color key for pin types.
func legendView() ui.View {
	return ui.HStack(
		ui.Badge("GPIO").Success(), ui.Text("User GPIO"),
		ui.FixedSpacer(12, 0),
		ui.Badge("GND").Secondary(), ui.Text("Ground"),
		ui.FixedSpacer(12, 0),
		ui.Badge("PWR").Danger(), ui.Text("Power"),
		ui.FixedSpacer(12, 0),
		ui.Badge("SPC").Warning(), ui.Text("Special"),
		ui.FixedSpacer(12, 0),
		ui.Text("Orange label = pin has a caveat (hover for details)").Caption().Color(cautionColor),
	).Spacing(4)
}

// layoutChipDiagram renders a QFN-style package with interactive,
// colored pin rectangles on all 4 sides of a central body.
// Each pin shows its GPIO number and changes color based on selection state.
func layoutChipDiagram(gtx layout.Context, th *theme.Theme, pins []pindata.Pin) layout.Dimensions {
	spec := currentSpec()
	n := len(pins)

	// Dynamic pin sizing — narrower pins for high pin counts.
	pinThick := gtx.Dp(24)
	pinLen := gtx.Dp(36)
	if n > 40 {
		pinThick = gtx.Dp(20)
		pinLen = gtx.Dp(32)
	}

	// Distribute GPIOs to 4 sides of the QFN package.
	topN, rightN, bottomN, leftN := chipSides(n)

	// Body size derived from the longest side.
	bodyW := intMax(topN, bottomN) * pinThick
	bodyH := intMax(leftN, rightN) * pinThick
	totalW := pinLen + bodyW + pinLen
	totalH := pinLen + bodyH + pinLen

	matTh := materialTheme(th)
	borderColor := color.NRGBA{R: 25, G: 25, B: 25, A: 255}
	bodyColor := color.NRGBA{R: 45, G: 45, B: 45, A: 255}

	// ── Body ─────────────────────────────────────────────────────────
	{
		off := op.Offset(image.Pt(pinLen, pinLen)).Push(gtx.Ops)
		r := clip.Rect(image.Rect(0, 0, bodyW, bodyH)).Push(gtx.Ops)
		paint.ColorOp{Color: bodyColor}.Add(gtx.Ops)
		paint.PaintOp{}.Add(gtx.Ops)
		r.Pop()

		// Chip name
		cgtx := gtx
		cgtx.Constraints = layout.Exact(image.Pt(bodyW, bodyH))
		chipLbl := material.H6(matTh, spec.Chip)
		chipLbl.Color = color.NRGBA{R: 170, G: 170, B: 170, A: 255}
		chipLbl.Alignment = text.Middle
		lOff := op.Offset(image.Pt(0, bodyH/2-gtx.Dp(18))).Push(gtx.Ops)
		chipLbl.Layout(cgtx)
		lOff.Pop()

		// Package name
		pkgLbl := material.Body2(matTh, chipPackageName(spec.Board))
		pkgLbl.Color = color.NRGBA{R: 120, G: 120, B: 120, A: 255}
		pkgLbl.Alignment = text.Middle
		pOff := op.Offset(image.Pt(0, bodyH/2+gtx.Dp(4))).Push(gtx.Ops)
		pkgLbl.Layout(cgtx)
		pOff.Pop()

		off.Pop()
	}

	// ── Pin 1 marker (dot on body corner) ────────────────────────────
	{
		dotR := gtx.Dp(4)
		cx := pinLen + gtx.Dp(10)
		cy := pinLen + gtx.Dp(10)
		r := clip.Ellipse(image.Rect(cx-dotR, cy-dotR, cx+dotR, cy+dotR)).Push(gtx.Ops)
		paint.ColorOp{Color: color.NRGBA{R: 200, G: 200, B: 200, A: 180}}.Add(gtx.Ops)
		paint.PaintOp{}.Add(gtx.Ops)
		r.Pop()
	}

	// ── Slice pins for each side ─────────────────────────────────────
	idx := 0
	topPins := pins[idx : idx+topN]
	idx += topN
	rightPins := pins[idx : idx+rightN]
	idx += rightN
	bottomPins := pins[idx : idx+bottomN]
	idx += bottomN
	leftPins := pins[idx:]

	// Centering offsets for sides with fewer pins than the body dimension.
	topOff := (bodyW - topN*pinThick) / 2
	bottomOff := (bodyW - bottomN*pinThick) / 2
	rightOff := (bodyH - rightN*pinThick) / 2
	leftOff := (bodyH - leftN*pinThick) / 2

	// ── Top pins (left → right) ──────────────────────────────────────
	for i, p := range topPins {
		x := pinLen + topOff + i*pinThick
		drawChipPin(gtx, matTh, p, x, 0, pinThick, pinLen, borderColor)
	}

	// ── Right pins (top → bottom) ────────────────────────────────────
	for i, p := range rightPins {
		x := pinLen + bodyW
		y := pinLen + rightOff + i*pinThick
		drawChipPin(gtx, matTh, p, x, y, pinLen, pinThick, borderColor)
	}

	// ── Bottom pins (right → left, reversed for QFN convention) ──────
	for i, p := range bottomPins {
		x := pinLen + bottomOff + (bottomN-1-i)*pinThick
		y := pinLen + bodyH
		drawChipPin(gtx, matTh, p, x, y, pinThick, pinLen, borderColor)
	}

	// ── Left pins (bottom → top, reversed for QFN convention) ────────
	for i, p := range leftPins {
		y := pinLen + leftOff + (leftN-1-i)*pinThick
		drawChipPin(gtx, matTh, p, 0, y, pinLen, pinThick, borderColor)
	}

	return layout.Dimensions{Size: image.Pt(totalW, totalH)}
}

// drawChipPin renders a single QFN pin rectangle.
// GPIO pins are clickable with state-dependent coloring.
// Non-GPIO pins (power, ground, special) are static colored blocks.
func drawChipPin(gtx layout.Context, matTh *material.Theme, p pindata.Pin, x, y, w, h int, border color.NRGBA) {
	physIdx := p.PhysicalPin - 1
	bg := chipPinBgColor(p)

	offStack := op.Offset(image.Pt(x, y)).Push(gtx.Ops)
	cgtx := gtx
	cgtx.Constraints = layout.Exact(image.Pt(w, h))

	drawPinRect := func(gtx layout.Context) layout.Dimensions {
		// Border (1px dark outline)
		bStack := clip.Rect(image.Rect(0, 0, w, h)).Push(gtx.Ops)
		paint.ColorOp{Color: border}.Add(gtx.Ops)
		paint.PaintOp{}.Add(gtx.Ops)
		bStack.Pop()

		// Fill
		fStack := clip.Rect(image.Rect(1, 1, w-1, h-1)).Push(gtx.Ops)
		paint.ColorOp{Color: bg}.Add(gtx.Ops)
		paint.PaintOp{}.Add(gtx.Ops)
		fStack.Pop()

		// Label
		label := chipPinLabel(p)
		lbl := material.Body2(matTh, label)
		lbl.Color = color.NRGBA{R: 255, G: 255, B: 255, A: 255}
		lbl.Alignment = text.Middle
		lbl.Font.Weight = font.Bold
		lbl.MaxLines = 1
		lbl.TextSize = unit.Sp(9)

		textH := gtx.Sp(lbl.TextSize)
		yOff := (h - textH) / 2
		if yOff < 0 {
			yOff = 0
		}
		tStack := op.Offset(image.Pt(0, yOff)).Push(gtx.Ops)
		lbl.Layout(gtx)
		tStack.Pop()

		return layout.Dimensions{Size: image.Pt(w, h)}
	}

	if p.IsGPIO {
		for pinClickables[physIdx].Clicked(cgtx) {
			handlePinClick(p)
		}
	}
	// All pins (GPIO and non-GPIO) use a Clickable for hover detection.
	pinClickables[physIdx].Layout(cgtx, func(gtx layout.Context) layout.Dimensions {
		return drawPinRect(gtx)
	})
	if pinClickables[physIdx].Hovered() {
		setHoverPin(gtx, p)
	}

	offStack.Pop()
}

// chipPinLabel returns the text shown on a QFN pin rectangle.
// GPIO pins show their GPIO number; non-GPIO pins show a short abbreviation.
func chipPinLabel(p pindata.Pin) string {
	if p.IsGPIO {
		return fmt.Sprintf("%d", p.GPIO)
	}
	if p.IsGround {
		return "G"
	}
	// Power/special: use first 2 chars of the label
	if len(p.Label) > 2 {
		return p.Label[:2]
	}
	return p.Label
}

// chipPinBgColor returns the background color for a QFN pin rectangle.
func chipPinBgColor(p pindata.Pin) color.NRGBA {
	// Non-GPIO pins: fixed colors by type.
	if !p.IsGPIO {
		if p.IsPower {
			return color.NRGBA{R: 140, G: 30, B: 30, A: 255} // dark red
		}
		if p.IsGround {
			return color.NRGBA{R: 60, G: 60, B: 60, A: 255} // dark gray
		}
		// Special
		return color.NRGBA{R: 160, G: 120, B: 20, A: 255} // amber
	}

	// GPIO pins: colored by selection state.
	sel := selections.Get()
	activeFn := selectedPeriphFunc.Get()

	// Assigned → category color.
	if fn, ok := sel[p.GPIO]; ok {
		hex := pindata.CategoryColor(fn.Category)
		return color.NRGBA{
			R: uint8((hex >> 16) & 0xFF),
			G: uint8((hex >> 8) & 0xFF),
			B: uint8(hex & 0xFF),
			A: 255,
		}
	}

	// Selection mode → cyan for eligible, dimmed for ineligible.
	if activeFn != "" {
		for _, f := range p.Functions {
			if f.Name == activeFn {
				return color.NRGBA{R: 0, G: 190, B: 230, A: 255}
			}
		}
		return color.NRGBA{R: 50, G: 50, B: 50, A: 255}
	}

	// Default GPIO.
	return color.NRGBA{R: 96, G: 125, B: 139, A: 255}
}

// chipSides returns the number of pins per side for a QFN package.
func chipSides(n int) (top, right, bottom, left int) {
	perSide := n / 4
	return perSide, perSide, perSide, perSide
}

func chipPackageName(b pindata.Board) string {
	switch b {
	case pindata.RP2040Chip:
		return "QFN-56"
	case pindata.RP2350AChip:
		return "QFN-60"
	case pindata.RP2350BChip:
		return "QFN-80"
	default:
		return ""
	}
}

func intMax(a, b int) int {
	if a > b {
		return a
	}
	return b
}
