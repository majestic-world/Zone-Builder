package ui

import (
	"image"

	"gioui.org/font"
	"gioui.org/io/semantic"
	"gioui.org/io/system"
	"gioui.org/layout"
	"gioui.org/op/clip"
	"gioui.org/unit"

	"zonebuilder/internal/locale"
	"zonebuilder/internal/ui/icon"
)

const (
	titleBarHeight = unit.Dp(48)
	// brandWidth is the window width from which the title bar spells out
	// the app's name and version beside the mark.
	brandWidth = unit.Dp(1000)
)

// barItem is one control placed along the title bar or the toolbar. While
// the pointer rests on click, tip shows under it.
type barItem struct {
	w     layout.Widget
	click clicker
	tip   string
}

// placeRow lays items out from x on, centred on a bar of height h, gap
// apart, and returns the x after the last one. top is the bar's y in the
// window, for the tooltips.
func (s *Shell) placeRow(gtx layout.Context, x, top, h, gap int, items []barItem) int {
	for i, it := range items {
		if i > 0 {
			x += gap
		}
		call, size := measure(gtx, it.w)
		place(gtx, image.Pt(x, (h-size.Y)/2), call)
		if it.click != nil && it.tip != "" && it.click.Hovered() {
			s.tip.point(gtx, it.click, it.tip, image.Pt(x, top+h))
		}
		x += size.X
	}
	return x
}

// rowWidth is the width placeRow gives items.
func rowWidth(gtx layout.Context, gap int, items []barItem) int {
	w := gap * max(0, len(items)-1)
	for _, it := range items {
		_, size := measure(gtx, it.w)
		w += size.X
	}
	return w
}

// barDivider separates groups of a bar.
func barDivider(gtx layout.Context) layout.Dimensions {
	size := image.Pt(gtx.Dp(9), gtx.Dp(20))
	fillRect(gtx, image.Rect(size.X/2, 0, size.X/2+gtx.Dp(1), size.Y), lineColor)
	return layout.Dimensions{Size: size}
}

// titleBar is the window's top bar: the brand, then in a mode Início and
// the project menu; on the right undo, redo and Compilar XML, the language
// and the window buttons. What lies between is the caption, left to
// Windows for dragging, snapping and double-clicks. It returns its height.
func (s *Shell) titleBar(gtx layout.Context) int {
	size := image.Pt(gtx.Constraints.Max.X, min(gtx.Constraints.Max.Y, gtx.Dp(titleBarHeight)))
	defer clip.Rect{Max: size}.Push(gtx.Ops).Pop()
	fillRect(gtx, image.Rectangle{Max: size}, backColor)
	gtx.Constraints = layout.Constraints{Max: size}
	gap := gtx.Dp(4)
	button := gtx.Dp(46)

	right := []barItem{{w: s.languageSelector}}
	if s.Mode != ModeHome {
		right = []barItem{
			{w: s.editorControls(s.iconToggle(&s.Undo, icon.Undo2, false)), click: &s.Undo, tip: locale.Text(s.Language, "ui.command.undo")},
			{w: s.editorControls(s.iconToggle(&s.Redo, icon.Redo2, false)), click: &s.Redo, tip: locale.Text(s.Language, "ui.command.redo")},
			{w: s.editorControls(s.button(&s.Compile, primaryButton, icon.CodeXML, locale.Text(s.Language, "ui.command.compile")))},
			{w: barDivider},
			{w: s.languageSelector},
		}
	}
	rightAt := size.X - 3*button - gtx.Dp(10) - rowWidth(gtx, gap, right)

	wide := size.X >= gtx.Dp(brandWidth)
	call, brand := measure(gtx, func(gtx layout.Context) layout.Dimensions { return s.brand(gtx, wide) })
	x := gtx.Dp(14)
	place(gtx, image.Pt(x, (size.Y-brand.Y)/2), call)
	moveArea(gtx, image.Rect(0, 0, x+brand.X, size.Y))
	x += brand.X + gtx.Dp(8)
	if s.Mode != ModeHome {
		left := []barItem{
			{w: s.iconToggle(&s.Home.Back, icon.House, false), click: &s.Home.Back, tip: locale.Text(s.Language, "ui.command.home")},
			{w: barDivider},
		}
		x = s.placeRow(gtx, x, 0, size.Y, gap, left)
		s.Project.anchor = image.Pt(x, size.Y-gtx.Dp(4))
		x = s.placeRow(gtx, x, 0, size.Y, gap, []barItem{{w: s.editorControls(s.projectButton)}})
	}
	moveArea(gtx, image.Rect(x, 0, max(x, rightAt), size.Y))
	s.placeRow(gtx, rightAt, 0, size.Y, gap, right)

	maximize := s.windowButton(system.ActionMaximize, icon.Square, locale.Text(s.Language, "ui.window.maximize"))
	if s.Decorations.Maximized {
		maximize = s.windowButton(system.ActionMaximize, icon.Copy, locale.Text(s.Language, "ui.window.restore"))
	}
	for i, w := range []layout.Widget{
		s.windowButton(system.ActionMinimize, icon.Minus, locale.Text(s.Language, "ui.window.minimize")),
		maximize,
		s.windowButton(system.ActionClose, icon.X, locale.Text(s.Language, "ui.window.close")),
	} {
		left := size.X - (3-i)*button
		region(gtx, image.Rect(left, 0, left+button, size.Y), w)
	}
	return size.Y
}

// moveArea hands r to Windows as the part of the caption that drags the
// window.
func moveArea(gtx layout.Context, r image.Rectangle) {
	defer clip.Rect(r).Push(gtx.Ops).Pop()
	system.ActionInputOp(system.ActionMove).Add(gtx.Ops)
}

// brand is the app's mark and, when wide, its name and version.
func (s *Shell) brand(gtx layout.Context, wide bool) layout.Dimensions {
	children := []layout.FlexChild{
		layout.Rigid(func(gtx layout.Context) layout.Dimensions { return logo.Layout(gtx, 24, white) }),
	}
	if wide {
		children = append(children,
			layout.Rigid(layout.Spacer{Width: unit.Dp(10)}.Layout),
			layout.Rigid(s.text("Zone Builder", titleSize, font.SemiBold, textColor, 1)),
			layout.Rigid(layout.Spacer{Width: unit.Dp(10)}.Layout),
			layout.Rigid(s.text(s.Version, bodySize, font.Normal, dimText, 1)),
		)
	}
	return layout.Flex{Alignment: layout.Middle}.Layout(gtx, children...)
}

// languageSelector switches the interface between Portuguese and English.
func (s *Shell) languageSelector(gtx layout.Context) layout.Dimensions {
	current := 0
	if s.Language == locale.En {
		current = 1
	}
	return s.segments(current, false, segment{&s.languageButtons[0], "PT-BR"}, segment{&s.languageButtons[1], "EN"})(gtx)
}

func (s *Shell) windowButton(action system.Action, ic *icon.Icon, label string) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		c := s.Decorations.Clickable(action)
		return c.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			semantic.LabelOp(label).Add(gtx.Ops)
			size := gtx.Constraints.Max
			bg, ink := ghostButton.colors(gtx, c)
			if action == system.ActionClose && (c.Hovered() || c.Pressed()) {
				bg, ink = closeColor, white
			}
			fillRect(gtx, image.Rectangle{Max: size}, bg)
			pointerCursor(gtx, size)
			return layout.Center.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return ic.Layout(gtx, iconSize, ink)
			})
		})
	}
}
