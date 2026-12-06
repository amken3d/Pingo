// ┌──────────────────────────────────────────────────────────────────────┐
// │  board_render.go — Drawing Any Dev Board in Code (Escape Hatch)    │
// │                                                                    │
// │  Demonstrates:                                                     │
// │  • ui.ViewFunc + raw Gio ops to draw a board from data, not art    │
// │  • clip.UniformRRect / clip.Ellipse + paint.FillShape for shapes   │
// │  • A single mm→px scale so drawing, pads and labels always line up │
// │  • Per-pin widget.Clickable kept at package level (pinClickables)  │
// │                                                                    │
// │  Why: the first version of Pingo positioned labels against one     │
// │  SVG (the Pico) using constants measured from that file. That does │
// │  not scale to a dozen boards. Here every board is described by its │
// │  size in millimetres, where its first pin sits, and which pins are │
// │  on which side (pindata.BoardSpec.HeaderSides). The Pico still     │
// │  shows its SVG artwork; every other board is drawn procedurally.  │
// │                                                                    │
// │  ImmyGo's stacks can't place a label at "pin 7's Y coordinate", so │
// │  this is exactly the job ViewFunc exists for.                      │
// └──────────────────────────────────────────────────────────────────────┘
package main

import (
	"fmt"
	"image"
	"image/color"

	"gioui.org/f32"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/text"
	"gioui.org/widget/material"

	"github.com/amken3d/Pingo/pindata"
	"github.com/amken3d/immygo/theme"
)

const (
	headerPitchMM = 2.54 // 0.1" — every board here uses standard pitch
	pitchDp       = 22   // on-screen distance between two header pins
	labelColW     = 280  // max dp width of each label column
)

// Board colours per family (PCB solder mask).
var pcbColors = map[pindata.Family]color.NRGBA{
	pindata.FamilyRP:     {R: 0x1E, G: 0x6B, B: 0x3A, A: 0xFF},
	pindata.FamilyTeensy: {R: 0x1F, G: 0x5E, B: 0x2E, A: 0xFF},
	pindata.FamilyESP32:  {R: 0x22, G: 0x22, B: 0x26, A: 0xFF},
}

var (
	padGold   = color.NRGBA{R: 0xD4, G: 0xA0, B: 0x17, A: 0xFF}
	padHole   = color.NRGBA{R: 0x30, G: 0x24, B: 0x08, A: 0xFF}
	metalGrey = color.NRGBA{R: 0xC4, G: 0xC6, B: 0xCC, A: 0xFF}
	silkWhite = color.NRGBA{R: 0xF2, G: 0xF2, B: 0xF2, A: 0xFF}
)

// materialTheme returns a Gio material.Theme that shares ImmyGo's text
// shaper, for code that draws Gio material labels inside a ViewFunc.
//
// Why not material.NewTheme()? In Gio v0.10 it comes with an empty
// text.Shaper: no bundled fonts, only system fonts found at runtime.
// Where none resolve, every label is silently blank — and a new shaper
// per frame also rescans the system fonts every frame. ImmyGo's theme
// already holds a shaper loaded with the Go fonts, so reuse that one.
func materialTheme(th *theme.Theme) *material.Theme {
	if sharedMaterial == nil {
		sharedMaterial = material.NewTheme()
	}
	sharedMaterial.Shaper = th.Shaper
	return sharedMaterial
}

// sharedMaterial is reused across frames (only touched on the UI goroutine).
var sharedMaterial *material.Theme

// layoutHeaderDiagram draws a two-header dev board with interactive pin
// labels on both sides and, below it, any extra solder pads.
func layoutHeaderDiagram(gtx layout.Context, th *theme.Theme, spec pindata.BoardSpec) layout.Dimensions {
	leftPins, rightPins, extraPins := spec.HeaderSides()

	// One scale for everything: px per millimetre.
	mm := float64(gtx.Dp(pitchDp)) / headerPitchMM
	px := func(v float64) int { return int(v * mm) }

	boardW, boardH := px(spec.BoardWMM), px(spec.BoardLMM)
	gap := gtx.Dp(4)
	labelH := gtx.Dp(16)

	labelW := (gtx.Constraints.Max.X - boardW) / 2
	labelW = max(min(labelW, gtx.Dp(labelColW)), gtx.Dp(80))
	totalW := labelW + boardW + labelW

	pinY := func(i int) int { return px(spec.FirstPinMM + float64(i)*headerPitchMM) }
	padInset := px(1.27 + 0.3) // pad centre distance from the board edge

	// ── Board ───────────────────────────────────────────────────────
	board := image.Rect(labelW, 0, labelW+boardW, boardH)
	if img := boardImage(spec.Board); img != nil {
		drawImageInRect(gtx.Ops, img, board)
	} else {
		drawDevBoard(gtx, th, spec, board, mm)
		for i := range leftPins {
			drawPad(gtx.Ops, image.Pt(board.Min.X+padInset, pinY(i)), px(0.85), i == 0)
		}
		for i := range rightPins {
			drawPad(gtx.Ops, image.Pt(board.Max.X-padInset, pinY(i)), px(0.85), false)
		}
	}

	matTh := materialTheme(th)

	// ── Header labels ───────────────────────────────────────────────
	for i, p := range leftPins {
		layoutPinLabel(gtx, matTh, p, image.Pt(0, pinY(i)-labelH/2), labelW-gap, labelH, text.End)
	}
	for i, p := range rightPins {
		layoutPinLabel(gtx, matTh, p, image.Pt(labelW+boardW+gap, pinY(i)-labelH/2), labelW-gap, labelH, text.Start)
	}

	// Connector ticks between labels and the board edge.
	tick := color.NRGBA{R: 160, G: 160, B: 160, A: 180}
	for i := range leftPins {
		drawHLine(gtx.Ops, labelW-gap, pinY(i), labelW, tick)
	}
	for i := range rightPins {
		drawHLine(gtx.Ops, labelW+boardW, pinY(i), labelW+boardW+gap, tick)
	}

	// Pin numbers printed on the board next to each pad.
	numW := gtx.Dp(28)
	for i, p := range leftPins {
		num := headerPinNumber(spec, p, i)
		off := op.Offset(image.Pt(board.Min.X+padInset+px(1.1), pinY(i)-labelH/2)).Push(gtx.Ops)
		cg := gtx
		cg.Constraints = layout.Exact(image.Pt(numW, labelH))
		makePinLabel(matTh, num, text.Start, silkWhite).Layout(cg)
		off.Pop()
	}
	for i, p := range rightPins {
		num := headerPinNumber(spec, p, i)
		off := op.Offset(image.Pt(board.Max.X-padInset-px(1.1)-numW, pinY(i)-labelH/2)).Push(gtx.Ops)
		cg := gtx
		cg.Constraints = layout.Exact(image.Pt(numW, labelH))
		makePinLabel(matTh, num, text.End, silkWhite).Layout(cg)
		off.Pop()
	}

	totalH := boardH

	// ── Extra pads (e.g. Teensy bottom pads) ────────────────────────
	if len(extraPins) > 0 {
		y := boardH + gtx.Dp(16)
		off := op.Offset(image.Pt(labelW, y)).Push(gtx.Ops)
		cg := gtx
		cg.Constraints = layout.Exact(image.Pt(boardW, labelH))
		makePinLabel(matTh, "Bottom pads", text.Middle, color.NRGBA{R: 120, G: 120, B: 120, A: 255}).Layout(cg)
		off.Pop()
		y += labelH + gtx.Dp(6)

		row := gtx.Dp(pitchDp)
		for i, p := range extraPins {
			ry := y + (i/2)*row
			if i%2 == 0 {
				layoutPinLabel(gtx, matTh, p, image.Pt(0, ry), labelW+boardW/2-gap, labelH, text.End)
			} else {
				layoutPinLabel(gtx, matTh, p, image.Pt(labelW+boardW/2+gap, ry), labelW+boardW/2-gap, labelH, text.Start)
			}
		}
		totalH = y + ((len(extraPins)+1)/2)*row
	}

	return layout.Dimensions{Size: image.Pt(totalW, totalH)}
}

// layoutPinLabel draws one pin's label at pos. GPIO pins are clickable;
// every pin reports hover so the detail panel can describe it.
func layoutPinLabel(gtx layout.Context, matTh *material.Theme, p pindata.Pin, pos image.Point, w, h int, align text.Alignment) {
	idx := p.PhysicalPin - 1
	if idx < 0 || idx >= len(pinClickables) {
		return
	}
	off := op.Offset(pos).Push(gtx.Ops)
	defer off.Pop()

	cg := gtx
	cg.Constraints = layout.Exact(image.Pt(w, h))
	click := &pinClickables[idx]

	if p.IsGPIO {
		for click.Clicked(cg) {
			handlePinClick(p)
		}
	}
	click.Layout(cg, func(gtx layout.Context) layout.Dimensions {
		if p.IsGPIO {
			return makePinLabel(matTh, interactivePinText(p), align, interactivePinColor(p)).Layout(gtx)
		}
		return makePinLabel(matTh, formatPinLabel(p), align, colorForPin(p)).Layout(gtx)
	})
	if click.Hovered() {
		setHoverPin(gtx, p)
	}
}

// setHoverPin records the pin under the cursor for the detail panel.
//
// The panel is laid out above the diagram, so in this frame it has
// already drawn the previous value. Since ImmyGo v0.1.7 only redraws on
// demand, nothing would draw the next frame — so when the hovered pin
// changes we ask Gio for one more frame (op.InvalidateCmd).
func setHoverPin(gtx layout.Context, p pindata.Pin) {
	if hp := currentHoverPin; hp != nil && hp.PhysicalPin == p.PhysicalPin && hp.Label == p.Label {
		return
	}
	pp := p
	currentHoverPin = &pp
	gtx.Execute(op.InvalidateCmd{})
}

// headerPinNumber is the number printed next to a pad: the physical pin
// number for DIP layouts, or the position on its own header (J1/J3)
// for Espressif boards.
func headerPinNumber(spec pindata.BoardSpec, p pindata.Pin, sideIdx int) string {
	switch spec.Layout {
	case pindata.LayoutColumns:
		return fmt.Sprintf("%d", sideIdx+1)
	case pindata.LayoutRows:
		// Teensy users think in Arduino pin numbers, which the labels
		// already show; a physical index would only confuse.
		return ""
	}
	return fmt.Sprintf("%d", p.PhysicalPin)
}

// drawImageInRect paints img scaled to fill r.
func drawImageInRect(ops *op.Ops, img image.Image, r image.Rectangle) {
	b := img.Bounds()
	sx := float32(r.Dx()) / float32(b.Dx())
	sy := float32(r.Dy()) / float32(b.Dy())
	off := op.Offset(r.Min).Push(ops)
	aff := op.Affine(f32.NewAffine2D(sx, 0, 0, 0, sy, 0)).Push(ops)
	paint.NewImageOp(img).Add(ops)
	cl := clip.Rect(b).Push(ops)
	paint.PaintOp{}.Add(ops)
	cl.Pop()
	aff.Pop()
	off.Pop()
}

// drawDevBoard draws a stylised PCB: solder mask, the module or chip,
// and the USB connector, positioned from the board's real dimensions.
func drawDevBoard(gtx layout.Context, th *theme.Theme, spec pindata.BoardSpec, r image.Rectangle, mm float64) {
	ops := gtx.Ops
	px := func(v float64) int { return int(v * mm) }
	pcb, ok := pcbColors[spec.Family]
	if !ok {
		pcb = pcbColors[pindata.FamilyRP]
	}
	paint.FillShape(ops, pcb, clip.UniformRRect(r, px(1.2)).Op(ops))

	cx := r.Min.X + r.Dx()/2
	matTh := materialTheme(th)
	// Text stays between the two pad columns and their pin numbers.
	inset := px(6)
	if spec.Layout == pindata.LayoutRows { // no pin numbers printed on the board
		inset = px(2.5)
	}
	centred := func(s string, y, h int, c color.NRGBA) {
		off := op.Offset(image.Pt(r.Min.X+inset, y)).Push(ops)
		cg := gtx
		cg.Constraints = layout.Exact(image.Pt(r.Dx()-2*inset, h))
		lbl := material.Caption(matTh, s)
		lbl.Alignment = text.Middle
		lbl.Color = c
		lbl.MaxLines = 1
		lbl.Layout(cg)
		off.Pop()
	}
	usb := func(top bool) {
		w, h := px(8), px(5.5)
		y := r.Max.Y - h + px(1)
		if top {
			y = r.Min.Y - px(1)
		}
		paint.FillShape(ops, metalGrey, clip.UniformRRect(image.Rect(cx-w/2, y, cx+w/2, y+h), px(0.6)).Op(ops))
	}

	switch spec.Family {
	case pindata.FamilyESP32:
		// RF module: antenna keep-out at the top, metal shield below it.
		modW := min(px(18), r.Dx()-px(8))
		antH, canH := px(6), px(17)
		mx := cx - modW/2
		ant := image.Rect(mx, r.Min.Y+px(0.8), mx+modW, r.Min.Y+px(0.8)+antH)
		paint.FillShape(ops, color.NRGBA{R: 0x14, G: 0x3D, B: 0x2B, A: 0xFF}, clip.Rect(ant).Op())
		// Meandered antenna trace.
		trace := color.NRGBA{R: 0xB8, G: 0x92, B: 0x2E, A: 0xFF}
		for i := 0; i < 6; i++ {
			x := ant.Min.X + px(1.5) + i*(ant.Dx()-px(3))/6
			paint.FillShape(ops, trace, clip.Rect(image.Rect(x, ant.Min.Y+px(1), x+px(0.5), ant.Max.Y-px(1))).Op())
		}
		can := image.Rect(mx, ant.Max.Y, mx+modW, ant.Max.Y+canH)
		paint.FillShape(ops, metalGrey, clip.UniformRRect(can, px(0.6)).Op(ops))
		centred(spec.Chip, can.Min.Y+canH/2-px(2), px(4), color.NRGBA{R: 0x40, G: 0x40, B: 0x48, A: 0xFF})
		usb(false)
		// EN / BOOT buttons near the USB end.
		btn := px(3)
		for _, bx := range []int{cx - px(9), cx + px(9) - btn} {
			paint.FillShape(ops, color.NRGBA{R: 0x70, G: 0x70, B: 0x78, A: 0xFF},
				clip.Rect(image.Rect(bx, r.Max.Y-px(6), bx+btn, r.Max.Y-px(6)+btn)).Op())
		}

	case pindata.FamilyTeensy:
		usb(true)
		chip := px(10)
		cy := r.Min.Y + r.Dy()*45/100
		paint.FillShape(ops, color.NRGBA{R: 0x18, G: 0x18, B: 0x1A, A: 0xFF},
			clip.Rect(image.Rect(cx-chip/2, cy-chip/2, cx+chip/2, cy+chip/2)).Op())
		centred("i.MX RT", cy-px(2), px(4), silkWhite)
		// Program button.
		paint.FillShape(ops, silkWhite, clip.Rect(image.Rect(cx-px(2), r.Max.Y-px(5), cx+px(2), r.Max.Y-px(2))).Op())

	default:
		usb(true)
		chip := px(7)
		cy := r.Min.Y + r.Dy()/2
		paint.FillShape(ops, color.NRGBA{R: 0x18, G: 0x18, B: 0x1A, A: 0xFF},
			clip.Rect(image.Rect(cx-chip/2, cy-chip/2, cx+chip/2, cy+chip/2)).Op())
	}

	centred(spec.ShortName, r.Max.Y-px(10), px(4), silkWhite)
}

// drawPad draws a plated through-hole pad; pin 1 gets a square pad.
func drawPad(ops *op.Ops, c image.Point, radius int, square bool) {
	outer := image.Rect(c.X-radius, c.Y-radius, c.X+radius, c.Y+radius)
	if square {
		paint.FillShape(ops, padGold, clip.Rect(outer).Op())
	} else {
		paint.FillShape(ops, padGold, clip.Ellipse(outer).Op(ops))
	}
	h := radius / 2
	paint.FillShape(ops, padHole, clip.Ellipse(image.Rect(c.X-h, c.Y-h, c.X+h, c.Y+h)).Op(ops))
}
