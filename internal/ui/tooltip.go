package ui

import (
	"image"
	"time"

	"gioui.org/font"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
)

// tipDelay is how long the pointer rests on a control before its tooltip
// shows.
const tipDelay = 400 * time.Millisecond

// tooltip names the control under the pointer, for the bars' icon-only
// buttons and the shortcuts.
type tooltip struct {
	// owner is the control being hovered since since; nil for none.
	owner clicker
	since time.Time
	// text and at, in window pixels, are what this frame's hovered
	// control asked for; empty when none did.
	text string
	at   image.Point
}

// point asks for text under the hovered control c, whose bottom-left
// corner is at p.
func (t *tooltip) point(gtx layout.Context, c clicker, text string, p image.Point) {
	if t.owner != c {
		t.owner, t.since = c, gtx.Now
	}
	t.text, t.at = text, p
}

// tooltip draws the tip asked for since the last call, once the pointer
// has rested long enough. It takes no pointer input.
func (s *Shell) tooltip(gtx layout.Context) {
	t := &s.tip
	if t.text == "" {
		t.owner = nil
		return
	}
	txt := t.text
	t.text = ""
	if show := t.since.Add(tipDelay); gtx.Now.Before(show) {
		gtx.Execute(op.InvalidateCmd{At: show})
		return
	}
	call, size := measure(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.Inset{Top: unit.Dp(6), Bottom: unit.Dp(6), Left: unit.Dp(10), Right: unit.Dp(10)}.Layout(gtx, s.text(txt, bodySize, font.Normal, textColor, 1))
	})
	x := max(0, min(t.at.X, gtx.Constraints.Max.X-size.X-gtx.Dp(6)))
	defer op.Offset(image.Pt(x, t.at.Y)).Push(gtx.Ops).Pop()
	floatSurface(gtx, size)
	call.Add(gtx.Ops)
}
