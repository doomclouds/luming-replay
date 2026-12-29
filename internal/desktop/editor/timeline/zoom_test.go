package timeline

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
	v := testModel()
	v.Clip.Duration, v.Clip.Out, v.Position = 2*time.Hour, 2*time.Hour, time.Hour
	win := testWindow(v, 360, 285)
	labels := words("zh-Hans")
	checkBounds(t, win, image.Pt(360, 285), []string{labels.zoomOut, labels.zoomIn, labels.reset, labels.mark})
	for range 7 {
		click(t, win, labels.zoomIn)
	}
	rail := find(t, win, labels.time)
	center, y := rail.X+rail.W/2, rail.Y+rail.H/2
	win.Press(center, y)
	win.Move(center+(rail.W-gripWidth)*0.2, y)
	win.Release(center+(rail.W-gripWidth)*0.2, y)
	if v.Position != time.Hour+200*time.Millisecond {
		t.Fatalf("fine drag seek: %v", v.Position)
	}
	win.Key(0, ui.KeyLeft)
	if v.Position != time.Hour+160*time.Millisecond {
		t.Fatalf("frame step after zoom: %v", v.Position)
	}
	click(t, win, labels.reset)
	win.ClickAt(center, y)
	if v.Position != time.Hour || v.Clip.Out != v.Clip.Duration {
		t.Fatalf("full timeline changed clip or seek: %+v %v", v.Clip, v.Position)
	}
}

func TestStudioZoomRatio(t *testing.T) {
	for _, duration := range []time.Duration{3 * time.Second, 8 * time.Second} {
		v := testModel()
		v.Clip.Duration, v.Clip.Out = duration, duration
		win := testWindow(v, 360, 285)
		labels := words("zh-Hans")
		click(t, win, labels.zoomIn)
		click(t, win, labels.zoomIn)
		if !win.HasText(fmt.Sprintf("%d×", duration/time.Second)) {
			t.Fatalf("wrong multiplier for %v: %v", duration, win.Texts())
		}
	}
}

func TestStudioLastFrame(t *testing.T) {
	v := testModel()
	v.Clip.Duration = 10*time.Second + 31*time.Millisecond
	v.Clip.Out = v.Clip.Duration
	win := testWindow(v, 550, 390)
	rail := find(t, win, "播放位置")
	win.ClickAt(rail.X+rail.W-gripWidth/2, rail.Y+10)
	if v.Position != v.Clip.Duration {
		t.Fatalf("last edge seek: %v", v.Position)
	}
	win.Key(0, ui.KeyHome)
	if v.Position != 0 {
		t.Fatalf("first edge seek: %v", v.Position)
	}
}

func TestStudioZoomFollow(t *testing.T) {
	v := testModel()
	v.Locale = "en"
	win := testWindow(v, 550, 390)
	labels := words("en")
	click(t, win, labels.zoomIn)
	rail := find(t, win, labels.time)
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
	click(t, win, labels.zoomOut)
	win.ClickAt(rail.X+rail.W/2, y)
	if v.Position != 5*time.Second {
		t.Fatalf("zoom out: %v", v.Position)
	}
}

func TestStudioTouchingHandles(t *testing.T) {
	v := testModel()
	v.Clip.In = 5 * time.Second
	v.Clip.Out = v.Clip.In + v.Clip.MinSpan()
	win := testWindow(v, 550, 390)
	left, right := find(t, win, "入点"), find(t, win, "出点")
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
	v := testModel()
	v.Compare = true
	v.Other = ui.NewBitmap(image.NewRGBA(image.Rect(0, 0, 90, 160)))
	win := testWindow(v, 850, 490)
	a, b := find(t, win, "添加焦点"), find(t, win, "B · 原片")
	if a.W <= b.W || a.X+a.W > b.X || a.H != b.H {
		t.Fatalf("bad pane layout: %+v %+v", a, b)
	}
	g := layout(b, *v, true)
	if ratio := g.video.W / g.video.H; ratio < 0.56249 || ratio > 0.56251 {
		t.Fatalf("distorted portrait: %+v", g.video)
	}
}

func TestStudioLocalFilm(t *testing.T) {
	v := testModel()
	v.Position = 5 * time.Second
	v.Clip.Marks = []domain.Mark{{At: 2 * time.Second, Kind: domain.Note}}
	v.Thumbs = []*ui.Bitmap{bitmap(color.RGBA{G: 255, A: 255})}
	win := testWindow(v, 550, 390)
	click(t, win, words("zh-Hans").zoomIn)
	rail := find(t, win, "播放位置")
	y := int(rail.Y + rail.H/2)
	img := win.Image()
	if img.RGBAAt(int(rail.X+rail.W/2)+12, y).G != 255 || img.RGBAAt(int(rail.X+rail.W/4), y).G == 255 {
		t.Fatal("a local sample covered the entire timeline")
	}
}
