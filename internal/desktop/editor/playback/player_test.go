package playback

import (
	"context"
	"image"
	"testing"
	"time"

	"github.com/doomclouds/luming-replay/internal/application"
	"github.com/doomclouds/luming-replay/internal/desktop/view"
	"github.com/doomclouds/luming-replay/internal/domain"
)

func TestStillFrameOwnership(t *testing.T) {
	host := view.NewHost()
	defer host.Close()
	p := New(host, nil)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	p.stopStill = cancel
	p.state.Waiting = true
	p.Pause()
	if ctx.Err() != nil || !p.Snapshot().Waiting {
		t.Fatal("pause interrupted a pending seek")
	}
	p.Close()
	if ctx.Err() == nil || p.Snapshot().Waiting {
		t.Fatal("did not release pending seek")
	}
}

func TestPlaybackBufferReturn(t *testing.T) {
	host := view.NewHost()
	defer host.Close()
	p := New(host, nil)
	defer p.Close()
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	render := p.presenter(ctx, stream{})
	a, b := image.NewRGBA(image.Rect(0, 0, 8, 8)), image.NewRGBA(image.Rect(0, 0, 8, 8))
	if render(a, 0) != nil || render(b, time.Second) != a {
		t.Fatal("returned the displayed buffer")
	}
	cancel()
	if render(a, 2*time.Second) != nil || p.Snapshot().Position != time.Second || p.primary.pixels != b {
		t.Fatal("a canceled callback replaced the displayed frame")
	}
}

type cursorEngine struct {
	application.Engine
	calls []request
}

func (e *cursorEngine) CursorFrame(_ context.Context, clip domain.Clip, at time.Duration,
	_ int, step int) (*image.RGBA, time.Duration, error) {
	e.calls = append(e.calls, request{clip: clip, at: at, step: step})
	pts := 520 * time.Millisecond
	if clip.ID == "B" {
		pts = 2 * time.Second
	}
	return image.NewRGBA(image.Rect(0, 0, 8, 8)), pts, nil
}

func TestPausedFrameAndComparison(t *testing.T) {
	host := view.NewHost()
	defer host.Close()
	engine := &cursorEngine{}
	p := New(host, engine)
	defer p.Close()
	a := domain.Clip{ID: "A", In: 450 * time.Millisecond, Out: time.Second, Duration: 2 * time.Second}
	b := domain.Clip{ID: "B", In: 2 * time.Second, Out: 2200 * time.Millisecond, Duration: 3 * time.Second}
	p.Open(a)
	p.Compare(b)
	p.Seek(a.Out)
	primary, other, err := p.readStill(t.Context(), request{clip: a, other: b, at: a.Out})
	if err != nil || len(engine.calls) != 2 {
		t.Fatal(err)
	}
	if engine.calls[0].clip.In != a.In || engine.calls[1].at != b.Out {
		t.Fatal("lost selection or failed to clamp the short comparison")
	}
	p.applyStill(primary, other, nil)
	state := p.Snapshot()
	if state.Position != a.Out || state.Presented != 520*time.Millisecond || state.Frame == nil || state.Other == nil {
		t.Fatal("the final preview must retain the last actual frame")
	}
}

func TestPauseDropsSlowComparison(t *testing.T) {
	host := view.NewHost()
	defer host.Close()
	p := New(host, nil)
	defer p.Close()
	p.Open(domain.Clip{Duration: 2 * time.Second, Out: 2 * time.Second, FPS: 30})
	p.Compare(domain.Clip{ID: "B", Duration: 2 * time.Second, Out: 2 * time.Second, FPS: 30})
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	p.stopPlay = cancel
	p.state.Playing = true
	frame := image.NewRGBA(image.Rect(0, 0, 8, 8))
	p.present(frame, 0, true)
	if p.Snapshot().Other == nil {
		t.Fatal("missing aligned frame")
	}
	p.present(image.NewRGBA(frame.Rect), time.Second, false)
	if p.Snapshot().Other != nil {
		t.Fatal("stale comparison was displayed")
	}
	p.Pause()
	p.presenter(ctx, stream{second: true})(image.NewRGBA(frame.Rect), time.Second)
	if p.Snapshot().Other != nil || p.Snapshot().Playing {
		t.Fatal("late frame was accepted after pausing")
	}
}

func TestComparisonStartsTogether(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()
	a, b := make(chan struct{}), make(chan struct{})
	first := &startGate{ready: a, wait: b}
	second := &startGate{ready: b, wait: a}
	done := make(chan struct{})
	go func() {
		first.arrive(ctx)
		close(done)
	}()
	select {
	case <-a:
	case <-ctx.Done():
		t.Fatal("first decoder did not signal readiness")
	}
	select {
	case <-done:
		t.Fatal("a decoder advanced before its partner arrived")
	default:
	}
	second.arrive(ctx)
	select {
	case <-done:
	case <-ctx.Done():
		t.Fatal("both decoders failed to start")
	}
}

func TestCanceledComparisonStartup(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	gate := &startGate{ready: make(chan struct{}), wait: make(chan struct{})}
	done := make(chan struct{})
	go func() {
		gate.arrive(ctx)
		close(done)
	}()
	cancel()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("a canceled decoder remained blocked")
	}
}
