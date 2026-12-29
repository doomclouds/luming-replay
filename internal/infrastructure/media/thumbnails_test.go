package media_test

import (
	"context"
	"errors"
	"image"
	"os"
	"testing"
	"time"

	"github.com/doomclouds/luming-replay/internal/domain"
	"github.com/doomclouds/luming-replay/internal/infrastructure/media"
)

func TestFilmstrip(t *testing.T) {
	clip := sample(t)
	engine := media.New()
	frames, err := engine.Strip(t.Context(), clip, 160, 12)
	if err != nil {
		t.Fatal(err)
	}
	if len(frames) != 12 {
		t.Fatalf("unexpected length %d", len(frames))
	}
	for i, f := range frames {
		color := f.RGBAAt(80, 45)
		if f.Rect != image.Rect(0, 0, 160, 90) || cap(f.Pix) != 4*160*90 {
			t.Fatalf("frame %d size", i)
		}
		if i < 6 && color.R < 220 || i >= 6 && color.B < 220 {
			t.Fatalf("sample %d: %+v", i, color)
		}
	}
}

func TestStripBoundaries(t *testing.T) {
	clip := sample(t)
	engine := media.New()
	if _, err := engine.Strip(t.Context(), clip, 160, 17); !errors.Is(err, domain.ErrMedia) {
		t.Fatal("unbounded thumbnails")
	}
	ctx, stop := context.WithCancel(t.Context())
	stop()
	if _, err := engine.Strip(ctx, clip, 160, 6); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}

func TestReuseOnlyTimestampIndex(t *testing.T) {
	clip := sample(t)
	engine := media.New()
	first, err := engine.Frame(t.Context(), clip, 0, 160)
	if err != nil {
		t.Fatal(err)
	}
	last, err := engine.Frame(t.Context(), clip, clip.Duration, 160)
	if err != nil {
		t.Fatal(err)
	}
	if first.RGBAAt(80, 45).R < 220 || last.RGBAAt(80, 45).B < 220 {
		t.Fatal("mutated earlier frame")
	}
	clip.In = time.Second
	_, at, err := engine.SelectionFrame(t.Context(), clip, clip.In, 160)
	if err != nil || at != clip.In {
		t.Fatal("cached timestamp accepted outside selection", at, err)
	}
	if err = os.Truncate(clip.Path, 16); err != nil {
		t.Fatal(err)
	}
	if _, err = engine.Frame(t.Context(), clip, 0, 160); !errors.Is(err, domain.ErrSourceChanged) {
		t.Fatal(err)
	}
}
