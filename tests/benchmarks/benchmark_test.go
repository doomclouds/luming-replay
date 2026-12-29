package main

import (
	"context"
	"testing"
	"time"

	"github.com/doomclouds/luming-replay/internal/domain"
)

func BenchmarkCamera(b *testing.B) {
	clip := cameraClip()
	b.ReportAllocs()
	for i := 0; b.Loop(); i++ {
		domain.Camera(clip, time.Duration(i%batchSize)*clip.Out/batchSize)
	}
}

func BenchmarkMedia(b *testing.B) {
	b.StopTimer()
	ctx, cancel := context.WithTimeout(b.Context(), 10*time.Minute)
	defer cancel()
	f, err := generate(ctx, b.TempDir())
	if err != nil {
		b.Fatal(err)
	}
	for _, workload := range f.operations() {
		if workload.name == camera {
			continue
		}
		b.Run(workload.name, func(b *testing.B) { benchmarkMedia(b, ctx, f, workload.name, workload.run) })
	}
}

func benchmarkMedia(b *testing.B, ctx context.Context, f fixture, name string, run operation) {
	b.Helper()
	b.ReportAllocs()
	frames := 0
	for b.Loop() {
		s := sample{ArrivalNS: make([]int64, 0, frameCount)}
		if err := run(ctx, &s); err != nil {
			b.Fatal(err)
		}
		if name == export {
			b.StopTimer()
			if err := f.checkExport(ctx); err != nil {
				b.Fatal(err)
			}
			b.StartTimer()
		}
		frames += s.Units
	}
	if name == raw || name == reuse {
		b.ReportMetric(float64(frames)/float64(b.N), "frames/op")
	}
}
