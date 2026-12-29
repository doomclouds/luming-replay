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

func TestExportRace(t *testing.T) {
	clip := sample(t)
	dir := t.TempDir()
	path := filepath.Join(dir, "occupied.mp4")
	req := domain.Render{Destination: path, Format: "mp4", Encoder: domain.Software, Quality: 18}
	const sentinel = "created by another process"
	var created bool
	err := media.New().Export(t.Context(), clip, req, func(value float64) {
		if value == 0.999 {
			created = true
			if writeErr := os.WriteFile(path, []byte(sentinel), 0600); writeErr != nil {
				t.Error(writeErr)
			}
		}
	})
	if !created || !errors.Is(err, domain.ErrExistingFile) || !errors.Is(err, os.ErrExist) {
		t.Fatalf("export collision at publication: %v", err)
	}
	checkDestination(t, dir, path, sentinel)
}

func checkDestination(t *testing.T, dir, path, sentinel string) {
	t.Helper()
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	data, err := root.ReadFile(filepath.Base(path))
	if err = errors.Join(err, root.Close()); err != nil || string(data) != sentinel {
		t.Fatalf("destination contents: %q: %v", data, err)
	}
	files, err := os.ReadDir(dir)
	if err != nil || len(files) != 1 {
		t.Fatalf("unexpected leftovers: %v: %v", files, err)
	}
}

func TestCursorFrame(t *testing.T) {
	clip := variableRate(t)
	engine := media.New()
	for _, tc := range []struct {
		at   time.Duration
		step int
		want time.Duration
	}{
		{0, 1, 400 * time.Millisecond}, {400 * time.Millisecond, 1, 520 * time.Millisecond},
		{400 * time.Millisecond, 2, time.Second}, {600 * time.Millisecond, 0, 520 * time.Millisecond},
		{600 * time.Millisecond, -1, 400 * time.Millisecond}, {time.Second, -1, 520 * time.Millisecond},
		{clip.Out, 0, 2 * time.Second}, {clip.Out, 1, 2 * time.Second}, {0, -10, 0},
	} {
		_, at, err := engine.CursorFrame(t.Context(), clip, tc.at, 160, tc.step)
		if err != nil || at != tc.want {
			t.Fatalf("cursor at %v step %d: %v, %v", tc.at, tc.step, at, err)
		}
	}
	clip.In, clip.Out = 450*time.Millisecond, time.Second
	for _, step := range []int{-10, 0, 10} {
		frame, at, err := engine.CursorFrame(t.Context(), clip, clip.In, 160, step)
		if err != nil || at != 520*time.Millisecond {
			t.Fatalf("trimmed cursor: %s: %v", at, err)
		}
		checkGreen(t, frame)
	}
}

func TestCursorTimeBase(t *testing.T) {
	path := filepath.Join(t.TempDir(), "30fps.mp4")
	video := "color=red:s=160x90:r=30:d=1,drawbox=c=blue:t=fill:enable='eq(n,1)'"
	args := []string{"-v", "error", "-n", "-f", "lavfi", "-i", video, "-c:v", "libx264", path}
	if data, err := av.FFmpeg(t.Context(), args...).CombinedOutput(); err != nil {
		t.Fatalf("generate 30 fps: %s: %v", data, err)
	}
	engine := media.New()
	clip, err := engine.Probe(t.Context(), path)
	if err != nil {
		t.Fatal(err)
	}
	frame, at, err := engine.CursorFrame(t.Context(), clip, 0, 160, 1)
	if err != nil || at != 33333333*time.Nanosecond || frame.RGBAAt(80, 45).B < 220 {
		t.Fatalf("first step: %v %v", at, err)
	}
	shared, pts, err := engine.SelectionFrame(t.Context(), clip, at, 160)
	if err != nil || pts != at || shared.RGBAAt(80, 45) != frame.RGBAAt(80, 45) {
		t.Fatalf("handoff: %s: %v", pts, err)
	}
}

func TestPlayLastFrame(t *testing.T) {
	clip := variableRate(t)
	clip.In, clip.Out = 450*time.Millisecond, time.Second
	engine := media.New()
	count := 0
	err := engine.Play(t.Context(), clip, clip.Out-1, 160, func(frame *image.RGBA, at time.Duration) *image.RGBA {
		checkGreen(t, frame)
		if at != clip.Out-1 {
			t.Fatalf("last frame position: %s", at)
		}
		count++
		return nil
	})
	if err != nil || count != 1 {
		t.Fatalf("last frame: %d: %v", count, err)
	}
}

func TestPresentedAt(t *testing.T) {
	clip := variableRate(t)
	clip.In, clip.Out = 450*time.Millisecond, 1050*time.Millisecond
	engine := media.New()
	for _, tc := range []struct{ at, want time.Duration }{
		{clip.In, 520 * time.Millisecond}, {600 * time.Millisecond, 520 * time.Millisecond},
		{clip.Out, 1040 * time.Millisecond},
	} {
		pts, err := engine.PresentedAt(t.Context(), clip, tc.at)
		if err != nil || pts != tc.want {
			t.Fatalf("at %v got %v: %v", tc.at, pts, err)
		}
	}
	if _, err := engine.PresentedAt(t.Context(), clip, clip.In-1); !errors.Is(err, domain.ErrTrim) {
		t.Fatalf("accepted an out-of-range time: %v", err)
	}
	if err := os.Truncate(clip.Path, 16); err != nil {
		t.Fatal(err)
	}
	if _, err := engine.PresentedAt(t.Context(), clip, clip.In); !errors.Is(err, domain.ErrSourceChanged) {
		t.Fatalf("accepted a stale cache: %v", err)
	}
}
