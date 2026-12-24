package ui

import (
	"image"

	"gioui.org/font"
	"gioui.org/layout"
	"gioui.org/unit"
	"gioui.org/widget"

	"zonebuilder/internal/locale"
	"zonebuilder/internal/ui/icon"
)

// Mode is what the window shows: the home screen, or one of the 2
// editors over the shared map, viewport, camera and project.
type Mode uint8

const (
	// ModeHome is the home screen: one option per editor.
	ModeHome Mode = iota
	// ModeZones is the zone editor ("Construir zonas").
	ModeZones
	// ModePopulate is the spawn area editor ("Popular zona").
	ModePopulate
)

// HomeScreen holds the home screen's 2 options and the title bar's Início
// button. It only collects input: ModeRequested reports the picks and the
// window loop switches Shell.Mode.
type HomeScreen struct {
	Zones, Populate widget.Clickable
	// Back is the title bar's Início button.
	Back widget.Clickable
	sink pointerSink
}

// ModeRequested reports the mode picked since the last call: a home
// card's, or ModeHome from Início.
func (s *Shell) ModeRequested(gtx layout.Context) (Mode, bool) {
	h := &s.Home
	switch {
	case h.Zones.Clicked(gtx):
		return ModeZones, true
	case h.Populate.Clicked(gtx):
		return ModePopulate, true
	case h.Back.Clicked(gtx):
		return ModeHome, true
	}
	return 0, false
}

// homeWidth is the width of the home screen's column.
const homeWidth = unit.Dp(560)

// homeScreen covers the viewport, and takes its pointer input, with the
// question of what to do and one row per editor.
func (s *Shell) homeScreen(gtx layout.Context) layout.Dimensions {
	size := gtx.Constraints.Max
	fillRect(gtx, image.Rectangle{Max: size}, backColor)
	s.Home.sink.add(gtx, size)
	h := &s.Home
	call, column := measure(gtx, func(gtx layout.Context) layout.Dimensions {
		w := min(gtx.Dp(homeWidth), size.X-2*gtx.Dp(floatMargin))
		gtx.Constraints.Min.X, gtx.Constraints.Max.X = w, w
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(s.text(locale.Text(s.Language, "spawn.home.title"), headingSize, font.SemiBold, textColor, 0)),
			layout.Rigid(layout.Spacer{Height: unit.Dp(6)}.Layout),
			layout.Rigid(s.text(locale.Text(s.Language, "ui.brand.subtitle"), bodySize, font.Normal, dimText, 1)),
			layout.Rigid(layout.Spacer{Height: unit.Dp(20)}.Layout),
			layout.Rigid(s.homeOption(&h.Zones, icon.LandPlot, locale.Text(s.Language, "spawn.home.zones.title"), locale.Text(s.Language, "spawn.home.zones.phrase"))),
			layout.Rigid(layout.Spacer{Height: unit.Dp(8)}.Layout),
			layout.Rigid(s.homeOption(&h.Populate, icon.Users, locale.Text(s.Language, "spawn.home.populate.title"), locale.Text(s.Language, "spawn.home.populate.phrase"))),
		)
	})
	place(gtx, size.Sub(column).Div(2), call)
	return layout.Dimensions{Size: size}
}

// homeOption is one editor's row: its icon, the title over the phrase and
// a chevron, clickable as a whole.
func (s *Shell) homeOption(c *widget.Clickable, ic *icon.Icon, title, phrase string) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		return c.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			call, content := measure(gtx, func(gtx layout.Context) layout.Dimensions {
				return layout.UniformInset(unit.Dp(20)).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
						layout.Rigid(func(gtx layout.Context) layout.Dimensions { return ic.Layout(gtx, 26, gold) }),
						layout.Rigid(layout.Spacer{Width: unit.Dp(18)}.Layout),
						layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
							return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
								layout.Rigid(s.text(title, titleSize, font.SemiBold, textColor, 1)),
								layout.Rigid(layout.Spacer{Height: unit.Dp(4)}.Layout),
								layout.Rigid(s.text(phrase, bodySize, font.Normal, dimText, 0)),
							)
						}),
						layout.Rigid(layout.Spacer{Width: unit.Dp(18)}.Layout),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions { return icon.ChevronRight.Layout(gtx, iconSize, dimText) }),
					)
				})
			})
			size := image.Pt(gtx.Constraints.Max.X, content.Y)
			bg := rowColor(gtx, c, false)
			if bg.A == 0 {
				bg = panelColor
			}
			fillRRect(gtx, size, cardRadius, bg)
			call.Add(gtx.Ops)
			pointerCursor(gtx, size)
			return layout.Dimensions{Size: size}
		})
	}
}

