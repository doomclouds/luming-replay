package capture

import (
	"testing"
	"time"

	"github.com/doomclouds/luming-replay/internal/domain"
)

func TestLatestCaptureProgress(t *testing.T) {
	p := &process{status: make(chan struct{}, 1)}
	for i := range 5 {
		p.update(domain.Progress{Ready: true, Elapsed: time.Duration(i+1) * time.Second})
	}
	if len(p.status) != 1 {
		t.Fatal("expected one pending notification")
	}
	r, cfg := synthetic()
	r.desktop.pointer = func(domain.Capture) (float64, float64, bool) { return 0.25, 0.5, true }
	s := session{recorder: r, cfg: cfg}
	deadline := time.NewTimer(time.Second)
	defer deadline.Stop()
	if err := s.observe(p.snapshot(), deadline, true, false); err != nil {
		t.Fatal(err)
	}
	p.update(domain.Progress{Ready: true, Elapsed: 6 * time.Second})
	if err := s.observe(p.snapshot(), deadline, false, true); err != nil {
		t.Fatal(err)
	}
	if len(s.marks) != 2 || s.marks[0].At != 5*time.Second || s.marks[1].At != 6*time.Second {
		t.Fatalf("stale capture clock: %v", s.marks)
	}
	if s.flags != 1 || s.rejected != 0 {
		t.Fatalf("automatic click counted as a manual mark: %d, %d", s.flags, s.rejected)
	}
}

func TestFlagRejections(t *testing.T) {
	var last domain.Progress
	s := session{report: func(p domain.Progress) { last = p }}
	s.flag()
	s.current.Ready = true
	s.flag()
	s.current.Paused = true
	s.flag()
	s.current.Paused = false
	s.marks = make([]domain.Mark, domain.MaxMarks)
	s.flag()
	s.current.Finishing = true
	s.marks = nil
	s.flag()
	if last.Flags != 1 || last.Rejected != 4 || len(s.marks) != 0 {
		t.Fatalf("invalid acknowledgements: %+v", last)
	}
}
