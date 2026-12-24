package ui

import (
	"image"
	"image/color"

	"gioui.org/font"
	"gioui.org/io/event"
	"gioui.org/io/pointer"
	"gioui.org/io/semantic"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/text"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"

	"zonebuilder/internal/ui/fonts"
	"zonebuilder/internal/ui/icon"
)

// The palette, shared with the Geodata Editor: neutral graphite surfaces
// docked around the scene, and one gold accent for the brand, unsaved
// work, the keyboard focus and the main action of a panel. Selection is a
// lighter grey, so it reads without colour. Red is for problems and for
// what destroys.
//
// Gio blends in linear light on the sRGB surface, where a faint white
// overlay comes out far brighter than the same alpha in a design tool; so
// every colour here is opaque.
var (
	// backColor is the window's frame: title bar, toolbar, status bar.
	backColor = color.NRGBA{R: 0x28, G: 0x28, B: 0x28, A: 0xFF}
	// panelColor is the inspector, the menus and the floating windows.
	panelColor = color.NRGBA{R: 0x22, G: 0x22, B: 0x22, A: 0xFF}
	// wellColor is what holds typed or read content.
	wellColor     = color.NRGBA{R: 0x17, G: 0x17, B: 0x17, A: 0xFF}
	raisedColor   = color.NRGBA{R: 0x32, G: 0x32, B: 0x32, A: 0xFF}
	hoverColor    = color.NRGBA{R: 0x39, G: 0x39, B: 0x39, A: 0xFF}
	selectedColor = color.NRGBA{R: 0x43, G: 0x43, B: 0x43, A: 0xFF}
	pressColor    = color.NRGBA{R: 0x4E, G: 0x4E, B: 0x4E, A: 0xFF}
	// lineColor separates regions; it never outlines a control.
	lineColor  = color.NRGBA{R: 0x38, G: 0x38, B: 0x38, A: 0xFF}
	thumbColor = color.NRGBA{R: 0x6A, G: 0x6A, B: 0x6A, A: 0xFF}

	textColor = color.NRGBA{R: 0xE8, G: 0xE8, B: 0xE8, A: 0xFF}
	dimText   = color.NRGBA{R: 0xA3, G: 0xA3, B: 0xA3, A: 0xFF}
	faintText = color.NRGBA{R: 0x82, G: 0x82, B: 0x82, A: 0xFF}
	white     = color.NRGBA{R: 0xFF, G: 0xFF, B: 0xFF, A: 0xFF}

	gold      = color.NRGBA{R: 0xEB, G: 0xC7, B: 0x85, A: 0xFF}
	goldSoft  = color.NRGBA{R: 0x3D, G: 0x34, B: 0x24, A: 0xFF}
	goldHover = color.NRGBA{R: 0x4C, G: 0x40, B: 0x2B, A: 0xFF}
	goldPress = color.NRGBA{R: 0x59, G: 0x4B, B: 0x31, A: 0xFF}
	// focusColor fills the control the keyboard focus is on.
	focusColor = color.NRGBA{R: 0x66, G: 0x54, B: 0x33, A: 0xFF}

	errorText  = color.NRGBA{R: 0xF2, G: 0x8B, B: 0x82, A: 0xFF}
	errorSoft  = color.NRGBA{R: 0x45, G: 0x2A, B: 0x28, A: 0xFF}
	errorPress = color.NRGBA{R: 0x57, G: 0x33, B: 0x30, A: 0xFF}
	closeColor = color.NRGBA{R: 0xBC, G: 0x30, B: 0x30, A: 0xFF}
)

// The metrics, in dp: surfaces, controls and the gaps between them.
const (
	cardRadius    = unit.Dp(8)
	controlRadius = unit.Dp(5)
	controlHeight = unit.Dp(32)
	iconSize      = unit.Dp(16)
	panelPadding  = unit.Dp(14)
	floatMargin   = unit.Dp(16)
)

// The type scale, in sp. bodySize is the smallest text in the window: rank
// comes from weight and ink, not from smaller type.
const (
	bodySize    = unit.Sp(13)
	titleSize   = unit.Sp(15)
	headingSize = unit.Sp(24)
)

// NewTheme is the window's theme: Inter on the graphite palette.
func NewTheme() *material.Theme {
	th := material.NewTheme()
	th.Shaper = text.NewShaper(text.WithCollection(fonts.Collection()))
	th.Face = fonts.Interface
	th.TextSize = bodySize
	th.Palette = material.Palette{Fg: textColor, Bg: panelColor, ContrastBg: gold, ContrastFg: wellColor}
	return th
}

// fillRRect paints the rounded rectangle of size in c.
func fillRRect(gtx layout.Context, size image.Point, r unit.Dp, c color.NRGBA) {
	if c.A == 0 {
		return
	}
	paint.FillShape(gtx.Ops, c, clip.UniformRRect(image.Rectangle{Max: size}, gtx.Dp(r)).Op(gtx.Ops))
}

// fillRect paints r in c.
func fillRect(gtx layout.Context, r image.Rectangle, c color.NRGBA) {
	paint.FillShape(gtx.Ops, c, clip.Rect(r).Op())
}

// floatSurface paints the surface of what floats over the scene (a menu, a
// window, the message card), with a line that keeps its edge visible over
// dark ground.
func floatSurface(gtx layout.Context, size image.Point) {
	fillRRect(gtx, size, cardRadius, selectedColor)
	line := gtx.Dp(1)
	defer op.Offset(image.Pt(line, line)).Push(gtx.Ops).Pop()
	fillRRect(gtx, size.Sub(image.Pt(2*line, 2*line)), cardRadius-1, panelColor)
}

// pointerSink takes every pointer event over the area it is added to, so
// a card floating over the viewport keeps the clicks, drags and wheel
// that miss its controls from reaching the scene below.
type pointerSink struct{ _ byte }

// add takes the pointer input over size; controls laid out afterwards sit
// on top of it and still get theirs.
func (k *pointerSink) add(gtx layout.Context, size image.Point) {
	area := clip.Rect{Max: size}.Push(gtx.Ops)
	event.Op(gtx.Ops, k)
	area.Pop()
	for {
		if _, ok := gtx.Event(pointer.Filter{
			Target:  k,
			Kinds:   pointer.Press | pointer.Release | pointer.Drag | pointer.Move | pointer.Scroll,
			ScrollX: pointer.ScrollRange{Min: -1 << 20, Max: 1 << 20},
			ScrollY: pointer.ScrollRange{Min: -1 << 20, Max: 1 << 20},
		}); !ok {
			return
		}
	}
}

// card lays w out on a floating surface: padding inset, and a pointer sink
// under it all.
func card(gtx layout.Context, sink *pointerSink, inset layout.Inset, w layout.Widget) layout.Dimensions {
	m := op.Record(gtx.Ops)
	dims := inset.Layout(gtx, w)
	call := m.Stop()
	floatSurface(gtx, dims.Size)
	sink.add(gtx, dims.Size)
	call.Add(gtx.Ops)
	return dims
}

// at lays w out with its top-left corner at p, measured with no minimum
// size, and returns its size.
func at(gtx layout.Context, p image.Point, w layout.Widget) image.Point {
	defer op.Offset(p).Push(gtx.Ops).Pop()
	gtx.Constraints.Min = image.Point{}
	return w(gtx).Size
}

// region lays w out over exactly r, clipped to it.
func region(gtx layout.Context, r image.Rectangle, w layout.Widget) {
	defer clip.Rect(r).Push(gtx.Ops).Pop()
	defer op.Offset(r.Min).Push(gtx.Ops).Pop()
	gtx.Constraints = layout.Exact(r.Size())
	w(gtx)
}

// measure records w with no minimum size, to place it once its size is
// known.
func measure(gtx layout.Context, w layout.Widget) (op.CallOp, image.Point) {
	m := op.Record(gtx.Ops)
	gtx.Constraints.Min = image.Point{}
	dims := w(gtx)
	return m.Stop(), dims.Size
}

// pointerCursor shows the hand over size, unless the controls are
// disabled.
func pointerCursor(gtx layout.Context, size image.Point) {
	if !gtx.Enabled() {
		return
	}
	defer clip.Rect{Max: size}.Push(gtx.Ops).Pop()
	pointer.CursorPointer.Add(gtx.Ops)
}

// text is one run of text in the given size, weight and colour; maxLines
// 0 wraps freely.
func (s *Shell) text(txt string, size unit.Sp, weight font.Weight, c color.NRGBA, maxLines int) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		lbl := material.Label(s.Theme, size, txt)
		lbl.Font.Weight = weight
		lbl.Color = c
		lbl.MaxLines = maxLines
		return lbl.Layout(gtx)
	}
}

// mono is one line of technical text (coordinates, versions) in the code
// typeface.
func (s *Shell) mono(txt string, c color.NRGBA) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		lbl := material.Label(s.Theme, bodySize, txt)
		lbl.Font.Typeface = fonts.Mono
		lbl.Color = c
		lbl.MaxLines = 1
		return lbl.Layout(gtx)
	}
}

// dimLabel is secondary text with room under it.
func (s *Shell) dimLabel(txt string) layout.Widget {
	return s.spaced(s.text(txt, bodySize, font.Normal, dimText, 0))
}

// errorLabel is an error message with room under it.
func (s *Shell) errorLabel(txt string) layout.Widget {
	return s.spaced(s.text(txt, bodySize, font.Normal, errorText, 0))
}

// fieldLabel names the control below it.
func (s *Shell) fieldLabel(txt string) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		return layout.Inset{Bottom: unit.Dp(6)}.Layout(gtx, s.text(txt, bodySize, font.Normal, dimText, 0))
	}
}

// spaced puts the gap between stacked controls under w.
func (s *Shell) spaced(w layout.Widget) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		return layout.Inset{Bottom: unit.Dp(8)}.Layout(gtx, w)
	}
}

// clicker is a control that takes clicks: a widget.Clickable or a
// widget.Bool.
type clicker interface {
	Layout(gtx layout.Context, w layout.Widget) layout.Dimensions
	Hovered() bool
	Pressed() bool
}

// buttonKind is a button's look.
type buttonKind int

const (
	// primaryButton is the window's, or a dialog's, call to action: light
	// on the dark frame.
	primaryButton buttonKind = iota
	// accentButton is the main action of a panel section.
	accentButton
	// secondaryButton is a quiet filled button.
	secondaryButton
	// dangerButton destroys something.
	dangerButton
	// ghostButton has no surface until hovered.
	ghostButton
	// selectedButton is a ghostButton that is on.
	selectedButton
	// disabledButton is greyed out: it takes no click.
	disabledButton
)

// colors are the button's surface and ink for c's state. The keyboard
// focus wins over the pointer, so a hovered button still shows it.
func (k buttonKind) colors(gtx layout.Context, c clicker) (bg, ink color.NRGBA) {
	pick := func(rest, hover, press color.NRGBA) color.NRGBA {
		switch {
		case c.Pressed():
			return press
		case c.Hovered():
			return hover
		}
		return rest
	}
	if !gtx.Enabled() || k == disabledButton {
		switch k {
		case ghostButton:
			return color.NRGBA{}, faintText
		case selectedButton:
			return hoverColor, faintText
		}
		return raisedColor, faintText
	}
	if gtx.Focused(c) {
		if k == primaryButton || k == accentButton {
			return gold, wellColor
		}
		return focusColor, white
	}
	switch k {
	case primaryButton:
		return pick(textColor, white, color.NRGBA{R: 0xC8, G: 0xC8, B: 0xC8, A: 0xFF}), wellColor
	case accentButton:
		return pick(goldSoft, goldHover, goldPress), gold
	case dangerButton:
		return pick(raisedColor, errorSoft, errorPress), errorText
	case ghostButton:
		return pick(color.NRGBA{}, hoverColor, pressColor), textColor
	case selectedButton:
		return pick(selectedColor, pressColor, pressColor), textColor
	}
	return pick(raisedColor, selectedColor, pressColor), textColor
}

// rowColor is the surface of a clickable list row: none at rest, the
// selection's while selected.
func rowColor(gtx layout.Context, c clicker, selected bool) color.NRGBA {
	kind := ghostButton
	if selected {
		kind = selectedButton
	}
	bg, _ := kind.colors(gtx, c)
	return bg
}

// button is a button of kind k with an optional icon before its text (no
// text: an icon-only square). It is as wide as its content, or as the
// minimum width when wider, with the content centred.
func (s *Shell) button(c clicker, k buttonKind, ic *icon.Icon, txt string) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		return c.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			semantic.Button.Add(gtx.Ops)
			bg, ink := k.colors(gtx, c)
			h := gtx.Dp(controlHeight)
			call, content := measure(gtx, func(gtx layout.Context) layout.Dimensions {
				pad := unit.Dp(9)
				if txt == "" {
					pad = unit.Dp(8)
				}
				return layout.Inset{Left: pad, Right: pad}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							if ic == nil {
								return layout.Dimensions{}
							}
							return ic.Layout(gtx, iconSize, ink)
						}),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							if ic == nil || txt == "" {
								return layout.Dimensions{}
							}
							return layout.Spacer{Width: unit.Dp(7)}.Layout(gtx)
						}),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							if txt == "" {
								return layout.Dimensions{}
							}
							return s.text(txt, bodySize, font.Medium, ink, 1)(gtx)
						}),
					)
				})
			})
			size := image.Pt(max(content.X, gtx.Constraints.Min.X), h)
			if txt == "" {
				size.X = max(size.X, h)
			}
			fillRRect(gtx, size, controlRadius, bg)
			place(gtx, image.Pt((size.X-content.X)/2, (size.Y-content.Y)/2), call)
			pointerCursor(gtx, size)
			return layout.Dimensions{Size: size, Baseline: (size.Y - content.Y) / 2}
		})
	}
}

// fullButton is button stretched over the width it is given.
func (s *Shell) fullButton(c clicker, k buttonKind, ic *icon.Icon, txt string) layout.Widget {
	b := s.button(c, k, ic, txt)
	return func(gtx layout.Context) layout.Dimensions {
		gtx.Constraints.Min.X = gtx.Constraints.Max.X
		return b(gtx)
	}
}

// stretch lays w out at the full width it is given.
func (s *Shell) stretch(w layout.Widget) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		gtx.Constraints.Min.X = gtx.Constraints.Max.X
		return w(gtx)
	}
}

// toggleButton is a quiet button that fills while on.
func (s *Shell) toggleButton(c clicker, ic *icon.Icon, txt string, on bool) layout.Widget {
	if on {
		return s.button(c, selectedButton, ic, txt)
	}
	return s.button(c, ghostButton, ic, txt)
}

// iconToggle is a square icon-only toggleButton.
func (s *Shell) iconToggle(c clicker, ic *icon.Icon, on bool) layout.Widget {
	return s.toggleButton(c, ic, "", on)
}

// buttonRow lays buttons out side by side, sharing the width equally, with
// a gap between them.
func buttonRow(buttons ...layout.Widget) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		children := make([]layout.FlexChild, 0, 2*len(buttons))
		for i, b := range buttons {
			if i > 0 {
				children = append(children, layout.Rigid(layout.Spacer{Width: unit.Dp(6)}.Layout))
			}
			children = append(children, layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints.Min.X = gtx.Constraints.Max.X
				return b(gtx)
			}))
		}
		return layout.Inset{Bottom: unit.Dp(8)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{}.Layout(gtx, children...)
		})
	}
}

// segment is one option of a segmented choice: a click target and its
// name.
type segment struct {
	click *widget.Clickable
	text  string
}

// segments lays the options of a closed choice side by side in a well, the
// current one filled; stretch shares the whole width equally between them.
func (s *Shell) segments(current int, stretch bool, options ...segment) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		pad, h := gtx.Dp(3), gtx.Dp(controlHeight)
		widths := make([]int, len(options))
		total := 2 * pad
		for i, o := range options {
			_, size := measure(gtx, s.text(o.text, bodySize, font.Medium, textColor, 1))
			widths[i] = size.X + gtx.Dp(20)
			if stretch {
				widths[i] = (gtx.Constraints.Max.X - 2*pad) / len(options)
			}
			total += widths[i]
		}
		fillRRect(gtx, image.Pt(total, h), controlRadius+1, wellColor)
		x := pad
		for i, o := range options {
			size := image.Pt(widths[i], h-2*pad)
			at(gtx, image.Pt(x, pad), func(gtx layout.Context) layout.Dimensions {
				return o.click.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					fillRRect(gtx, size, controlRadius-1, rowColor(gtx, o.click, i == current))
					ink := dimText
					if i == current {
						ink = textColor
					}
					gtx.Constraints.Max.X = size.X
					call, txt := measure(gtx, s.text(o.text, bodySize, font.Medium, ink, 1))
					place(gtx, size.Sub(txt).Div(2), call)
					pointerCursor(gtx, size)
					return layout.Dimensions{Size: size}
				})
			})
			x += widths[i]
		}
		return layout.Dimensions{Size: image.Pt(total, h)}
	}
}

// field is a single-line text field with an optional icon inside on the
// left; its well turns gold-brown while it has the focus.
func (s *Shell) field(e *widget.Editor, hint string, lead *icon.Icon) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		return layout.Inset{Bottom: unit.Dp(8)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			return s.bareField(gtx, e, hint, lead)
		})
	}
}

// bareField is field without the gap under it.
func (s *Shell) bareField(gtx layout.Context, e *widget.Editor, hint string, lead *icon.Icon) layout.Dimensions {
	gtx.Constraints.Min.X = gtx.Constraints.Max.X
	h := gtx.Dp(controlHeight)
	size := image.Pt(gtx.Constraints.Max.X, h)
	bg := wellColor
	if gtx.Focused(e) {
		bg = goldSoft
	}
	defer s.fieldArea(gtx, size)()
	fillRRect(gtx, size, controlRadius, bg)
	left := unit.Dp(10)
	if lead != nil {
		off := (h - gtx.Dp(iconSize)) / 2
		at(gtx, image.Pt(gtx.Dp(10), off), func(gtx layout.Context) layout.Dimensions { return lead.Layout(gtx, iconSize, dimText) })
		left = unit.Dp(10) + iconSize + unit.Dp(8)
	}
	ed := material.Editor(s.Theme, e, hint)
	ed.Color = textColor
	ed.HintColor = faintText
	ed.SelectionColor = focusColor
	ed.TextSize = bodySize
	call, content := measure(gtx, func(gtx layout.Context) layout.Dimensions {
		gtx.Constraints.Max.X = max(0, size.X-gtx.Dp(left)-gtx.Dp(10))
		gtx.Constraints.Min.X = gtx.Constraints.Max.X
		return ed.Layout(gtx)
	})
	place(gtx, image.Pt(gtx.Dp(left), (h-content.Y)/2), call)
	return layout.Dimensions{Size: size}
}

// fieldButton is a field with a button after it, on one line.
func (s *Shell) fieldButton(e *widget.Editor, hint string, lead *icon.Icon, b layout.Widget) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		return layout.Inset{Bottom: unit.Dp(8)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
				layout.Flexed(1, func(gtx layout.Context) layout.Dimensions { return s.bareField(gtx, e, hint, lead) }),
				layout.Rigid(layout.Spacer{Width: unit.Dp(6)}.Layout),
				layout.Rigid(b),
			)
		})
	}
}

// checkBox is a check mark and its text, over a widget.Bool.
func (s *Shell) checkBox(b *widget.Bool, txt string) layout.Widget {
	return s.checkRow(b, txt, b.Value)
}

// checkRow is a check mark and its text, set by on and clicked through c.
func (s *Shell) checkRow(c clicker, txt string, on bool) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		return c.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			dims := layout.Flex{Alignment: layout.Middle}.Layout(gtx,
				layout.Rigid(func(gtx layout.Context) layout.Dimensions { return checkMark(gtx, c, on) }),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return layout.Inset{Left: unit.Dp(8)}.Layout(gtx, s.text(txt, bodySize, font.Normal, textColor, 1))
				}),
			)
			pointerCursor(gtx, dims.Size)
			return dims
		})
	}
}

// checkMark is the 16 dp box of a check box that c clicks: a filled grey
// square, gold with a check while on.
func checkMark(gtx layout.Context, c clicker, on bool) layout.Dimensions {
	n := gtx.Dp(16)
	size := image.Pt(n, n)
	bg := pressColor
	switch {
	case !gtx.Enabled():
		bg = hoverColor
	case gtx.Focused(c):
		bg = white
	case on:
		bg = gold
	case c.Hovered():
		bg = thumbColor
	}
	fillRRect(gtx, size, 4, bg)
	if on {
		off := (n - gtx.Dp(12)) / 2
		at(gtx, image.Pt(off, off), func(gtx layout.Context) layout.Dimensions { return icon.Check.Layout(gtx, 12, wellColor) })
	}
	return layout.Dimensions{Size: size}
}

// chip is a small button with text only; current shows it filled.
func (s *Shell) chip(c *widget.Clickable, txt string, current bool) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		return c.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			kind := secondaryButton
			if current {
				kind = accentButton
			}
			bg, ink := kind.colors(gtx, c)
			call, content := measure(gtx, s.text(txt, bodySize, font.Medium, ink, 1))
			h := gtx.Dp(26)
			size := image.Pt(content.X+gtx.Dp(20), h)
			fillRRect(gtx, size, controlRadius, bg)
			place(gtx, image.Pt(gtx.Dp(10), (h-content.Y)/2), call)
			pointerCursor(gtx, size)
			return layout.Dimensions{Size: size}
		})
	}
}

// stepper is "‹ text ›" in a well: prev and next step through a closed
// list; with toggle set, clicking the text clicks it (opening the whole
// list).
func (s *Shell) stepper(prev, next, toggle *widget.Clickable, txt string) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		return layout.Inset{Bottom: unit.Dp(8)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			size := image.Pt(gtx.Constraints.Max.X, gtx.Dp(controlHeight))
			fillRRect(gtx, size, controlRadius, wellColor)
			gtx.Constraints = layout.Exact(size)
			return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
				layout.Rigid(s.iconToggle(prev, icon.ChevronLeft, false)),
				layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
					w := func(gtx layout.Context) layout.Dimensions {
						gtx.Constraints.Min = gtx.Constraints.Max
						return layout.Center.Layout(gtx, s.text(txt, bodySize, font.Medium, textColor, 1))
					}
					if toggle == nil {
						return w(gtx)
					}
					return toggle.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
						fillRRect(gtx, gtx.Constraints.Max, controlRadius, rowColor(gtx, toggle, false))
						dims := w(gtx)
						pointerCursor(gtx, dims.Size)
						return dims
					})
				}),
				layout.Rigid(s.iconToggle(next, icon.ChevronRight, false)),
			)
		})
	}
}

// listItem is one clickable row of a closed list; the current one is
// filled.
func (s *Shell) listItem(c *widget.Clickable, txt string, current bool) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		gtx.Constraints.Min.X = gtx.Constraints.Max.X
		return c.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			ink := dimText
			if current {
				ink = textColor
			}
			call, content := measure(gtx, func(gtx layout.Context) layout.Dimensions {
				return layout.Inset{Top: unit.Dp(6), Bottom: unit.Dp(6), Left: unit.Dp(10)}.Layout(gtx, s.text(txt, bodySize, font.Normal, ink, 1))
			})
			size := image.Pt(gtx.Constraints.Max.X, content.Y)
			fillRRect(gtx, size, controlRadius, rowColor(gtx, c, current))
			call.Add(gtx.Ops)
			pointerCursor(gtx, size)
			return layout.Dimensions{Size: size}
		})
	}
}

// fold is an inspector section's header click and whether its body is
// folded away.
type fold struct {
	click  widget.Clickable
	closed bool
}

// section is an inspector section across the whole panel: a header with
// the icon, the title, an optional note and a chevron that folds the body
// away, then the body, and a line under it all. id names the section
// whatever the language, so it stays folded.
func (s *Shell) section(id string, ic *icon.Icon, title, note string, body ...layout.FlexChild) layout.Widget {
	f, ok := s.folds[id]
	if !ok {
		f = new(fold)
		s.folds[id] = f
	}
	return func(gtx layout.Context) layout.Dimensions {
		for f.click.Clicked(gtx) {
			f.closed = !f.closed
		}
		header := func(gtx layout.Context) layout.Dimensions {
			return f.click.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				size := image.Pt(gtx.Constraints.Max.X, gtx.Dp(42))
				fillRect(gtx, image.Rectangle{Max: size}, rowColor(gtx, &f.click, false))
				chevron := icon.ChevronDown
				if f.closed {
					chevron = icon.ChevronRight
				}
				call, content := measure(gtx, func(gtx layout.Context) layout.Dimensions {
					return layout.Inset{Left: panelPadding, Right: panelPadding}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
						return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
							layout.Rigid(func(gtx layout.Context) layout.Dimensions { return ic.Layout(gtx, iconSize, dimText) }),
							layout.Rigid(layout.Spacer{Width: unit.Dp(8)}.Layout),
							layout.Rigid(s.text(title, bodySize, font.SemiBold, textColor, 1)),
							layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
								gtx.Constraints.Min.X = gtx.Constraints.Max.X
								return layout.Inset{Left: unit.Dp(12), Right: unit.Dp(8)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
									return layout.E.Layout(gtx, s.text(note, bodySize, font.Normal, dimText, 1))
								})
							}),
							layout.Rigid(func(gtx layout.Context) layout.Dimensions { return chevron.Layout(gtx, 14, dimText) }),
						)
					})
				})
				place(gtx, image.Pt(0, (size.Y-content.Y)/2), call)
				pointerCursor(gtx, size)
				return layout.Dimensions{Size: size}
			})
		}
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(header),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				if f.closed || len(body) == 0 {
					return layout.Dimensions{}
				}
				return layout.Inset{Left: panelPadding, Right: panelPadding, Bottom: unit.Dp(8)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{Axis: layout.Vertical}.Layout(gtx, body...)
				})
			}),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				size := image.Pt(gtx.Constraints.Max.X, gtx.Dp(1))
				fillRect(gtx, image.Rectangle{Max: size}, lineColor)
				return layout.Dimensions{Size: size}
			}),
		)
	}
}

// progressBar is a thin gold bar filled to p (0 to 1).
func progressBar(gtx layout.Context, p float32) layout.Dimensions {
	size := image.Pt(gtx.Constraints.Max.X, gtx.Dp(4))
	fillRRect(gtx, size, 2, selectedColor)
	done := image.Pt(int(float32(size.X)*min(max(p, 0), 1)), size.Y)
	if done.X > 0 {
		fillRRect(gtx, done, 2, gold)
	}
	return layout.Dimensions{Size: size}
}

// scrollList is the material list styled to the palette. Its bar shows
// whenever the content overflows; anchor tells whether it takes room of
// its own or lies over the content's padding.
func (s *Shell) scrollList(l *widget.List, anchor material.AnchorStrategy) material.ListStyle {
	ls := material.List(s.Theme, l)
	ls.AnchorStrategy = anchor
	ls.Indicator.Color = thumbColor
	ls.Indicator.HoverColor = dimText
	ls.Indicator.MinorWidth = 5
	ls.Indicator.CornerRadius = 2
	ls.Track.Color = lineColor
	return ls
}

// The inspector's lists of zones and areas show this many rows; longer
// ones scroll on their own, so the selection's section stays in reach.
const (
	listRows   = 7
	listHeight = unit.Dp(344)
)

// rowList stacks n rows, scrolling in l past listRows of them.
func (s *Shell) rowList(l *widget.List, n int, row func(i int) layout.Widget) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		return layout.Inset{Bottom: unit.Dp(6)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			if n <= listRows {
				rows := make([]layout.FlexChild, n)
				for i := range rows {
					rows[i] = layout.Rigid(row(i))
				}
				return layout.Flex{Axis: layout.Vertical}.Layout(gtx, rows...)
			}
			l.Axis = layout.Vertical
			gtx.Constraints = layout.Exact(image.Pt(gtx.Constraints.Max.X, gtx.Dp(listHeight)))
			return s.scrollList(l, material.Occupy).Layout(gtx, n, func(gtx layout.Context, i int) layout.Dimensions { return row(i)(gtx) })
		})
	}
}
