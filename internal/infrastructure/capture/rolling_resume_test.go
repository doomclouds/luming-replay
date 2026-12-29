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
	first := r.desktop.prepare
	r.desktop.prepare = func(ctx context.Context, settings domain.Capture) (input, error) {
		r.desktop.prepare = testSource("testsrc2=size=128x96:rate=30,realtime=speed=3")
		return first(ctx, settings)
	}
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
	if len(events.markTimes) != 2 {
		t.Fatalf("missing mark acknowledgements: %v", events.markTimes)
	}
	firstMark, secondMark := events.markTimes[0], events.markTimes[1]
	if take.Marks[1].At-take.Marks[0].At != secondMark-firstMark {
		t.Fatalf("marker interval shifted: %v", take.Marks)
	}
	offset := events.end - window
	if take.Marks[0].At != firstMark-offset || take.Marks[1].At != secondMark-offset {
		t.Fatalf("incorrect crop origin %s: %v", offset, take.Marks)
	}
	checkCleanup(t, dir, 1)
}

type replayCommands struct {
	commands            chan domain.Command
	paused, end         time.Duration
	pauseSent, stopSent bool
	markTimes           []time.Duration
}

func (e *replayCommands) report(p domain.Progress) {
	switch {
	case p.Finishing:
		e.end = p.Elapsed
	case p.Paused:
		if e.paused == 0 {
			e.paused = p.Elapsed
			e.commands <- domain.Resume
		}
	case p.Flags > len(e.markTimes):
		e.markTimes = append(e.markTimes, p.Elapsed)
	case !e.pauseSent && p.Elapsed >= 62*time.Second:
		e.pauseSent = true
		e.commands <- domain.Flag
		e.commands <- domain.Pause
	case e.paused != 0 && p.Ready && !e.stopSent:
		e.stopSent = true
		e.commands <- domain.Flag
		e.commands <- domain.Stop
	}
}
