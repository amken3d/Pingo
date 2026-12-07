// ┌──────────────────────────────────────────────────────────────────────┐
// │  page_mypins.go — Review, Name, Check & Export                     │
// │                                                                    │
// │  Demonstrates: card-based page layout with a max-width column,     │
// │  a table built from fixed-width HStack cells, inline Gio editors   │
// │  (persistent, see state.go) and data-driven export buttons.        │
// └──────────────────────────────────────────────────────────────────────┘
package main

import (
	"fmt"
	"sort"
	"strings"

	"gioui.org/layout"
	giowidget "gioui.org/widget"
	"gioui.org/widget/material"

	"github.com/amken3d/Pingo/pindata"
	"github.com/amken3d/immygo/theme"
	"github.com/amken3d/immygo/ui"
	"github.com/amken3d/immygo/widget"
)

// myPinsPage reviews the selection: every assigned pin with an editable
// name, design checks (conflicts, shared PWM, pin caveats) and exports.
func myPinsPage() ui.View {
	t := curTheme()
	spec := currentSpec()
	sel := selections.Get()

	header := ui.VStack(
		overline(t, "PROJECT"),
		ui.Text("My Pins").Headline(),
		ui.Text(fmt.Sprintf("%s  ·  %d %s assigned", spec.Name, len(sel), plural(len(sel), "pin", "pins"))).Color(mutedText(t)),
	).Spacing(2)

	if len(sel) == 0 {
		return page(t, myPinsScrollList, header, card(t, ui.VStack(
			ui.Icon(widget.IconAdd).Size(28).Color(mutedText(t)),
			ui.FixedSpacer(0, 8),
			ui.Text("Nothing assigned yet").Bold(),
			ui.Text("Assign pins on the Pinout page, then come back to name, check and export them.").Small().Color(mutedText(t)),
			ui.FixedSpacer(0, 12),
			ui.Button("Go to Pinout").OnClick(func() { currentPage = 0 }),
		).Center()))
	}

	// ── Pins ────────────────────────────────────────────────────────
	rows := []ui.View{ui.HStack(
		cell(120, overline(t, "GPIO")),
		cell(170, overline(t, "FUNCTION")),
		ui.Flex(1, overline(t, "NAME IN CODE")),
	), ui.FixedSpacer(0, 4)}
	for _, gp := range sortedGPIOs(sel) {
		g, fn := gp, sel[gp]
		c := categoryColor(t, fn.Category)
		rows = append(rows, ui.Style(ui.HStack(
			cell(120, ui.HStack(swatch(c, 4, 26, 2), ui.Text(spec.GPIOName(g)).Bold()).Spacing(10).Center()),
			cell(170, ui.VStack(ui.Text(fn.Name), ui.Text(fn.Category).Small().Color(c)).Spacing(0)),
			ui.Flex(1, ui.Style(pinNameEditor(g)).PaddingXY(10, 7).Background(t.Palette.SurfaceVariant).Rounded(6)),
			ui.FixedSpacer(12, 0),
			ui.Icon(widget.IconDelete).Size(18).Color(mutedText(t)).OnTap(func() { removePin(g) }),
		).Center()).PaddingXY(0, 6))
	}
	pinsCard := card(t, ui.VStack(rows...).Spacing(2))

	// ── Checks ──────────────────────────────────────────────────────
	var checks []ui.View
	for _, c := range pindata.CheckConflicts(sel) {
		checks = append(checks, callout(t, fmt.Sprintf("%s: %s conflicts with %s",
			spec.GPIOName(c.GPIO), c.Function1.Name, c.Function2.Name)))
	}
	for _, w := range checkPWMSharing(sel) {
		checks = append(checks, callout(t, w))
	}
	for _, gp := range sortedGPIOs(sel) {
		if p, ok := spec.PinForGPIO(gp); ok {
			for _, w := range p.CautionsFor(sel[gp]) {
				checks = append(checks, callout(t, spec.GPIOName(gp)+" ("+sel[gp].Name+"): "+w))
			}
		}
	}
	if len(checks) == 0 {
		checks = append(checks, ui.Style(ui.HStack(
			ui.Icon(widget.IconCheck).Size(16).Color(t.Palette.Success),
			ui.FixedSpacer(8, 0),
			ui.Text("No conflicts or caveats found.").Small(),
		).Center()).Padding(10).Background(alpha(t.Palette.Success, 28)).Rounded(8))
	}
	checksCard := card(t, ui.VStack(append([]ui.View{
		ui.Text("Design checks").Bold(),
		ui.Text("Conflicts, shared PWM channels and pin caveats for this selection.").Small().Color(mutedText(t)),
		ui.FixedSpacer(0, 8),
	}, checks...)...).Spacing(6))

	// ── Export ──────────────────────────────────────────────────────
	type format struct {
		label, file, filter, pattern string
		gen                          func(map[int]pindata.Function, map[int]string) string
	}
	formats := []format{
		{"C / C++ header", "pingo_pins.h", "C/C++ Header", "*.h", exportCHeader},
		{"Arduino", "pingo_pins.h", "Arduino Header", "*.h", exportArduino},
		{"TinyGo", "pingo_pins.go", "Go Source", "*.go", exportTinyGo},
		{"MicroPython", "pingo_pins.py", "Python", "*.py", exportMicroPython},
		{"CSV", "pingo_pins.csv", "CSV", "*.csv", exportCSV},
	}
	if spec.Family == pindata.FamilyESP32 {
		formats = append(formats, format{"ESP-IDF", "pingo_pins.h", "ESP-IDF Header", "*.h", exportESPIDF})
	}
	var btns []ui.View
	for _, f := range formats {
		f := f
		btns = append(btns, ui.Button(f.label).Outline().OnClick(func() {
			saveExport(f.file, f.filter, f.pattern, f.gen(sel, customNames.Get()))
		}))
	}
	status := exportStatus.Get()
	if status == "" {
		status = "Files use the names above; unnamed pins are named after their function."
	}
	exportCard := card(t, ui.VStack(
		ui.Text("Export").Bold(),
		ui.Text(status).Small().Color(mutedText(t)),
		ui.FixedSpacer(0, 8),
		ui.HStack(btns...).Spacing(8),
	).Spacing(2))

	return page(t, myPinsScrollList, header,
		pinsCard,
		ui.HStack(ui.Flex(1, checksCard)),
		exportCard,
		ui.HStack(ui.Spacer(), ui.Button("Clear all pins").TextButton().OnClick(clearAllSelections)),
	)
}

// page lays out a scrollable, max-width content column.
func page(t *theme.Theme, list *giowidget.List, header ui.View, sections ...ui.View) ui.View {
	views := []ui.View{header, ui.FixedSpacer(0, 8)}
	for _, s := range sections {
		views = append(views, fillWidth(s))
	}
	content := ui.VStack(views...).Spacing(16)
	return ui.ScrollPersistent(list, ui.Style(ui.Style(content).MaxWidth(980)).PaddingXY(32, 28))
}

func pinNameEditor(gpio int) ui.View {
	return ui.ViewFunc(func(gtx layout.Context, th *theme.Theme) layout.Dimensions {
		ed := &pinNameEditors[gpio]

		// Render the editor.
		matTh := materialTheme(th)
		style := material.Editor(matTh, ed, "e.g. LED_STATUS")
		style.Color = th.Palette.OnSurface
		style.HintColor = faintText(th)
		style.TextSize = 13
		dims := style.Layout(gtx)

		// Sync editor → state.
		currentNames := customNames.Get()
		currentName := currentNames[gpio]
		if ed.Text() != currentName {
			updated := make(map[int]string, len(currentNames)+1)
			for k, v := range currentNames {
				updated[k] = v
			}
			if t := ed.Text(); t != "" {
				updated[gpio] = t
			} else {
				delete(updated, gpio)
			}
			customNames.Set(updated)
		}

		return dims
	})
}

// sortedGPIOs returns GPIO numbers from the selection map in ascending order.
func sortedGPIOs(sel map[int]pindata.Function) []int {
	gpios := make([]int, 0, len(sel))
	for gp := range sel {
		gpios = append(gpios, gp)
	}
	sort.Ints(gpios)
	return gpios
}

// checkPWMSharing detects GPIOs that share the same PWM slice+channel.
func checkPWMSharing(sel map[int]pindata.Function) []string {
	spec := currentSpec()
	type pwmKey struct {
		slice   int
		channel string
	}
	pwmUsage := make(map[pwmKey][]int)
	for gp, fn := range sel {
		if fn.Category != "PWM" {
			continue // sharing a slice only matters when both pins output PWM
		}
		for _, p := range spec.Pins {
			if p.GPIO == gp && p.PWMSlice >= 0 {
				key := pwmKey{p.PWMSlice, p.PWMChannel}
				pwmUsage[key] = append(pwmUsage[key], gp)
			}
		}
	}

	var warnings []string
	for key, gpios := range pwmUsage {
		if len(gpios) > 1 {
			labels := make([]string, len(gpios))
			for i, g := range gpios {
				labels[i] = currentSpec().GPIOName(g)
			}
			warnings = append(warnings,
				fmt.Sprintf("PWM%d%s is shared by %s — they will output the same signal.",
					key.slice, key.channel, strings.Join(labels, " and ")))
		}
	}
	return warnings
}

func plural(n int, one, many string) string {
	if n == 1 {
		return one
	}
	return many
}
