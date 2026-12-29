package capture

import (
	"context"
	"crypto/rand"
	"errors"
	"os"
	"time"

	"github.com/doomclouds/luming-replay/internal/domain"
)

type session struct {
	recorder           *Recorder
	cfg                domain.Capture
	dir                string
	root               *os.Root
	events             <-chan domain.Command
	report             func(domain.Progress)
	marks              []domain.Mark
	index              int
	completed, current domain.Progress

	clips   []clip
	held    bool
	merging bool
}

func (s *session) record(ctx context.Context) error {
	for {
		p, err := s.start(ctx)
		if err != nil {
			return err
		}
		action, err := s.run(ctx, p)
		if err != nil {
			return err
		}
		if err = s.collect(); err != nil {
			return err
		}
		if action == domain.Stop {
			return ctx.Err()
		}
		action, err = s.paused(ctx)
		if err != nil || action == domain.Stop {
			return err
		}
		s.completed.Elapsed += s.current.Elapsed
		s.completed.Frames += s.current.Frames
		s.completed.Bytes += s.current.Bytes
		s.index++
		s.held = false
		s.current = domain.Progress{}
	}
}

func (s *session) paused(ctx context.Context) (domain.Command, error) {
	s.current.Paused = true
	s.notify()
	for {
		select {
		case <-ctx.Done():
			return domain.Stop, ctx.Err()
		case command, open := <-s.events:
			if !open || command == domain.Stop {
				return domain.Stop, nil
			}
			if command == domain.Resume {
				return domain.Resume, nil
			}
		}
	}
}

func (s *session) run(ctx context.Context, p *process) (domain.Command, error) {
	timeout := time.NewTimer(12 * time.Second)
	defer timeout.Stop()
	clicks, stop := s.clickTimer()
	defer stop()
	for {
		select {
		case <-ctx.Done():
			return domain.Stop, p.abort(ctx.Err()).err
		case <-timeout.C:
			return domain.Stop, p.abort(errors.New("no video frames received")).err
		case final := <-p.done:
			s.current = final.progress
			return domain.Stop, errors.Join(ctx.Err(), final.err)
		case progress := <-p.status:
			if err := s.update(progress, timeout); err != nil {
				return domain.Stop, p.abort(err).err
			}
		case <-clicks:
			s.click()
		case command, open := <-s.events:
			action := s.command(command, open)
			if action == domain.Resume {
				continue
			}
			final := p.finish()
			s.current = final.progress
			return action, errors.Join(ctx.Err(), final.err)
		}
	}
}

func (s *session) clickTimer() (<-chan time.Time, func()) {
	if !s.cfg.Clicks {
		return nil, func() {}
	}
	ticks := time.NewTicker(20 * time.Millisecond)
	return ticks.C, ticks.Stop
}

func (s *session) command(command domain.Command, open bool) domain.Command {
	if !open {
		return domain.Stop
	}
	if command == domain.Stop || command == domain.Pause {
		return command
	}
	if command == domain.Flag && s.current.Ready {
		s.addMark(domain.Note, 0, 0)
	}
	return domain.Resume
}

func (s *session) update(progress domain.Progress, timeout *time.Timer) error {
	if progress.Ready {
		timeout.Stop()
	}
	s.current = progress
	if s.cfg.Rolling {
		if err := s.prune(); err != nil {
			return err
		}
	}
	s.notify()
	return nil
}

func (s *session) notify() {
	if s.report == nil {
		return
	}
	progress := s.current
	progress.Frames += s.completed.Frames
	progress.Elapsed += s.completed.Elapsed
	progress.Bytes += s.completed.Bytes
	s.report(progress)
}

func (s *session) click() {
	if !s.current.Ready {
		return
	}
	x, y, pressed := s.recorder.desktop.pointer(s.cfg)
	if pressed && !s.held {
		s.addMark(domain.Click, x, y)
	}
	s.held = pressed
}

func (s *session) canMark(kind string) bool {
	if kind != domain.Click {
		return len(s.marks) < domain.MaxMarks
	}
	count, first := 0, -1
	for i, m := range s.marks {
		if m.Kind == domain.Click {
			count++
			if first < 0 {
				first = i
			}
		}
	}
	if s.cfg.Rolling && count >= domain.MaxFocus {
		s.marks = append(s.marks[:first], s.marks[first+1:]...)
		count--
	}
	return count < domain.MaxFocus && len(s.marks) < domain.MaxMarks
}

func (s *session) addMark(kind string, x, y float64) {
	if !s.canMark(kind) {
		return
	}
	s.marks = append(s.marks, domain.Mark{
		ID: rand.Text(), Kind: kind, At: s.completed.Elapsed + s.current.Elapsed, X: x, Y: y,
	})
}
