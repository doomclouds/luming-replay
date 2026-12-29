package timeline

import (
	"math"
	"time"

	"github.com/doomclouds/luming-replay/internal/domain"

	"github.com/egoist/mygo/ui"
)

type geometry struct {
	outer, video ui.Rect
	crop         ui.Rect
}

func frameBox(box ui.Rect, w, h int) ui.Rect {
	if w <= 0 || h <= 0 || box.W <= 0 || box.H <= 0 {
		return ui.Rect{}
	}
	scale := min(box.W/float32(w), box.H/float32(h))
	width, height := float32(w)*scale, float32(h)*scale
	return ui.Rect{X: box.X + (box.W-width)/2, Y: box.Y + (box.H-height)/2, W: width, H: height}
}

func layout(box ui.Rect, v Model, other bool) geometry {
	clip := v.Clip
	if other {
		w, h := v.Other.Size()
		frame := frameBox(box, w, h)
		return geometry{outer: frame, video: frame, crop: ui.Rect{W: 1, H: 1}}
	}
	outer := frameBox(box, clip.Width, clip.Height)
	margin := min(outer.W, outer.H) * float32(clip.Style.Padding) / 100
	if clip.Style.Backdrop == domain.Original {
		margin = 0
	}
	video := ui.Rect{X: outer.X + margin, Y: outer.Y + margin, W: outer.W - 2*margin, H: outer.H - 2*margin}
	zoom, x, y := domain.Camera(clip, v.Position)
	size := float32(1 / zoom)
	crop := ui.Rect{X: float32(x) - size/2, Y: float32(y) - size/2, W: size, H: size}
	return geometry{outer: outer, video: video, crop: crop}
}

func (g geometry) focus(x, y float32) (float64, float64) {
	fx := g.crop.X + (x-g.video.X)/g.video.W*g.crop.W
	fy := g.crop.Y + (y-g.video.Y)/g.video.H*g.crop.H
	return float64(max(0, min(1, fx))), float64(max(0, min(1, fy)))
}

func Backdrop(style string, box ui.Rect) ui.LinearGradient {
	angle := 90 + math.Atan2(float64(box.H), float64(box.W))*180/math.Pi
	gradient := ui.LinearGradient{Angle: float32(angle)}
	switch style {
	case domain.Dusk:
		gradient.From, gradient.To = ui.Hex("6658D4"), ui.Hex("F3A17A")
	case domain.Lagoon:
		gradient.From, gradient.To = ui.Hex("137E88"), ui.Hex("A1E9DD")
	case domain.Graphite:
		gradient.From, gradient.To = ui.Hex("202838"), ui.Hex("56647F")
	}
	return gradient
}

func Preview(p *ui.Painter, r ui.Rect, clip domain.Clip, frame *ui.Bitmap, at time.Duration) {
	if frame == nil {
		return
	}
	g := layout(r, Model{Clip: clip, Position: at}, false)
	g.paint(p, frame, clip.Style.Backdrop)
}

func (g geometry) paint(p *ui.Painter, frame *ui.Bitmap, backdrop string) {
	p.Fill(ui.Rect{X: g.outer.X, Y: g.outer.Y + 3, W: g.outer.W, H: g.outer.H}, ui.Hex("0e0f12"), 0)
	if backdrop != domain.Original && g.outer != g.video {
		p.FillGradient(g.outer, Backdrop(backdrop, g.outer), 0)
	}
	w, h := frame.Size()
	source := ui.Rect{
		X: g.crop.X * float32(w), Y: g.crop.Y * float32(h),
		W: g.crop.W * float32(w), H: g.crop.H * float32(h),
	}
	p.ImageRegion(frame, source, g.video, ui.ImageOptions{})
	p.Stroke(g.outer, ui.Hex("ffffff").Alpha(0.14), 0, 1)
}

func crosshair(p *ui.Painter, x, y float32) {
	ring := ui.Rect{X: x - 9, Y: y - 9, W: 18, H: 18}
	p.Stroke(ring, ui.Hex("101114").Alpha(0.7), 9, 4)
	p.Stroke(ring, ui.Hex("ffffff"), 9, 2)
	p.Fill(ui.Rect{X: x - 3, Y: y - 3, W: 6, H: 6}, ui.Hex("ff6847"), 3)
}

func canvas(c *ui.Context, v Model, text labels) {
	ui.Row(c.Key("canvas")).Grow(1).Basis(0).MinHeight(0).FillWidth().Gap(12).Padding(14).Children(func() {
		pane(c, v, text, false)
		if v.Compare {
			pane(c, v, text, true)
		}
	})
}

func paneWeight(v Model, other bool) float32 {
	if !v.Compare || v.Other == nil || v.Clip.Height <= 0 {
		return 1
	}
	w, h := v.Other.Size()
	if h <= 0 {
		return 1
	}
	a, b := float32(v.Clip.Width)/float32(v.Clip.Height), float32(w)/float32(h)
	share := max(0.34, min(0.66, a/(a+b)))
	if other {
		return 1 - share
	}
	return share
}

func pane(c *ui.Context, v Model, text labels, other bool) {
	frame, badge := v.Frame, text.edited
	if other {
		frame, badge = v.Other, text.original
	}
	pane := ui.Box(c.Key(other)).Grow(paneWeight(v, other)).Basis(0).MinWidth(0).FillHeight().Center().Clip()
	if frame == nil {
		pane.Children(func() { ui.Text(c, text.waiting).TextColor(ui.Hex("a8aab4")).FontSize(13) })
		return
	}
	if other {
		pane.Role(ui.RoleImage).Label(badge)
	} else if v.Focus != nil {
		focus(pane, v, text)
	}
	pane.Draw(func(p *ui.Painter, r ui.Rect) {
		g := layout(r, v, other)
		backdrop := v.Clip.Style.Backdrop
		if other {
			backdrop = domain.Original
		}
		g.paint(p, frame, backdrop)
		g.drawPin(p, v)
		if v.Compare && g.outer.Y-r.Y >= 24 {
			p.Text(g.outer.X, g.outer.Y-21, badge, 11, ui.Hex("b6b8c3"))
		}
	})
}

func focus(pane ui.Element, v Model, text labels) {
	if v.PinMode {
		text.focus = text.pin
	}
	pane.Focusable().Role(ui.RoleButton).Label(text.focus)
	x, y, over := pane.PointerPosition()
	bounds := pane.Bounds()
	g := layout(ui.Rect{W: bounds.W, H: bounds.H}, v, false)
	over = over && g.video.Contains(x, y)
	if over {
		pane.Cursor(ui.CursorCrosshair).Tooltip(text.focus)
	}
	pane.OnClick(func() {
		if pane.FocusVisible() && g.video.W > 0 && g.video.H > 0 {
			v.Focus(g.focus(bounds.W/2, bounds.H/2))
		} else if over {
			v.Focus(g.focus(x, y))
		}
	})
	if over && !v.Playing {
		pane.DrawOver(func(p *ui.Painter, r ui.Rect) { crosshair(p, r.X+x, r.Y+y) })
	}
}

func (g geometry) drawPin(p *ui.Painter, v Model) {
	pin := v.Pin
	if !pin.Pinned || pin.At != v.Presented || v.Playing || v.Compare || g.crop.W <= 0 || g.crop.H <= 0 {
		return
	}
	x := g.video.X + (float32(pin.X)-g.crop.X)*g.video.W/g.crop.W
	y := g.video.Y + (float32(pin.Y)-g.crop.Y)*g.video.H/g.crop.H
	if !g.video.Contains(x, y) {
		return
	}
	accent := ui.Hex("ff704f")
	p.Clip(g.video, 0, func() {
		r := ui.Rect{X: x - 16, Y: y - 16, W: 32, H: 32}
		p.Fill(r, accent.Alpha(.18), 16)
		p.Stroke(r, ui.Hex("15161a").Alpha(.65), 16, 5)
		p.Stroke(r, accent, 16, 3)
		p.Fill(ui.Rect{X: x - 4, Y: y - 4, W: 8, H: 8}, ui.Hex("f5f5f8"), 4)
		dx, dy := float32(1), float32(-1)
		if x > g.video.X+g.video.W/2 {
			dx = -1
		}
		if y < g.video.Y+g.video.H/2 {
			dy = 1
		}
		points := [][2]float32{{x + dx*12, y + dy*12}, {x + dx*38, y + dy*38}, {x + dx*70, y + dy*38}}
		p.StrokePolyline(points, 5, ui.Hex("141518").Alpha(0.65))
		p.StrokePolyline(points, 3, accent)
	})
}
