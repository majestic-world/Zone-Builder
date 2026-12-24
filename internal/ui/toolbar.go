package ui

import (
	"image"

	"gioui.org/layout"
	"gioui.org/unit"

	"zonebuilder/internal/locale"
	"zonebuilder/internal/ui/icon"
)

const toolbarHeight = unit.Dp(44)

// barButton is a toolbar button before the toolbar's width decides whether
// it spells out its name.
type barButton struct {
	click clicker
	icon  *icon.Icon
	name  string
	on    bool
	// editor buttons are disabled while the editor is locked.
	editor bool
	// apart starts a new group.
	apart bool
}

// barItems are buttons as placed on the toolbar: with their names, or as
// icons whose names are tooltips.
func (s *Shell) barItems(buttons []barButton, names bool) []barItem {
	items := make([]barItem, 0, len(buttons)+2)
	for _, b := range buttons {
		if b.apart {
			items = append(items, barItem{w: barDivider})
		}
		it := barItem{click: b.click}
		txt := b.name
		if !names {
			txt, it.tip = "", b.name
		}
		it.w = s.toggleButton(b.click, b.icon, txt, b.on)
		if b.editor {
			it.w = s.editorControls(it.w)
		}
		items = append(items, it)
	}
	return items
}

// toolbar is the bar over the scene: the mode's drawing tools on the left;
// on the right what the scene shows and Jogar. When the names do not fit,
// the right group drops them first, then the tools.
func (s *Shell) toolbar(top int) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		size := gtx.Constraints.Max
		fillRect(gtx, image.Rectangle{Max: size}, backColor)
		fillRect(gtx, image.Rect(0, size.Y-gtx.Dp(1), size.X, size.Y), lineColor)
		gap, pad := gtx.Dp(2), gtx.Dp(8)
		tools, view := s.toolButtons(), s.viewButtons()
		var left, right []barItem
		var rightW int
		for _, names := range [...][2]bool{{true, true}, {true, false}, {false, false}} {
			left, right = s.barItems(tools, names[0]), s.barItems(view, names[1])
			rightW = rowWidth(gtx, gap, right)
			if rowWidth(gtx, gap, left)+rightW+3*pad <= size.X {
				break
			}
		}
		s.placeRow(gtx, pad, top, size.Y, gap, left)
		s.placeRow(gtx, size.X-pad-rightW, top, size.Y, gap, right)
		return layout.Dimensions{Size: size}
	}
}

// toolButtons are the mode's drawing tools. The zone mode's work on the
// selected zone: the shapes and Tile inteiro, the exclusion switch, then
// the restart points. The population mode's each draw a new area.
func (s *Shell) toolButtons() []barButton {
	p, tools := &s.Spawn.Tools, []Tool{ToolPolygon, ToolRectangle, ToolCircle}
	if s.Mode == ModeZones {
		p, tools = &s.Zone.Tools, shapeTools
	}
	tool := func(t Tool) barButton {
		return barButton{click: &p.buttons[t], icon: t.icon(), name: t.label(s.Language), on: p.Active && p.Armed == t, editor: true}
	}
	var buttons []barButton
	for _, t := range tools {
		buttons = append(buttons, tool(t))
	}
	if s.Mode != ModeZones {
		return buttons
	}
	restart := tool(ToolRestart)
	restart.apart = true
	return append(buttons,
		barButton{click: &p.WholeTile, icon: icon.Grid2x2, name: locale.Text(s.Language, "ui.tool.whole_tile"), editor: true},
		barButton{click: &p.Banned, icon: icon.SquareDashed, name: locale.Text(s.Language, "ui.tool.exclusion"), on: p.Banned.Value, editor: true, apart: true},
		restart, tool(ToolPKRestart),
	)
}

// viewButtons are what the scene shows, each filled while visible, and
// Jogar (Sair while Playing).
func (s *Shell) viewButtons() []barButton {
	meshes := icon.Eye
	if s.Meshes.On {
		meshes = icon.EyeOff
	}
	buttons := []barButton{
		{click: &s.Meshes.button, icon: meshes, name: locale.Text(s.Language, "ui.command.meshes"), on: !s.Meshes.On},
		{click: &s.Ground.button, icon: icon.Grid3x3, name: locale.Text(s.Language, "ui.command.ground"), on: s.Ground.On},
	}
	if s.Mode == ModePopulate {
		buttons = append(buttons, barButton{click: &s.Preview.button, icon: icon.Swords, name: locale.Text(s.Language, "spawn.preview.button"), on: s.Preview.On})
	}
	play := barButton{click: &s.Play, icon: icon.Gamepad2, name: locale.Text(s.Language, "spawn.play.button"), apart: true}
	if s.Playing {
		play.icon, play.name, play.on = icon.X, locale.Text(s.Language, "spawn.play.exit_button"), true
	}
	return append(buttons, play)
}
