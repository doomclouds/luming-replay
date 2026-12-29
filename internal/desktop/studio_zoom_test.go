package desktop

import (
	"fmt"
	"image"
	"image/color"
	"testing"
	"time"

	"github.com/doomclouds/luming-replay/internal/domain"
	"github.com/egoist/mygo/ui"
)

func TestStudioZoomSeek(t *testing.T) {
	v := studioTestModel()
	v.Clip.Duration, v.Clip.Out, v.Position = 2*time.Hour, 2*time.Hour, time.Hour
	win := studioTestWindow(v, 360, 285)
	labels := studioWords(false)
	studioCheckBounds(t, win, image.Pt(360, 285), []string{labels.zoomOut, labels.zoomIn, labels.reset, labels.mark})
	for range 7 {
		studioClick(t, win, labels.zoomIn)
	}
	rail := studioFind(t, win, labels.time)
	center, y := rail.X+rail.W/2, rail.Y+rail.H/2
	win.Press(center, y)
	win.Move(center+(rail.W-studioGrip)*0.2, y)
	win.Release(center+(rail.W-studioGrip)*0.2, y)
	if v.Position != time.Hour+200*time.Millisecond {
		t.Fatalf("fine drag seek: %v", v.Position)
	}
	win.Key(0, ui.KeyLeft)
	if v.Position != time.Hour+160*time.Millisecond {
		t.Fatalf("frame step after zoom: %v", v.Position)
	}
	studioClick(t, win, labels.reset)
	win.ClickAt(center, y)
	if v.Position != time.Hour || v.Clip.Out != v.Clip.Duration {
		t.Fatalf("full timeline changed clip or seek: %+v %v", v.Clip, v.Position)
	}
}

func TestStudioZoomRatio(t *testing.T) {
	for _, duration := range []time.Duration{3 * time.Second, 8 * time.Second} {
		v := studioTestModel()
		v.Clip.Duration, v.Clip.Out = duration, duration
		win := studioTestWindow(v, 360, 285)
		labels := studioWords(false)
		studioClick(t, win, labels.zoomIn)
		studioClick(t, win, labels.zoomIn)
		if !win.HasText(fmt.Sprintf("%d×", duration/time.Second)) {
			t.Fatalf("wrong multiplier for %v: %v", duration, win.Texts())
		}
	}
}

func TestStudioLastFrame(t *testing.T) {
	v := studioTestModel()
	v.Clip.Duration = 10*time.Second + 31*time.Millisecond
	v.Clip.Out = v.Clip.Duration
	win := studioTestWindow(v, 550, 390)
	rail := studioFind(t, win, "播放位置")
	win.ClickAt(rail.X+rail.W-studioGrip/2, rail.Y+10)
	if v.Position != v.Clip.Duration {
		t.Fatalf("last edge seek: %v", v.Position)
	}
	win.Key(0, ui.KeyHome)
	if v.Position != 0 {
		t.Fatalf("first edge seek: %v", v.Position)
	}
}

func TestStudioZoomFollow(t *testing.T) {
	v := studioTestModel()
	v.English = true
	win := studioTestWindow(v, 550, 390)
	labels := studioWords(true)
	studioClick(t, win, labels.zoomIn)
	rail := studioFind(t, win, labels.time)
	y := rail.Y + rail.H/2
	win.ClickAt(rail.X+rail.W/2, y)
	win.Key(0, ui.KeyEnd)
	if v.Position != v.Clip.Duration {
		t.Fatalf("end: %v", v.Position)
	}
	win.ClickAt(rail.X+rail.W/2, y)
	if v.Position < 8*time.Second || v.Position >= 9*time.Second {
		t.Fatalf("playhead outside zoomed range: %v", v.Position)
	}
	studioClick(t, win, labels.zoomOut)
	win.ClickAt(rail.X+rail.W/2, y)
	if v.Position != 5*time.Second {
		t.Fatalf("zoom out: %v", v.Position)
	}
}

func TestStudioTouchingHandles(t *testing.T) {
	v := studioTestModel()
	v.Clip.In = 5 * time.Second
	v.Clip.Out = v.Clip.In + v.Clip.MinSpan()
	win := studioTestWindow(v, 550, 390)
	left, right := studioFind(t, win, "入点"), studioFind(t, win, "出点")
	if left.X+left.W > right.X {
		t.Fatalf("overlapping handles: %+v %+v", left, right)
	}
	x, y := left.X+left.W/2, left.Y+left.H/2
	win.Press(x, y)
	win.Move(x-60, y)
	win.Release(x-60, y)
	if v.Clip.In >= 5*time.Second || v.Clip.Out != 5*time.Second+v.Clip.MinSpan() {
		t.Fatalf("could not drag start: %v %v", v.Clip.In, v.Clip.Out)
	}
	x = right.X + right.W/2
	win.Press(x, y)
	win.Move(x+60, y)
	win.Release(x+60, y)
	if v.Clip.Out <= 6*time.Second {
		t.Fatalf("could not drag end: %v", v.Clip.Out)
	}
}

func TestStudioDifferentRatios(t *testing.T) {
	v := studioTestModel()
	v.Compare = true
	v.Other = ui.NewBitmap(image.NewRGBA(image.Rect(0, 0, 90, 160)))
	win := studioTestWindow(v, 850, 490)
	a, b := studioFind(t, win, "添加焦点"), studioFind(t, win, "B · 原片")
	if a.W <= b.W || a.X+a.W > b.X || a.H != b.H {
		t.Fatalf("bad pane layout: %+v %+v", a, b)
	}
	g := studioLayout(b, *v, true)
	if ratio := g.video.W / g.video.H; ratio < 0.56249 || ratio > 0.56251 {
		t.Fatalf("distorted portrait: %+v", g.video)
	}
}

func TestStudioLocalFilm(t *testing.T) {
	v := studioTestModel()
	v.Position = 5 * time.Second
	v.Clip.Marks = []domain.Mark{{At: 2 * time.Second, Kind: domain.Note}}
	v.Thumbs = []*ui.Bitmap{studioBitmap(color.RGBA{G: 255, A: 255})}
	win := studioTestWindow(v, 550, 390)
	studioClick(t, win, studioWords(false).zoomIn)
	rail := studioFind(t, win, "播放位置")
	y := int(rail.Y + rail.H/2)
	img := win.Image()
	if img.RGBAAt(int(rail.X+rail.W/2)+12, y).G != 255 || img.RGBAAt(int(rail.X+rail.W/4), y).G == 255 {
		t.Fatal("a local sample covered the entire timeline")
	}
}
