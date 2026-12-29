package capture

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/doomclouds/luming-replay/internal/domain"
	"github.com/doomclouds/luming-replay/internal/infrastructure/av"
)

func synthetic() (*Recorder, domain.Capture) {
	cfg := domain.Capture{Source: domain.Source{
		Kind: domain.Display, Name: "Test", Handle: 42, PID: 1, Width: 128, Height: 96,
	}, FPS: 30, Encoder: domain.Software, Cursor: true}
	r := &Recorder{desktop: &desktop{prepare: testSource("testsrc2=size=128x96:rate=30,realtime=speed=15")}}
	return r, cfg
}

func testSource(filter string) func(context.Context, domain.Capture) (input, error) {
	return func(ctx context.Context, _ domain.Capture) (input, error) {
		return input{filter: filter}, ctx.Err()
	}
}

func TestCaptureValidation(t *testing.T) {
	r, cfg := synthetic()
	cfg.Source.Kind = domain.Window
	if !strings.HasPrefix(sourceFilter(cfg), "gfxcapture=hwnd=42:") {
		t.Fatal("window capture must use its exact handle")
	}
	cfg.Source.Kind = domain.Region
	cfg.Area = domain.Rect{X: 2, Y: 4, Width: 120, Height: 92}
	filter := sourceFilter(cfg)
	if !strings.Contains(filter, "hmonitor=42:") ||
		!strings.Contains(filter, "crop_left=2:crop_top=4:crop_right=6:crop_bottom=0") {
		t.Fatal(filter)
	}
	cfg.Area.Width = 128
	output := filepath.Join(t.TempDir(), "capture.mp4")
	if _, err := r.Record(t.Context(), cfg, output, nil, nil); !errors.Is(err, domain.ErrSource) {
		t.Fatalf("unexpected validation error: %v", err)
	}
	if _, err := os.Stat(output); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("invalid capture wrote a file")
	}
}

func TestAudioInputs(t *testing.T) {
	log := `[dshow @ 0x123] "Camera" (video)
[dshow @ 0x123] "Mic (测试)" (audio)
[dshow @ 0x123]   Alternative name "@device_pnp_123"
[dshow @ 0x123] "USB input" (audio)`
	names, listed := parseInputs(log)
	if !listed || !slices.Equal(names, []string{"Mic (测试)", "USB input"}) {
		t.Fatal(names)
	}
}

func duration(t *testing.T, path string) time.Duration {
	t.Helper()
	cmd := av.FFprobe(t.Context(), "-v", "error", "-select_streams", "v:0", "-show_entries", "stream=duration",
		"-of", "default=nw=1:nk=1", path)
	data, err := cmd.Output()
	if err != nil {
		t.Fatal(err)
	}
	d, err := time.ParseDuration(strings.TrimSpace(string(data)) + "s")
	if err != nil {
		t.Fatal(err)
	}
	return d
}

type captureCommands struct {
	events                          chan domain.Command
	pausedAt                        time.Duration
	final                           domain.Progress
	pauseSent, resumeSent, stopSent bool
}

func (c *captureCommands) report(p domain.Progress) {
	c.final = p
	switch {
	case p.Paused && !c.resumeSent:
		c.resumeSent = true
		c.pausedAt = p.Elapsed
		c.events <- domain.Flag
		c.events <- domain.Resume
	case p.Ready && !c.pauseSent:
		c.pauseSent = true
		c.events <- domain.Flag
		c.events <- domain.Pause
	case p.Ready && c.resumeSent && !p.Paused && !c.stopSent:
		c.stopSent = true
		c.events <- domain.Stop
		c.events <- domain.Flag
	}
}

func TestCaptureCommands(t *testing.T) {
	r, cfg := synthetic()
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
	defer cancel()
	commands := captureCommands{events: make(chan domain.Command, 4)}
	output := filepath.Join(t.TempDir(), "测试 录制.mp4")
	take, err := r.Record(ctx, cfg, output, commands.events, commands.report)
	if err != nil {
		t.Fatal(err)
	}
	checkCommands(t, output, take, commands.pausedAt, commands.final)
}

func TestRepeatedCaptureProgress(t *testing.T) {
	commands := captureCommands{events: make(chan domain.Command, 8)}
	ready := domain.Progress{Ready: true, Elapsed: time.Second}
	commands.report(ready)
	ready.Elapsed += time.Second
	commands.report(ready)
	expectCommands(t, commands.events, domain.Flag, domain.Pause)
	ready.Paused = true
	ready.Flags = 1
	commands.report(ready)
	ready.Rejected = 1
	commands.report(ready)
	expectCommands(t, commands.events, domain.Flag, domain.Resume)
	ready.Paused = false
	ready.Elapsed += time.Second
	commands.report(ready)
	ready.Elapsed += time.Second
	commands.report(ready)
	expectCommands(t, commands.events, domain.Stop, domain.Flag)
}

func expectCommands(t *testing.T, events chan domain.Command, want ...domain.Command) {
	t.Helper()
	if len(events) != len(want) {
		t.Fatalf("expected %v, got %d pending commands", want, len(events))
	}
	for _, cmd := range want {
		if got := <-events; got != cmd {
			t.Fatalf("expected %v, got %v", cmd, got)
		}
	}
}

func checkCommands(t *testing.T, output string, take domain.Take, pausedAt time.Duration, final domain.Progress) {
	t.Helper()
	if pausedAt <= 0 || duration(t, output) <= pausedAt || len(take.Marks) != 1 || take.Marks[0].Kind != domain.Note {
		t.Fatalf("recording did not resume correctly: %v %v", pausedAt, take.Marks)
	}
	if !take.Published || !final.Finishing || final.Flags != 1 || final.Rejected != 2 {
		t.Fatalf("unexpected final acknowledgements: %+v", final)
	}
	checkCleanup(t, filepath.Dir(output), 1)
}

func TestRollingCapture(t *testing.T) {
	r, cfg := synthetic()
	cfg.Rolling = true
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
	defer cancel()
	events := make(chan domain.Command, 4)
	dir := t.TempDir()
	output := filepath.Join(dir, "rolling.mp4")
	marked := false
	stopping := false
	take, err := r.Record(ctx, cfg, output, events, func(p domain.Progress) {
		if p.Ready && !marked {
			marked = true
			events <- domain.Flag
		}
		if p.Elapsed > 40*time.Second && !stopping {
			stopping = true
			events <- domain.Flag
			events <- domain.Stop
		}
	})
	if err != nil {
		t.Fatal(err)
	}
	if d := duration(t, output); d != window {
		t.Fatalf("expected 30s, got %v", d)
	}
	if len(take.Marks) != 1 || take.Marks[0].At < 20*time.Second || take.Marks[0].At > window {
		t.Fatalf("incorrect marker time: %v", take.Marks)
	}
	checkCleanup(t, dir, 1)
}

func TestCaptureEOF(t *testing.T) {
	r, cfg := synthetic()
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	dir := t.TempDir()
	output := filepath.Join(dir, "closed.mp4")
	r.desktop.prepare = testSource("testsrc2=size=128x96:rate=30:duration=1")
	if _, err := r.Record(ctx, cfg, output, nil, nil); err != nil {
		t.Fatal(err)
	}
	if d := duration(t, output); d != time.Second {
		t.Fatalf("expected one second after source EOF, got %v", d)
	}
	r.desktop.prepare = testSource("private_window_title")
	failed := filepath.Join(dir, "failed.mp4")
	_, err := r.Record(ctx, cfg, failed, nil, nil)
	if err == nil || strings.Contains(err.Error(), "private_window_title") {
		t.Fatalf("unsafe or missing diagnostic: %v", err)
	}
	checkCleanup(t, dir, 1)
}

func TestRollingMarks(t *testing.T) {
	s := session{cfg: domain.Capture{Rolling: true}}
	s.addMark(domain.Note, 0, 0)
	for i := range domain.MaxFocus + 1 {
		s.current.Elapsed = time.Duration(i) * time.Millisecond
		s.addMark(domain.Click, 0.5, 0.5)
	}
	if len(s.marks) != domain.MaxFocus+1 || s.marks[0].Kind != domain.Note || s.marks[1].At != time.Millisecond {
		t.Fatal("rolling focus quota did not keep the latest clicks and the manual note")
	}
	s.completed.Elapsed = time.Second
	s.current.Elapsed = 30 * time.Second
	if err := s.prune(); err != nil {
		t.Fatal(err)
	}
	s.addMark(domain.Click, 0.8, 0.9)
	if len(s.marks) != 1 || s.marks[0].At != 31*time.Second {
		t.Fatal("expired clicks still occupy the focus quota")
	}
}

func checkCleanup(t *testing.T, dir string, count int) {
	t.Helper()
	files, err := os.ReadDir(dir)
	if err != nil || len(files) != count {
		t.Fatalf("staging files remain: %v %v", files, err)
	}
}
