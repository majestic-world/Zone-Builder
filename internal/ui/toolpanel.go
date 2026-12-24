package ui

import (
	"gioui.org/layout"
	"gioui.org/widget"

	"zonebuilder/internal/locale"
	"zonebuilder/internal/ui/icon"
)

// Tool is a viewport tool that turns clicks into zone elements.
type Tool int

const (
	// ToolPolygon adds a vertex per click; Enter or a click on the first
	// vertex closes the polygon.
	ToolPolygon Tool = iota
	// ToolRectangle takes 2 opposite corners.
	ToolRectangle
	// ToolCircle takes the center, then a point on the circle.
	ToolCircle
	// ToolBox places a box of default size centred on the click.
	ToolBox
	// ToolRestart adds a restart_point per click.
	ToolRestart
	// ToolPKRestart adds a PKrestart_point per click.
	ToolPKRestart
)

// shapeTools are the tools that draw a shape, in button order.
var shapeTools = []Tool{ToolPolygon, ToolRectangle, ToolCircle, ToolBox}

// IsShape reports whether t draws a shape (rather than placing points).
func (t Tool) IsShape() bool { return t <= ToolBox }

func (t Tool) label(language locale.Language) string {
	switch t {
	case ToolPolygon:
		return locale.Text(language, "ui.tool.polygon")
	case ToolRectangle:
		return locale.Text(language, "ui.tool.rectangle")
	case ToolCircle:
		return locale.Text(language, "ui.tool.circle")
	case ToolBox:
		return locale.Text(language, "ui.tool.box")
	case ToolRestart:
		return locale.Text(language, "ui.tool.restart")
	case ToolPKRestart:
		return locale.Text(language, "ui.tool.pk_restart")
	}
	return "?"
}

// ToolPanel holds the tool buttons. The window loop reads requests from
// it and tells it which tool is armed, which it highlights.
type ToolPanel struct {
	buttons [ToolPKRestart + 1]widget.Clickable
	// Banned makes the shape tools draw exclusions (banned_polygon).
	Banned widget.Bool
	// WholeTile adds a polygon over the whole tile in view.
	WholeTile widget.Clickable
	// Shape is the shape tool a new zone starts with: the last one chosen.
	Shape Tool
	// Armed is the tool taking viewport clicks; Active tells whether one
	// is.
	Armed  Tool
	Active bool
}

// Requested returns a tool whose button was clicked since the last call;
// choosing a shape tool also makes it the one new zones start with.
func (p *ToolPanel) Requested(gtx layout.Context) (Tool, bool) {
	var t Tool
	ok := false
	for i := range p.buttons {
		for p.buttons[i].Clicked(gtx) {
			t, ok = Tool(i), true
		}
	}
	if ok && t.IsShape() {
		p.Shape = t
	}
	return t, ok
}

// Discard consumes tool requests without changing the chosen shape.
func (p *ToolPanel) Discard(gtx layout.Context) {
	for i := range p.buttons {
		discardClicks(gtx, &p.buttons[i])
	}
	discardClicks(gtx, &p.WholeTile)
	banned := p.Banned.Value
	p.Banned.Update(gtx)
	p.Banned.Value = banned
}

// icon is the tool's toolbar icon.
func (t Tool) icon() *icon.Icon {
	switch t {
	case ToolPolygon:
		return icon.Pentagon
	case ToolRectangle:
		return icon.Square
	case ToolCircle:
		return icon.Circle
	case ToolBox:
		return icon.Box
	case ToolRestart:
		return icon.MapPin
	}
	return icon.Swords
}

