package ui

import (
	"image"
	"strings"
	"testing"

	"gioui.org/f32"
	"gioui.org/io/input"
	"gioui.org/io/pointer"
	"gioui.org/io/system"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
)

func TestTitleBarKeepsWindowActionsSeparateFromPicking(t *testing.T) {
	s := NewShell(NewTheme(), "", "")
	s.Mode = ModeZones
	s.Project.Name = strings.Repeat("long project name ", 40) + ".zbproj"
	var router input.Router
	var ops op.Ops
	gtx := layout.Context{
		Ops: &ops, Source: router.Source(), Metric: unit.Metric{PxPerDp: 1.5, PxPerSp: 1.5},
		Constraints: layout.Exact(image.Pt(1920, 1200)),
	}
	s.Viewport.Update(gtx)
	viewport := s.Layout(gtx)
	router.Frame(&ops)
	if action, ok := router.ActionAt(f32.Pt(900, 25)); !ok || action != system.ActionMove {
		t.Fatal("the caption cannot be dragged")
	}
	click := func(x, y float32) {
		p := f32.Pt(x, y)
		router.Queue(
			pointer.Event{Kind: pointer.Press, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary, Position: p},
			pointer.Event{Kind: pointer.Release, Source: pointer.Mouse, Position: p},
		)
	}
	for _, tc := range []struct {
		x    float32
		want system.Action
	}{
		{1750, system.ActionMinimize},
		{1815, system.ActionMaximize},
		{1815, system.ActionUnmaximize},
		{1885, system.ActionClose},
	} {
		s.Decorations.Maximized = tc.want == system.ActionUnmaximize
		click(tc.x, 25)
		if got := s.Decorations.Update(gtx); got != tc.want {
			t.Fatalf("window control at %v: got %v, want %v", tc.x, got, tc.want)
		}
	}
	click(850, 600)
	for {
		e, ok := s.Viewport.Update(gtx)
		if !ok {
			t.Fatal("scene click did not reach the viewport")
		}
		if p, ok := e.(pointer.Event); ok && p.Kind == pointer.Press {
			if want := f32.Pt(850-float32(viewport.Min.X), 600-float32(viewport.Min.Y)); p.Position != want {
				t.Fatalf("picked at %v, want %v", p.Position, want)
			}
			break
		}
	}
}
