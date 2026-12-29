package media_test

import (
	"image"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/doomclouds/luming-replay/internal/domain"
	"github.com/doomclouds/luming-replay/internal/infrastructure/av"
	"github.com/doomclouds/luming-replay/internal/infrastructure/media"
)

func variableRate(t *testing.T) domain.Clip {
	t.Helper()
	path := filepath.Join(t.TempDir(), "variable.mp4")
	video := "color=red:s=160x90:r=25:d=2.04,drawbox=c=lime:t=fill:enable='between(t,0.45,0.95)'," +
		"drawbox=c=blue:t=fill:enable='gte(t,1)',select='eq(n,0)+eq(n,10)+eq(n,13)+between(n,25,30)+eq(n,50)'"
	args := []string{"-v", "error", "-n", "-f", "lavfi", "-i", video,
		"-fps_mode", "vfr", "-c:v", "libx264", "-bf", "0", path}
	if data, err := av.FFmpeg(t.Context(), args...).CombinedOutput(); err != nil {
		t.Fatalf("generate VFR video: %s: %v", data, err)
	}
	clip, err := media.New().Probe(t.Context(), path)
	if err != nil {
		t.Fatal(err)
	}
	return clip
}

func checkGreen(t *testing.T, frame *image.RGBA) {
	t.Helper()
	color := frame.RGBAAt(80, 45)
	if color.G < 220 || color.B > 30 || color.R > 30 {
		t.Fatalf("unexpected frame outside selection: %v", color)
	}
}

func TestVFRSelectionBoundary(t *testing.T) {
	clip := variableRate(t)
	clip.In, clip.Out = 400*time.Millisecond+time.Microsecond, time.Second
	engine := media.New()
	checkGreen(t, frameAt(t, clip, 816*time.Millisecond))
	for _, at := range []time.Duration{clip.In, 612 * time.Millisecond, 816 * time.Millisecond, clip.Out - 1} {
		frame, pts, err := engine.SelectionFrame(t.Context(), clip, at, 160)
		if err != nil || pts != 520*time.Millisecond {
			t.Fatalf("frame at %s returned %s: %v", at, pts, err)
		}
		checkGreen(t, frame)
	}
	if _, _, err := engine.SelectionFrame(t.Context(), clip, clip.Out, 160); err == nil {
		t.Fatal("accepted the exclusive end")
	}
	checkSelectionOutput(t, clip)
	clip.In, clip.Out = 600*time.Millisecond, 900*time.Millisecond
	checkEmptySelection(t, clip)
}

func checkSelectionOutput(t *testing.T, clip domain.Clip) {
	t.Helper()
	engine := media.New()
	var frames []*image.RGBA
	err := engine.Play(t.Context(), clip, clip.In, 160, func(frame *image.RGBA, _ time.Duration) *image.RGBA {
		frames = append(frames, frame)
		return nil
	})
	if err != nil || len(frames) == 0 {
		t.Fatalf("playback of selection: %v", err)
	}
	for _, frame := range frames {
		checkGreen(t, frame)
	}
	for _, format := range []string{"mp4", "gif"} {
		req := domain.Render{Destination: filepath.Join(t.TempDir(), "selection."+format), Format: format,
			Encoder: domain.Software, Quality: 18, FPS: 10}
		if err = engine.Export(t.Context(), clip, req, nil); err != nil {
			t.Fatal(err)
		}
		result, err := engine.Probe(t.Context(), req.Destination)
		if err != nil {
			t.Fatal(err)
		}
		checkGreen(t, frameAt(t, result, 0))
		checkGreen(t, frameAt(t, result, result.Duration))
	}
}

func checkEmptySelection(t *testing.T, clip domain.Clip) {
	t.Helper()
	engine := media.New()
	if _, _, err := engine.SelectionFrame(t.Context(), clip, clip.In, 160); err == nil {
		t.Fatal("accepted an empty selection")
	}
	emit := func(*image.RGBA, time.Duration) *image.RGBA {
		t.Error("played a frame outside the requested range")
		return nil
	}
	if err := engine.Play(t.Context(), clip, clip.In, 160, emit); err == nil {
		t.Fatal("played an empty selection")
	}
	dir := t.TempDir()
	req := domain.Render{Destination: filepath.Join(dir, "empty.mp4"), Format: "mp4",
		Encoder: domain.Software, Quality: 18}
	if err := engine.Export(t.Context(), clip, req, nil); err == nil {
		t.Fatal("published a selection with no video frames")
	}
	files, err := os.ReadDir(dir)
	if err != nil || len(files) != 0 {
		t.Fatalf("unexpected temporary results: %v: %v", files, err)
	}
}

func TestPlaybackReuse(t *testing.T) {
	clip := sample(t)
	buffers := map[*byte]bool{}
	var previous *image.RGBA
	var previousPixel [4]byte
	count := 0
	emit := func(frame *image.RGBA, _ time.Duration) *image.RGBA {
		if previous != nil && (previous == frame || previousPixel != [4]byte(previous.Pix[:4])) {
			t.Fatal("overwrote a frame still in use")
		}
		buffers[&frame.Pix[0]] = true
		retired := previous
		previous = frame
		previousPixel = [4]byte(frame.Pix[:4])
		count++
		return retired
	}
	if err := media.New().Play(t.Context(), clip, 0, 160, emit); err != nil {
		t.Fatal(err)
	}
	if count < 30 || len(buffers) != 2 {
		t.Fatalf("%d frames, %d pixel buffers", count, len(buffers))
	}
	t.Logf("%d frames, %d pixel buffers", count, len(buffers))
}
