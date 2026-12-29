package recording

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/doomclouds/luming-replay/internal/application"
	"github.com/doomclouds/luming-replay/internal/desktop/view"
	"github.com/doomclouds/luming-replay/internal/domain"
	"github.com/doomclouds/luming-replay/internal/locales"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

const stopShortcut = "Ctrl+Shift+F10"
const pauseShortcut = "Ctrl+Shift+F9"

func (s *Page) compact() {
	if s.Window() == nil {
		return
	}
	p := &s.picker
	p.stopBound = mygo.GlobalShortcut.Register(stopShortcut, func() { s.command(domain.Stop) }) == nil
	p.pauseBound = mygo.GlobalShortcut.Register(pauseShortcut, s.pauseCapture) == nil
	p.bounds = s.Window().Bounds()
	s.Window().SetMinimumSize(580, 198)
	s.Window().SetSize(640, 204)
	s.Window().SetAlwaysOnTop(true)
	if p.stopBound && p.cfg.Source.Kind != domain.Window {
		s.Window().Minimize()
	}
}

func (s *Page) unregister() {
	if s.picker.stopBound {
		mygo.GlobalShortcut.Unregister(stopShortcut)
		s.picker.stopBound = false
	}
	if s.picker.pauseBound {
		mygo.GlobalShortcut.Unregister(pauseShortcut)
		s.picker.pauseBound = false
	}
}

func (s *Page) restore() {
	s.unregister()
	if s.Window() == nil {
		return
	}
	s.Window().SetAlwaysOnTop(false)
	s.Show()
	s.Window().SetMinimumSize(840, 600)
	s.Window().SetBounds(s.picker.bounds)
}

func (s *Page) startRecording() {
	p := &s.picker
	if s.Busy() || s.Running() || p.cfg.Validate() != nil {
		return
	}
	p.progress = domain.Progress{}
	p.stopping = false
	p.waitPause = false
	p.flagPending = false
	p.commands = make(chan domain.Command, 4)
	cfg, commands := p.cfg, p.commands
	s.Clear()
	s.compact()
	s.Job(func(ctx context.Context) (func(), error) {
		clip, err := s.work.Record(ctx, cfg, commands, func(progress domain.Progress) {
			s.Post(ctx, func() { s.recordProgress(progress) })
		})
		warning := errors.Is(err, application.ErrCleanup)
		result := err
		if warning {
			result = nil
		}
		return func() {
			p.commands = nil
			s.restore()
			if err != nil && clip.ID == "" {
				s.Clear()
				return
			}
			p.list = nil
			p.cfg.Source = domain.Source{}
			p.cfg.Audio = ""
			p.inputs = nil
			s.open(clip)
			if warning {
				s.ProblemAs(locales.Cleanup, err)
			}
		}, result
	})
}

func (s *Page) recordProgress(report domain.Progress) {
	p := &s.picker
	if report.Paused != p.progress.Paused {
		p.waitPause = false
	}
	if report.Flags > p.progress.Flags {
		p.flagPending = false
		s.Message(locales.Added)
	} else if report.Rejected > p.progress.Rejected {
		p.flagPending = false
		s.Message(locales.MarkRejected)
	}
	p.progress = report
	if report.Finishing {
		p.stopping = true
	}
	if report.Elapsed >= domain.MaxDuration-time.Second {
		s.command(domain.Stop)
	}
}

func (s *Page) pauseCapture() {
	p := &s.picker
	if !p.progress.Ready || p.waitPause {
		return
	}
	if p.progress.Paused {
		s.command(domain.Resume)
	} else {
		s.command(domain.Pause)
	}
}

func (p *captureState) queueFull(cmd domain.Command) bool {
	return cmd == domain.Flag && p.flagPending || cmd != domain.Stop && len(p.commands) >= cap(p.commands)-1
}

func (s *Page) command(cmd domain.Command) {
	p := &s.picker
	if !s.Running() || p.stopping {
		return
	}
	if p.queueFull(cmd) {
		return
	}
	select {
	case p.commands <- cmd:
		switch cmd {
		case domain.Stop:
			p.stopping = true
		case domain.Pause, domain.Resume:
			p.waitPause = true
		case domain.Flag:
			p.flagPending = true
		}
	default:
		return
	}
	if s.Window() != nil {
		s.Window().Invalidate()
	}
}

func (s *Page) captureStatus() string {
	p := &s.picker
	switch {
	case p.stopping:
		return s.T(locales.Finishing)
	case p.progress.Paused:
		return s.T(locales.Paused)
	case !p.progress.Ready:
		return s.T(locales.Preparing)
	default:
		return s.T(locales.Live)
	}
}

func (s *Page) recording(c *ui.Context) {
	p := &s.picker
	ui.Column(c).Fill().Padding(0, 22).Justify(ui.Center).Gap(12).Children(func() {
		ui.Row(c).FillWidth().Gap(12).AlignItems(ui.Center).Children(func() {
			color := view.Accent
			if p.progress.Paused {
				color = view.Pale
			}
			ui.Box(c).Size(11, 11).Background(color).Radius(6)
			view.Label(c, s.captureStatus(), 14, color).FontWeight(620)
			view.Label(c, view.ShortTime(p.progress.Elapsed), 23, view.White).FontWeight(640)
			ui.Spacer(c)
			s.recordControls(c)
		})
		ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(12).Children(func() {
			if p.cfg.Audio != "" {
				view.DrawIcon(c, view.MicIcon, 15, view.Accent)
			}
			summary := locales.In(s.Locale()).RecordingSummary(strconv.Itoa(p.cfg.FPS),
				strconv.FormatInt(p.progress.Frames, 10))
			view.Label(c, p.cfg.Source.Name, 12, view.Pale).Grow(1).Basis(0).Tooltip(p.cfg.Source.Name)
			view.Label(c, summary, 12, view.Silver)
			text := s.T(locales.NoHotkey)
			if p.stopBound {
				text = stopShortcut + "  " + s.T(locales.Stop)
			}
			view.Label(c, text, 12, view.Silver)
		})
	})
}

func (s *Page) recordControls(c *ui.Context) {
	p := &s.picker
	name, icon := s.T(locales.PauseCapture), view.PauseIcon
	if p.progress.Paused {
		name, icon = s.T(locales.Resume), view.PlayIcon
	}
	disabled := !p.progress.Ready || p.stopping || p.waitPause
	view.Tool(c, s.T(locales.Flag), view.FlagIcon, func() { s.command(domain.Flag) }).
		Disabled(disabled || p.progress.Paused || p.queueFull(domain.Flag))
	pause := view.Tool(c, name, icon, s.pauseCapture).Disabled(disabled)
	if p.pauseBound {
		pause.Tooltip(fmt.Sprintf("%s   %s", name, pauseShortcut))
	}
	view.Action(c, s.T(locales.Stop), view.StopIcon, view.Primary, func() { s.command(domain.Stop) }).
		Disabled(p.stopping)
}
