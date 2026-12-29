package desktop

import (
	"math"

	"github.com/doomclouds/luming-replay/internal/domain"
	"github.com/egoist/mygo/ui"
)

type studioGeometry struct {
	outer, video ui.Rect
	crop         ui.Rect
}

func studioFrameBox(box ui.Rect, w, h int) ui.Rect {
	if w <= 0 || h <= 0 || box.W <= 0 || box.H <= 0 {
		return ui.Rect{}
	}
	scale := min(box.W/float32(w), box.H/float32(h))
	width, height := float32(w)*scale, float32(h)*scale
	return ui.Rect{X: box.X + (box.W-width)/2, Y: box.Y + (box.H-height)/2, W: width, H: height}
}

func studioLayout(box ui.Rect, v studioModel, other bool) studioGeometry {
	clip := v.Clip
	if other {
		w, h := v.Other.Size()
		frame := studioFrameBox(box, w, h)
		return studioGeometry{outer: frame, video: frame, crop: ui.Rect{W: 1, H: 1}}
	}
	outer := studioFrameBox(box, clip.Width, clip.Height)
	margin := min(outer.W, outer.H) * float32(clip.Style.Padding) / 100
	if clip.Style.Backdrop == domain.Original {
		margin = 0
	}
	video := ui.Rect{X: outer.X + margin, Y: outer.Y + margin, W: outer.W - 2*margin, H: outer.H - 2*margin}
	zoom, x, y := domain.Camera(clip, v.Position)
	size := float32(1 / zoom)
	crop := ui.Rect{X: float32(x) - size/2, Y: float32(y) - size/2, W: size, H: size}
	return studioGeometry{outer: outer, video: video, crop: crop}
}

func (g studioGeometry) focus(x, y float32) (float64, float64) {
	fx := g.crop.X + (x-g.video.X)/g.video.W*g.crop.W
	fy := g.crop.Y + (y-g.video.Y)/g.video.H*g.crop.H
	return float64(max(0, min(1, fx))), float64(max(0, min(1, fy)))
}

func studioBackdrop(style string, box ui.Rect) ui.LinearGradient {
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

func (g studioGeometry) paint(p *ui.Painter, frame *ui.Bitmap, backdrop string) {
	p.Fill(ui.Rect{X: g.outer.X, Y: g.outer.Y + 3, W: g.outer.W, H: g.outer.H}, ui.Hex("0e0f12"), 0)
	if backdrop != domain.Original && g.outer != g.video {
		p.FillGradient(g.outer, studioBackdrop(backdrop, g.outer), 0)
	}
	w, h := frame.Size()
	source := ui.Rect{
		X: g.crop.X * float32(w), Y: g.crop.Y * float32(h),
		W: g.crop.W * float32(w), H: g.crop.H * float32(h),
	}
	p.ImageRegion(frame, source, g.video, ui.ImageOptions{})
	p.Stroke(g.outer, ui.Hex("ffffff").Alpha(0.14), 0, 1)
}

func studioCrosshair(p *ui.Painter, x, y float32) {
	ring := ui.Rect{X: x - 9, Y: y - 9, W: 18, H: 18}
	p.Stroke(ring, ui.Hex("101114").Alpha(0.7), 9, 4)
	p.Stroke(ring, ui.Hex("ffffff"), 9, 2)
	p.Fill(ui.Rect{X: x - 3, Y: y - 3, W: 6, H: 6}, ui.Hex("ff6847"), 3)
}

func studioCanvas(c *ui.Context, v studioModel, text studioLabels) {
	ui.Row(c.Key("canvas")).Grow(1).Basis(0).MinHeight(0).FillWidth().Gap(12).Padding(14).Children(func() {
		studioPane(c, v, text, false)
		if v.Compare {
			studioPane(c, v, text, true)
		}
	})
}

func studioPaneWeight(v studioModel, other bool) float32 {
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

func studioPane(c *ui.Context, v studioModel, text studioLabels, other bool) {
	frame, badge := v.Frame, text.edited
	if other {
		frame, badge = v.Other, text.original
	}
	pane := ui.Box(c.Key(other)).Grow(studioPaneWeight(v, other)).Basis(0).MinWidth(0).FillHeight().Center().Clip()
	if frame == nil {
		pane.Children(func() { ui.Text(c, text.waiting).TextColor(ui.Hex("a8aab4")).FontSize(13) })
		return
	}
	if other {
		pane.Role(ui.RoleImage).Label(badge)
	} else if v.Focus != nil {
		studioFocus(pane, v, text)
	}
	pane.Draw(func(p *ui.Painter, r ui.Rect) {
		g := studioLayout(r, v, other)
		backdrop := v.Clip.Style.Backdrop
		if other {
			backdrop = domain.Original
		}
		g.paint(p, frame, backdrop)
		if v.Compare && g.outer.Y-r.Y >= 24 {
			p.Text(g.outer.X, g.outer.Y-21, badge, 11, ui.Hex("b6b8c3"))
		}
	})
}

func studioFocus(pane ui.Element, v studioModel, text studioLabels) {
	pane.Focusable().Role(ui.RoleButton).Label(text.focus)
	x, y, over := pane.PointerPosition()
	bounds := pane.Bounds()
	g := studioLayout(ui.Rect{W: bounds.W, H: bounds.H}, v, false)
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
		pane.DrawOver(func(p *ui.Painter, r ui.Rect) { studioCrosshair(p, r.X+x, r.Y+y) })
	}
}
