// ┌──────────────────────────────────────────────────────────────────────┐
// │  page_pinout.go — Pinout Workbench (three panels)                  │
// │                                                                    │
// │   ┌ left 264dp ─┬────────── canvas ───────────┬ right 344dp ──┐    │
// │   │ board card  │                             │ inspector     │    │
// │   │ peripherals │   dotted canvas + diagram   │ [Pins][AI]    │    │
// │   │ functions   │   (board_render/chip_render)│ tab content   │    │
// │   └─────────────┴──────── legend ─────────────┴───────────────┘    │
// │                                                                    │
// │  Workflow: pick a peripheral → (optionally) a function → click a   │
// │  highlighted pin. Click an assigned pin to free it.                │
// │                                                                    │
// │  Demonstrates:                                                     │
// │  • Declarative panels built from VStack/HStack + Style modifiers   │
// │  • Selectable list rows with Style(...).OnTap (stable in loops)    │
// │  • ui.TabBar driven by a State[int]                                │
// │  • An inspector that reads a plain variable set during diagram     │
// │    layout (see setHoverPin in board_render.go)                     │
// └──────────────────────────────────────────────────────────────────────┘
package main

import (
	"fmt"
	"image"
	"image/color"
	"sort"
	"strings"

	"gioui.org/layout"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/unit"
	"gioui.org/widget"

	"github.com/amken3d/immygo/theme"
	"github.com/amken3d/immygo/ui"
	immywidget "github.com/amken3d/immygo/widget"

	"github.com/amken3d/Pingo/pindata"
)

// Persistent click state for physical pins (80 covers the RP2350B QFN-80).
var pinClickables [80]widget.Clickable

// currentHoverPin is the pin the inspector describes. A plain variable,
// not State: it is set during diagram layout every frame the pointer is
// over a pin, and State.Set would trigger endless redraws.
var currentHoverPin *pindata.Pin

// rightTabs switches the right panel between assignments and the AI.
var rightTabs = ui.TabBar("Assignments", "AI Assistant").OnSelect(func(i int) { rightTab.Set(i) })

func pinoutPage() ui.View {
	t := curTheme()
	spec := currentSpec()

	var diagram ui.View
	if spec.Layout == pindata.LayoutQFN {
		diagram = ui.ViewFunc(func(gtx layout.Context, th *theme.Theme) layout.Dimensions {
			return layoutChipDiagram(gtx, th, spec)
		})
	} else {
		diagram = ui.ViewFunc(func(gtx layout.Context, th *theme.Theme) layout.Dimensions {
			return layoutHeaderDiagram(gtx, th, spec)
		})
	}

	return ui.HStack(
		fixedWidth(264, ui.Style(ui.ScrollPersistent(leftPanelScroll, leftPanel(t, spec))).Background(t.Palette.Surface)),
		vline(),
		ui.Flex(1, ui.VStack(
			ui.Flex(1, pinCanvas(diagram)),
			fillWidth(legendBar(t)),
		).Spacing(0)),
		vline(),
		fixedWidth(344, panel(t, rightPanel(t, spec))),
	).Spacing(0)
}

// ─── Left panel: board + peripheral picker ───────────────────────────

func leftPanel(t *theme.Theme, spec pindata.BoardSpec) ui.View {
	views := []ui.View{boardCard(t, spec), ui.FixedSpacer(0, 20), overline(t, "PERIPHERALS"), ui.FixedSpacer(0, 6)}

	filter := activeFilter.Get()
	for _, cat := range spec.Categories() {
		views = append(views, categoryRow(t, spec, cat, cat == filter))
	}

	if filter != "" && filter != "All" {
		views = append(views, ui.FixedSpacer(0, 18), overline(t, "FUNCTIONS · "+strings.ToUpper(filter)), ui.FixedSpacer(0, 6))
		assignedTo := map[string]int{}
		for gp, fn := range selections.Get() {
			assignedTo[fn.Name] = gp
		}
		for _, fn := range functionsForCategory(spec, filter) {
			gp, used := assignedTo[fn]
			views = append(views, functionRow(t, spec, filter, fn, gp, used))
		}
		views = append(views, ui.FixedSpacer(0, 10),
			ui.Text("Click a highlighted pin to assign. Click an assigned pin to free it.").Small().Color(mutedText(t)))
	} else {
		views = append(views, ui.FixedSpacer(0, 10),
			ui.Text("Pick a peripheral to see its functions and where they can go.").Small().Color(mutedText(t)))
	}
	return ui.Style(ui.VStack(views...).Spacing(2)).Padding(16)
}

// boardCard summarises the selected board.
func boardCard(t *theme.Theme, spec pindata.BoardSpec) ui.View {
	mem := fmt.Sprintf("%s RAM · %s flash", kb(spec.RAMKB), kb(spec.FlashKB))
	if spec.FlashKB == 0 {
		mem = fmt.Sprintf("%s RAM · external flash", kb(spec.RAMKB))
	}
	rows := []ui.View{
		ui.Text(spec.Name).Subtitle(),
		ui.Text(spec.Family.Info().Name).Small().Color(mutedText(t)),
		ui.FixedSpacer(0, 10),
		kv(t, "Chip", spec.Chip),
		kv(t, "CPU", fmt.Sprintf("%s %s @ %d MHz", coreCount(spec.CPUCores), spec.CPUArch, spec.MaxClockMHz)),
		kv(t, "Memory", mem),
	}
	if spec.Wireless != "" {
		rows = append(rows, kv(t, "Radio", spec.Wireless))
	}
	rows = append(rows, ui.FixedSpacer(0, 6), ui.Text(spec.SpecLine).Small().Color(mutedText(t)))
	if spec.DataNote != "" {
		rows = append(rows, ui.FixedSpacer(0, 8), callout(t, spec.DataNote))
	}
	return card(t, fillWidth(ui.VStack(rows...).Spacing(3)))
}

func kv(t *theme.Theme, k, v string) ui.View {
	return ui.HStack(
		cell(56, ui.Text(k).Small().Color(mutedText(t))),
		ui.Flex(1, ui.Text(v).Small()),
	)
}

// callout is a caution box: tinted background, warning icon, text.
func callout(t *theme.Theme, msg string) ui.View {
	return ui.Style(ui.HStack(
		ui.Icon(immywidget.IconWarning).Size(16).Color(cautionColor(t)),
		ui.FixedSpacer(8, 0),
		ui.Flex(1, ui.Text(msg).Small()),
	)).Padding(10).Background(alpha(cautionColor(t), 22)).Rounded(8)
}

func categoryRow(t *theme.Theme, spec pindata.BoardSpec, cat string, selected bool) ui.View {
	c := categoryColor(t, cat)
	n := len(pindata.PinsForCategory(spec, cat))
	bg := alpha(c, 0)
	fg := t.Palette.OnSurface
	if selected {
		bg, fg = alpha(c, 40), c
	}
	row := ui.HStack(
		swatch(c, 10, 10, 3),
		ui.FixedSpacer(10, 0),
		ui.Text(cat).Bold().Color(fg),
		ui.Spacer(),
		ui.Text(fmt.Sprintf("%d pins", n)).Small().Color(mutedText(t)),
	).Center()
	return ui.Style(row).PaddingXY(10, 7).Background(bg).Rounded(8).OnTap(func() {
		if activeFilter.Get() == cat {
			activeFilter.Set("")
		} else {
			activeFilter.Set(cat)
		}
		selectedPeriphFunc.Set("")
		pinHint.Set("")
	})
}

func functionRow(t *theme.Theme, spec pindata.BoardSpec, cat, fn string, gp int, used bool) ui.View {
	c := categoryColor(t, cat)
	active := selectedPeriphFunc.Get() == fn
	bg, fg, sub := alpha(c, 0), t.Palette.OnSurface, mutedText(t)
	if active {
		bg, fg, sub = c, onColor(c), onColor(c)
	}
	right := ui.Text("").Small()
	if used {
		right = ui.Text(spec.GPIOName(gp)).Small().Color(sub)
	}
	row := ui.HStack(
		swatch(alpha(c, 200), 6, 6, 3),
		ui.FixedSpacer(10, 0),
		ui.Text(fn).Color(fg),
		ui.Spacer(),
		right,
	).Center()
	return ui.Style(row).PaddingXY(10, 6).Background(bg).Rounded(8).OnTap(func() {
		if selectedPeriphFunc.Get() == fn {
			selectedPeriphFunc.Set("")
		} else {
			selectedPeriphFunc.Set(fn)
		}
		pinHint.Set("")
	})
}

// swatch is a small rounded colour square.
func swatch(c color.NRGBA, w, h, r unit.Dp) ui.View {
	return ui.ViewFunc(func(gtx layout.Context, th *theme.Theme) layout.Dimensions {
		sz := image.Pt(gtx.Dp(w), gtx.Dp(h))
		paint.FillShape(gtx.Ops, c, clip.UniformRRect(image.Rectangle{Max: sz}, gtx.Dp(r)).Op(gtx.Ops))
		return layout.Dimensions{Size: sz}
	})
}

// ─── Canvas legend ───────────────────────────────────────────────────

func legendBar(t *theme.Theme) ui.View {
	item := func(c color.NRGBA, s string) ui.View {
		return ui.HStack(swatch(c, 10, 10, 5), ui.FixedSpacer(6, 0), ui.Text(s).Small().Color(mutedText(t))).Center()
	}
	return ui.Style(ui.HStack(
		item(t.Palette.OnSurface, "GPIO"),
		item(cautionColor(t), "Has caveat"),
		item(eligibleColor(t), "Can take function"),
		item(alpha(eligibleColor(t), 110), "Via GPIO matrix"),
		item(powerColor(t), "Power"),
		item(groundColor(t), "Ground"),
		item(specialColor(t), "Special"),
	).Spacing(18).Center()).PaddingXY(16, 10).Background(canvasColor(t))
}

// ─── Right panel: inspector + tabs ───────────────────────────────────

func rightPanel(t *theme.Theme, spec pindata.BoardSpec) ui.View {
	var body ui.View
	if rightTab.Get() == 1 {
		body = aiTab(t, spec)
	} else {
		body = assignmentsTab(t, spec)
	}
	views := []ui.View{inspector(t, spec)}
	// A click that assigned nothing explains why here, next to the pin's
	// details: the left panel may have scrolled its hint out of view.
	if h := pinHint.Get(); h != "" {
		views = append(views, ui.FixedSpacer(0, 10), callout(t, h))
	}
	views = append(views,
		ui.FixedSpacer(0, 14),
		rightTabs,
		ui.FixedSpacer(0, 10),
		ui.Flex(1, body),
	)
	return ui.VStack(views...).Spacing(0)
}

// inspector describes the pin under the cursor (or the last one hovered).
func inspector(t *theme.Theme, spec pindata.BoardSpec) ui.View {
	hp := currentHoverPin
	if hp == nil {
		return ui.Style(card(t, fillWidth(ui.VStack(
			overline(t, "INSPECTOR"),
			ui.FixedSpacer(0, 8),
			ui.Text("Hover a pin on the board").Bold(),
			ui.Text("Its functions, assignment and caveats appear here.").Small().Color(mutedText(t)),
		).Spacing(2)))).MinHeight(190)
	}
	p := *hp

	title := p.Label
	sub := fmt.Sprintf("Pin %d", p.PhysicalPin)
	if p.IsGPIO {
		title = spec.GPIOName(p.GPIO)
		sub = fmt.Sprintf("Silkscreen %s  ·  pin %d", p.Label, p.PhysicalPin)
	}

	rows := []ui.View{
		ui.HStack(overline(t, "INSPECTOR"), ui.Spacer(), statusChip(t, p)).Center(),
		ui.FixedSpacer(0, 6),
		ui.Text(title).Subtitle(),
		ui.Text(sub).Small().Color(mutedText(t)),
	}

	var fixed []pindata.Function
	var routed []string
	seen := map[string]bool{}
	for _, f := range p.Functions {
		switch {
		case f.Category == "GPIO":
		case f.Routed:
			if !seen[f.Category] {
				seen[f.Category] = true
				routed = append(routed, f.Category)
			}
		default:
			fixed = append(fixed, f)
		}
	}
	if len(fixed) > 0 {
		var chips []ui.View
		for _, f := range fixed {
			chips = append(chips, chip(categoryColor(t, f.Category), f.Name))
		}
		rows = append(rows, ui.FixedSpacer(0, 10), overline(t, "FUNCTIONS"), ui.FixedSpacer(0, 4), wrapRows(chips, 3))
	}
	if len(routed) > 0 {
		var chips []ui.View
		for _, c := range routed {
			chips = append(chips, chip(mix(categoryColor(t, c), t.Palette.OnSurface, 0.3), c))
		}
		rows = append(rows, ui.FixedSpacer(0, 10), overline(t, "VIA GPIO MATRIX"), ui.FixedSpacer(0, 4), wrapRows(chips, 5))
	}

	cautions := append(append([]string{}, p.Warnings...), p.ADCWarnings...)
	if len(cautions) > 0 {
		rows = append(rows, ui.FixedSpacer(0, 10))
		for _, w := range cautions {
			rows = append(rows, callout(t, w), ui.FixedSpacer(0, 4))
		}
	}
	for _, n := range p.Notes {
		rows = append(rows, ui.FixedSpacer(0, 4), ui.Text(n).Small().Color(mutedText(t)))
	}
	return ui.Style(card(t, fillWidth(ui.VStack(rows...).Spacing(2)))).MinHeight(190)
}

func statusChip(t *theme.Theme, p pindata.Pin) ui.View {
	switch {
	case p.IsPower:
		return chip(powerColor(t), "Power")
	case p.IsGround:
		return chip(groundColor(t), "Ground")
	case !p.IsGPIO:
		return chip(specialColor(t), "Special")
	}
	if fn, ok := selections.Get()[p.GPIO]; ok {
		c := categoryColor(t, fn.Category)
		return ui.Style(ui.Text(fn.Name).Small().Color(onColor(c))).PaddingXY(8, 3).Background(c).Rounded(10)
	}
	return chip(t.Palette.Success, "Available")
}

// chip is a small tinted label.
func chip(c color.NRGBA, s string) ui.View {
	return ui.Style(ui.Text(s).Small().Color(c)).PaddingXY(8, 3).Background(alpha(c, 34)).Rounded(10)
}

// wrapRows lays views out n per row (ImmyGo stacks don't wrap).
func wrapRows(views []ui.View, n int) ui.View {
	var rows []ui.View
	for i := 0; i < len(views); i += n {
		rows = append(rows, ui.HStack(views[i:min(i+n, len(views))]...).Spacing(6))
	}
	return ui.VStack(rows...).Spacing(6)
}

// ─── Assignments tab ─────────────────────────────────────────────────

func assignmentsTab(t *theme.Theme, spec pindata.BoardSpec) ui.View {
	sel := selections.Get()
	if len(sel) == 0 {
		return ui.VStack(
			ui.FixedSpacer(0, 24),
			ui.Icon(immywidget.IconAdd).Size(28).Color(mutedText(t)),
			ui.FixedSpacer(0, 8),
			ui.Text("No pins assigned yet").Bold(),
			ui.Text("Pick a peripheral on the left, then click a highlighted pin.").Small().Color(mutedText(t)).Center(),
		).Center()
	}

	gpios := make([]int, 0, len(sel))
	for gp := range sel {
		gpios = append(gpios, gp)
	}
	sort.Ints(gpios)

	names := customNames.Get()
	rows := make([]ui.View, 0, len(gpios))
	for _, gp := range gpios {
		g, fn := gp, sel[gp]
		c := categoryColor(t, fn.Category)
		title := spec.GPIOName(g)
		if n := names[g]; n != "" {
			title += "  ·  " + n
		}
		rows = append(rows, ui.Style(ui.HStack(
			swatch(c, 4, 30, 2),
			ui.FixedSpacer(10, 0),
			ui.Flex(1, ui.VStack(
				ui.Text(title).Bold(),
				ui.Text(fn.Name+"  ·  "+fn.Category).Small().Color(mutedText(t)),
			)),
			ui.Icon(immywidget.IconClose).Size(16).Color(mutedText(t)).OnTap(func() { removePin(g) }),
		).Center()).PaddingXY(10, 8).Background(t.Palette.SurfaceVariant).Rounded(8))
	}

	return ui.VStack(
		ui.HStack(
			ui.Text(fmt.Sprintf("%d assigned", len(sel))).Small().Color(mutedText(t)),
			ui.Spacer(),
			ui.Button("Clear all").TextButton().OnClick(clearAllSelections),
		).Center(),
		ui.FixedSpacer(0, 6),
		ui.Flex(1, ui.ScrollPersistent(assignedPinsScrollList, ui.VStack(rows...).Spacing(6))),
		ui.FixedSpacer(0, 10),
		ui.Button("Review & export").OnClick(func() { currentPage = 1 }),
	)
}

// ─── AI tab ──────────────────────────────────────────────────────────

func aiTab(t *theme.Theme, spec pindata.BoardSpec) ui.View {
	if webBuild {
		return desktopOnlyNote(t)
	}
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

	status := aiStatus.Get()
	var statusView ui.View
	switch {
	case strings.HasPrefix(status, "ready:"):
		statusView = chip(t.Palette.Success, strings.TrimSpace(strings.TrimPrefix(status, "ready:")))
	case strings.HasPrefix(status, "error:"):
		statusView = chip(t.Palette.Error, "Error")
	default:
		statusView = chip(cautionColor(t), "Loading…")
	}

	// Quick actions are pills rather than buttons: compact, and they line
	// up regardless of label length.
	pill := func(label string, filled bool, fn func()) ui.View {
		bg, fg := alpha(t.Palette.Primary, 30), t.Palette.Primary
		if filled {
			bg, fg = t.Palette.Primary, t.Palette.OnPrimary
		}
		return ui.Style(ui.Text(label).Small().Color(fg)).PaddingXY(12, 6).Background(bg).Rounded(14).OnTap(fn)
	}
	quick := func(label, q string) ui.View {
		return pill(label, false, func() { askAI(q + " " + selCtx) })
	}
	views := []ui.View{
		ui.HStack(ui.Text("Ask about pin choices").Small().Color(mutedText(t)), ui.Spacer(), statusView).Center(),
		ui.FixedSpacer(0, 8),
		ui.HStack(
			quick("I2C pins?", "What are the best GPIO pins to use for I2C on this board?"),
			quick("SPI setup?", "Recommend a good SPI pin configuration."),
			quick("Check my pins", "Review my pin selections for conflicts or issues:"),
		).Spacing(6),
		ui.FixedSpacer(0, 4),
		ui.HStack(
			pill("Apply AI suggestions", true, func() { aiApplyStatus.Set(applySuggestions()) }),
		),
	}
	if r := aiApplyStatus.Get(); r != "" {
		views = append(views, ui.FixedSpacer(0, 4), ui.Text(r).Small().Color(mutedText(t)))
	}
	views = append(views, ui.FixedSpacer(0, 10), ui.Flex(1, selectableChatView()))
	return ui.VStack(views...).Spacing(2)
}

// desktopOnlyNote stands in for the AI assistant in the browser build.
func desktopOnlyNote(t *theme.Theme) ui.View {
	return card(t, fillWidth(ui.VStack(
		ui.Text("AI assistant").Subtitle(),
		ui.Text("The assistant runs in the desktop app, where it can use a local model (Ollama or Yzma) or your own Anthropic API key. Everything else works the same here.").Small().Color(mutedText(t)),
		ui.FixedSpacer(0, 8),
		ui.Text("Download it free at pin-go.app").Small().Color(t.Palette.Primary),
	).Spacing(4)))
}

// ─── Behaviour ───────────────────────────────────────────────────────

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

// handlePinClick toggles an assignment: clicking an assigned pin frees it;
// clicking an eligible pin while a function is active assigns it there
// (moving it if it was assigned elsewhere — each function has one pin).
// With only a peripheral chosen, the click assigns the pin's own function
// in that peripheral (see quickAssign).
func handlePinClick(p pindata.Pin) {
	sel := selections.Get()
	pinHint.Set("")
	if _, ok := sel[p.GPIO]; ok {
		removePin(p.GPIO)
		return
	}
	activeFn := selectedPeriphFunc.Get()
	if activeFn == "" {
		cat := activeFilter.Get()
		if cat == "" || cat == "All" {
			return
		}
		f, hint := quickAssign(currentSpec(), p, cat, sel)
		if hint != "" {
			pinHint.Set(hint)
			return
		}
		if f.Name == "" {
			return
		}
		activeFn = f.Name
	}
	f, ok := pinFunction(p, activeFn)
	if !ok {
		return
	}
	updated := make(map[int]pindata.Function, len(sel)+1)
	for k, v := range sel {
		if v.Name != activeFn {
			updated[k] = v
		}
	}
	updated[p.GPIO] = f
	selections.Set(updated)
}

// quickAssign picks the function a pin click assigns when a peripheral is
// chosen but no function: the pin's one wired function in that peripheral.
// It returns a hint instead when the choice is ambiguous (several wired
// functions, or only GPIO-matrix routes) or when the function already sits
// on another pin, which a click with no function chosen should not move.
// A zero Function and empty hint mean the pin has nothing in the category.
func quickAssign(spec pindata.BoardSpec, p pindata.Pin, cat string, sel map[int]pindata.Function) (pindata.Function, string) {
	var fixed, routed []string
	var only pindata.Function
	for _, f := range p.Functions {
		switch {
		case f.Category != cat:
		case f.Routed:
			routed = append(routed, f.Name)
		default:
			fixed = append(fixed, f.Name)
			only = f
		}
	}
	switch {
	case len(fixed) == 1:
		for gp, used := range sel {
			if used.Name == only.Name {
				return pindata.Function{}, fmt.Sprintf("%s is already on %s. Pick it in the list to move it.",
					only.Name, spec.GPIOName(gp))
			}
		}
		return only, ""
	case len(fixed) > 1:
		return pindata.Function{}, fmt.Sprintf("%s offers %s. Pick one in the list, then click the pin.",
			pinName(p), strings.Join(fixed, ", "))
	case len(routed) > 0:
		what := "any " + cat + " function"
		if len(routed) <= 4 { // e.g. only the RX inputs on an input-only pin
			what = strings.Join(routed, ", ")
		}
		return pindata.Function{}, fmt.Sprintf("%s can take %s through the GPIO matrix. Pick one in the list, then click the pin.",
			pinName(p), what)
	}
	return pindata.Function{}, ""
}

// askAI sends a question through the chat panel, prefixed with the board,
// and switches the right panel to the AI tab so the answer is visible.
func askAI(question string) {
	spec := currentSpec()
	rightTab.Set(1)
	rightTabs.SetSelected(1)
	chatPanel.SendMessage(fmt.Sprintf("[Board: %s] %s", spec.Name, question))
}

func kb(n int) string {
	if n >= 1024 && n%1024 == 0 {
		return fmt.Sprintf("%d MB", n/1024)
	}
	return fmt.Sprintf("%d KB", n)
}

func coreCount(n int) string {
	if n == 1 {
		return "1×"
	}
	return fmt.Sprintf("%d×", n)
}
