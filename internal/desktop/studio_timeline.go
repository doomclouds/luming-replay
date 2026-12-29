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
}

func studioTimeline(c *ui.Context, v studioModel, text studioLabels, height float32) {
	strip := min(126, max(82, height*0.22))
	track := studioTrack{v: v, start: v.Clip.In, end: v.Clip.Out}
	area := ui.Box(c.Key("rail")).FillWidth().Height(strip).Shrink(0).Padding(0, 10).
		Background(ui.Hex("212227"))
	area.Children(func() {
		track.slider(c, text)
		if v.Trim != nil {
			track.start = studioHandle(c, area.Bounds().W-20, v, text.start, true)
			track.end = studioHandle(c, area.Bounds().W-20, v, text.end, false)
		}
	})
}

func (track *studioTrack) slider(c *ui.Context, text studioLabels) {
	v := track.v
	pos := v.Position.Seconds()
	slider := ui.SliderBase(c.Key("position"), &pos, 0, v.Clip.Duration.Seconds()).
		Step(v.Clip.MinSpan().Seconds()).Label(text.time).Fill().PaddingX(studioGrip / 2).
		Disabled(v.Seek == nil).Cursor(ui.CursorPointer)
	slider.OnChange(func() {
		target := time.Duration(math.Round(pos * float64(time.Second)))
		if slider.Pressed() {
			x, y, _ := slider.PointerPosition()
			target = track.snap(slider.Bounds(), x, y, target)
		}
		v.Seek(max(0, min(v.Clip.Duration, target)))
	})
	slider.Draw(func(p *ui.Painter, r ui.Rect) { track.paint(p, r) })
}

func (track *studioTrack) snap(box ui.Rect, x, y float32, target time.Duration) time.Duration {
	if y < box.H-22 {
		return target
	}
	near := float32(8)
	for _, mark := range track.v.Clip.Marks {
		dx := x - studioTimeX(ui.Rect{W: box.W}, mark.At, track.v.Clip.Duration)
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
	studioRuler(p, film, clip.Duration)
	studioFilm(p, film, track.v.Thumbs)
	a, b := studioTimeX(r, track.start, clip.Duration), studioTimeX(r, track.end, clip.Duration)
	shade := ui.Hex("0c0d11").Alpha(0.7)
	p.Fill(ui.Rect{X: film.X, Y: film.Y, W: a - film.X, H: film.H}, shade, 0)
	p.Fill(ui.Rect{X: b, Y: film.Y, W: film.X + film.W - b, H: film.H}, shade, 0)
	p.Stroke(ui.Rect{X: a, Y: film.Y, W: b - a, H: film.H}, ui.Hex("ff6847"), 3, 2)
	for _, mark := range clip.Marks {
		studioFlag(p, studioTimeX(r, mark.At, clip.Duration), film.Y+film.H+10, mark.Kind)
	}
	x := studioTimeX(r, track.v.Position, clip.Duration)
	handleColor := ui.Hex("f8f9fb")
	p.Fill(ui.Rect{X: x - 1, Y: r.Y + 18, W: 2, H: r.H - 22}, handleColor, 1)
	point := new(ui.Path).MoveTo(x-6, r.Y+15).LineTo(x+6, r.Y+15).LineTo(x, r.Y+22).Close()
	p.FillPath(point, handleColor)
}

func studioRuler(p *ui.Painter, film ui.Rect, duration time.Duration) {
	if film.W <= 0 {
		return
	}
	desired := duration.Seconds() * 82 / float64(film.W)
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
	for i := 0; float64(i)*step <= duration.Seconds(); i++ {
		x := film.X + film.W*float32(float64(i)*step/duration.Seconds())
		p.Fill(ui.Rect{X: x, Y: film.Y - 6, W: 1, H: 5}, minor, 0)
		if x+55 < film.X+film.W {
			p.Text(x, film.Y-23, studioTick(float64(i)*step, step), 11, label)
		}
		for j := 1; j < 4; j++ {
			tick := x + film.W*float32(float64(j)*step/(4*duration.Seconds()))
			if tick < film.X+film.W {
				p.Fill(ui.Rect{X: tick, Y: film.Y - 4, W: 1, H: 3}, minor, 0)
			}
		}
	}
}

func studioTick(seconds, step float64) string {
	if step < 1 {
		return fmt.Sprintf("%.1fs", seconds)
	}
	n := int(seconds)
	if n >= 3600 {
		return fmt.Sprintf("%d:%02d:%02d", n/3600, n/60%60, n%60)
	}
	return fmt.Sprintf("%02d:%02d", n/60, n%60)
}

func studioFilm(p *ui.Painter, film ui.Rect, frames []*ui.Bitmap) {
	p.Fill(film, ui.Hex("30323a"), 4)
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

func studioFlag(p *ui.Painter, x, y float32, kind string) {
	color := ui.Hex("79d6ca")
	if kind == domain.Note {
		p.Fill(ui.Rect{X: x - 4, Y: y - 4, W: 8, H: 8}, color, 2)
		return
	}
	point := new(ui.Path).MoveTo(x, y-6).LineTo(x+6, y).LineTo(x, y+6).LineTo(x-6, y).Close()
	p.FillPath(point, ui.Hex("ffaf7f"))
}
