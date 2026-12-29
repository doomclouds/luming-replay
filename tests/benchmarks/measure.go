package main

import (
	"context"
	"fmt"
	"runtime"
	"runtime/metrics"
	"time"
)

const (
	interval   = 2 * time.Millisecond
	maxSamples = 30
)

type sample struct {
	ElapsedNS   int64   `json:"elapsed_ns"`
	Units       int     `json:"units"`
	ArrivalNS   []int64 `json:"arrival_ns,omitempty"`
	OutputBytes int64   `json:"output_bytes,omitempty"`
	AllocBytes  uint64  `json:"go_alloc_bytes"`
	Allocations uint64  `json:"go_allocations"`
	StartHeap   uint64  `json:"go_heap_start_bytes"`
	PeakHeap    uint64  `json:"go_heap_peak_sampled_bytes"`
	EndHeap     uint64  `json:"go_heap_end_bytes"`
	GC          uint32  `json:"go_gc_cycles"`
	PauseNS     uint64  `json:"go_gc_pause_ns"`
}

type scenario struct {
	Name    string   `json:"name"`
	Samples []sample `json:"samples"`
}

const (
	raw    = "play.raw"
	reuse  = "play.reuse"
	seek   = "frame"
	export = "export"
	camera = "camera"
)

func (f fixture) operations() []struct {
	name string
	run  operation
} {
	return []struct {
		name string
		run  operation
	}{
		{raw, f.play(false)}, {reuse, f.play(true)}, {seek, f.seek}, {export, f.export}, {camera, cameraOperation()},
	}
}

func heapSampler(stop <-chan struct{}, done chan<- uint64) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	reads := []metrics.Sample{{Name: "/memory/classes/heap/objects:bytes"}}
	var peak uint64
	for {
		select {
		case <-stop:
			done <- peak
			return
		case <-ticker.C:
			metrics.Read(reads)
			peak = max(peak, reads[0].Value.Uint64())
		}
	}
}

func (s *sample) memory(before, after *runtime.MemStats, peak uint64) {
	s.AllocBytes = after.TotalAlloc - before.TotalAlloc
	s.Allocations = after.Mallocs - before.Mallocs
	s.StartHeap = before.HeapAlloc
	s.EndHeap = after.HeapAlloc
	s.PeakHeap = max(peak, s.StartHeap, s.EndHeap)
	s.GC = after.NumGC - before.NumGC
	s.PauseNS = after.PauseTotalNs - before.PauseTotalNs
}

func measure(ctx context.Context, run operation) (sample, error) {
	result := sample{ArrivalNS: make([]int64, 0, frameCount)}
	stop := make(chan struct{})
	done := make(chan uint64, 1)
	runtime.GC()
	go heapSampler(stop, done)
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	start := time.Now()
	err := run(ctx, &result)
	result.ElapsedNS = time.Since(start).Nanoseconds()
	runtime.ReadMemStats(&after)
	close(stop)
	result.memory(&before, &after, <-done)
	return result, err
}

func (f fixture) collectSample(ctx context.Context, name string, run operation) (sample, error) {
	s, err := measure(ctx, run)
	if err == nil && name == export {
		err = f.checkExport(ctx)
	}
	return s, err
}

func (f fixture) collect(ctx context.Context, count int) ([]scenario, error) {
	workloads := f.operations()
	results := make([]scenario, len(workloads))
	for i, w := range workloads {
		results[i] = scenario{Name: w.name, Samples: make([]sample, 0, count)}
	}
	for round := 0; round <= count; round++ {
		for offset := range workloads {
			i := (offset + round) % len(workloads)
			w := workloads[i]
			s, err := f.collectSample(ctx, w.name, w.run)
			if err != nil {
				return nil, fmt.Errorf("%s round %d: %w", w.name, round, err)
			}
			if round > 0 {
				results[i].Samples = append(results[i].Samples, s)
			}
		}
	}
	return results, nil
}
