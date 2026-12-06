// ┌──────────────────────────────────────────────────────────────────────┐
// │  tokens.go — Themes & Design Tokens                                 │
// │                                                                    │
// │  Demonstrates:                                                     │
// │  • Building a custom theme.Theme from an ImmyGo base theme         │
// │  • A theme picker over ImmyGo's built-in themes (ThemeRefValue)    │
// │  • Semantic colour tokens derived from the active theme, so every  │
// │    pin label, highlight and chip follows light/dark and any theme  │
// │                                                                    │
// │  Rule of thumb: UI code never writes an RGB literal. It asks for a │
// │  role ("caution", "eligible", the SPI colour) and the token        │
// │  function picks a value that works on the current background.      │
// └──────────────────────────────────────────────────────────────────────┘
package main

import (
	"image/color"

	"github.com/amken3d/immygo/theme"

	"github.com/amken3d/Pingo/pindata"
)

// ─── Workbench themes ────────────────────────────────────────────────
//
// An EDA-style palette (KiCad / CubeMX feel): near-black canvas, slightly
// lifted panels, one cyan accent. Built on FluentDark/FluentLight so we
// keep their typography, spacing and shaper and only swap the palette.

func workbenchDark() *theme.Theme {
	th := theme.FluentDark()
	p := &th.Palette
	p.Background = hex(0x0E1014)
	p.Surface = hex(0x161920)
	p.SurfaceVariant = hex(0x1E222B)
	p.OnBackground = hex(0xE7E9EE)
	p.OnSurface = hex(0xD0D4DD)
	p.Outline = hex(0x343A47)
	p.OutlineVariant = hex(0x262B35)
	p.Primary = hex(0x3DC2FF)
	p.PrimaryLight = hex(0x7AD6FF)
	p.PrimaryDark = hex(0x1A8FC4)
	p.OnPrimary = hex(0x041219)
	p.Secondary = hex(0xB18CFF)
	p.OnSecondary = hex(0x150A2B)
	p.Success = hex(0x3DDC97)
	p.Warning = hex(0xFFB547)
	p.Error = hex(0xFF5C7A)
	p.OnError = hex(0x1A0509)
	p.Info = hex(0x3DC2FF)
	p.InverseSurface = hex(0xE7E9EE)
	p.InverseOnSurface = hex(0x161920)
	return th
}

func workbenchLight() *theme.Theme {
	th := theme.FluentLight()
	p := &th.Palette
	p.Background = hex(0xF3F5F9)
	p.Surface = hex(0xFFFFFF)
	p.SurfaceVariant = hex(0xEDF0F5)
	p.OnBackground = hex(0x14171D)
	p.OnSurface = hex(0x2A2F3A)
	p.Outline = hex(0xCDD3DE)
	p.OutlineVariant = hex(0xE2E6ED)
	p.Primary = hex(0x0A7FC2)
	p.PrimaryLight = hex(0x3DA3DD)
	p.PrimaryDark = hex(0x075F92)
	p.OnPrimary = hex(0xFFFFFF)
	p.Secondary = hex(0x7048E8)
	p.Success = hex(0x12935F)
	p.Warning = hex(0xC77700)
	p.Error = hex(0xD3264A)
	p.Info = hex(0x0A7FC2)
	return th
}

// appTheme is one entry in the theme picker.
type appTheme struct {
	Name  string
	Build func() *theme.Theme
}

// appThemes lists Pingo's own themes first, then ImmyGo's built-ins.
var appThemes = []appTheme{
	{"Workbench Dark", workbenchDark},
	{"Workbench Light", workbenchLight},
	{"Nord Dark", theme.NordDark},
	{"Nord Light", theme.NordLight},
	{"Catppuccin Mocha", theme.CatppuccinMocha},
	{"Catppuccin Latte", theme.CatppuccinLatte},
	{"Solarized Dark", theme.SolarizedDark},
	{"Solarized Light", theme.SolarizedLight},
	{"Material Dark", theme.MaterialDark},
	{"Material Light", theme.MaterialLight},
	{"Fluent Dark", theme.FluentDark},
	{"Fluent Light", theme.FluentLight},
}

func themeNames() []string {
	names := make([]string, len(appThemes))
	for i, t := range appThemes {
		names[i] = t.Name
	}
	return names
}

// curTheme returns the active theme for code that builds declarative views
// (the build function itself has no *theme.Theme parameter).
func curTheme() *theme.Theme { return themeRefVal.Get() }

// ─── Colour helpers ──────────────────────────────────────────────────

func hex(v uint32) color.NRGBA {
	return color.NRGBA{R: uint8(v >> 16), G: uint8(v >> 8), B: uint8(v), A: 0xFF}
}

func alpha(c color.NRGBA, a uint8) color.NRGBA { c.A = a; return c }

// luminance is the perceived brightness of c in [0,1].
func luminance(c color.NRGBA) float64 {
	return (0.299*float64(c.R) + 0.587*float64(c.G) + 0.114*float64(c.B)) / 255
}

// isDarkTheme reports whether the theme draws light text on a dark background.
func isDarkTheme(t *theme.Theme) bool { return luminance(t.Palette.Background) < 0.5 }

// onColor returns black or white, whichever reads better on c.
func onColor(c color.NRGBA) color.NRGBA {
	if luminance(c) > 0.6 {
		return hex(0x0B0E14)
	}
	return hex(0xFFFFFF)
}

// mix blends a toward b by t (0 = a, 1 = b).
func mix(a, b color.NRGBA, t float64) color.NRGBA {
	l := func(x, y uint8) uint8 { return uint8(float64(x) + (float64(y)-float64(x))*t) }
	return color.NRGBA{R: l(a.R, b.R), G: l(a.G, b.G), B: l(a.B, b.B), A: l(a.A, b.A)}
}

// ─── Semantic tokens ─────────────────────────────────────────────────

// categoryColor is the accent for a peripheral category: bright on dark
// themes, deeper on light ones so it keeps contrast.
func categoryColor(t *theme.Theme, cat string) color.NRGBA {
	type pair struct{ dark, light uint32 }
	m := map[string]pair{
		"SPI":   {0xFF9F43, 0xD46B00},
		"I2C":   {0x4DA3FF, 0x1E6FD9},
		"UART":  {0x3DDC97, 0x12935F},
		"PWM":   {0xB18CFF, 0x7048E8},
		"ADC":   {0xFF6B8B, 0xD6335A},
		"DAC":   {0xFF7AD9, 0xC2359F},
		"Touch": {0xE6B873, 0x9A6A2A},
		"CAN":   {0x8C9EFF, 0x3F51B5},
		"PIO":   {0x2DD4BF, 0x0F9488},
	}
	p, ok := m[cat]
	if !ok {
		return mutedText(t)
	}
	if isDarkTheme(t) {
		return hex(p.dark)
	}
	return hex(p.light)
}

// Pin roles.
func powerColor(t *theme.Theme) color.NRGBA   { return t.Palette.Error }
func groundColor(t *theme.Theme) color.NRGBA  { return mutedText(t) }
func specialColor(t *theme.Theme) color.NRGBA { return mix(t.Palette.Warning, t.Palette.OnSurface, 0.35) }
func cautionColor(t *theme.Theme) color.NRGBA { return t.Palette.Warning }
func eligibleColor(t *theme.Theme) color.NRGBA {
	return t.Palette.Primary
}
func mutedText(t *theme.Theme) color.NRGBA {
	return mix(t.Palette.OnSurface, t.Palette.Surface, 0.45)
}
func faintText(t *theme.Theme) color.NRGBA {
	return mix(t.Palette.OnSurface, t.Palette.Surface, 0.7)
}

// pinTypeColor is the text colour for a pin that isn't assigned or
// highlighted.
func pinTypeColor(t *theme.Theme, p pindata.Pin) color.NRGBA {
	switch {
	case p.IsGround:
		return groundColor(t)
	case p.IsPower:
		return powerColor(t)
	case p.IsSpecial:
		return specialColor(t)
	case len(p.Warnings) > 0:
		return cautionColor(t)
	default:
		return t.Palette.OnSurface
	}
}

// Canvas behind the board diagram: a touch darker than the panels.
func canvasColor(t *theme.Theme) color.NRGBA {
	if isDarkTheme(t) {
		return mix(t.Palette.Background, hex(0x000000), 0.25)
	}
	return t.Palette.Background
}
func canvasDotColor(t *theme.Theme) color.NRGBA { return alpha(t.Palette.OnSurface, 28) }
