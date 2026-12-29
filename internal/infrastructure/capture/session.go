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

	clips           []clip
	held            bool
	merging         bool
	flags, rejected int
}

func (s *session) record(ctx context.Context) error {
	for {
		p, err := s.start(ctx)
		if err != nil {
			return err
		}
		final, pause := s.run(ctx, p)
		s.current = final.progress
		if err = errors.Join(ctx.Err(), final.err); err != nil {
			return err
		}
		if err = s.collect(); err != nil {
			return err
		}
		if pause {
			resume, waitErr := s.paused(ctx)
			if waitErr != nil {
				return waitErr
			}
			if resume {
				s.nextSegment()
				continue
			}
		}
		s.finish()
		return ctx.Err()
	}
}

func (s *session) nextSegment() {
	s.completed.Elapsed += s.current.Elapsed
	s.completed.Frames += s.current.Frames
	s.completed.Bytes += s.current.Bytes
	s.index++
	s.held = false
	s.current = domain.Progress{}
}

func (s *session) paused(ctx context.Context) (bool, error) {
	s.current.Paused = true
	s.notify()
	for {
		select {
		case <-ctx.Done():
			return false, ctx.Err()
		case command, open := <-s.events:
			if !open || command == domain.Stop {
				return false, nil
			}
			if command == domain.Resume {
				return true, nil
			}
			if command == domain.Flag {
				s.flag()
			}
		}
	}
}

func (s *session) run(ctx context.Context, p *process) (result, bool) {
	timeout := time.NewTimer(12 * time.Second)
	defer timeout.Stop()
	clicks, stop := s.clickTimer()
	defer stop()
	for {
		var click bool
		var command domain.Command
		select {
		case <-ctx.Done():
			return p.abort(ctx.Err()), false
		case <-timeout.C:
			return p.abort(errors.New("no video frames received")), false
		case final := <-p.done:
			return final, false
		case <-p.status:
		case <-clicks:
			click = true
		case command = <-s.events:
			if endsSegment(command) {
				return p.finish(command)
			}
		}
		if err := s.observe(p.snapshot(), timeout, click, command == domain.Flag); err != nil {
			return p.abort(err), false
		}
	}
}

func endsSegment(command domain.Command) bool {
	return command == 0 || command == domain.Stop || command == domain.Pause
}

func (s *session) observe(progress domain.Progress, timeout *time.Timer, click, flag bool) error {
	changed := s.current != progress
	if changed {
		if err := s.update(progress, timeout); err != nil {
			return err
		}
	}
	if click {
		s.click()
	}
	if flag {
		s.flag()
	} else if changed && !progress.Finishing {
		s.notify()
	}
	return nil
}

func (s *session) clickTimer() (<-chan time.Time, func()) {
	if !s.cfg.Clicks {
		return nil, func() {}
	}
	ticks := time.NewTicker(20 * time.Millisecond)
	return ticks.C, ticks.Stop
}

func (s *session) flag() {
	if s.current.Ready && !s.current.Paused && !s.current.Finishing && s.addMark(domain.Note, 0, 0) {
		s.flags++
	} else {
		s.rejected++
	}
	s.notify()
}

func (s *session) finish() {
	s.current.Ready = false
	s.current.Paused = false
	s.current.Finishing = true
	for range len(s.events) {
		if <-s.events == domain.Flag {
			s.rejected++
		}
	}
	s.notify()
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
	return nil
}

func (s *session) notify() {
	if s.report == nil {
		return
	}
	progress := s.current
	progress.Flags = s.flags
	progress.Rejected = s.rejected
	progress.Frames += s.completed.Frames
	progress.Elapsed += s.completed.Elapsed
	progress.Bytes += s.completed.Bytes
	s.report(progress)
}

func (s *session) click() {
	if !s.current.Ready || s.current.Finishing {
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

func (s *session) addMark(kind string, x, y float64) bool {
	if !s.canMark(kind) {
		return false
	}
	s.marks = append(s.marks, domain.Mark{
		ID: rand.Text(), Kind: kind, At: s.completed.Elapsed + s.current.Elapsed, X: x, Y: y,
	})
	return true
}
