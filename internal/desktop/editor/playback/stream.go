package playback

import (
	"context"
	"image"
	"sync"
	"time"

	"github.com/doomclouds/luming-replay/internal/domain"
)

type stream struct {
	clip   domain.Clip
	start  time.Duration
	second bool
	gate   *startGate
}

type startGate struct {
	ready chan struct{}
	wait  <-chan struct{}
	once  sync.Once
}

func (g *startGate) arrive(ctx context.Context) {
	if g == nil {
		return
	}
	g.once.Do(func() { close(g.ready) })
	select {
	case <-ctx.Done():
	case <-g.wait:
	}
}

func (p *Player) Toggle() {
	if p.state.Playing {
		p.Pause()
		return
	}
	if !p.host.Attached() || p.host.Busy() {
		return
	}
	p.cancelStill()
	clip := p.clip
	start := p.state.Position
	if start < clip.In || start >= clip.Out {
		start = clip.In
	}
	ctx, cancel := context.WithCancel(p.host.Context())
	p.stopPlay = cancel
	p.state.Playing = true
	p.state.Other = nil
	p.secondReady = false
	p.state.Position = start
	primary := stream{clip: clip, start: start}
	if p.other.ID != "" {
		a, b := make(chan struct{}), make(chan struct{})
		primary.gate = &startGate{ready: a, wait: b}
		other := stream{clip: p.other, start: secondPosition(clip, p.other, start), second: true}
		other.gate = &startGate{ready: b, wait: a}
		p.play(ctx, other)
	}
	p.play(ctx, primary)
}

func (p *Player) play(ctx context.Context, s stream) {
	p.host.Run(func() {
		if !p.takeSlot(ctx) {
			return
		}
		defer p.freeSlot()
		var err error
		if !s.second || s.start < s.clip.Out-s.clip.MinSpan() {
			err = p.engine.Play(ctx, s.clip, s.start, s.clip.PreviewWidth(1120), p.presenter(ctx, s))
		}
		if s.second && err == nil {
			p.finishSecond(ctx, s)
			return
		}
		p.host.Post(ctx, func() {
			if err != nil {
				p.Pause()
				p.host.Problem(err)
				return
			}
			p.seek(s.clip.Out, 0)
		})
	})
}

func (p *Player) finishSecond(ctx context.Context, s stream) {
	clip := s.clip
	frame, _, err := p.engine.CursorFrame(ctx, clip, clip.Out, clip.PreviewWidth(1120), 0)
	s.gate.arrive(ctx)
	p.host.Post(ctx, func() {
		if err != nil {
			p.secondReady = false
			p.state.Other = nil
			p.host.Problem(err)
			return
		}
		p.secondary.show(frame)
		p.secondAt = clip.Out
		p.secondReady = true
		p.syncSecond()
	})
}

func (p *Player) presenter(ctx context.Context, s stream) func(*image.RGBA, time.Duration) *image.RGBA {
	retired := make(chan *image.RGBA, 1)
	first := true
	return func(frame *image.RGBA, at time.Duration) *image.RGBA {
		if first {
			s.gate.arrive(ctx)
		}
		p.host.Post(ctx, func() {
			if first && !s.second {
				p.playAudio(ctx, s.clip, s.start)
			}
			first = false
			retired <- p.present(frame, at, s.second)
		})
		select {
		case <-ctx.Done():
			return nil
		case ready := <-retired:
			return ready
		}
	}
}

func (p *Player) present(frame *image.RGBA, at time.Duration, second bool) *image.RGBA {
	if second {
		retired := p.secondary.show(frame)
		p.secondAt = at
		p.secondReady = true
		p.syncSecond()
		return retired
	}
	retired := p.primary.show(frame)
	p.state.Frame = p.primary.bitmap
	p.state.Position = at
	p.state.Presented = at
	p.syncSecond()
	return retired
}

func (p *Player) syncSecond() {
	if !p.secondReady {
		return
	}
	target := secondPosition(p.clip, p.other, p.state.Position)
	diff := p.secondAt - target
	tolerance := max(time.Second/30, p.other.MinSpan(), p.clip.MinSpan())
	if diff < -tolerance || diff > tolerance {
		p.state.Other = nil
		return
	}
	p.state.Other = p.secondary.bitmap
}

func (p *Player) playAudio(ctx context.Context, clip domain.Clip, start time.Duration) {
	if !clip.Audio || clip.Style.Muted {
		return
	}
	p.host.Run(func() {
		err := playSound(ctx, p.engine, clip, start)
		if err != nil {
			p.host.Post(ctx, func() { p.host.Problem(err) })
		}
	})
}
