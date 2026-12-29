package view

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/doomclouds/luming-replay/internal/domain"
	"github.com/doomclouds/luming-replay/internal/locales"

	"github.com/egoist/mygo"
)

type Host struct {
	window         *mygo.Window
	ctx            context.Context
	cancel         context.CancelFunc
	workers        sync.WaitGroup
	locale, notice string
	failure        error
	until          time.Time
	detail, busy   bool
	cancelJob      context.CancelFunc
}

func NewHost() *Host {
	ctx, cancel := context.WithCancel(context.Background())
	return &Host{ctx: ctx, cancel: cancel}
}

func (s *Host) Attach(w *mygo.Window)    { s.window = w }
func (s *Host) Attached() bool           { return s.window != nil }
func (s *Host) Window() *mygo.Window     { return s.window }
func (s *Host) Context() context.Context { return s.ctx }
func (s *Host) Busy() bool               { return s.busy }
func (s *Host) Locale() string           { return s.locale }
func (s *Host) SetLocale(tag string)     { s.locale = tag }
func (s *Host) T(key locales.Key) string { return locales.In(s.locale).Text(key) }
func (s *Host) CancelJob() {
	if s.cancelJob != nil {
		s.cancelJob()
	}
}
func (s *Host) Close() { s.cancel(); s.workers.Wait() }

func (s *Host) Post(ctx context.Context, fn func()) {
	if ctx.Err() != nil {
		return
	}
	if s.window == nil {
		fn()
		return
	}
	s.window.Update(func() {
		if ctx.Err() == nil && !s.window.IsDestroyed() {
			fn()
		}
	})
}

func (s *Host) Run(fn func()) {
	if s.window == nil {
		fn()
		return
	}
	s.workers.Go(fn)
}

func (s *Host) Job(task func(context.Context) (func(), error)) {
	if s.busy {
		return
	}
	s.Clear()
	s.busy = true
	ctx, stop := context.WithCancel(s.ctx)
	s.cancelJob = stop
	s.Run(func() {
		after, err := task(ctx)
		s.Post(s.ctx, func() {
			defer stop()
			s.busy = false
			s.cancelJob = nil
			if after != nil {
				after()
			}
			if err != nil {
				if errors.Is(err, context.Canceled) {
					s.Message(locales.Cancelled)
				} else {
					s.Problem(err)
				}
			}
		})
	})
}

func (s *Host) Clear() {
	s.notice = ""
	s.failure = nil
	s.detail = false
}

func (s *Host) Message(key locales.Key) {
	s.Clear()
	s.Flash(s.T(key))
}

func (s *Host) Flash(text string) {
	s.notice = text
	s.until = time.Now().Add(3 * time.Second)
}

func (s *Host) Problem(err error) {
	s.ProblemAs(errorKey(err), err)
}

func (s *Host) ProblemAs(key locales.Key, err error) {
	s.Clear()
	s.failure = err
	s.notice = s.T(key)
}

func errorKey(err error) locales.Key {
	switch {
	case errors.Is(err, domain.ErrExistingFile):
		return locales.FileExists
	case errors.Is(err, domain.ErrSave):
		return locales.SaveFailed
	case errors.Is(err, domain.ErrMedia):
		return locales.InvalidVideo
	case errors.Is(err, domain.ErrTitle):
		return locales.InvalidTitle
	case errors.Is(err, domain.ErrTrim):
		return locales.InvalidTrim
	case errors.Is(err, domain.ErrMark):
		return locales.InvalidMark
	case errors.Is(err, domain.ErrFocus):
		return locales.LimitFocus
	case errors.Is(err, domain.ErrSourceChanged):
		return locales.SourceChanged
	case errors.Is(err, domain.ErrSource):
		return locales.InvalidSource
	default:
		return locales.Error
	}
}

func (s *Host) Show() {
	if s.window == nil || s.window.IsDestroyed() {
		return
	}
	if s.window.IsMinimized() {
		s.window.Restore()
	}
	s.window.Show()
}
