package media_test

import (
	"context"
	"errors"
	"image"
	"math"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/doomclouds/luming-replay/internal/domain"
	"github.com/doomclouds/luming-replay/internal/infrastructure/av"
	"github.com/doomclouds/luming-replay/internal/infrastructure/media"
)

func sample(t *testing.T) domain.Clip {
	t.Helper()
	path := filepath.Join(t.TempDir(), "彩色 测试.mp4")
	video := "color=red:s=320x180:r=20:d=2,drawbox=c=blue:t=fill:enable='gte(t,1)'," +
		"drawbox=x=230:y=20:w=50:h=40:c=lime:t=fill"
	args := []string{"-v", "error", "-n", "-f", "lavfi", "-i", video,
		"-f", "lavfi", "-i", "sine=frequency=440:duration=2",
		"-c:v", "libx264", "-c:a", "aac", path}
	if data, err := av.FFmpeg(t.Context(), args...).CombinedOutput(); err != nil {
		t.Fatalf("create synthetic video: %s: %v", data, err)
	}
	clip, err := media.New().Probe(t.Context(), path)
	if err != nil {
		t.Fatal(err)
	}
	return clip
}

func TestProbeAndFrame(t *testing.T) {
	clip := sample(t)
	checkVideo(t, clip, image.Pt(320, 180), 20, 2*time.Second)
	red := frameAt(t, clip, 999*time.Millisecond)
	blue := frameAt(t, clip, clip.Duration)
	if red.Rect != image.Rect(0, 0, 160, 90) || blue.Rect != red.Rect {
		t.Fatalf("preview dimensions: %v %v", red.Rect, blue.Rect)
	}
	if red.RGBAAt(80, 45).R < 220 || blue.RGBAAt(80, 45).B < 220 {
		t.Fatal("preview did not seek to the expected frames")
	}
}

func checkVideo(t *testing.T, clip domain.Clip, size image.Point, fps float64, duration time.Duration) {
	t.Helper()
	if image.Pt(clip.Width, clip.Height) != size || !clip.Audio || clip.Duration != duration || clip.FPS != fps {
		t.Fatalf("video metadata: %+v", clip)
	}
}

func frameAt(t *testing.T, clip domain.Clip, at time.Duration) *image.RGBA {
	t.Helper()
	frame, err := media.New().Frame(t.Context(), clip, at, 160)
	if err != nil {
		t.Fatal(err)
	}
	return frame
}

func TestPlayback(t *testing.T) {
	clip := sample(t)
	clip.Out = 1100 * time.Millisecond
	var frames []*image.RGBA
	var times []time.Duration
	emit := func(frame *image.RGBA, at time.Duration) *image.RGBA {
		frames = append(frames, frame)
		times = append(times, at)
		return nil
	}
	err := media.New().Play(t.Context(), clip, 900*time.Millisecond, 160, emit)
	if err != nil {
		t.Fatal(err)
	}
	if len(frames) != 4 || times[0] != 900*time.Millisecond || times[3] != 1050*time.Millisecond {
		t.Fatalf("playback timestamps: %v", times)
	}
	if frames[0].RGBAAt(80, 45).R < 220 || frames[3].RGBAAt(80, 45).B < 220 {
		t.Fatal("playback frames were overwritten or out of order")
	}
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	err = media.New().Play(ctx, clip, 0, 160, func(_ *image.RGBA, _ time.Duration) *image.RGBA { cancel(); return nil })
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled playback: %v", err)
	}
}

func TestFrameBoundaries(t *testing.T) {
	for _, format := range []string{"mp4", "mkv"} {
		path := filepath.Join(t.TempDir(), "boundary."+format)
		video := "color=red:s=128x72:r=60:d=3,drawbox=c=blue:t=fill:enable='eq(n,123)'"
		args := []string{"-v", "error", "-n", "-f", "lavfi", "-i", video, "-c:v", "libx264", path}
		if data, err := av.FFmpeg(t.Context(), args...).CombinedOutput(); err != nil {
			t.Fatalf("create synthetic video: %s: %v", data, err)
		}
		clip, err := media.New().Probe(t.Context(), path)
		if err != nil {
			t.Fatal(err)
		}
		at := time.Duration(math.Ceil(123 * float64(time.Second) / clip.FPS))
		frame := frameAt(t, clip, at)
		if frame.RGBAAt(80, 45).B < 220 {
			t.Fatalf("%s sought to the wrong frame at %s", format, at)
		}
	}
}

func TestExportSelection(t *testing.T) {
	clip := sample(t)
	clip.In, clip.Out = 500*time.Millisecond, 1500*time.Millisecond
	clip.Style = domain.Style{Backdrop: domain.Dusk, Padding: 10, Zoom: true}
	clip.Marks = []domain.Mark{{Kind: domain.Click, At: time.Second, X: 0.8, Y: 0.2}}
	engine := media.New()
	req := domain.Render{Destination: filepath.Join(t.TempDir(), "选区.mp4"), Format: "mp4",
		Encoder: domain.Software, Height: 90, FPS: 10, Quality: 18}
	var progress []float64
	err := engine.Export(t.Context(), clip, req, func(value float64) { progress = append(progress, value) })
	if err != nil {
		t.Fatal(err)
	}
	if len(progress) < 2 || progress[0] != 0 || progress[len(progress)-1] != 1 {
		t.Fatalf("export progress: %v", progress)
	}
	result, err := engine.Probe(t.Context(), req.Destination)
	if err != nil {
		t.Fatal(err)
	}
	checkVideo(t, result, image.Pt(160, 90), 10, time.Second)
	first := frameAt(t, result, 0)
	last := frameAt(t, result, 900*time.Millisecond)
	checkEffects(t, first, last)
	if err = engine.Export(t.Context(), clip, req, nil); !errors.Is(err, os.ErrExist) {
		t.Fatalf("overwriting existing video: %v", err)
	}
}

func checkEffects(t *testing.T, first, last *image.RGBA) {
	t.Helper()
	if first.RGBAAt(80, 45).R < 220 || last.RGBAAt(80, 45).B < 220 || first.RGBAAt(1, 1).B < 160 {
		t.Fatal("wrong selection or missing gradient")
	}
	if last.RGBAAt(100, 25).G < 180 {
		t.Fatal("focus target did not move toward the center")
	}
}

func TestSilentAndGIF(t *testing.T) {
	clip := sample(t)
	clip.Style = domain.Style{Backdrop: domain.Original, Muted: true}
	clip.Out = 500 * time.Millisecond
	engine := media.New()
	for _, format := range []string{"gif", "mp4"} {
		req := domain.Render{Destination: filepath.Join(t.TempDir(), "silent."+format), Format: format,
			Encoder: domain.Software, Height: 90, FPS: 10, Quality: 18}
		if err := engine.Export(t.Context(), clip, req, nil); err != nil {
			t.Fatal(err)
		}
		result, err := engine.Probe(t.Context(), req.Destination)
		if err != nil {
			t.Fatal(err)
		}
		if result.Audio || result.Duration != clip.Out {
			t.Fatalf("silent export: %+v", result)
		}
	}
}

func TestFocusLimit(t *testing.T) {
	clip := sample(t)
	clip.Style = domain.Style{Backdrop: domain.Graphite, Zoom: true, Padding: 5}
	clip.Out = 500 * time.Millisecond
	for index := range domain.MaxFocus {
		mark := domain.Mark{Kind: domain.Focus, At: time.Duration(index) * time.Millisecond, X: 0.5, Y: 0.5}
		clip.Marks = append(clip.Marks, mark)
	}
	req := domain.Render{Destination: filepath.Join(t.TempDir(), "focus.mp4"), Format: "mp4",
		Encoder: domain.Software, Quality: 18}
	if err := media.New().Export(t.Context(), clip, req, nil); err != nil {
		t.Fatal(err)
	}
	result, err := media.New().Probe(t.Context(), req.Destination)
	if err != nil {
		t.Fatal(err)
	}
	checkVideo(t, result, image.Pt(320, 180), 20, clip.Out)
}

func TestExportCleanup(t *testing.T) {
	clip := sample(t)
	dir := t.TempDir()
	req := domain.Render{Destination: filepath.Join(dir, "cancel.mp4"), Format: "mp4",
		Encoder: domain.Software, Quality: 18}
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	err := media.New().Export(ctx, clip, req, func(_ float64) { cancel() })
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled export: %v", err)
	}
	files, err := os.ReadDir(dir)
	if err != nil || len(files) != 0 {
		t.Fatalf("unexpected output files: %v: %v", files, err)
	}
}

func TestRejectPlaylist(t *testing.T) {
	clip := sample(t)
	path := filepath.Join(t.TempDir(), "playlist.mp4")
	data := []byte("ffconcat version 1.0\nfile '" + filepath.ToSlash(clip.Path) + "'\n")
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := media.New().Probe(t.Context(), path); err == nil {
		t.Fatal("accepted a playlist")
	}
}
