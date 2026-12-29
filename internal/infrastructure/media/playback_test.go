package media_test

import (
	"context"
	"errors"
	"image"
	"path/filepath"
	"testing"
	"time"

	"github.com/doomclouds/luming-replay/internal/domain"
	"github.com/doomclouds/luming-replay/internal/infrastructure/av"
	"github.com/doomclouds/luming-replay/internal/infrastructure/media"
)

func TestSingleFramePlayback(t *testing.T) {
	path := filepath.Join(t.TempDir(), "single.mp4")
	args := []string{"-v", "error", "-n", "-f", "lavfi", "-i", "color=red:s=160x90:r=1:d=1",
		"-f", "lavfi", "-i", "sine=frequency=440:duration=1", "-c:v", "libx264", "-c:a", "aac", path}
	if data, err := av.FFmpeg(t.Context(), args...).CombinedOutput(); err != nil {
		t.Fatalf("create single frame clip: %s: %v", data, err)
	}
	engine := media.New()
	clip, err := engine.Probe(t.Context(), path)
	if err != nil {
		t.Fatal(err)
	}
	checkVideo(t, clip, image.Pt(160, 90), 1, time.Second)
	t.Run("complete", func(t *testing.T) { checkComplete(t, engine, clip) })
	t.Run("cancel", func(t *testing.T) { checkCanceled(t, engine, clip) })
}

func checkComplete(t *testing.T, engine *media.Engine, clip domain.Clip) {
	t.Helper()
	var shown time.Time
	err := engine.Play(t.Context(), clip, 0, 160, func(frame *image.RGBA, at time.Duration) *image.RGBA {
		if at != 0 || frame.RGBAAt(80, 45).R < 220 || !shown.IsZero() {
			t.Fatal("unexpected frame")
		}
		shown = time.Now()
		return nil
	})
	if err != nil || shown.IsZero() || time.Since(shown) < clip.Duration {
		t.Fatalf("playback returned after %s: %v", time.Since(shown), err)
	}
	t.Logf("kept the frame for %s", time.Since(shown))
}

func checkCanceled(t *testing.T, engine *media.Engine, clip domain.Clip) {
	t.Helper()
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	var timer *time.Timer
	var shown time.Time
	err := engine.Play(ctx, clip, 0, 160, func(*image.RGBA, time.Duration) *image.RGBA {
		shown = time.Now()
		timer = time.AfterFunc(80*time.Millisecond, cancel)
		return nil
	})
	if timer != nil {
		timer.Stop()
	}
	if !errors.Is(err, context.Canceled) || shown.IsZero() || time.Since(shown) >= clip.Duration {
		t.Fatalf("canceled after %s: %v", time.Since(shown), err)
	}
	t.Logf("canceled after %s", time.Since(shown))
}
