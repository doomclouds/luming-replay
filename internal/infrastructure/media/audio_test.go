package media_test

import (
	"context"
	"errors"
	"math"
	"path/filepath"
	"testing"
	"time"

	"github.com/doomclouds/luming-replay/internal/infrastructure/av"
	"github.com/doomclouds/luming-replay/internal/infrastructure/media"
)

func TestPreviewAudioSelection(t *testing.T) {
	path := filepath.Join(t.TempDir(), "双声道 测试.mov")
	signal := "aevalsrc='if(between(t,0.5,1),0.25,0.75)|if(between(t,0.5,1),-0.5,0.75)':s=48000:d=2"
	args := []string{"-v", "error", "-f", "lavfi", "-i", "color=s=64x64:r=20:d=2",
		"-f", "lavfi", "-i", signal, "-c:v", "libx264", "-c:a", "pcm_f32le", path}
	if data, err := av.FFmpeg(t.Context(), args...).CombinedOutput(); err != nil {
		t.Fatalf("create synthetic stereo signal: %s: %v", data, err)
	}
	engine := media.New()
	clip, err := engine.Probe(t.Context(), path)
	if err != nil {
		t.Fatal(err)
	}
	clip.In, clip.Out = 250*time.Millisecond, 950*time.Millisecond
	var samples []float32
	err = engine.Sound(t.Context(), clip, 500*time.Millisecond, func(block []float32) error {
		samples = append(samples, block...)
		return nil
	})
	if err != nil || len(samples) != 2*48000*450/1000 {
		t.Fatalf("selection returned %d samples: %v", len(samples), err)
	}
	for i := 0; i < len(samples); i += 2 {
		if samples[i] != 0.25 || samples[i+1] != -0.5 {
			t.Fatalf("unexpected frame at %d: %v", i/2, samples[i:i+2])
		}
	}
}

func TestPreviewAudioCancellation(t *testing.T) {
	clip := sample(t)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	calls := 0
	emit := func(block []float32) error {
		calls++
		if len(block) == 0 || len(block)%2 != 0 || math.Abs(float64(block[0])) > 1 {
			t.Fatalf("invalid stereo samples: %d", len(block))
		}
		cancel()
		return nil
	}
	engine := media.New()
	err := engine.Sound(ctx, clip, clip.In, emit)
	if !errors.Is(err, context.Canceled) || calls != 1 {
		t.Fatalf("canceled after %d blocks: %v", calls, err)
	}
	clip.Style.Muted = true
	err = engine.Sound(t.Context(), clip, clip.In, emit)
	if err != nil || calls != 1 {
		t.Fatalf("muted playback emitted audio: %d, %v", calls, err)
	}
}

func TestPreviewAudioDelay(t *testing.T) {
	path := filepath.Join(t.TempDir(), "delayed.mp4")
	args := []string{"-v", "error", "-f", "lavfi", "-i", "color=s=64x64:r=20:d=2",
		"-itsoffset", "0.5", "-f", "lavfi", "-i", "sine=frequency=440:duration=1:sample_rate=44100",
		"-c:v", "libx264", "-c:a", "aac", path}
	if data, err := av.FFmpeg(t.Context(), args...).CombinedOutput(); err != nil {
		t.Fatalf("create delayed signal: %s: %v", data, err)
	}
	engine := media.New()
	clip, err := engine.Probe(t.Context(), path)
	if err != nil {
		t.Fatal(err)
	}
	clip.In, clip.Out = 250*time.Millisecond, 750*time.Millisecond
	var samples []float32
	err = engine.Sound(t.Context(), clip, clip.In, func(block []float32) error {
		samples = append(samples, block...)
		return nil
	})
	if err != nil || len(samples) != 48000 {
		t.Fatalf("delay returned %d samples: %v", len(samples), err)
	}
	if peak(samples[:16000]) != 0 || peak(samples[32000:]) < 0.01 {
		t.Fatal("audio did not preserve the initial silence")
	}
}

func peak(samples []float32) float64 {
	var level float64
	for _, sample := range samples {
		level = max(level, math.Abs(float64(sample)))
	}
	return level
}
