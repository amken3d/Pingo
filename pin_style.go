// ┌──────────────────────────────────────────────────────────────────────┐
// │  pin_style.go — How a Pin Looks in Each State                      │
// │                                                                    │
// │  One function, pinVisual, decides a pin label's text and colours   │
// │  from app state (assigned? function being placed? category         │
// │  filter?) and the theme's tokens. The diagram renderers only draw  │
// │  what it returns, so the two diagrams (dev board and bare chip)    │
// │  always agree, and restyling means editing one place.              │
// └──────────────────────────────────────────────────────────────────────┘
package main

import (
	"fmt"
	"image/color"
	"strings"

	"github.com/amken3d/immygo/theme"

	"github.com/amken3d/Pingo/pindata"
)

// pinLook is what a renderer needs to draw one pin label.
type pinLook struct {
	Text   string
	Fg     color.NRGBA
	Bg     color.NRGBA // zero alpha = no pill
	Border color.NRGBA // zero alpha = no outline
	Strong bool        // semibold text
}

// pinVisual returns the label for p in the current state, in priority order:
// assigned → placing a function → category filter → default.
func pinVisual(t *theme.Theme, p pindata.Pin) pinLook {
	if !p.IsGPIO {
		return pinLook{Text: formatPinLabel(p), Fg: pinTypeColor(t, p)}
	}

	// Assigned: solid pill in the category colour.
	if fn, ok := selections.Get()[p.GPIO]; ok {
		bg := categoryColor(t, fn.Category)
		return pinLook{Text: pinName(p) + "  ›  " + fn.Name, Fg: onColor(bg), Bg: bg, Strong: true}
	}

	// Placing a function: highlight where it can go.
	if activeFn := selectedPeriphFunc.Get(); activeFn != "" {
		f, ok := pinFunction(p, activeFn)
		switch {
		case !ok:
			return pinLook{Text: pinName(p), Fg: faintText(t)}
		case f.Routed:
			return pinLook{Text: pinName(p) + "  ·  via matrix",
				Fg: mix(eligibleColor(t), t.Palette.OnSurface, 0.35), Bg: alpha(eligibleColor(t), 22)}
		default:
			label := pinName(p) + "  ·  " + f.Name
			if curSpecFamily() == pindata.FamilyESP32 && isMuxCategory(f.Category) {
				label += " (IO_MUX)"
			}
			return pinLook{Text: label, Fg: eligibleColor(t), Bg: alpha(eligibleColor(t), 40),
				Border: eligibleColor(t), Strong: true}
		}
	}

	// Category filter: show what this pin offers in that category.
	if cat := activeFilter.Get(); cat != "" && cat != "All" {
		var fixed []string
		routed := false
		for _, f := range p.Functions {
			if f.Category != cat {
				continue
			}
			if f.Routed {
				routed = true
			} else {
				fixed = append(fixed, f.Name)
			}
		}
		c := categoryColor(t, cat)
		switch {
		case len(fixed) > 0:
			return pinLook{Text: pinName(p) + "  ·  " + strings.Join(fixed, ", "), Fg: c, Bg: alpha(c, 34)}
		case routed:
			return pinLook{Text: pinName(p) + "  ·  via matrix", Fg: mix(c, t.Palette.OnSurface, 0.4)}
		default:
			return pinLook{Text: pinName(p), Fg: faintText(t)}
		}
	}

	// Default GPIO: neutral pill; orange outline if the pin has caveats.
	look := pinLook{Text: formatPinLabel(p), Fg: t.Palette.OnSurface, Bg: t.Palette.SurfaceVariant}
	if len(p.Warnings) > 0 {
		look.Fg = cautionColor(t)
		look.Border = alpha(cautionColor(t), 150)
	}
	return look
}

func isMuxCategory(cat string) bool { return cat == "SPI" || cat == "UART" || cat == "I2C" }

func curSpecFamily() pindata.Family { return currentSpec().Family }

// pinFunction looks up a function by name on a pin.
func pinFunction(p pindata.Pin, name string) (pindata.Function, bool) {
	for _, f := range p.Functions {
		if f.Name == name {
			return f, true
		}
	}
	return pindata.Function{}, false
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

// formatPinLabel is the default label: the pin name plus up to two
// functions wired to it. Matrix-routed functions (ESP32) are available on
// nearly every pin, so listing them would only add noise.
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
	if len(funcs) > 2 {
		funcs = funcs[:2]
	}
	if len(funcs) > 0 {
		return pinName(p) + "  ·  " + strings.Join(funcs, ", ")
	}
	return pinName(p)
}
