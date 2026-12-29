package main

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestBenchmarkMetrics(t *testing.T) {
	before := runtime.MemStats{TotalAlloc: 50, Mallocs: 11, HeapAlloc: mib, NumGC: 9, PauseTotalNs: 456}
	after := runtime.MemStats{TotalAlloc: 150, Mallocs: 14, HeapAlloc: 2 * mib, NumGC: 11, PauseTotalNs: 2000456}
	s := sample{ElapsedNS: time.Second.Nanoseconds(), Units: 3, ArrivalNS: []int64{1e6, 36e6, 66e6}}
	s.memory(&before, &after, 5*mib)
	if s.AllocBytes != 100 || s.Allocations != 3 || s.GC != 2 || s.PauseNS != 2e6 || s.PeakHeap != 5*mib {
		t.Fatalf("wrong allocation or GC delta: %+v", s)
	}
	s2 := s
	s2.ElapsedNS = 2 * time.Second.Nanoseconds()
	s2.memory(&before, &after, 0)
	if s2.PeakHeap != after.HeapAlloc {
		t.Fatal("missing end-of-sample heap reading")
	}
	checkSummary(t, summarize(scenario{Name: raw, Samples: []sample{s, s2}}))
}

func checkSummary(t *testing.T, result summary) {
	t.Helper()
	want := map[string]float64{"调用耗时 P50": 1000, "调用耗时 P95": 2000, "首帧 P50": 1,
		"回调间隔 P95": 35, "吞吐量": 2, "缺帧": 54, "堆峰值": 5, "堆峰值增量": 4,
		"平均分配": 100, "分配次数": 3, "GC 周期": 4, "GC 总暂停": 4}
	for _, m := range result.Metrics {
		value, ok := want[m.Name]
		if !ok {
			continue
		}
		if m.Value != value {
			t.Fatalf("%s: got %f, want %f", m.Name, m.Value, value)
		}
		delete(want, m.Name)
	}
	if len(want) > 0 {
		t.Fatalf("missing metrics: %v", want)
	}
}

func reportFixture(name string) report {
	hash := strings.Repeat("a", 64)
	r := report{Schema: schema, Label: name, Taken: time.Unix(1, 0).UTC(), Count: 1, Protocol: method(),
		Machine: environment{CPU: "test", OS: "test", Arch: "test", Logical: 4, Procs: 4, Go: "test",
			FFmpeg: "test", FFprobe: "test", SourceHash: hash},
		Revision: revision{Commit: "unborn", State: "dirty", SourceHash: hash}}
	for _, group := range []string{raw, reuse, seek, export, camera} {
		s := sample{ElapsedNS: 1e9, Units: 1, StartHeap: 1, PeakHeap: 2, EndHeap: 2, AllocBytes: 10}
		switch group {
		case raw, reuse:
			s.Units = 2
			s.ArrivalNS = []int64{1e6, 2e6}
		case export:
			s.OutputBytes = 1
		case camera:
			s.Units = batchSize
		}
		r.Results = append(r.Results, scenario{group, []sample{s}})
	}
	return r
}

func TestBenchmarkComparison(t *testing.T) {
	base := reportFixture("base")
	candidate := reportFixture("<script>alert(1)</script>")
	candidate.Revision.Commit = "new"
	candidate.Results[0].Samples[0].ElapsedNS = 500e6
	last := reportFixture("last")
	last.Results[0].Samples[0].ElapsedNS = 2e9
	reports := []report{base, candidate, last}
	if err := compare(reports); err != nil {
		t.Fatal(err)
	}
	result := buildView(reports)
	cells := result.Sections[0].Rows[0].Cells
	if cells[1].Delta != "-50.00%" || cells[2].Delta != "+100.00%" || change(0, 1) != "基线为零" {
		t.Fatalf("bad comparison: %+v", cells)
	}
	page, err := render(result)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(page), "<script>") || !strings.Contains(string(page), "&lt;script&gt;") {
		t.Fatal("unescaped label")
	}
	checkIncompatible(t, base)
	checkPersistence(t, base)
}

func checkIncompatible(t *testing.T, base report) {
	t.Helper()
	mutations := map[string]func(*report){
		"label":         func(r *report) { r.Label = base.Label },
		"cpu":           func(r *report) { r.Machine.CPU = "different" },
		"schema":        func(r *report) { r.Schema = "unknown" },
		"ffmpeg":        func(r *report) { r.Machine.FFmpeg = "different" },
		"resolution":    func(r *report) { r.Protocol.Source = "4k" },
		"sample count":  func(r *report) { r.Count = 2 },
		"missing scene": func(r *report) { r.Results = r.Results[:1] },
		"invalid heap":  func(r *report) { r.Results[0].Samples[0].PeakHeap = 0 },
		"invalid frame": func(r *report) { r.Results[0].Samples[0].ArrivalNS[1] = 0 },
	}
	for name, mutate := range mutations {
		r := reportFixture("candidate")
		mutate(&r)
		if err := compare([]report{base, r}); err == nil {
			t.Errorf("accepted invalid %s", name)
		}
	}
}

func checkPersistence(t *testing.T, base report) {
	t.Helper()
	dir := t.TempDir()
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if closeErr := root.Close(); closeErr != nil {
			t.Error(closeErr)
		}
	})
	if err = save(root, "baseline", []report{base}); err != nil {
		t.Fatal(err)
	}
	if err = save(root, "baseline", []report{reportFixture("other")}); !errors.Is(err, os.ErrExist) {
		t.Fatal("existing baseline was not protected")
	}
	result, err := load(filepath.Join(dir, "baseline", "report.json"))
	if err != nil || result.Label != base.Label {
		t.Fatalf("failed reading baseline: %v", err)
	}
	if _, err = outputDirectory("artifacts/benchmarks/../escape"); err == nil {
		t.Fatal("accepted traversal")
	}
}
