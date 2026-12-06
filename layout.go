// ┌──────────────────────────────────────────────────────────────────────┐
// │  layout.go — App Shell: Top Bar, Nav Rail, Page Routing            │
// │                                                                    │
// │  Demonstrates:                                                     │
// │  • Composing a custom shell from stacks instead of AppBar/SideNav  │
// │  • ui.Icon vector icons + Style(...).OnTap for a nav rail          │
// │  • Theme-driven colours via curTheme() (tokens.go)                 │
// │  • ui.Layout(gtx, th, view) — laying out a View from Gio code,     │
// │    used here to make a panel fill the full height                  │
// │  • Page routing with a plain Go switch statement                   │
// │                                                                    │
// │  Layout:                                                           │
// │                                                                    │
// │    ┌──────────────── top bar ────────────────┐                     │
// │    │ [P] Pingo      Board [▾]   Theme [▾]   │                     │
// │    ├────┬────────────────────────────────────┤                     │
// │    │rail│            page                    │                     │
// │    └────┴────────────────────────────────────┘                     │
// └──────────────────────────────────────────────────────────────────────┘
package main

import (
	"image"
	"image/color"

	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/unit"

	"github.com/amken3d/immygo/theme"
	"github.com/amken3d/immygo/ui"
	"github.com/amken3d/immygo/widget"
)

// buildApp constructs the top-level View tree. It is called every frame.
func buildApp() ui.View {
	t := curTheme()
	// Structural stacks use Spacing(0): ImmyGo stacks default to 8dp
	// gaps, which would show as dark seams between the panels.
	return ui.Style(ui.VStack(
		topBar(t),
		hline(),
		ui.Flex(1, ui.HStack(
			fillHeight(t.Palette.Surface, navRail(t)),
			vline(),
			ui.Flex(1, pageContent()),
		).Spacing(0)),
	).Spacing(0)).Background(t.Palette.Background)
}

// topBar is the branded header with the board and theme pickers.
func topBar(t *theme.Theme) ui.View {
	brand := ui.Style(ui.Centered(ui.Text("P").Bold().Color(t.Palette.OnPrimary))).
		Size(30, 30).Background(t.Palette.Primary).Rounded(8)

	return ui.Style(ui.HStack(
		brand,
		ui.FixedSpacer(10, 0),
		ui.VStack(
			ui.Text("Pingo").Bold(),
			ui.Text("Microcontroller pin planner").Small().Color(mutedText(t)),
		),
		ui.Spacer(),
		overline(t, "BOARD"),
		ui.FixedSpacer(8, 0),
		boardDropdown,
		ui.FixedSpacer(20, 0),
		overline(t, "THEME"),
		ui.FixedSpacer(8, 0),
		themeDropdown,
	).Spacing(0).Center()).PaddingXY(16, 8).Background(t.Palette.Surface)
}

// navRail is a compact vertical navigation with vector icons.
func navRail(t *theme.Theme) ui.View {
	return ui.Style(ui.VStack(
		navItem(t, widget.IconHome, "Pinout", 0),
		navItem(t, widget.IconCheck, "My Pins", 1),
		navItem(t, widget.IconSettings, "Settings", 2),
	).Spacing(6)).PaddingXY(8, 12)
}

func navItem(t *theme.Theme, icon widget.IconName, label string, idx int) ui.View {
	fg, bg := mutedText(t), alpha(t.Palette.Surface, 0)
	if currentPage == idx {
		fg, bg = t.Palette.Primary, alpha(t.Palette.Primary, 34)
	}
	content := ui.VStack(
		ui.Icon(icon).Size(22).Color(fg),
		ui.Text(label).Small().Color(fg),
	).Center().Spacing(4)
	return ui.Style(content).Width(64).PaddingXY(0, 10).Background(bg).Rounded(10).
		OnTap(func() { currentPage = idx })
}

// pageContent routes to the correct page based on currentPage.
func pageContent() ui.View {
	switch currentPage {
	case 1:
		return myPinsPage()
	case 2:
		return settingsPage()
	default:
		return pinoutPage()
	}
}

// ─── Small shared building blocks ────────────────────────────────────

// overline is a small, muted, upper-case section label.
func overline(t *theme.Theme, s string) ui.View {
	return ui.Text(s).Small().Color(mutedText(t))
}

// panel is a surface-coloured area with padding.
func panel(t *theme.Theme, child ui.View) *ui.Styled {
	return ui.Style(child).Padding(16).Background(t.Palette.Surface)
}

// card is a rounded, outlined block on a panel or page background.
func card(t *theme.Theme, child ui.View) *ui.Styled {
	return ui.Style(ui.Style(child).Padding(16).Background(t.Palette.Surface)).
		BorderRadius(1, t.Palette.OutlineVariant, 12)
}

// hline / vline are 1dp separators in the outline colour.
func hline() ui.View {
	return ui.ViewFunc(func(gtx layout.Context, th *theme.Theme) layout.Dimensions {
		sz := image.Pt(gtx.Constraints.Max.X, gtx.Dp(1))
		paint.FillShape(gtx.Ops, th.Palette.OutlineVariant, clip.Rect{Max: sz}.Op())
		return layout.Dimensions{Size: sz}
	})
}

func vline() ui.View {
	return ui.ViewFunc(func(gtx layout.Context, th *theme.Theme) layout.Dimensions {
		sz := image.Pt(gtx.Dp(1), gtx.Constraints.Max.Y)
		paint.FillShape(gtx.Ops, th.Palette.OutlineVariant, clip.Rect{Max: sz}.Op())
		return layout.Dimensions{Size: sz}
	})
}

// fillHeight paints bg down the full available height and lays v on top.
//
// ESCAPE HATCH: a VStack is only as tall as its content, and there is no
// declarative "fill height" modifier, so a Background() would stop where
// the content ends. In Gio we can paint the full-height background first,
// then use ui.Layout (ImmyGo v0.1.7) to lay out the declarative View.
func fillHeight(bg color.NRGBA, v ui.View) ui.View {
	return ui.ViewFunc(func(gtx layout.Context, th *theme.Theme) layout.Dimensions {
		m := op.Record(gtx.Ops)
		d := ui.Layout(gtx, th, v)
		call := m.Stop()
		size := image.Pt(d.Size.X, gtx.Constraints.Max.Y)
		paint.FillShape(gtx.Ops, bg, clip.Rect{Max: size}.Op())
		call.Add(gtx.Ops)
		return layout.Dimensions{Size: size}
	})
}

// fillWidth makes a view at least as wide as the space it is given, so
// cards line up whether their content is short or long.
func fillWidth(v ui.View) ui.View {
	return ui.ViewFunc(func(gtx layout.Context, th *theme.Theme) layout.Dimensions {
		gtx.Constraints.Min.X = gtx.Constraints.Max.X
		return ui.Layout(gtx, th, v)
	})
}

// cell gives a view an exact width but its natural height: a table
// column. (Style(v).Width only caps the width; short content stays short,
// which breaks column alignment.)
func cell(w unit.Dp, v ui.View) ui.View {
	return ui.ViewFunc(func(gtx layout.Context, th *theme.Theme) layout.Dimensions {
		px := gtx.Dp(w)
		gtx.Constraints.Min.X, gtx.Constraints.Max.X = px, px
		d := ui.Layout(gtx, th, v)
		d.Size.X = px
		return d
	})
}

// fixedWidth gives a view an exact width and the full available height.
func fixedWidth(w unit.Dp, v ui.View) ui.View {
	return ui.ViewFunc(func(gtx layout.Context, th *theme.Theme) layout.Dimensions {
		px := gtx.Dp(w)
		gtx.Constraints = layout.Exact(image.Pt(px, gtx.Constraints.Max.Y))
		return ui.Layout(gtx, th, v)
	})
}
