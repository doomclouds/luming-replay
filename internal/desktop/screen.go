package desktop

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/doomclouds/luming-replay/internal/application"
	"github.com/doomclouds/luming-replay/internal/domain"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

type pageID int

const (
	homePage pageID = iota
	libraryPage
	importPage
	sourcePage
	recordPage
	editPage
	exportPage
)

type Screen struct {
	decoders           chan struct{}
	work               *application.Workspace
	window             *mygo.Window
	ctx                context.Context
	cancel             context.CancelFunc
	workers            sync.WaitGroup
	page               pageID
	english            bool
	locale             string
	clips              []domain.Clip
	notice             string
	failure            error
	until              time.Time
	detail             bool
	busy               bool
	cancelJob          context.CancelFunc
	importPath, search string
	menu               bool
	picker             captureState
	edit               editState
	preview            previewState
	output             exportState
	posters            map[string]*ui.Bitmap
	stopPosters        context.CancelFunc
}

func New(workspace *application.Workspace) *Screen {
	ctx, cancel := context.WithCancel(context.Background())
	s := &Screen{decoders: make(chan struct{}, 2), work: workspace, ctx: ctx, cancel: cancel, clips: workspace.All(),
		posters: make(map[string]*ui.Bitmap)}
	s.picker.cfg = domain.Capture{FPS: 30, Encoder: domain.Software, Cursor: true,
		Clicks: workspace.Capabilities.Clicks}
	return s
}

func (s *Screen) Close() {
	s.cancel()
	s.unregister()
	s.workers.Wait()
}

func (s *Screen) post(ctx context.Context, fn func()) {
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

func (s *Screen) run(fn func()) {
	if s.window == nil {
		fn()
		return
	}
	s.workers.Go(fn)
}

func (s *Screen) job(task func(context.Context) (func(), error)) {
	if s.busy {
		return
	}
	s.clear()
	s.busy = true
	ctx, stop := context.WithCancel(s.ctx)
	s.cancelJob = stop
	s.run(func() {
		after, err := task(ctx)
		s.post(s.ctx, func() {
			defer stop()
			s.busy = false
			s.cancelJob = nil
			if after != nil {
				after()
			}
			if err != nil {
				if errors.Is(err, context.Canceled) {
					s.message(msgCancelled)
				} else {
					s.problem(err)
				}
			}
		})
	})
}

func (s *Screen) clear() {
	s.notice = ""
	s.failure = nil
	s.detail = false
}

func (s *Screen) message(key phrase) {
	s.clear()
	s.notice = s.t(key)
	s.until = time.Now().Add(3 * time.Second)
}

func (s *Screen) problem(err error) {
	s.clear()
	s.failure = err
	s.notice = s.t(errorKey(err))
}

func errorKey(err error) phrase {
	switch {
	case errors.Is(err, domain.ErrMedia):
		return msgInvalidVideo
	case errors.Is(err, domain.ErrTitle):
		return msgInvalidTitle
	case errors.Is(err, domain.ErrTrim):
		return msgInvalidTrim
	case errors.Is(err, domain.ErrMark):
		return msgInvalidMark
	case errors.Is(err, domain.ErrFocus):
		return msgLimitFocus
	case errors.Is(err, domain.ErrSourceChanged):
		return msgSourceChanged
	case errors.Is(err, domain.ErrSource):
		return msgInvalidSource
	default:
		return msgError
	}
}

func (s *Screen) goTo(page pageID) {
	if s.page == page {
		return
	}
	if s.stopPosters != nil {
		s.stopPosters()
		s.stopPosters = nil
	}
	if s.page == sourcePage && page == homePage {
		s.picker.list = nil
		s.picker.inputs = nil
		s.picker.cfg.Audio = ""
		s.picker.cfg.Source = domain.Source{}
	}
	if s.page == editPage {
		s.pause()
	}
	s.page = page
	s.search = ""
	s.menu = false
	s.clear()
	if s.window != nil {
		s.window.Invalidate()
	}
}

func (s *Screen) home() {
	if !s.canLeave() {
		return
	}
	s.goTo(homePage)
	s.releasePlayer()
	s.edit = editState{}
	s.clips = s.work.All()
}

func (s *Screen) back() {
	if s.busy || s.page == recordPage {
		return
	}
	switch s.page {
	case homePage, recordPage:
		return
	case exportPage:
		s.goTo(editPage)
	case editPage:
		if s.edit.choosing || s.edit.other.ID != "" {
			s.compare(domain.Clip{})
			return
		}
		s.home()
	case libraryPage, sourcePage, importPage:
		s.home()
	}
}

func (s *Screen) View(c *ui.Context) {
	if s.locale != c.Locale() {
		s.edit.feedback = domain.Package{}
	}
	s.locale = c.Locale()
	s.english = s.locale != "zh-Hans"
	if c.Shortcut(0, ui.KeyEscape) {
		if s.menu {
			s.menu = false
		} else {
			s.back()
		}
	}
	ui.Column(c.Key("root")).Fill().Background(ink).Children(func() {
		s.header(c)
		if s.menu {
			s.languages(c)
		}
		if s.work.ReadOnly() {
			s.banner(c, s.t(msgBroken))
		}
		if s.notice != "" {
			s.feedback(c)
		}
		ui.Column(c.Key(s.page)).Grow(1).Basis(0).MinHeight(0).FillWidth().Clip().Children(func() {
			s.content(c)
		})
	})
}

func (s *Screen) content(c *ui.Context) {
	switch s.page {
	case homePage:
		s.landing(c)
	case libraryPage:
		s.library(c)
	case importPage:
		s.importView(c)
	case sourcePage:
		s.sources(c)
	case recordPage:
		s.recording(c)
	case editPage:
		s.editor(c)
	case exportPage:
		s.exportView(c)
	}
}
