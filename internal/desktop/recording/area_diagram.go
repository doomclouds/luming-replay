package recording

import (
	"fmt"
	"math"

	"github.com/doomclouds/luming-replay/internal/domain"

	"github.com/egoist/mygo/ui"
)

type areaProjection struct {
	box ui.Rect
	src domain.Source
}

func areaFit(src domain.Source, box ui.Rect) areaProjection {
	scale := min(max(0, box.W-10)/float32(src.Width), max(0, box.H-10)/float32(src.Height))
	w, h := float32(src.Width)*scale, float32(src.Height)*scale
	box = ui.Rect{X: box.X + (box.W-w)/2, Y: box.Y + (box.H-h)/2, W: w, H: h}
	return areaProjection{src: src, box: box}
}

func (d areaProjection) toPixel(x, y float32) (int, int) {
	fx := max(0, min(1, (x-d.box.X)/d.box.W))
	fy := max(0, min(1, (y-d.box.Y)/d.box.H))
	return int(math.Round(float64(fx) * float64(d.src.Width))), int(math.Round(float64(fy) * float64(d.src.Height)))
}

func (d areaProjection) project(r domain.Rect) ui.Rect {
	x, y := d.box.W/float32(d.src.Width), d.box.H/float32(d.src.Height)
	return ui.Rect{
		X: d.box.X + float32(r.X)*x, Y: d.box.Y + float32(r.Y)*y,
		W: float32(r.Width) * x, H: float32(r.Height) * y,
	}
}

func areaDiagram(c *ui.Context, src domain.Source, area *domain.Rect, text areaLabels) {
	ui.Column(c).Grow(1).Basis(0).MinWidth(0).FillHeight().Gap(5).AlignItems(ui.Center).Children(func() {
		pad := ui.Box(c.Key("area")).Grow(1).Basis(0).MinHeight(0).FillWidth().Radius(10).
			Background(ui.Hex("17181c")).Label(text.drag).Tooltip(text.drag).Focusable().Cursor(ui.CursorCrosshair)
		pad.Draw(func(p *ui.Painter, r ui.Rect) {
			d := areaFit(src, r)
			areaPaper(p, d.box)
			areaSelected(p, d.project(*area))
		})
		areaPointer(pad, src, area)
		areaKeys(pad, src, area)
		ui.Text(c, fmt.Sprintf("%d × %d px", src.Width, src.Height)).SingleLine().FontSize(11).
			TextColor(ui.Hex("a8acba"))
	})
}

type areaDrag struct {
	held   bool
	active bool
	x, y   int
}

func areaPointer(pad ui.Element, src domain.Source, area *domain.Rect) {
	drag := ui.Local(pad, "drag", func() areaDrag { return areaDrag{} })
	dx, dy, held := pad.Dragged()
	if !held {
		*drag = areaDrag{}
		return
	}
	bounds := pad.Bounds()
	d := areaFit(src, ui.Rect{W: bounds.W, H: bounds.H})
	x, y, _ := pad.PointerPosition()
	if !drag.held {
		drag.held = true
		drag.active = d.box.Contains(x, y)
		if drag.active {
			drag.x, drag.y = d.toPixel(x, y)
		}
	}
	if !drag.active || dx == 0 && dy == 0 {
		return
	}
	endX, endY := d.toPixel(x, y)
	left, top := min(drag.x, endX), min(drag.y, endY)
	*area = areaClamp(src, domain.Rect{
		X: left, Y: top, Width: max(drag.x, endX) - left, Height: max(drag.y, endY) - top,
	})
}

func areaKeys(pad ui.Element, src domain.Source, area *domain.Rect) {
	move := func(dx, dy int) {
		area.X = max(0, min(src.Width-area.Width, area.X+dx))
		area.Y = max(0, min(src.Height-area.Height, area.Y+dy))
	}
	pad.OnShortcut(0, ui.KeyLeft, func() { move(-1, 0) })
	pad.OnShortcut(0, ui.KeyRight, func() { move(1, 0) })
	pad.OnShortcut(0, ui.KeyUp, func() { move(0, -1) })
	pad.OnShortcut(0, ui.KeyDown, func() { move(0, 1) })
}

func areaPaper(p *ui.Painter, box ui.Rect) {
	p.FillGradient(box, ui.LinearGradient{From: ui.Hex("343947"), To: ui.Hex("252731"), Angle: 140}, 3)
	grid := ui.Hex("818899").Alpha(0.24)
	for i := 1; i < 8; i++ {
		x := box.X + float32(i)*box.W/8
		y := box.Y + float32(i)*box.H/8
		p.Line(x, box.Y, x, box.Y+box.H, 1, grid)
		p.Line(box.X, y, box.X+box.W, y, 1, grid)
	}
	p.Stroke(box, ui.Hex("5a5e6c"), 3, 1)
}

func areaSelected(p *ui.Painter, r ui.Rect) {
	accent := ui.Hex("ff6847")
	p.Fill(r, accent.Alpha(0.2), 1)
	p.Stroke(r, accent, 1, 1.5)
	for _, x := range []float32{r.X, r.X + r.W} {
		for _, y := range []float32{r.Y, r.Y + r.H} {
			p.Fill(ui.Rect{X: x - 2.5, Y: y - 2.5, W: 5, H: 5}, ui.Hex("ffad92"), 1)
		}
	}
}
