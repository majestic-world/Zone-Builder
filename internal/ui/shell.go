package ui

import (
	"image"

	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/widget"
	"gioui.org/widget/material"

	appicon "zonebuilder/assets/icon"
	"zonebuilder/internal/locale"
	"zonebuilder/internal/ui/icon"
)

// logo is the app icon, drawn as the brand mark.
var logo = func() *icon.Icon {
	ic, err := icon.Parse(appicon.SVG)
	if err != nil {
		// The file is embedded: a parse failure is a broken build.
		panic(err)
	}
	return ic
}()

// Shell arranges the window. On the home screen (ModeHome) the 2 modes
// fill the space under the title bar. In a mode, docked bars frame the 3D
// viewport and never cover it: the title bar with the project, the history
// and Compilar XML; the toolbar with the drawing tools and what the scene
// shows; the inspector down the right side, with a tab for the mode's
// editor and one for the map; and the status bar. Over the viewport float
// only the armed tool's hints and the windows the user moves.
type Shell struct {
	Theme *material.Theme
	// Version is the app's version as the title bar shows it.
	Version string
	// Decorations follows the window's maximize state.
	Decorations widget.Decorations
	// Language controls the presentation of this shell without replacing its widgets.
	Language locale.Language
	// Mode picks what Layout shows: the home screen, or the inspector
	// panel, dock and viewport overlays of one mode. The window loop sets
	// it; ModeRequested reports the user's picks.
	Mode Mode
	// EditorLocked freezes editor controls while preparing/playing.
	EditorLocked bool
	Viewport     Viewport
	// Home holds the home screen's options and the title bar's Início
	// button.
	Home HomeScreen
	// Client is the client folder (the folder above Maps); Browse opens
	// the folder picker for it.
	Client widget.Editor
	Browse widget.Clickable
	// Tile is the map tile X_Y to open; Open (or Enter in Tile) opens it.
	Tile widget.Editor
	Open widget.Clickable
	// Neighbours opens the tile with its neighbours, up to 3×3 around the
	// camera's tile.
	Neighbours widget.Bool
	// GoTo holds the x y z the Go button (or Enter) flies the camera to.
	GoTo widget.Editor
	Go   widget.Clickable
	// Loading is the map loading line shown under Open, with Progress (0
	// to 1) as a bar; "" shows neither.
	Loading  string
	Progress float32
	// Warnings are what failed to load in the open tiles.
	Warnings []string
	// Project holds the project menu and the recent maps.
	Project ProjectPanel
	// Zone holds the new zone controls and the drawing tools.
	Zone ZonePanel
	// Zones is the zone list.
	Zones ZoneList
	// Problems is the problem list.
	Problems ProblemList
	// Props edits the selected zone's type and parameters.
	Props PropertiesPanel
	// Edit holds the shape/vertex editing controls.
	Edit EditPanel
	// Spawn is the population mode's drawing tools, area list, problems and
	// selected area.
	Spawn AreaPanel
	// Undo, Redo and Compile are the title bar's buttons, for the
	// active mode's history and output.
	Undo, Redo, Compile widget.Clickable
	// Play starts the game mode, from either editing mode; while Playing
	// it reads Sair and ends it.
	Play    widget.Clickable
	Playing bool
	// Height raises, lowers and sizes the selected zone, or spawn area,
	// from a window floating over the viewport.
	Height HeightPanel
	// Gizmo is the viewport's handle that moves the selected zone along
	// X, Y and Z.
	Gizmo MoveGizmo
	// BoxHandles resize the current box face by face.
	BoxHandles BoxHandles
	// Meshes is the toolbar's switch that hides the static meshes
	// while On.
	Meshes Switch
	// Ground is the toolbar's switch that shows, while On, the
	// terrain grid, the selected zone's footprint on the ground and
	// EdgeLabels.
	Ground Switch
	// Preview is the populate mode's toolbar switch that shows, while
	// On, the preview monster on every spawn point instead of its pin.
	Preview Switch
	// EdgeLabels are the lengths of the selected zone's edges, drawn on
	// the viewport at their midpoints.
	EdgeLabels []EdgeLabel
	// Pins are the labels of the selected shape's worst-point pins (its
	// highest and lowest floor); unlike EdgeLabels a click on one is
	// reported by PinClicked.
	Pins     []EdgeLabel
	pinPicks []widget.Clickable
	// XML shows the last compilation, to copy.
	XML XMLWindow
	// NPCIDs asks for the balanced NPC list when compiling spawn XML.
	NPCIDs NPCIDsWindow
	// WaterMenu is the viewport's context menu over the water.
	WaterMenu WaterMenu
	// Water lists the loaded water volumes, in the zone mode, to select
	// them for the water zone.
	Water WaterWindow
	// MeshMenu is the viewport's context menu over a static mesh.
	MeshMenu MeshMenu
	// HiddenMeshes lists, in the map section, the static meshes hidden
	// one by one.
	HiddenMeshes HiddenMeshes
	// Message is the last outcome ("" for none), shown on the status bar,
	// or over the scene when it does not fit there.
	Message string
	// CameraPos is the status bar's camera position; Tiles names the
	// open tiles.
	CameraPos, Tiles string

	languageButtons [2]widget.Clickable
	// tab is the inspector's; each tab keeps its own scroll position.
	tab                 inspectorTab
	editorTab, mapTab   widget.Clickable
	editorList, mapList widget.List
	// folds are the inspector's sections by id.
	folds map[string]*fold
	tip   tooltip
	// messageLong is set while the status bar has no room for Message.
	messageLong bool
	messageSink pointerSink
	// root takes the presses over the whole window, fields those on a text
	// field; see Begin.
	root, fields pointerSink
}

// NewShell returns a shell with single-line fields holding client and
// tile, and the preview on.
func NewShell(th *material.Theme, client, tile string) *Shell {
	s := &Shell{Theme: th, Language: locale.PtBR, folds: map[string]*fold{}}
	s.Client.SingleLine = true
	s.Client.SetText(client)
	s.Tile.SingleLine = true
	s.Tile.Submit = true
	s.Tile.SetText(tile)
	s.GoTo.SingleLine = true
	s.GoTo.Submit = true
	s.Zone.init()
	s.Zones.init()
	s.Props.init()
	s.Edit.init()
	s.Height.init()
	s.Spawn.init()
	s.NPCIDs.Window.Closed = true
	s.Water.Window.Closed = true
	s.HiddenMeshes.Window.Closed = true
	s.Preview.On = true
	return s
}

// OpenRequested reports a click on Open or Enter in the tile field since
// the last call.
func (s *Shell) OpenRequested(gtx layout.Context) bool {
	return requested(gtx, &s.Tile, &s.Open)
}

// GoToRequested reports a click on Go or Enter in the go-to field since
// the last call, with the field's text.
func (s *Shell) GoToRequested(gtx layout.Context) (string, bool) {
	if submitted(gtx, &s.GoTo) || s.Go.Clicked(gtx) {
		return s.GoTo.Text(), true
	}
	return "", false
}

// LanguageRequested reports a new choice from the always-visible selector.
func (s *Shell) LanguageRequested(gtx layout.Context) (locale.Language, bool) {
	for i, lang := range [...]locale.Language{locale.PtBR, locale.En} {
		if s.languageButtons[i].Clicked(gtx) && s.Language != lang {
			return lang, true
		}
	}
	return "", false
}

func (s *Shell) editorControls(w layout.Widget) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		if s.EditorLocked {
			gtx = gtx.Disabled()
		}
		return w(gtx)
	}
}

// DiscardEditorInput consumes requests even while locked; none may replay
// after Esc. The editor's document, selection and history are not consulted.
func (s *Shell) DiscardEditorInput(gtx layout.Context) {
	discardClicks(gtx, &s.Undo, &s.Redo, &s.Compile, &s.Zone.PrevType, &s.Zone.NextType, &s.Zone.Create, &s.Edit.PrevFrom, &s.Edit.NextFrom, &s.Edit.GroundZ, &s.Edit.InsertAfter, &s.Edit.RemoveVertex, &s.Edit.SetZRange, &s.Edit.MoveShape, &s.Edit.SetBox, &s.Edit.SetCoords, &s.Height.Up, &s.Height.Down, &s.Height.SetBase, &s.Height.SetHeight, &s.Height.FloorToGround, &s.Height.TopToGround, &s.Height.Reopen, &s.Project.OpenProject, &s.Project.Save, &s.Project.SaveAs)
	discardEditorEvents(gtx, &s.Zone.Name, &s.Spawn.XMLName, &s.Edit.Margin, &s.Edit.ZRange, &s.Edit.Offset, &s.Edit.BoxCenter, &s.Edit.BoxSize, &s.Edit.BoxBase, &s.Edit.BoxYaw, &s.Edit.Coords, &s.Height.Step, &s.Height.Base, &s.Height.Height)
	s.NPCIDs.Discard(gtx)
	s.Water.Discard(gtx)
	s.HiddenMeshes.Discard(gtx)
	s.Project.Requests(gtx)
	s.WaterMenu.CompileRequested(gtx)
	s.MeshMenu.HideRequested(gtx)
}

// place adds the recorded call at p.
func place(gtx layout.Context, p image.Point, call op.CallOp) {
	defer op.Offset(p).Push(gtx.Ops).Pop()
	call.Add(gtx.Ops)
}

