package timeline

import (
	"image/color"
	"slices"
	"testing"
	"time"

	"github.com/doomclouds/luming-replay/internal/domain"

	"github.com/egoist/mygo/ui"
)

func TestStudioFrameStep(t *testing.T) {
	v := testModel()
	v.Position = 5 * time.Second
	var steps []int
	v.Step = func(n int) { steps = append(steps, n) }
	v.Seek = func(at time.Duration) { t.Fatalf("step issued seek to %v", at) }
	win := testWindow(v, 550, 390)
	text := words(v.Locale)
	click(t, win, text.back)
	click(t, win, text.next)
	click(t, win, text.time)
	for _, key := range []ui.Key{ui.KeyRight, ui.KeyRight, ui.KeyLeft, ui.KeyUp, ui.KeyDown} {
		win.Key(0, key)
	}
	if !slices.Equal(steps, []int{-1, 1, 1, 1, -1, 1, -1}) {
		t.Fatalf("frame requests %v", steps)
	}
}

func TestStudioTimecode(t *testing.T) {
	cases := []struct {
		at   time.Duration
		fps  float64
		want string
	}{
		{0, 30, "00:00:00"},
		{33333332, 30, "00:00:00"},
		{33333333, 30, "00:00:01"},
		{66666666, 30, "00:00:02"},
		{time.Second - 1, 30, "00:00:29"},
		{time.Second, 30, "00:01:00"},
		{40*time.Millisecond - 1, 25, "00:00:00"},
		{40 * time.Millisecond, 25, "00:00:01"},
		{33366666, 30000.0 / 1001, "00:00:01"},
		{time.Second - 1, 30000.0 / 1001, "00:00:29"},
		{time.Hour + time.Minute + time.Second + 33333333, 30, "1:01:01:01"},
	}
	for _, tc := range cases {
		if got := Timecode(tc.at, tc.fps); got != tc.want {
			t.Fatalf("timecode at %v (%v fps) = %s, want %s", tc.at, tc.fps, got, tc.want)
		}
	}
}

func TestStudioCompareActions(t *testing.T) {
	v := testModel()
	v.Compare = true
	v.Other = bitmap(color.RGBA{B: 220, A: 255})
	v.AddMark = func() { v.Compare = false }
	win := testWindow(v, 850, 490)
	text := words(v.Locale)
	click(t, win, text.original)
	if len(v.Clip.Marks) != 0 {
		t.Fatal("side B accepted an edit")
	}
	click(t, win, text.focus)
	if len(v.Clip.Marks) != 1 {
		t.Fatal("side A did not accept focus")
	}
	win.Key(0, ui.KeyI)
	if v.Clip.In != v.Position {
		t.Fatal("trim did not follow playhead")
	}
	win.Key(0, ui.KeyM)
	if v.Compare {
		t.Fatal("marker shortcut did not reach editor")
	}
}

func TestStudioPinPreview(t *testing.T) {
	v := testModel()
	v.PinMode = true
	v.Presented = v.Position
	v.Pin = domain.Mark{At: v.Position, Pinned: true, X: 0.5, Y: 0.5, Kind: domain.Note}
	win := testWindow(v, 550, 390)
	rect := find(t, win, words(v.Locale).pin)
	x, y := int(rect.X+rect.W/2), int(rect.Y+rect.H/2)
	if got := win.Image().RGBAAt(x, y); got.G < 200 || got.B < 200 {
		t.Fatalf("missing marker: %v", got)
	}
	v.Position += time.Millisecond
	win.Frame()
	if got := win.Image().RGBAAt(x+24, y-24); got.G < 40 || got.B < 30 {
		t.Fatalf("missing diagonal leader: %v", got)
	}
	v.Position += time.Second
	v.Presented = v.Position
	win.Frame()
	if got := win.Image().RGBAAt(x, y); got.G != 0 || got.B != 0 {
		t.Fatalf("marker persisted past its frame: %v", got)
	}
}
