package domain_test

import (
	"math"
	"testing"
	"time"

	"github.com/doomclouds/luming-replay/internal/domain"
)

func TestCamera(t *testing.T) {
	c := clip()
	c.Style.Zoom = true
	c.Marks[0].Kind = domain.Click
	c.Marks[0].X, c.Marks[0].Y = 0.6, 0.4
	for _, point := range []struct {
		at   time.Duration
		zoom float64
	}{
		{650 * time.Millisecond, 1},
		{825 * time.Millisecond, 1.325},
		{time.Second, 1.65},
		{1800 * time.Millisecond, 1.65},
		{2025 * time.Millisecond, 1.325},
		{2250 * time.Millisecond, 1},
	} {
		x, y := 0.6, 0.4
		if point.zoom == 1 {
			x, y = 0.5, 0.5
		}
		checkCamera(t, c, point.at, [3]float64{point.zoom, x, y})
	}
	c.Marks[0].X, c.Marks[0].Y = 0, 1
	edge := 0.5 / 1.65
	checkCamera(t, c, time.Second, [3]float64{1.65, edge, 1 - edge})
	c.Marks = append(c.Marks, domain.Mark{Kind: domain.Focus, At: time.Second, X: 1, Y: 0})
	checkCamera(t, c, time.Second, [3]float64{1.65, 0.5, 0.5})
}

func TestCameraSelection(t *testing.T) {
	c := clip()
	c.In, c.Out = time.Second, 2*time.Second
	c.Marks[0].Kind = domain.Focus
	plain := [3]float64{1, 0.5, 0.5}
	checkCamera(t, c, c.In, plain)
	c.Style.Zoom = true
	checkCamera(t, c, c.In-1, plain)
	checkCamera(t, c, c.Out+1, plain)
	c.Marks[0].At = c.In - 1
	checkCamera(t, c, c.In, plain)
	c.Marks[0].At = c.Out + 1
	checkCamera(t, c, c.Out, plain)
	c.Marks[0].At = c.Out
	c.Marks[0].Kind = domain.Note
	checkCamera(t, c, c.Out, plain)
}

func checkCamera(t *testing.T, c domain.Clip, at time.Duration, want [3]float64) {
	t.Helper()
	zoom, x, y := domain.Camera(c, at)
	got := [3]float64{zoom, x, y}
	for i, value := range got {
		if math.IsNaN(value) || math.Abs(value-want[i]) > 1e-9 {
			t.Fatalf("camera at %s: got %v, want %v", at, got, want)
		}
	}
}
