package desktop

import (
	"fmt"
	"math"
	"time"

	"github.com/doomclouds/luming-replay/internal/domain"
	"github.com/egoist/mygo/ui"
)

const studioGrip float32 = 24

type studioTrack struct {
	v          studioModel
	start, end time.Duration
	window     studioWindow
}

func studioTimeline(c *ui.Context, v studioModel, text studioLabels, height float32, window studioWindow) {
	strip := min(126, max(82, height*0.22))
	track := studioTrack{v: v, start: v.Clip.In, end: v.Clip.Out, window: window}
	area := ui.Box(c.Key("rail")).FillWidth().Height(strip).Shrink(0).Padding(0, 10).
		Background(ui.Hex("212227"))
	area.Children(func() {
		track.slider(c, text)
		if v.Trim != nil {
			track.start = track.handle(c, area.Bounds().W-20, text.start, true)
			track.end = track.handle(c, area.Bounds().W-20, text.end, false)
		}
	})
}

func (track *studioTrack) slider(c *ui.Context, text studioLabels) {
	v := track.v
	slider := ui.Box(c.Key("position")).Fill().Focusable().Role(ui.RoleSlider).
		Range(0, v.Clip.Duration.Seconds(), v.Position.Seconds()).Step(v.Clip.MinSpan().Seconds()).
		Label(text.time).Disabled(v.Seek == nil).Cursor(ui.CursorPointer)
	if v.Seek != nil {
		track.scrub(slider)
		slider.OnShortcut(0, ui.KeyHome, func() { v.Seek(0) })
		slider.OnShortcut(0, ui.KeyEnd, func() { v.Seek(v.Clip.Duration) })
		slider.OnShortcut(0, ui.KeyDown, func() { studioStep(v, false) })
		slider.OnShortcut(0, ui.KeyUp, func() { studioStep(v, true) })
		slider.OnShortcut(0, ui.KeyPageDown, func() { v.Seek(max(0, v.Position-track.window.span/10)) })
		slider.OnShortcut(0, ui.KeyPageUp, func() { v.Seek(min(v.Clip.Duration, v.Position+track.window.span/10)) })
	}
	slider.Draw(func(p *ui.Painter, r ui.Rect) { track.paint(p, r) })
}

func (track *studioTrack) scrub(slider ui.Element) {
	dx, dy, held := slider.Dragged()
	prev := ui.Local(slider, track.v.Clip.ID, func() bool { return false })
	still := *prev && dx == 0 && dy == 0
	*prev = held
	if !held || still {
		return
	}
	box := slider.Bounds()
	x, y, _ := slider.PointerPosition()
	if box.W <= studioGrip {
		return
	}
	fraction := max(0, min(1, float64((x-studioGrip/2)/(box.W-studioGrip))))
	w := track.window
	target := w.left + time.Duration(math.Round(fraction*float64(w.span)))
	if fraction > 0 && fraction < 1 {
		target = studioFrameTime(target, track.v.Clip.FPS)
	}
	target = track.snap(box, x, y, max(w.left, min(w.left+w.span, target)))
	if target != track.v.Position || track.v.Playing {
		track.v.Seek(target)
	}
}

func studioFrameTime(at time.Duration, fps float64) time.Duration {
	return time.Duration(math.Round(math.Round(at.Seconds()*fps) * float64(time.Second) / fps))
}

func (track *studioTrack) snap(box ui.Rect, x, y float32, target time.Duration) time.Duration {
	if y < box.H-22 {
		return target
	}
	near := float32(8)
	for _, mark := range track.v.Clip.Marks {
		if !track.window.contains(mark.At) {
			continue
		}
		dx := x - track.window.x(ui.Rect{W: box.W}, mark.At)
		if dx >= -near && dx <= near {
			near = max(dx, -dx)
			target = mark.At
		}
	}
	return target
}

func studioTimeX(r ui.Rect, t, duration time.Duration) float32 {
	return r.X + studioGrip/2 + (r.W-studioGrip)*float32(float64(t)/float64(duration))
}

func (track *studioTrack) paint(p *ui.Painter, r ui.Rect) {
	clip := track.v.Clip
	film := ui.Rect{X: r.X + studioGrip/2, Y: r.Y + 24, W: r.W - studioGrip, H: r.H - 46}
	w := track.window
	studioRuler(p, film, w)
	track.film(p, film)
	track.selection(p, r, film)
	for _, mark := range clip.Marks {
		if w.contains(mark.At) {
			studioFlag(p, w.x(r, mark.At), film.Y+film.H+10, mark.Kind)
		}
	}
	x := w.x(r, track.v.Position)
	handleColor := ui.Hex("f8f9fb")
	p.Fill(ui.Rect{X: x - 2, Y: r.Y + 20, W: 4, H: r.H - 24}, ui.Hex("15161c").Alpha(0.65), 1)
	p.Fill(ui.Rect{X: x - 1, Y: r.Y + 18, W: 2, H: r.H - 22}, handleColor, 1)
	point := new(ui.Path).MoveTo(x-6, r.Y+15).LineTo(x+6, r.Y+15).LineTo(x, r.Y+22).Close()
	p.FillPath(point, handleColor)
}

func (track *studioTrack) selection(p *ui.Painter, r, film ui.Rect) {
	w := track.window
	shade := ui.Hex("0c0d11").Alpha(0.7)
	if track.end < w.left || track.start > w.left+w.span {
		p.Fill(film, shade, 4)
		return
	}
	a, b := w.x(r, max(w.left, track.start)), w.x(r, min(w.left+w.span, track.end))
	p.Fill(ui.Rect{X: film.X, Y: film.Y, W: a - film.X, H: film.H}, shade, 0)
	p.Fill(ui.Rect{X: b, Y: film.Y, W: film.X + film.W - b, H: film.H}, shade, 0)
	p.Stroke(ui.Rect{X: a, Y: film.Y, W: b - a, H: film.H}, ui.Hex("ff6847"), 3, 2)
}

func studioRuler(p *ui.Painter, film ui.Rect, w studioWindow) {
	if film.W <= 0 {
		return
	}
	desired := w.span.Seconds() * 82 / float64(film.W)
	step := 43200.0
	intervals := []float64{0.1, 0.2, 0.5, 1, 2, 5, 10, 15, 30, 60, 120, 300, 600, 900, 1800, 3600, 7200, 14400}
	for _, tick := range intervals {
		if tick >= desired {
			step = tick
			break
		}
	}
	minor := ui.Hex("696b76")
	label := ui.Hex("b4b6c0")
	for i := int(math.Ceil(w.left.Seconds() / step)); float64(i)*step <= (w.left + w.span).Seconds(); i++ {
		x := film.X + film.W*float32((float64(i)*step-w.left.Seconds())/w.span.Seconds())
		p.Fill(ui.Rect{X: x, Y: film.Y - 6, W: 1, H: 5}, minor, 0)
		if x+55 < film.X+film.W {
			p.Text(x, film.Y-23, studioTick(float64(i)*step, step), 11, label)
		}
		for j := 1; j < 4; j++ {
			tick := x + film.W*float32(float64(j)*step/(4*w.span.Seconds()))
			if tick < film.X+film.W {
				p.Fill(ui.Rect{X: tick, Y: film.Y - 4, W: 1, H: 3}, minor, 0)
			}
		}
	}
}

func studioTick(seconds, step float64) string {
	if step < 1 && seconds < 60 {
		return fmt.Sprintf("%.1fs", seconds)
	}
	n := int(seconds)
	if step < 1 {
		tenth := int(math.Round(seconds*10)) % 10
		if n >= 3600 {
			return fmt.Sprintf("%d:%02d:%02d.%d", n/3600, n/60%60, n%60, tenth)
		}
		return fmt.Sprintf("%02d:%02d.%d", n/60, n%60, tenth)
	}
	if n >= 3600 {
		return fmt.Sprintf("%d:%02d:%02d", n/3600, n/60%60, n%60)
	}
	return fmt.Sprintf("%02d:%02d", n/60, n%60)
}

func (track *studioTrack) film(p *ui.Painter, film ui.Rect) {
	p.Fill(film, ui.Hex("30323a"), 4)
	frames := track.v.Thumbs
	if track.window.span < track.v.Clip.Duration {
		track.detail(p, film)
		return
	}
	if len(frames) == 0 {
		return
	}
	count := max(1, min(len(frames), int(film.W/65)))
	width := film.W / float32(count)
	p.Clip(film, 4, func() {
		for i := range count {
			frame := frames[i*len(frames)/count]
			if frame != nil {
				tile := ui.Rect{X: film.X + float32(i)*width, Y: film.Y, W: width - 1, H: film.H}
				p.Image(frame, tile, ui.Cover)
			}
		}
	})
}

func (track *studioTrack) detail(p *ui.Painter, film ui.Rect) {
	w := track.window
	clip := track.v.Clip
	frames := track.v.Thumbs
	gap := film.W / float32(w.span.Seconds()*clip.FPS)
	if gap >= 4 {
		index := int(math.Ceil(w.left.Seconds() * clip.FPS))
		for i := index; float64(i) <= float64((w.left+w.span).Seconds()*clip.FPS); i++ {
			x := film.X + film.W*float32((float64(i)/clip.FPS-w.left.Seconds())/w.span.Seconds())
			p.Fill(ui.Rect{X: x, Y: film.Y, W: 1, H: film.H}, ui.Hex("474953"), 0)
		}
	}
	p.Clip(film, 4, func() {
		for i, frame := range frames {
			at := time.Duration(2*i+1) * clip.Duration / time.Duration(2*len(frames))
			if frame == nil || !w.contains(at) {
				continue
			}
			x := film.X + film.W*float32(float64(at-w.left)/float64(w.span))
			width := min(film.H*1.6, film.W*float32(float64(clip.Duration)/float64(w.span)/float64(len(frames))))
			p.Image(frame, ui.Rect{X: x - width/2, Y: film.Y, W: width - 1, H: film.H}, ui.Cover)
		}
	})
}

func studioFlag(p *ui.Painter, x, y float32, kind string) {
	color := ui.Hex("79d6ca")
	if kind == domain.Note {
		p.Fill(ui.Rect{X: x - 4, Y: y - 4, W: 8, H: 8}, color, 2)
		return
	}
	point := new(ui.Path).MoveTo(x, y-6).LineTo(x+6, y).LineTo(x, y+6).LineTo(x-6, y).Close()
	p.FillPath(point, ui.Hex("ffaf7f"))
}
