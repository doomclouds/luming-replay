package media_test

import (
	"context"
	"errors"
	"math"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/doomclouds/luming-replay/internal/domain"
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

func TestAudioSampleBoundary(t *testing.T) {
	path := filepath.Join(t.TempDir(), "boundary.mov")
	signal := "aevalsrc='if(gt(t,0.5)*lt(t,0.55),0.25,0.75)|if(gt(t,0.5)*lt(t,0.55),-0.5,0.75)':s=48000:d=2"
	args := []string{"-v", "error", "-f", "lavfi", "-i", "color=s=64x64:r=20:d=2",
		"-f", "lavfi", "-i", signal, "-c:v", "libx264", "-c:a", "pcm_f32le", path}
	if data, err := av.FFmpeg(t.Context(), args...).CombinedOutput(); err != nil {
		t.Fatalf("create sample boundary: %s: %v", data, err)
	}
	engine := media.New()
	clip, err := engine.Probe(t.Context(), path)
	if err != nil {
		t.Fatal(err)
	}
	clip.In, clip.Out = 500*time.Millisecond+1, 550*time.Millisecond
	var samples []float32
	err = engine.Sound(t.Context(), clip, clip.In, func(block []float32) error {
		samples = append(samples, block...)
		return nil
	})
	if err != nil || len(samples) != 2*2399 {
		t.Fatalf("wrong sample count: %d: %v", len(samples), err)
	}
	for i := 0; i < len(samples); i += 2 {
		if samples[i] != 0.25 || samples[i+1] != -0.5 {
			t.Fatalf("out-of-range audio at %d: %v", i/2, samples[i:i+2])
		}
	}
}

func TestAudioBoundaryAfterSeek(t *testing.T) {
	path := filepath.Join(t.TempDir(), "seek.mov")
	signal := "aevalsrc='if(gt(n,48000)*lt(n,50400),0.25*sin(2*PI*n/48),0.75)|" +
		"if(gt(n,48000)*lt(n,50400),-0.5*sin(2*PI*n/48),0.75)':s=48000:d=2"
	args := []string{"-v", "error", "-f", "lavfi", "-i", "color=s=64x64:r=30:d=2",
		"-f", "lavfi", "-i", signal, "-c:v", "libx264", "-c:a", "pcm_f32le", path}
	if data, err := av.FFmpeg(t.Context(), args...).CombinedOutput(); err != nil {
		t.Fatalf("create sample boundary: %s: %v", data, err)
	}
	engine := media.New()
	clip, err := engine.Probe(t.Context(), path)
	if err != nil {
		t.Fatal(err)
	}
	clip.In, clip.Out = time.Second+1, 1050*time.Millisecond
	t.Run("preview", func(t *testing.T) {
		var samples []float32
		readErr := engine.Sound(t.Context(), clip, clip.In, func(block []float32) error {
			samples = append(samples, block...)
			return nil
		})
		if readErr != nil || len(samples) != 2*2399 {
			t.Fatalf("got %d stereo samples: %v", len(samples)/2, readErr)
		}
		for i := 0; i < len(samples); i += 2 {
			wave := math.Sin(2 * math.Pi * float64(i/2+1) / 48)
			if math.Abs(float64(samples[i])-wave*0.25) > 1e-6 || math.Abs(float64(samples[i+1])+wave*0.5) > 1e-6 {
				t.Fatalf("sample %d: %v", i/2, samples[i:i+2])
			}
		}
	})
	t.Run("mp4", func(t *testing.T) {
		checkAudioExport(t, engine, clip)
	})
}

func checkAudioExport(t *testing.T, engine *media.Engine, clip domain.Clip) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "export.mp4")
	req := domain.Render{Destination: path, Format: "mp4", Encoder: domain.Software, Quality: 18}
	if err := engine.Export(t.Context(), clip, req, nil); err != nil {
		t.Fatal(err)
	}
	args := []string{"-v", "error", "-select_streams", "a:0", "-show_entries", "stream=duration_ts,time_base",
		"-of", "csv=p=0", path}
	data, err := av.FFprobe(t.Context(), args...).Output()
	if err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(string(data)) != "1/48000,2399" {
		t.Fatalf("audio stream time base and duration: %s", data)
	}
	exported, err := engine.Probe(t.Context(), path)
	if err != nil {
		t.Fatal(err)
	}
	exported.Out = 2399 * time.Second / 48000
	var samples []float32
	err = engine.Sound(t.Context(), exported, 0, func(block []float32) error {
		samples = append(samples, block...)
		return nil
	})
	if err != nil || len(samples) != 2*2399 {
		t.Fatalf("decoded %d stereo samples: %v", len(samples)/2, err)
	}
	checkChannelAmplitudes(t, samples)
}

func checkChannelAmplitudes(t *testing.T, samples []float32) {
	t.Helper()
	var left, right float64
	for i := 0; i < len(samples); i += 2 {
		wave := math.Sin(2 * math.Pi * float64(i/2+1) / 48)
		left += float64(samples[i]) * wave
		right += float64(samples[i+1]) * wave
	}
	left, right = left*2/2399, right*2/2399
	t.Logf("MP4 audio: %d stereo samples, 1 kHz amplitudes %.4f %.4f", len(samples)/2, left, right)
	if left < 0.1 || right > -0.2 || math.Abs(left*2+right) > 0.04 {
		t.Fatalf("unexpected channel amplitudes: %.4f %.4f", left, right)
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
