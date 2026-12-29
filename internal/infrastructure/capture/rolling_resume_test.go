package capture

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/doomclouds/luming-replay/internal/domain"
)

func TestRollingResume(t *testing.T) {
	r, cfg := synthetic()
	cfg.Rolling = true
	ctx, cancel := context.WithTimeout(t.Context(), 25*time.Second)
	defer cancel()
	commands := make(chan domain.Command, 4)
	dir := t.TempDir()
	output := filepath.Join(dir, "resume.mp4")
	events := replayCommands{commands: commands}
	take, err := r.Record(ctx, cfg, output, commands, events.report)
	if err != nil {
		t.Fatal(err)
	}
	if d := duration(t, output); d != window {
		t.Fatalf("expected a full 30-second replay after resume, got %v", d)
	}
	if len(take.Marks) != 2 || take.Marks[0].At < 20*time.Second || take.Marks[1].At > window {
		t.Fatalf("incorrect marker offset %v", take.Marks)
	}
	if take.Marks[1].At-take.Marks[0].At != events.second-events.first {
		t.Fatalf("marker interval shifted: %v", take.Marks)
	}
	checkCleanup(t, dir, 1)
}

type replayCommands struct {
	commands              chan domain.Command
	paused, first, second time.Duration
}

func (e *replayCommands) report(p domain.Progress) {
	switch {
	case p.Paused:
		e.paused = p.Elapsed
		e.commands <- domain.Resume
	case e.paused == 0 && p.Elapsed >= 62*time.Second:
		e.first = p.Elapsed
		e.commands <- domain.Flag
		e.commands <- domain.Pause
	case e.paused != 0 && p.Elapsed > e.paused && p.Ready:
		e.second = p.Elapsed
		e.commands <- domain.Flag
		e.commands <- domain.Stop
	}
}
