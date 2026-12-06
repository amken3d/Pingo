// ┌──────────────────────────────────────────────────────────────────────┐
// │  chat_view.go — Custom Chat View with Selectable Text              │
// │                                                                    │
// │  Replaces the default ChatPanel.Layout() with a version that uses  │
// │  read-only giowidget.Editor for each message, enabling text        │
// │  selection and copy-to-clipboard.                                  │
// └──────────────────────────────────────────────────────────────────────┘
package main

import (
	"image"
	"image/color"
	"strings"
	"time"

	"gioui.org/f32"
	"gioui.org/font"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/text"
	"gioui.org/unit"
	giowidget "gioui.org/widget"
	"gioui.org/widget/material"

	"github.com/amken3d/immygo/ai"
	"github.com/amken3d/immygo/theme"
	"github.com/amken3d/immygo/ui"
)

// chatMsgEditors holds persistent read-only editors for chat messages.
// Grows dynamically as messages arrive.
var chatMsgEditors []*giowidget.Editor

// chatScrollList is a persistent scroll list for the chat messages area.
var chatScrollList = func() *giowidget.List {
	l := &giowidget.List{}
	l.Axis = layout.Vertical
	return l
}()

// ensureChatEditors grows the editor slice to match the message count.
func ensureChatEditors(n int) {
	for len(chatMsgEditors) < n {
		ed := &giowidget.Editor{}
		ed.ReadOnly = true
		ed.SingleLine = false
		chatMsgEditors = append(chatMsgEditors, ed)
	}
}

// selectableChatView returns a ui.View that renders the chat panel
// with selectable text in message bubbles.
func selectableChatView() ui.View {
	return ui.ViewFunc(func(gtx layout.Context, th *theme.Theme) layout.Dimensions {
		// Process input events (submit, send button click).
		for {
			ev, ok := chatPanel.Input.Update(gtx)
			if !ok {
				break
			}
			if _, ok := ev.(giowidget.SubmitEvent); ok {
				text := chatPanel.Input.Text()
				if text != "" {
					chatPanel.Input.SetText("")
					chatPanel.SendMessage(text)
				}
			}
		}
		if chatPanel.SendBtn.Clicked(gtx) {
			text := chatPanel.Input.Text()
			if text != "" {
				chatPanel.Input.SetText("")
				chatPanel.SendMessage(text)
			}
		}

		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			// Scrollable message area fills the space above the input.
			layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
				// Messages is public; reads from the UI goroutine are safe
				// as the original Layout() also reads directly in the same context.
				msgs := make([]ai.Message, len(chatPanel.Messages))
				copy(msgs, chatPanel.Messages)

				n := len(msgs)
				ensureChatEditors(n)

				// ImmyGo ≥ v0.1.7 redraws on demand: frames are drawn only
				// for input, State changes, ui.Post or an invalidate. The AI
				// reply is appended to chatPanel.Messages on a background
				// goroutine, which triggers none of those. The stock
				// ChatPanel.Layout polls while a reply is pending; since we
				// replaced it, do the same here — keep asking Gio for a frame
				// every 100ms until the newest message is no longer the
				// user's (i.e. the reply or an error has arrived).
				if n > 0 && msgs[n-1].Role == ai.RoleUser {
					gtx.Execute(op.InvalidateCmd{At: gtx.Now.Add(100 * time.Millisecond)})
				}

				if n == 0 {
					return layoutChatEmpty(gtx, th)
				}

				// Oldest first, like any chat; ScrollToEnd keeps the
				// newest message in view as replies arrive.
				chatScrollList.ScrollToEnd = true
				return chatScrollList.Layout(gtx, n, func(gtx layout.Context, index int) layout.Dimensions {
					msg := msgs[index]
					ed := chatMsgEditors[index]

					// Sync editor text if message content changed. The
					// "[Board: …]" prefix askAI adds is for the model only.
					shown := msg.Content
					if msg.Role == ai.RoleUser && strings.HasPrefix(shown, "[Board:") {
						if _, rest, ok := strings.Cut(shown, "] "); ok {
							shown = rest
						}
					}
					if ed.Text() != shown {
						ed.SetText(shown)
					}

					inset := layout.Inset{Top: unit.Dp(4), Bottom: unit.Dp(4)}
					return inset.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
						return layoutSelectableBubble(gtx, th, ed, msg.Role == ai.RoleUser)
					})
				})
			}),
			layout.Rigid(layout.Spacer{Height: unit.Dp(8)}.Layout),
			// Input bar at the bottom.
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return layoutChatInput(gtx, th)
			}),
		)
	})
}

// layoutSelectableBubble renders a chat bubble with a read-only selectable editor.
func layoutSelectableBubble(gtx layout.Context, th *theme.Theme, ed *giowidget.Editor, isUser bool) layout.Dimensions {
	maxW := gtx.Constraints.Max.X * 85 / 100

	var bgColor, fgColor color.NRGBA
	radius := 12

	if isUser {
		bgColor = th.Palette.Primary
		fgColor = th.Palette.OnPrimary
	} else {
		bgColor = th.Palette.SurfaceVariant
		fgColor = th.Palette.OnSurface
		radius = 10
	}

	// User messages hug the right edge, replies the left.
	spacing := layout.SpaceEnd
	if isUser {
		spacing = layout.SpaceStart
	}
	return layout.Flex{
		Axis:    layout.Horizontal,
		Spacing: spacing,
	}.Layout(gtx,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Max.X = maxW

			return layout.Stack{}.Layout(gtx,
				layout.Expanded(func(gtx layout.Context) layout.Dimensions {
					size := gtx.Constraints.Min
					rr := clip.UniformRRect(image.Rectangle{Max: size}, radius)
					defer rr.Push(gtx.Ops).Pop()
					paint.ColorOp{Color: bgColor}.Add(gtx.Ops)
					paint.PaintOp{}.Add(gtx.Ops)
					return layout.Dimensions{Size: size}
				}),
				layout.Stacked(func(gtx layout.Context) layout.Dimensions {
					inset := layout.UniformInset(unit.Dp(12))
					return inset.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
						selectColor := theme.WithAlpha(th.Palette.Primary, 60)
						return ed.Layout(gtx, th.Shaper, font.Font{}, th.Typo.BodyMedium.Size, colorMaterial(gtx.Ops, fgColor), colorMaterial(gtx.Ops, selectColor))
					})
				}),
			)
		}),
	)
}

// colorMaterial records a paint color on the given ops and returns it as a CallOp.
func colorMaterial(ops *op.Ops, c color.NRGBA) op.CallOp {
	m := op.Record(ops)
	paint.ColorOp{Color: c}.Add(ops)
	return m.Stop()
}

// layoutChatInput renders the chat input: a rounded field with a
// placeholder and a round send button.
func layoutChatInput(gtx layout.Context, th *theme.Theme) layout.Dimensions {
	return layout.Stack{}.Layout(gtx,
		layout.Expanded(func(gtx layout.Context) layout.Dimensions {
			size := gtx.Constraints.Min
			rr := clip.UniformRRect(image.Rectangle{Max: size}, gtx.Dp(20))
			paint.FillShape(gtx.Ops, th.Palette.SurfaceVariant, rr.Op(gtx.Ops))
			paint.FillShape(gtx.Ops, th.Palette.OutlineVariant, clip.Stroke{Path: rr.Path(gtx.Ops), Width: float32(gtx.Dp(1))}.Op())
			return layout.Dimensions{Size: size}
		}),
		layout.Stacked(func(gtx layout.Context) layout.Dimensions {
			inset := layout.Inset{Top: unit.Dp(4), Bottom: unit.Dp(4), Left: unit.Dp(14), Right: unit.Dp(4)}
			return inset.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				selectColor := theme.WithAlpha(th.Palette.Primary, 60)
				return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
					layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
						// A raw Gio editor has no placeholder, so draw one
						// underneath while it is empty.
						if chatPanel.Input.Len() == 0 {
							l := material.Label(materialTheme(th), th.Typo.BodyMedium.Size, "Ask about pins…")
							l.Color = faintText(th)
							m := op.Record(gtx.Ops)
							l.Layout(gtx)
							m.Stop().Add(gtx.Ops)
						}
						return chatPanel.Input.Layout(gtx, th.Shaper, font.Font{}, th.Typo.BodyMedium.Size, colorMaterial(gtx.Ops, th.Palette.OnSurface), colorMaterial(gtx.Ops, selectColor))
					}),
					layout.Rigid(layout.Spacer{Width: unit.Dp(8)}.Layout),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						size := image.Pt(gtx.Dp(32), gtx.Dp(32))
						return chatPanel.SendBtn.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
							paint.FillShape(gtx.Ops, th.Palette.Primary, clip.UniformRRect(image.Rectangle{Max: size}, size.X/2).Op(gtx.Ops))

							// Up-arrow glyph.
							arrowOff := op.Offset(image.Pt(size.X/2-gtx.Dp(5), size.Y/2-gtx.Dp(5))).Push(gtx.Ops)
							s := float32(gtx.Dp(10))
							var p clip.Path
							p.Begin(gtx.Ops)
							p.MoveTo(f32.Pt(0, s*0.55))
							p.LineTo(f32.Pt(s/2, 0))
							p.LineTo(f32.Pt(s, s*0.55))
							p.MoveTo(f32.Pt(s/2, 0))
							p.LineTo(f32.Pt(s/2, s))
							paint.FillShape(gtx.Ops, th.Palette.OnPrimary, clip.Stroke{Path: p.End(), Width: float32(gtx.Dp(2))}.Op())
							arrowOff.Pop()
							return layout.Dimensions{Size: size}
						})
					}),
				)
			})
		}),
	)
}

// layoutChatEmpty is shown before the first message.
func layoutChatEmpty(gtx layout.Context, th *theme.Theme) layout.Dimensions {
	l := material.Label(materialTheme(th), unit.Sp(12), "Ask a question, or use a quick action above. Suggestions in the reply can be applied with \"Apply AI\".")
	l.Color = mutedText(th)
	l.Alignment = text.Middle
	return layout.Inset{Top: unit.Dp(24), Left: unit.Dp(12), Right: unit.Dp(12)}.Layout(gtx, l.Layout)
}
