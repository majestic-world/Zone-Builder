package ui

import (
	"image"

	"gioui.org/font"
	"gioui.org/io/semantic"
	"gioui.org/io/system"
	"gioui.org/layout"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/unit"

	"zonebuilder/internal/locale"
	"zonebuilder/internal/ui/icon"
)

const titleBarHeight = unit.Dp(36)

// titleBar leaves the caption to Windows for dragging, snapping and
// double-clicks. Only the three buttons belong to the client area.
func (s *Shell) titleBar(gtx layout.Context) int {
	size := gtx.Constraints.Max
	size.Y = min(size.Y, gtx.Dp(titleBarHeight))
	gtx.Constraints = layout.Exact(size)
	defer clip.Rect{Max: size}.Push(gtx.Ops).Pop()
	bg := cardSurface
	bg.A = 0xff
	paint.Fill(gtx.Ops, bg)

	var maximize layout.Widget
	if s.Decorations.Maximized {
		maximize = s.windowButton(system.ActionMaximize, icon.Copy, locale.Text(s.Language, "ui.window.restore"))
	} else {
		maximize = s.windowButton(system.ActionMaximize, icon.Square, locale.Text(s.Language, "ui.window.maximize"))
	}
	layout.Flex{}.Layout(gtx,
		layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
			return s.Decorations.LayoutMove(gtx, s.caption)
		}),
		layout.Rigid(s.windowButton(system.ActionMinimize, icon.Minus, locale.Text(s.Language, "ui.window.minimize"))),
		layout.Rigid(maximize),
		layout.Rigid(s.windowButton(system.ActionClose, icon.X, locale.Text(s.Language, "ui.window.close"))),
	)
	paint.FillShape(gtx.Ops, hairline, clip.Rect(image.Rect(0, size.Y-1, size.X, size.Y)).Op())
	return size.Y
}

func (s *Shell) caption(gtx layout.Context) layout.Dimensions {
	size := gtx.Constraints.Max
	defer clip.Rect{Max: size}.Push(gtx.Ops).Pop()
	pad := gtx.Dp(12)
	gtx.Constraints.Max.X = max(0, size.X-2*pad)
	call, content := measure(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions { return logo.Layout(gtx, 22, white) }),
			layout.Rigid(layout.Spacer{Width: 8}.Layout),
			layout.Rigid(s.text(s.Title, bodySize, font.SemiBold, textColor, 1)),
			layout.Rigid(layout.Spacer{Width: 16}.Layout),
			layout.Rigid(s.text(locale.Text(s.Language, "ui.brand.subtitle"), smallSize, font.Normal, dimText, 1)),
		)
	})
	place(gtx, image.Pt(pad, (size.Y-content.Y)/2), call)
	return layout.Dimensions{Size: size}
}

func (s *Shell) windowButton(action system.Action, ic *icon.Icon, label string) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		c := s.Decorations.Clickable(action)
		gtx.Constraints = layout.Exact(image.Pt(gtx.Dp(46), gtx.Constraints.Max.Y))
		return c.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			semantic.LabelOp(label).Add(gtx.Ops)
			bg, _, ink := ghostButton.colors(c.Hovered(), c.Pressed())
			if action == system.ActionClose && (c.Hovered() || c.Pressed()) {
				bg, _, ink = dangerButton.colors(c.Hovered(), c.Pressed())
			}
			if bg.A != 0 {
				paint.FillShape(gtx.Ops, bg, clip.Rect{Max: gtx.Constraints.Max}.Op())
			}
			return layout.Center.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return ic.Layout(gtx, iconSize, ink)
			})
		})
	}
}
