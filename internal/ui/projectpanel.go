package ui

import (
	"image"

	"gioui.org/font"
	"gioui.org/layout"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/unit"
	"gioui.org/widget"

	"zonebuilder/internal/locale"
	"zonebuilder/internal/project"
	"zonebuilder/internal/ui/icon"
)

// ProjectFileFor is the localized project file type for a newly opened dialog.
func ProjectFileFor(lang locale.Language) FileType {
	return FileType{Name: locale.Text(lang, "ui.project.file_type"), Ext: project.Ext}
}

// ProjectPanel holds the project menu, opened from the project's name in
// the title bar (open, save, save as), and the recent maps in the map
// tab. It only collects input; the window loop reads and writes the
// project file.
type ProjectPanel struct {
	OpenProject, Save, SaveAs widget.Clickable
	// Name is the project file's name ("sem nome" before it has one);
	// Unsaved marks changes since it was last saved or opened.
	Name    string
	Unsaved bool
	// RecentMaps are the recent tiles, most recent first; a click on one
	// is reported by RecentMapClicked.
	RecentMaps []string
	recent     []widget.Clickable

	menu widget.Clickable
	// popup is the menu, dropped down below the title bar at anchor, which
	// the Shell sets as it places the button.
	popup  ContextMenu
	anchor image.Point
}

// Requests reports the menu items clicked since the last call, and closes
// the menu after one.
func (p *ProjectPanel) Requests(gtx layout.Context) (open, save, saveAs bool) {
	return p.popup.Chosen(gtx, &p.OpenProject), p.popup.Chosen(gtx, &p.Save), p.popup.Chosen(gtx, &p.SaveAs)
}

// RecentMapClicked returns the recent map clicked since the last call.
func (p *ProjectPanel) RecentMapClicked(gtx layout.Context) (string, bool) {
	for i := range p.recent {
		if p.recent[i].Clicked(gtx) && i < len(p.RecentMaps) {
			return p.RecentMaps[i], true
		}
	}
	return "", false
}

// projectButton is the project's name, gold after a dot while it has
// unsaved changes, opening the project menu.
func (s *Shell) projectButton(gtx layout.Context) layout.Dimensions {
	p := &s.Project
	c := &p.menu
	if c.Clicked(gtx) && !p.popup.Close() {
		p.popup.Open(p.anchor)
	}
	ink := textColor
	if p.Unsaved {
		ink = gold
	}
	return c.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		bg := rowColor(gtx, c, p.popup.IsOpen())
		call, content := measure(gtx, func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Left: unit.Dp(10), Right: unit.Dp(8)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						if !p.Unsaved {
							return layout.Dimensions{}
						}
						return layout.Inset{Right: unit.Dp(8)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
							n := gtx.Dp(7)
							paint.FillShape(gtx.Ops, gold, clip.Ellipse{Max: image.Pt(n, n)}.Op(gtx.Ops))
							return layout.Dimensions{Size: image.Pt(n, n)}
						})
					}),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						gtx.Constraints.Max.X = min(gtx.Constraints.Max.X, gtx.Dp(180))
						return s.text(p.Name, bodySize, font.Medium, ink, 1)(gtx)
					}),
					layout.Rigid(layout.Spacer{Width: unit.Dp(8)}.Layout),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions { return icon.ChevronDown.Layout(gtx, 14, dimText) }),
				)
			})
		})
		size := image.Pt(content.X, gtx.Dp(controlHeight))
		fillRRect(gtx, size, controlRadius, bg)
		place(gtx, image.Pt(0, (size.Y-content.Y)/2), call)
		pointerCursor(gtx, size)
		return layout.Dimensions{Size: size}
	})
}

// projectMenu drops the project menu down under the title bar while it is
// open; a press anywhere else closes it.
func (s *Shell) projectMenu(gtx layout.Context) {
	p := &s.Project
	s.contextMenu(gtx, &p.popup, image.Point{},
		MenuItem{Click: &p.OpenProject, Icon: icon.FolderOpen, Text: locale.Text(s.Language, "ui.project.open")},
		MenuItem{Click: &p.Save, Icon: icon.Save, Text: locale.Text(s.Language, "ui.project.save")},
		MenuItem{Click: &p.SaveAs, Icon: icon.SaveAll, Text: locale.Text(s.Language, "ui.project.save_as")},
	)
}

// recentMaps are the recent map chips, wrapping onto as many rows as they
// need; the one in the tile field stands out.
func (s *Shell) recentMaps() []layout.FlexChild {
	p := &s.Project
	if len(p.RecentMaps) == 0 {
		return nil
	}
	for len(p.recent) < len(p.RecentMaps) {
		p.recent = append(p.recent, widget.Clickable{})
	}
	current := s.Tile.Text()
	return []layout.FlexChild{
		layout.Rigid(s.fieldLabel(locale.Text(s.Language, "ui.map.recent"))),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			gap := gtx.Dp(6)
			x, y, rowH := 0, 0, 0
			for i, name := range p.RecentMaps {
				call, size := measure(gtx, s.chip(&p.recent[i], name, name == current))
				if x > 0 && x+size.X > gtx.Constraints.Max.X {
					x, y = 0, y+rowH+gap
					rowH = 0
				}
				place(gtx, image.Pt(x, y), call)
				x += size.X + gap
				rowH = max(rowH, size.Y)
			}
			return layout.Dimensions{Size: image.Pt(gtx.Constraints.Max.X, y+rowH+gtx.Dp(12))}
		}),
	}
}
