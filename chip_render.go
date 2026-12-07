// ┌──────────────────────────────────────────────────────────────────────┐
// │  chip_render.go — Bare Chip (QFN) Diagram                          │
// │                                                                    │
// │  Draws a QFN package with pins on all four sides using Gio ops.    │
// │  Pin colours come from pinVisual (pin_style.go), the same source   │
// │  as the dev-board pills, so both views show the same states.       │
// └──────────────────────────────────────────────────────────────────────┘
package main

import (
	"fmt"
	"image"

	"gioui.org/font"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/text"
	"gioui.org/unit"
	"gioui.org/widget/material"

	"github.com/amken3d/immygo/theme"

	"github.com/amken3d/Pingo/pindata"
)

// layoutChipDiagram renders a QFN package, centred in the canvas.
func layoutChipDiagram(gtx layout.Context, th *theme.Theme, spec pindata.BoardSpec) layout.Dimensions {
	pins := spec.Pins
	n := len(pins)

	pinThick, pinLen := gtx.Dp(26), gtx.Dp(40)
	if n > 60 {
		pinThick, pinLen = gtx.Dp(21), gtx.Dp(36)
	}
	perSide := n / 4
	body := perSide * pinThick
	total := pinLen + body + pinLen
	margin := gtx.Dp(32)

	originX := max((gtx.Constraints.Max.X-total)/2, 0)
	origin := op.Offset(image.Pt(originX, margin)).Push(gtx.Ops)
	defer origin.Pop()

	matTh := materialTheme(th)

	// ── Package body with shadow ────────────────────────────────────
	bodyR := image.Rect(pinLen, pinLen, pinLen+body, pinLen+body)
	for i, a := range []uint8{40, 26, 14} {
		d := gtx.Dp(unit.Dp(3 + 3*i))
		paint.FillShape(gtx.Ops, alpha(hex(0), a), clip.UniformRRect(bodyR.Add(image.Pt(0, d/2)).Inset(-d/2), gtx.Dp(8)+d).Op(gtx.Ops))
	}
	bodyColor := hex(0x1C1E23)
	paint.FillShape(gtx.Ops, bodyColor, clip.UniformRRect(bodyR, gtx.Dp(8)).Op(gtx.Ops))
	paint.FillShape(gtx.Ops, alpha(hex(0xFFFFFF), 18),
		clip.Stroke{Path: clip.UniformRRect(bodyR, gtx.Dp(8)).Path(gtx.Ops), Width: float32(gtx.Dp(1))}.Op())

	// Pin-1 marker.
	dot := gtx.Dp(5)
	c := bodyR.Min.Add(image.Pt(gtx.Dp(16), gtx.Dp(16)))
	paint.FillShape(gtx.Ops, alpha(hex(0xFFFFFF), 90), clip.Ellipse(image.Rect(c.X-dot, c.Y-dot, c.X+dot, c.Y+dot)).Op(gtx.Ops))

	// Chip and package names.
	centre := func(s string, y int, size unit.Sp, w font.Weight, col uint8) {
		off := op.Offset(image.Pt(bodyR.Min.X, y)).Push(gtx.Ops)
		cg := gtx
		cg.Constraints = layout.Exact(image.Pt(body, gtx.Dp(28)))
		l := material.Label(matTh, size, s)
		l.Alignment = text.Middle
		l.Font.Weight = w
		l.Color = alpha(hex(0xFFFFFF), col)
		l.Layout(cg)
		off.Pop()
	}
	mid := bodyR.Min.Y + body/2
	centre(spec.Chip, mid-gtx.Dp(26), 20, font.SemiBold, 220)
	centre(chipPackageName(spec.Board)+"  ·  "+fmt.Sprintf("%d pins", n), mid+gtx.Dp(4), 12, font.Medium, 130)

	// ── Pins: top L→R, right T→B, bottom R→L, left B→T ──────────────
	for i, p := range pins {
		side, k := i/perSide, i%perSide
		var r image.Rectangle
		switch side {
		case 0:
			x := pinLen + k*pinThick
			r = image.Rect(x, 0, x+pinThick, pinLen)
		case 1:
			y := pinLen + k*pinThick
			r = image.Rect(pinLen+body, y, total, y+pinThick)
		case 2:
			x := pinLen + (perSide-1-k)*pinThick
			r = image.Rect(x, pinLen+body, x+pinThick, total)
		default:
			y := pinLen + (perSide-1-k)*pinThick
			r = image.Rect(0, y, pinLen, y+pinThick)
		}
		drawChipPin(gtx, th, matTh, p, r.Inset(gtx.Dp(1)))
	}

	return layout.Dimensions{Size: image.Pt(originX+total, total+2*margin)}
}

// drawChipPin draws one pin cell; GPIO cells are clickable and every
// cell reports hover to the inspector.
func drawChipPin(gtx layout.Context, th *theme.Theme, matTh *material.Theme, p pindata.Pin, r image.Rectangle) {
	idx := p.PhysicalPin - 1
	if idx < 0 || idx >= len(pinClickables) {
		return
	}
	look := pinVisual(th, p)
	bg, fg := look.Bg, look.Fg
	if bg.A == 0 {
		// Non-GPIO and dimmed pins: tint the cell with the text colour.
		bg = alpha(fg, 40)
	}
	if !p.IsGPIO || bg == th.Palette.SurfaceVariant {
		bg = mix(th.Palette.SurfaceVariant, fg, 0.18)
	}

	off := op.Offset(r.Min).Push(gtx.Ops)
	defer off.Pop()
	cg := gtx
	cg.Constraints = layout.Exact(r.Size())
	click := &pinClickables[idx]
	if p.IsGPIO {
		for click.Clicked(cg) {
			handlePinClick(p)
		}
	}
	click.Layout(cg, func(gtx layout.Context) layout.Dimensions {
		rr := clip.UniformRRect(image.Rectangle{Max: r.Size()}, gtx.Dp(3))
		paint.FillShape(gtx.Ops, bg, rr.Op(gtx.Ops))
		if look.Border.A > 0 || click.Hovered() {
			bc := look.Border
			if click.Hovered() {
				bc = th.Palette.OnSurface
			}
			paint.FillShape(gtx.Ops, bc, clip.Stroke{Path: rr.Path(gtx.Ops), Width: float32(gtx.Dp(1))}.Op())
		}
		l := material.Label(matTh, unit.Sp(10), chipPinLabel(p))
		l.Alignment = text.Middle
		l.Font.Weight = font.SemiBold
		l.MaxLines = 1
		l.Color = fg
		if look.Bg.A == 255 { // assigned: solid fill
			l.Color = onColor(look.Bg)
		}
		m := op.Record(gtx.Ops)
		d := l.Layout(gtx)
		call := m.Stop()
		t := op.Offset(image.Pt(0, (gtx.Constraints.Max.Y-d.Size.Y)/2)).Push(gtx.Ops)
		call.Add(gtx.Ops)
		t.Pop()
		return layout.Dimensions{Size: gtx.Constraints.Max}
	})
	if click.Hovered() {
		setHoverPin(gtx, p)
	}
}

// chipPinLabel is the short text on a QFN cell.
func chipPinLabel(p pindata.Pin) string {
	switch {
	case p.IsGPIO:
		return fmt.Sprintf("%d", p.GPIO)
	case p.IsGround:
		return "G"
	case len(p.Label) > 3:
		return p.Label[:3]
	}
	return p.Label
}

func chipPackageName(b pindata.Board) string {
	switch b {
	case pindata.RP2040Chip:
		return "QFN-56"
	case pindata.RP2350AChip:
		return "QFN-60"
	case pindata.RP2350BChip:
		return "QFN-80"
	}
	return ""
}
