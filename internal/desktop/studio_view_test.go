package desktop

import (
	"image"
	"image/color"
	"image/draw"
	"testing"
	"time"

	"github.com/doomclouds/luming-replay/internal/domain"
	"github.com/egoist/mygo/ui"
)

func studioBitmap(fill color.RGBA) *ui.Bitmap {
	frame := image.NewRGBA(image.Rect(0, 0, 160, 90))
	draw.Draw(frame, frame.Bounds(), image.NewUniform(fill), image.Point{}, draw.Src)
	return ui.NewBitmap(frame)
}

func studioTestModel() *studioModel {
	v := &studioModel{Clip: domain.Clip{ID: "test", Width: 160, Height: 90, Duration: 10 * time.Second,
		In: time.Second, Out: 9 * time.Second, FPS: 25, Style: domain.Style{Backdrop: domain.Original}},
		Position: 2 * time.Second, Frame: studioBitmap(color.RGBA{R: 230, A: 255})}
	v.Thumbs = []*ui.Bitmap{v.Frame, studioBitmap(color.RGBA{G: 200, A: 255})}
	v.Seek = func(at time.Duration) { v.Position = at }
	v.Toggle = func() { v.Playing = !v.Playing }
	v.Trim = func(start, end time.Duration) { v.Clip.In, v.Clip.Out = start, end }
	v.AddMark = func() { v.Clip.Marks = append(v.Clip.Marks, domain.Mark{At: v.Position, Kind: domain.Note}) }
	v.Focus = func(x, y float64) {
		v.Clip.Marks = append(v.Clip.Marks, domain.Mark{At: v.Position, Kind: domain.Focus, X: x, Y: y})
	}
	return v
}

func studioTestWindow(v *studioModel, w, h int) *ui.Tester {
	win := ui.NewTester(func(c *ui.Context) { studioView(c, *v) }, w, h)
	win.Frame()
	return win
}

func studioFind(t *testing.T, win *ui.Tester, label string) ui.Rect {
	t.Helper()
	box, ok := win.Find(label)
	if !ok || box.W <= 0 || box.H <= 0 {
		t.Fatalf("missing %q, controls %v", label, win.Texts())
	}
	return box
}

func studioClick(t *testing.T, win *ui.Tester, label string) {
	t.Helper()
	if err := win.Click(label); err != nil {
		t.Fatal(err)
	}
}

func TestStudioSizing(t *testing.T) {
	for _, size := range []image.Point{{X: 360, Y: 285}, {X: 550, Y: 390}, {X: 1600, Y: 990}} {
		v := studioTestModel()
		v.English = size.X == 1600
		win := studioTestWindow(v, size.X, size.Y)
		text := studioWords(v.English)
		labels := []string{text.focus, text.time, text.play, text.mark, text.start, text.end, text.back, text.next}
		studioCheckBounds(t, win, size, labels)
		studioClick(t, win, text.play)
		if !v.Playing {
			t.Fatal("play did not start")
		}
		studioClick(t, win, text.pause)
		if v.Playing {
			t.Fatal("play did not pause")
		}
		studioClick(t, win, text.mark)
		if len(v.Clip.Marks) != 1 || v.Clip.Marks[0].At != v.Position {
			t.Fatal("marker did not use current position")
		}
	}
}

func studioCheckBounds(t *testing.T, win *ui.Tester, size image.Point, labels []string) {
	t.Helper()
	for _, label := range labels {
		box := studioFind(t, win, label)
		if box.X < 0 || box.Y < 0 || box.X+box.W > float32(size.X) || box.Y+box.H > float32(size.Y) {
			t.Fatalf("%q outside %v: %+v", label, size, box)
		}
	}
}

func TestStudioTrim(t *testing.T) {
	v := studioTestModel()
	win := studioTestWindow(v, 550, 390)
	handle := studioFind(t, win, "入点")
	x, y := handle.X+handle.W/2, handle.Y+handle.H/2
	win.Press(x, y)
	win.Move(x+100, y)
	win.Release(x+100, y)
	if v.Clip.In < 2*time.Second || v.Clip.In > 4*time.Second {
		t.Fatalf("dragged trim start %v", v.Clip.In)
	}
	before := v.Clip.In
	win.Key(0, ui.KeyLeft)
	if v.Clip.In != before-v.Clip.MinSpan() {
		t.Fatalf("keyboard in point: %v, previous %v", v.Clip.In, before)
	}
	end := studioFind(t, win, "出点")
	win.Press(end.X+end.W/2, y)
	win.Move(0, y)
	win.Release(0, y)
	if v.Clip.Out-v.Clip.In != v.Clip.MinSpan() {
		t.Fatalf("trim crossing: %v %v", v.Clip.In, v.Clip.Out)
	}
}

func TestStudioPlayback(t *testing.T) {
	v := studioTestModel()
	win := studioTestWindow(v, 550, 390)
	rail := studioFind(t, win, "播放位置")
	win.ClickAt(rail.X+rail.W/2, rail.Y+rail.H/2)
	if v.Position != 5*time.Second {
		t.Fatalf("seeked to %v", v.Position)
	}
	win.Key(0, ui.KeyRight)
	if v.Position != 5*time.Second+v.Clip.MinSpan() {
		t.Fatalf("step forward %v", v.Position)
	}
	win.Key(0, ui.KeyM)
	win.Key(0, ui.KeyLeft)
	win.Key(ui.Shift, ui.KeyRight)
	if len(v.Clip.Marks) != 1 || v.Position != v.Clip.Marks[0].At {
		t.Fatal("marker shortcut did not seek")
	}
	win.Key(0, ui.KeySpace)
	if !v.Playing {
		t.Fatal("space did not play")
	}
}

func TestStudioCompare(t *testing.T) {
	v := studioTestModel()
	v.Compare = true
	v.Other = studioBitmap(color.RGBA{B: 220, A: 255})
	win := studioTestWindow(v, 850, 490)
	left, right := studioFind(t, win, "添加焦点"), studioFind(t, win, "B · 原片")
	img := win.Image()
	if img.RGBAAt(int(left.X+left.W/2), int(left.Y+left.H/2)).R != 230 ||
		img.RGBAAt(int(right.X+right.W/2), int(right.Y+right.H/2)).B != 220 {
		t.Fatal("comparison frames not visible")
	}
	win.ClickAt(right.X+right.W/2, right.Y+right.H/2)
	if len(v.Clip.Marks) != 0 {
		t.Fatal("comparison side accepted an edit")
	}
	win.ClickAt(left.X+left.W/4, left.Y+left.H/2)
	if len(v.Clip.Marks) != 1 || v.Clip.Marks[0].X < 0.24 || v.Clip.Marks[0].X > 0.26 {
		t.Fatalf("focus marks %+v", v.Clip.Marks)
	}
}

func TestStudioCamera(t *testing.T) {
	v := studioTestModel()
	v.Clip.Style = domain.Style{Backdrop: domain.Dusk, Padding: 10, Zoom: true}
	v.Clip.Marks = []domain.Mark{{At: v.Position, Kind: domain.Focus, X: 0.6, Y: 0.4}}
	win := studioTestWindow(v, 550, 390)
	canvas := studioFind(t, win, "添加焦点")
	x, y := canvas.X+canvas.W/2, canvas.Y+canvas.H/2
	win.ClickAt(x, y)
	focus := v.Clip.Marks[1]
	if focus.X < 0.599 || focus.X > 0.601 || focus.Y < 0.399 || focus.Y > 0.401 {
		t.Fatalf("zoomed focus coordinate %+v", focus)
	}
	height := min(canvas.W*9/16, canvas.H)
	win.ClickAt(x, y-height*0.45)
	if len(v.Clip.Marks) != 2 {
		t.Fatal("backdrop accepted focus")
	}
	if win.Image().RGBAAt(int(x), int(y-height*0.45)).R == 230 {
		t.Fatal("backdrop missing")
	}
}

func TestStudioFilm(t *testing.T) {
	v := studioTestModel()
	v.Clip.Marks = []domain.Mark{{At: 3201 * time.Millisecond, Kind: domain.Note}}
	win := studioTestWindow(v, 550, 390)
	rail := studioFind(t, win, "播放位置")
	img := win.Image()
	y := rail.Y + rail.H/2
	if img.RGBAAt(int(rail.X+rail.W/4), int(y)).R != 230 ||
		img.RGBAAt(int(rail.X+rail.W*3/4), int(y)).G != 200 {
		t.Fatal("filmstrip did not draw both frames")
	}
	x := studioTimeX(rail, v.Clip.Marks[0].At, v.Clip.Duration)
	win.ClickAt(x, rail.Y+rail.H-12)
	if v.Position != v.Clip.Marks[0].At {
		t.Fatalf("marker click seeked to %v", v.Position)
	}
}

func TestStudioKeyboardFocus(t *testing.T) {
	v := studioTestModel()
	win := studioTestWindow(v, 550, 390)
	win.Key(0, ui.KeyTab)
	if !win.Focused("添加焦点") {
		t.Fatal("keyboard did not reach the canvas")
	}
	win.Key(0, ui.KeyEnter)
	if len(v.Clip.Marks) != 1 || v.Clip.Marks[0].X != 0.5 || v.Clip.Marks[0].Y != 0.5 {
		t.Fatal("keyboard failed to place a center focus")
	}
	win.Key(0, ui.KeyTab)
	win.Key(0, ui.KeyTab)
	if !win.Focused("播放") {
		t.Fatal("keyboard did not reach play")
	}
	win.Key(0, ui.KeySpace)
	if !v.Playing {
		t.Fatal("play did not start")
	}
	if !win.Focused("暂停") {
		t.Fatal("playback lost keyboard focus")
	}
	win.Key(0, ui.KeySpace)
	if v.Playing {
		t.Fatal("play did not pause")
	}
}

func TestStudioScrub(t *testing.T) {
	v := studioTestModel()
	win := studioTestWindow(v, 550, 390)
	rail := studioFind(t, win, "播放位置")
	y := rail.Y + rail.H/2
	win.Press(studioTimeX(rail, 3*time.Second, v.Clip.Duration), y)
	win.Move(studioTimeX(rail, 7*time.Second, v.Clip.Duration), y)
	if v.Position != 7*time.Second || !win.Focused("播放位置") {
		t.Fatalf("scrub position %v", v.Position)
	}
	win.Move(rail.X+rail.W+30, y)
	win.Release(rail.X+rail.W+30, y)
	if v.Position != v.Clip.Duration || v.Clip.In != time.Second || v.Clip.Out != 9*time.Second {
		t.Fatalf("scrub beyond end changed clip: %v, %v to %v", v.Position, v.Clip.In, v.Clip.Out)
	}
}
