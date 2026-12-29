package recording

import (
	"testing"

	"github.com/doomclouds/luming-replay/internal/domain"

	"github.com/egoist/mygo/ui"
)

func areaTestWindow(src domain.Source, area *domain.Rect, tag string) *ui.Tester {
	win := ui.NewTester(func(c *ui.Context) { areaView(c, src, area, tag) }, 340, 170)
	win.Frame()
	return win
}

func areaTestClick(t *testing.T, win *ui.Tester, label string) {
	t.Helper()
	if err := win.Click(label); err != nil {
		t.Fatal(err)
	}
}

func TestAreaPresets(t *testing.T) {
	src := domain.Source{Handle: 1, Kind: domain.Region, Width: 1921, Height: 1201, Left: -1921}
	for _, tag := range []string{"zh-Hans", "en"} {
		area := domain.Rect{X: 17, Y: 19, Width: 1000, Height: 750}
		win := areaTestWindow(src, &area, tag)
		words := areaWords(tag)
		names := []string{words.drag, words.full, words.ratio}
		for _, name := range append(names, words.hints[:]...) {
			r, ok := win.Find(name)
			if !ok || r.X < 0 || r.Y < 0 || r.X+r.W > 340 || r.Y+r.H > 170 {
				t.Fatalf("bad bounds for %q: %+v", name, r)
			}
		}
		areaTestClick(t, win, words.full)
		if area != (domain.Rect{Width: 1920, Height: 1200}) {
			t.Fatalf("full preset: %+v", area)
		}
		areaTestClick(t, win, words.ratio)
		if area != (domain.Rect{Y: 60, Width: 1920, Height: 1080}) {
			t.Fatalf("centered preset: %+v", area)
		}
	}
}

func TestAreaDrag(t *testing.T) {
	src := domain.Source{Handle: 1, Kind: domain.Region, Width: 1600, Height: 900, Left: -1600, Top: -900}
	area := domain.Rect{X: 50, Y: 50, Width: 600, Height: 500}
	win := areaTestWindow(src, &area, "zh-Hans")
	r, ok := win.Find(areaWords("zh-Hans").drag)
	if !ok {
		t.Fatal("missing selector")
	}
	d := areaFit(src, r)
	x, y := d.box.X+d.box.W*0.75, d.box.Y+d.box.H*0.75
	win.Press(x, y)
	win.Move(d.box.X+d.box.W*0.25, d.box.Y+d.box.H*0.25)
	win.Release(d.box.X+d.box.W*0.25, d.box.Y+d.box.H*0.25)
	if area != (domain.Rect{X: 400, Y: 225, Width: 800, Height: 450}) {
		t.Fatalf("reversed drag: %+v", area)
	}
	win.Key(0, ui.KeyRight)
	if area.X != 401 {
		t.Fatalf("keyboard move: %+v", area)
	}
	win.Press(x, y)
	win.Move(0, 0)
	win.Release(0, 0)
	if area != (domain.Rect{Width: 1200, Height: 674}) {
		t.Fatalf("out-of-bounds drag: %+v", area)
	}
}

func TestAreaPixels(t *testing.T) {
	src := domain.Source{Handle: 9, Kind: domain.Region, Width: 1920, Height: 1080}
	area := domain.Rect{X: 100, Y: 200, Width: 1400, Height: 800}
	win := areaTestWindow(src, &area, "en")
	fields := areaWords("en").hints
	for i, s := range []string{"123", "311", "641", "271"} {
		areaTestClick(t, win, fields[i])
		win.Key(ui.Cmd, ui.KeyA)
		win.Type(s)
		win.Key(0, ui.KeyEnter)
	}
	if area != (domain.Rect{X: 123, Y: 311, Width: 640, Height: 270}) {
		t.Fatalf("pixel input: %+v", area)
	}
	win.Key(0, ui.KeyUp)
	if area.Height != 272 {
		t.Fatalf("step: %+v", area)
	}
	win.Key(ui.Cmd, ui.KeyA)
	win.Type("invalid")
	win.Key(0, ui.KeyEscape)
	win.Key(ui.Cmd, ui.KeyA)
	win.Key(ui.Cmd, ui.KeyC)
	if area.Height != 272 || !area.Fits(src) || win.Clipboard() != "272" {
		t.Fatalf("invalid text: %+v %q", area, win.Clipboard())
	}
}

func TestAreaClamp(t *testing.T) {
	src := domain.Source{Handle: 1, Kind: domain.Region, Width: 1281, Height: 721}
	area := domain.Rect{X: -10, Y: 721, Width: 2001, Height: 473}
	areaTestWindow(src, &area, "zh-Hans")
	if area != (domain.Rect{Y: 719, Width: 1280, Height: 2}) || !area.Fits(src) {
		t.Fatalf("invalid image bounds: %+v", area)
	}
}

func TestAreaPortrait(t *testing.T) {
	src := domain.Source{Handle: 1, Kind: domain.Region, Width: 1080, Height: 1920, Left: -1080}
	area := domain.Rect{X: 200, Y: 300, Width: 680, Height: 1320}
	win := areaTestWindow(src, &area, "zh-Hans")
	pad, ok := win.Find(areaWords("zh-Hans").drag)
	if !ok {
		t.Fatal("missing portrait selector")
	}
	img := win.Image()
	d := areaFit(src, pad)
	crop := d.project(area)
	pixel := img.RGBAAt(int(crop.X), int(crop.Y))
	if pixel.R < 200 || pixel.G >= pixel.R {
		t.Fatalf("missing selection outline: %v", pixel)
	}
	before := area
	win.Press(pad.X+2, pad.Y+2)
	win.Move(pad.X+pad.W/2, pad.Y+pad.H/2)
	win.Release(pad.X+pad.W/2, pad.Y+pad.H/2)
	if area != before {
		t.Fatalf("outside drag changed portrait selection: %+v", area)
	}
}
