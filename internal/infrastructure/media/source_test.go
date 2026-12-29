package media_test

import (
	"errors"
	"image"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/doomclouds/luming-replay/internal/domain"
	"github.com/doomclouds/luming-replay/internal/infrastructure/av"
	"github.com/doomclouds/luming-replay/internal/infrastructure/media"
)

func replacement(t *testing.T) (domain.Clip, string) {
	t.Helper()
	clip := sample(t)
	alternate := filepath.Join(filepath.Dir(clip.Path), "new.mp4")
	args := []string{"-v", "error", "-n", "-f", "lavfi", "-i", "color=black:s=320x180:r=20:d=2",
		"-f", "lavfi", "-i", "sine=frequency=900:duration=2", "-c:v", "libx264", "-c:a", "aac", alternate}
	if data, err := av.FFmpeg(t.Context(), args...).CombinedOutput(); err != nil {
		t.Fatalf("replacement video: %s: %v", data, err)
	}
	return clip, alternate
}

func TestSourceChanged(t *testing.T) {
	clip, alternate := replacement(t)
	engine := media.New()
	info, err := os.Stat(alternate)
	if err != nil {
		t.Fatal(err)
	}
	size := max(info.Size(), clip.Version.Size)
	if err = errors.Join(os.Truncate(clip.Path, size), os.Truncate(alternate, size)); err != nil {
		t.Fatal(err)
	}
	clip, err = engine.Probe(t.Context(), clip.Path)
	if err != nil {
		t.Fatal(err)
	}
	modified := time.Unix(0, clip.Version.ModifiedNS)
	if err = errors.Join(os.Chtimes(alternate, modified, modified), os.Rename(alternate, clip.Path)); err != nil {
		t.Fatal(err)
	}
	newClip, err := engine.Probe(t.Context(), clip.Path)
	if err != nil || newClip.Version.Size != size || newClip.Version.ModifiedNS != clip.Version.ModifiedNS {
		t.Fatalf("replacement metadata: %+v: %v", newClip.Version, err)
	}
	checkStaleFrames(t, clip)
	checkStaleStreams(t, clip)
	checkStaleExport(t, clip, nil)
}

func checkStaleFrames(t *testing.T, clip domain.Clip) {
	t.Helper()
	engine := media.New()
	frame, err := engine.Frame(t.Context(), clip, 0, 160)
	if !errors.Is(err, domain.ErrSourceChanged) || frame != nil {
		t.Fatalf("stale preview: %v", err)
	}
	frame, _, err = engine.SelectionFrame(t.Context(), clip, 0, 160)
	if !errors.Is(err, domain.ErrSourceChanged) || frame != nil {
		t.Fatalf("stale handoff: %v", err)
	}
}

func checkStaleStreams(t *testing.T, clip domain.Clip) {
	t.Helper()
	engine := media.New()
	err := engine.Play(t.Context(), clip, 0, 160, func(*image.RGBA, time.Duration) *image.RGBA {
		t.Error("emitted a stale frame")
		return nil
	})
	if !errors.Is(err, domain.ErrSourceChanged) {
		t.Fatal(err)
	}
	err = engine.Sound(t.Context(), clip, 0, func([]float32) error {
		t.Error("emitted stale audio")
		return nil
	})
	if !errors.Is(err, domain.ErrSourceChanged) {
		t.Fatal(err)
	}
}

func checkStaleExport(t *testing.T, clip domain.Clip, progress func(float64)) {
	t.Helper()
	dir := t.TempDir()
	req := domain.Render{Destination: filepath.Join(dir, "result.mp4"), Format: "mp4",
		Encoder: domain.Software, Quality: 18}
	if err := media.New().Export(t.Context(), clip, req, progress); !errors.Is(err, domain.ErrSourceChanged) {
		t.Fatalf("stale export: %v", err)
	}
	files, err := os.ReadDir(dir)
	if err != nil || len(files) != 0 {
		t.Fatalf("published or left a temporary file: %v: %v", files, err)
	}
}

func TestSourceChangesDuringExport(t *testing.T) {
	clip, alternate := replacement(t)
	var replaced bool
	checkStaleExport(t, clip, func(value float64) {
		if value > 0.99 && value < 1 && !replaced {
			replaced = true
			if err := os.Rename(alternate, clip.Path); err != nil {
				t.Error(err)
			}
		}
	})
	if !replaced {
		t.Fatal("replacement was never triggered")
	}
}
