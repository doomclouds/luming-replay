package playback

import (
	"context"
	"errors"
	"image"
	"time"

	"github.com/doomclouds/luming-replay/internal/domain"
	"github.com/doomclouds/luming-replay/internal/locales"
)

type still struct {
	frame *image.RGBA
	at    time.Duration
}

type request struct {
	clip, other domain.Clip
	at          time.Duration
	step        int
}

func (p *Player) Seek(at time.Duration) {
	if !p.host.Busy() {
		p.seek(at, 0)
	}
}

func (p *Player) Step(n int) {
	if n == 0 || p.host.Busy() {
		return
	}
	p.seek(p.state.Position, p.steps+n)
}

func (p *Player) seek(at time.Duration, step int) {
	p.stopPlayback()
	p.cancelStill()
	at = max(0, min(p.clip.Duration, at))
	p.state.Position = at
	p.state.Other = nil
	if !p.host.Attached() {
		p.state.Presented = min(at, max(0, p.clip.Duration-1))
		if at == p.clip.Out {
			p.state.Presented = max(0, at-1)
		}
		return
	}
	ctx, cancel := context.WithCancel(p.host.Context())
	p.stopStill = cancel
	p.steps = step
	p.state.Waiting = true
	work := request{clip: p.clip, other: p.other, at: at, step: step}
	p.host.Run(func() { p.loadStill(ctx, work) })
}

func (p *Player) loadStill(ctx context.Context, work request) {
	timer := time.NewTimer(30 * time.Millisecond)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return
	case <-timer.C:
	}
	if !p.takeSlot(ctx) {
		return
	}
	defer p.freeSlot()
	snap, cancel := context.WithTimeout(ctx, 12*time.Second)
	defer cancel()
	a, b, err := p.readStill(snap, work)
	p.host.Post(ctx, func() { p.applyStill(a, b, err) })
}

func (p *Player) readStill(ctx context.Context, work request) (still, still, error) {
	clip := work.clip
	if work.at < clip.In || work.at > clip.Out {
		clip.In, clip.Out = 0, clip.Duration
	}
	frame, pts, err := p.engine.CursorFrame(ctx, clip, work.at, clip.PreviewWidth(1280), work.step)
	if err != nil {
		return still{}, still{}, err
	}
	a := still{frame: frame, at: pts}
	if work.other.ID == "" {
		return a, still{}, nil
	}
	at := work.at
	if work.step != 0 {
		at = pts
	}
	other := work.other
	second := secondPosition(work.clip, other, at)
	frame, pts, err = p.engine.CursorFrame(ctx, other, second, other.PreviewWidth(1280), 0)
	return a, still{frame: frame, at: pts}, err
}

func secondPosition(clip, other domain.Clip, at time.Duration) time.Duration {
	return max(other.In, min(other.Out, other.In+at-clip.In))
}

func (p *Player) applyStill(a, b still, err error) {
	if p.steps != 0 && a.frame != nil {
		p.state.Position = a.at
	}
	p.cancelStill()
	p.state.Frame, p.state.Other = nil, nil
	if a.frame != nil {
		p.primary.show(a.frame)
		p.state.Frame = p.primary.bitmap
		p.state.Presented = a.at
	}
	if b.frame != nil {
		p.secondary.show(b.frame)
		p.state.Other = p.secondary.bitmap
	}
	if err != nil {
		if errors.Is(err, domain.ErrSourceChanged) {
			p.host.Problem(err)
			return
		}
		p.host.ProblemAs(locales.PreviewFail, err)
	}
}
