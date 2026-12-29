package playback

import (
	"context"
	"errors"
	"io"
	"slices"
	"testing"
	"time"

	"github.com/doomclouds/luming-replay/internal/domain"
)

func TestSoundDecoderStereo(t *testing.T) {
	decoder := &soundDecoder{ctx: t.Context(), blocks: make(chan []float32, 1)}
	if decoder.SampleRate() != 48000 || decoder.Channels() != 2 || decoder.Len() != -1 {
		t.Fatal("unexpected preview format")
	}
	samples := []float32{0.25, -0.5, 0.5, -0.25, 0.75, -0.75}
	if err := decoder.enqueue(samples); err != nil {
		t.Fatal(err)
	}
	close(decoder.blocks)
	dst := make([]float32, 5)
	for _, want := range [][]float32{samples[:4], samples[4:]} {
		n, err := decoder.Read(dst)
		if err != nil || !slices.Equal(dst[:n], want) {
			t.Fatalf("read %v, %v, want %v", dst[:n], err, want)
		}
	}
	if n, err := decoder.Read(dst); n != 0 || !errors.Is(err, io.EOF) {
		t.Fatalf("end of stream: %d, %v", n, err)
	}
}

func TestSoundDecoderCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	decoder := &soundDecoder{ctx: ctx, blocks: make(chan []float32, 1)}
	block := []float32{0.25, -0.5}
	if err := decoder.enqueue(block); err != nil {
		t.Fatal(err)
	}
	cancel()
	if err := decoder.enqueue(block); !errors.Is(err, context.Canceled) {
		t.Fatalf("full queue after cancellation: %v", err)
	}
	if n, err := decoder.Read(block); n != 0 || !errors.Is(err, context.Canceled) {
		t.Fatalf("stale samples after cancellation: %d, %v", n, err)
	}
}

type emptySound struct {
	calls int
	err   error
}

func (s *emptySound) Sound(context.Context, domain.Clip, time.Duration, func([]float32) error) error {
	s.calls++
	return s.err
}

func TestSilentPreview(t *testing.T) {
	source := &emptySound{err: errors.New("synthetic decoder failure")}
	clip := domain.Clip{Out: time.Second}
	if err := playSound(t.Context(), source, clip, 0); err != nil {
		t.Fatal(err)
	}
	clip.Audio, clip.Style.Muted = true, true
	if err := playSound(t.Context(), source, clip, 0); err != nil || source.calls != 0 {
		t.Fatalf("muted preview called decoder: %d, %v", source.calls, err)
	}
	clip.Style.Muted = false
	if err := playSound(t.Context(), source, clip, 0); !errors.Is(err, source.err) || source.calls != 1 {
		t.Fatalf("initial decoder result: %d, %v", source.calls, err)
	}
}
