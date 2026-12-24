package ui

import (
	"image"
	"slices"
	"strings"

	"gioui.org/font"
	"gioui.org/io/event"
	"gioui.org/io/key"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op/clip"
	"gioui.org/unit"
	"gioui.org/widget/material"

	"zonebuilder/internal/locale"
	"zonebuilder/internal/ui/icon"
)

const (
	// inspectorWidth is the inspector's width.
	inspectorWidth  = unit.Dp(344)
	statusBarHeight = unit.Dp(28)
)

// inspectorTab is what the inspector shows. tabAuto, until the user picks
// one, is the map while none is open and the mode's editor after that.
type inspectorTab uint8

const (
	tabAuto inspectorTab = iota
	tabEditor
	tabMap
)

// Begin gives the keyboard back to the viewport on a press anywhere but on
// a text field, so a field lets go when the user clicks away from it (and
// applies what it holds) and the camera keys work again. Call it before
// any other input of the frame is read.
func (s *Shell) Begin(gtx layout.Context) {
	pressed := func(tag event.Tag) bool {
		hit := false
		for {
			ev, ok := gtx.Event(pointer.Filter{Target: tag, Kinds: pointer.Press})
			if !ok {
				return hit
			}
			e, ok := ev.(pointer.Event)
			hit = hit || ok && e.Kind == pointer.Press
		}
	}
	window, field := pressed(&s.root), pressed(&s.fields)
	if window && !field {
		gtx.Execute(key.FocusCmd{Tag: &s.Viewport})
	}
}

// fieldArea marks size as a text field's for Begin; the field is laid out
// before the returned func is called.
func (s *Shell) fieldArea(gtx layout.Context, size image.Point) (end func()) {
	area := clip.Rect{Max: size}.Push(gtx.Ops)
	event.Op(gtx.Ops, &s.fields)
	return area.Pop
}

// Layout draws the window and returns the scene's area in window pixels.
// The same offset applies to the scene overlays and Gio's pointer
// coordinates for picking.
func (s *Shell) Layout(gtx layout.Context) image.Rectangle {
	window := gtx.Constraints.Max
	defer clip.Rect{Max: window}.Push(gtx.Ops).Pop()
	event.Op(gtx.Ops, &s.root)

	top := s.titleBar(gtx)
	if s.Mode == ModeHome {
		scene := image.Rect(0, top, window.X, window.Y)
		region(gtx, scene, func(gtx layout.Context) layout.Dimensions {
			s.Viewport.Layout(gtx)
			return s.homeScreen(gtx)
		})
		s.tooltip(gtx)
		return scene
	}

	// The bars and the inspector frame the scene; nothing but what the
	// user moves (the windows, the menus) lies over it.
	bottom := max(top, window.Y-gtx.Dp(statusBarHeight))
	right := max(0, window.X-gtx.Dp(inspectorWidth))
	bar := min(bottom, top+gtx.Dp(toolbarHeight))
	scene := image.Rect(0, bar, right, bottom)

	s.messageLong = !s.messageFits(gtx, window.X)
	region(gtx, scene, s.scene)
	region(gtx, image.Rect(0, top, right, bar), s.toolbar(top))
	region(gtx, image.Rect(right, top, window.X, bottom), s.inspector)
	region(gtx, image.Rect(0, bottom, window.X, window.Y), s.statusBar)

	menu := func(w func(gtx layout.Context)) {
		s.editorControls(func(gtx layout.Context) layout.Dimensions { w(gtx); return layout.Dimensions{} })(gtx)
	}
	menu(s.projectMenu)
	if s.Mode == ModeZones {
		menu(func(gtx layout.Context) { s.waterMenu(gtx, scene.Min) })
	}
	menu(func(gtx layout.Context) { s.meshMenu(gtx, scene.Min) })
	s.tooltip(gtx)
	return scene
}

// scene is the viewport and what is drawn over it: the zone mode's handles
// and labels, the message card and the floating windows.
func (s *Shell) scene(gtx layout.Context) layout.Dimensions {
	area := gtx.Constraints.Max
	s.Viewport.Layout(gtx)
	zones := s.Mode == ModeZones
	// The gizmo and the labels sit where the edit camera projected them;
	// the game mode moves the camera without updating them, so they stay
	// hidden while the editor is locked.
	if zones && !s.EditorLocked {
		// The gizmo only paints; every window takes the pointer input over
		// its bounds, so the viewport gets what lands between them.
		s.Gizmo.Layout(gtx)
		s.BoxHandles.Layout(gtx)
		s.edgeLabels(gtx)
		s.pinLabels(gtx)
	}
	// The card centres on what the height window leaves free beside it.
	left := 0
	if w := &s.Height.Window; s.Height.Zone != "" && !w.Closed && !w.Collapsed && w.pos.X+w.size.X <= area.X/2 {
		left = w.pos.X + w.size.X
	}
	free := gtx
	free.Constraints.Max.X -= left
	if call, msg := measure(free, s.messageCard); msg.Y > 0 {
		place(gtx, image.Pt(left+max(0, (area.X-left-msg.X)/2), area.Y-gtx.Dp(floatMargin)-msg.Y), call)
	}
	s.editorControls(s.heightWindow)(gtx)
	if zones {
		s.editorControls(s.waterWindow)(gtx)
	}
	s.xmlWindow(gtx)
	if s.Mode == ModePopulate {
		s.editorControls(s.npcIDsWindow)(gtx)
	}
	s.editorControls(s.hiddenMeshesWindow)(gtx)
	return layout.Dimensions{Size: area}
}

// currentTab resolves tabAuto.
func (s *Shell) currentTab() inspectorTab {
	switch {
	case s.tab != tabAuto:
		return s.tab
	case s.Tiles == "":
		return tabMap
	}
	return tabEditor
}

// inspector is the panel down the right side: a tab with the mode's
// editor and one with the map, each a column of sections that scrolls when
// the window is too short for it.
func (s *Shell) inspector(gtx layout.Context) layout.Dimensions {
	size := gtx.Constraints.Max
	if s.editorTab.Clicked(gtx) {
		s.tab = tabEditor
	}
	if s.mapTab.Clicked(gtx) {
		s.tab = tabMap
	}
	fillRect(gtx, image.Rectangle{Max: size}, panelColor)
	line := gtx.Dp(1)

	editor := locale.Text(s.Language, "ui.zone.title")
	if s.Mode == ModePopulate {
		editor = locale.Text(s.Language, "spawn.areas.title")
	}
	head := gtx.Dp(toolbarHeight)
	tab, current := s.currentTab(), 0
	if tab == tabMap {
		current = 1
	}
	pad := gtx.Dp(8)
	at(gtx, image.Pt(pad, (head-gtx.Dp(controlHeight))/2), func(gtx layout.Context) layout.Dimensions {
		gtx.Constraints.Max.X = size.X - 2*pad
		return s.segments(current, true, segment{&s.editorTab, editor}, segment{&s.mapTab, locale.Text(s.Language, "ui.map.title")})(gtx)
	})
	fillRect(gtx, image.Rect(0, head-line, size.X, head), lineColor)

	list, content := &s.editorList, s.editorControls(s.editorSections)
	if tab == tabMap {
		list, content = &s.mapList, s.mapSections
	}
	list.Axis = layout.Vertical
	region(gtx, image.Rect(0, head, size.X, max(head, size.Y)), func(gtx layout.Context) layout.Dimensions {
		return s.scrollList(list, material.Overlay).Layout(gtx, 1, func(gtx layout.Context, _ int) layout.Dimensions { return content(gtx) })
	})
	fillRect(gtx, image.Rect(0, 0, line, size.Y), lineColor)
	return layout.Dimensions{Size: size}
}

// stack lays the sections of a tab one under the other.
func stack(gtx layout.Context, sections ...layout.Widget) layout.Dimensions {
	children := make([]layout.FlexChild, len(sections))
	for i, w := range sections {
		children[i] = layout.Rigid(w)
	}
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx, children...)
}

// editorSections are the active mode's sections.
func (s *Shell) editorSections(gtx layout.Context) layout.Dimensions {
	if s.Mode == ModePopulate {
		return stack(gtx, s.areaPanel()...)
	}
	return stack(gtx, s.zonePanel(), s.zoneList(), s.problemList(&s.Problems), s.selectedZone(), s.editPanel())
}

// mapSections are the map tab: the client folder, the tile to open and the
// recent maps; the go-to field; the static meshes hidden one by one; and
// what failed to load.
func (s *Shell) mapSections(gtx layout.Context) layout.Dimensions {
	open := []layout.FlexChild{
		layout.Rigid(s.fieldLabel(locale.Text(s.Language, "ui.map.client"))),
		layout.Rigid(s.fieldButton(&s.Client, locale.Text(s.Language, "ui.map.client_hint"), icon.Folder, s.button(&s.Browse, secondaryButton, icon.FolderOpen, ""))),
		layout.Rigid(s.fieldLabel(locale.Text(s.Language, "ui.map.tile"))),
		layout.Rigid(s.fieldButton(&s.Tile, "22_22", icon.Grid2x2, s.button(&s.Open, accentButton, nil, locale.Text(s.Language, "ui.map.open")))),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Top: unit.Dp(4), Bottom: unit.Dp(12)}.Layout(gtx, s.checkBox(&s.Neighbours, locale.Text(s.Language, "ui.map.neighbours")))
		}),
	}
	open = append(open, s.recentMaps()...)
	for _, w := range s.Warnings {
		open = append(open, layout.Rigid(s.dimLabel(w)))
	}
	return stack(gtx,
		s.section("map", icon.Map, locale.Text(s.Language, "ui.map.title"), s.Tiles, open...),
		s.section("camera", icon.Navigation, locale.Text(s.Language, "ui.map.camera"), "",
			layout.Rigid(s.fieldLabel(locale.Text(s.Language, "ui.map.go_to"))),
			layout.Rigid(s.fieldButton(&s.GoTo, "83400 147943 -3400", icon.Crosshair, s.button(&s.Go, secondaryButton, nil, locale.Text(s.Language, "ui.map.go")))),
		),
		s.section("meshes", icon.EyeOff, locale.Text(s.Language, "ui.meshes.hidden_title"), s.hiddenMeshesCount(), s.hiddenMeshes()...),
	)
}

// statusLeft is the open tiles and the camera's server position, or with
// no map CameraPos's request to open one.
func (s *Shell) statusLeft(gtx layout.Context) layout.Dimensions {
	if s.Tiles == "" {
		return s.text(s.CameraPos, bodySize, font.Normal, dimText, 1)(gtx)
	}
	return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Max.X = min(gtx.Constraints.Max.X, gtx.Dp(260))
			return layout.Inset{Right: unit.Dp(20)}.Layout(gtx, s.mono(s.Tiles, textColor))
		}),
		layout.Rigid(s.mono(s.CameraPos, dimText)),
	)
}

// statusBar is the window's bottom line: the tiles and the camera on the
// left; on the right the map loading, else the last outcome, unless
// messageCard shows it: it is too long for the bar, or it is a hint.
func (s *Shell) statusBar(gtx layout.Context) layout.Dimensions {
	size := gtx.Constraints.Max
	fillRect(gtx, image.Rectangle{Max: size}, backColor)
	fillRect(gtx, image.Rect(0, 0, size.X, gtx.Dp(1)), lineColor)
	pad := gtx.Dp(14)
	call, left := measure(gtx, s.statusLeft)
	place(gtx, image.Pt(pad, (size.Y-left.Y)/2), call)

	right := s.text(s.Message, bodySize, font.Normal, textColor, 1)
	if s.Loading != "" {
		right = func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					gtx.Constraints.Max.X = gtx.Dp(140)
					return progressBar(gtx, s.Progress)
				}),
				layout.Rigid(layout.Spacer{Width: unit.Dp(12)}.Layout),
				layout.Rigid(s.text(s.Loading, bodySize, font.Normal, textColor, 1)),
			)
		}
	} else if s.messageLong || slices.Contains(s.hints(), s.Message) {
		return layout.Dimensions{Size: size}
	}
	gtx.Constraints.Max.X = max(0, size.X-left.X-4*pad)
	call, msg := measure(gtx, right)
	place(gtx, image.Pt(size.X-pad-msg.X, (size.Y-msg.Y)/2), call)
	return layout.Dimensions{Size: size}
}

// messageFits reports whether Message shows whole on a status bar of width
// px.
func (s *Shell) messageFits(gtx layout.Context, width int) bool {
	if strings.Contains(s.Message, "\n") {
		return false
	}
	_, left := measure(gtx, s.statusLeft)
	gtx.Constraints.Max.X = 1 << 20
	_, msg := measure(gtx, s.text(s.Message, bodySize, font.Normal, textColor, 1))
	return left.X+msg.X+4*gtx.Dp(14) <= width
}

// hints are the active mode's armed tool's hints.
func (s *Shell) hints() []string {
	if s.Mode == ModePopulate {
		return s.Spawn.Info
	}
	return s.Zone.Info
}

// messageCard floats over the scene with the armed tool's hints, and with
// the last outcome when the status bar has no room for it; nothing when
// there are neither.
func (s *Shell) messageCard(gtx layout.Context) layout.Dimensions {
	hints := s.hints()
	var children []layout.FlexChild
	line := func(ic *icon.Icon, txt string) {
		top := unit.Dp(0)
		if len(children) > 0 {
			top = unit.Dp(6)
		}
		children = append(children, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Top: top}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{}.Layout(gtx,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return layout.Inset{Top: unit.Dp(1), Right: unit.Dp(8)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
							return ic.Layout(gtx, 14, dimText)
						})
					}),
					layout.Rigid(s.text(txt, bodySize, font.Normal, textColor, 4)),
				)
			})
		}))
	}
	if s.messageLong && s.Loading == "" && !slices.Contains(hints, s.Message) {
		line(icon.Info, s.Message)
	}
	for _, h := range hints {
		line(icon.MousePointer2, h)
	}
	if len(children) == 0 {
		return layout.Dimensions{}
	}
	gtx.Constraints.Max.X = min(gtx.Constraints.Max.X-2*gtx.Dp(floatMargin), gtx.Dp(600))
	inset := layout.Inset{Top: unit.Dp(10), Bottom: unit.Dp(10), Left: unit.Dp(14), Right: unit.Dp(16)}
	return card(gtx, &s.messageSink, inset, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx, children...)
	})
}
