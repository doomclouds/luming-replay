package desktop

import (
	"context"
	"fmt"
	"time"

	"github.com/doomclouds/luming-replay/internal/domain"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

const stopShortcut = "Ctrl+Shift+F10"
const pauseShortcut = "Ctrl+Shift+F9"

func (s *Screen) compact() {
	if s.window == nil {
		return
	}
	p := &s.picker
	p.stopBound = mygo.GlobalShortcut.Register(stopShortcut, func() { s.command(domain.Stop) }) == nil
	p.pauseBound = mygo.GlobalShortcut.Register(pauseShortcut, s.pauseCapture) == nil
	p.bounds = s.window.Bounds()
	s.window.SetMinimumSize(580, 198)
	s.window.SetSize(640, 204)
	s.window.SetAlwaysOnTop(true)
	if p.stopBound && p.cfg.Source.Kind != domain.Window {
		s.window.Minimize()
	}
}

func (s *Screen) unregister() {
	if s.picker.stopBound {
		mygo.GlobalShortcut.Unregister(stopShortcut)
		s.picker.stopBound = false
	}
	if s.picker.pauseBound {
		mygo.GlobalShortcut.Unregister(pauseShortcut)
		s.picker.pauseBound = false
	}
}

func (s *Screen) restore() {
	s.unregister()
	if s.window == nil {
		return
	}
	s.window.SetAlwaysOnTop(false)
	s.show()
	s.window.SetMinimumSize(840, 600)
	s.window.SetBounds(s.picker.bounds)
}

func (s *Screen) startRecording() {
	p := &s.picker
	if s.busy || s.page != sourcePage || p.cfg.Validate() != nil {
		return
	}
	p.progress = domain.Progress{}
	p.stopping = false
	p.waitPause = false
	p.commands = make(chan domain.Command, 4)
	cfg, commands := p.cfg, p.commands
	s.goTo(recordPage)
	s.compact()
	s.job(func(ctx context.Context) (func(), error) {
		clip, err := s.work.Record(ctx, cfg, commands, func(progress domain.Progress) {
			s.post(ctx, func() { s.recordProgress(progress) })
		})
		return func() {
			p.commands = nil
			s.restore()
			if err != nil {
				s.goTo(sourcePage)
				return
			}
			p.list = nil
			p.cfg.Source = domain.Source{}
			p.cfg.Audio = ""
			p.inputs = nil
			s.open(clip)
		}, err
	})
}

func (s *Screen) recordProgress(report domain.Progress) {
	p := &s.picker
	if report.Paused != p.progress.Paused {
		p.waitPause = false
	}
	p.progress = report
	if report.Finishing {
		p.stopping = true
	}
	if report.Elapsed >= domain.MaxDuration-time.Second {
		s.command(domain.Stop)
	}
}

func (s *Screen) pauseCapture() {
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

func (s *Screen) command(cmd domain.Command) {
	p := &s.picker
	if s.page != recordPage || p.stopping {
		return
	}
	if cmd != domain.Stop && len(p.commands) >= cap(p.commands)-1 {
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
			s.message(msgAdded)
		}
	default:
		return
	}
	if s.window != nil {
		s.window.Invalidate()
	}
}

func (s *Screen) captureStatus() string {
	p := &s.picker
	switch {
	case p.stopping:
		return s.t(msgFinishing)
	case p.progress.Paused:
		return s.t(msgPaused)
	case !p.progress.Ready:
		return s.t(msgPreparing)
	default:
		return s.t(msgLive)
	}
}

func (s *Screen) recording(c *ui.Context) {
	p := &s.picker
	ui.Column(c).Fill().Padding(0, 22).Justify(ui.Center).Gap(12).Children(func() {
		ui.Row(c).FillWidth().Gap(12).AlignItems(ui.Center).Children(func() {
			color := accent
			if p.progress.Paused {
				color = pale
			}
			ui.Box(c).Size(11, 11).Background(color).Radius(6)
			label(c, s.captureStatus(), 14, color).FontWeight(620)
			label(c, shortTime(p.progress.Elapsed), 23, white).FontWeight(640)
			ui.Spacer(c)
			s.recordControls(c)
		})
		ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(12).Children(func() {
			label(c, p.cfg.Source.Name, 12, pale).Grow(1).Basis(0)
			text := s.t(msgNoHotkey)
			if p.stopBound {
				text = stopShortcut + "  " + s.t(msgStop)
			}
			label(c, text, 12, silver)
		})
	})
}

func (s *Screen) recordControls(c *ui.Context) {
	p := &s.picker
	name, icon := s.t(msgPauseCapture), pauseIcon
	if p.progress.Paused {
		name, icon = s.t(msgResume), playIcon
	}
	disabled := !p.progress.Ready || p.stopping || p.waitPause
	tool(c, s.t(msgFlag), flagIcon, func() { s.command(domain.Flag) }).Disabled(disabled || p.progress.Paused)
	pause := tool(c, name, icon, s.pauseCapture).Disabled(disabled)
	if p.pauseBound {
		pause.Tooltip(fmt.Sprintf("%s   %s", name, pauseShortcut))
	}
	action(c, s.t(msgStop), stopIcon, primary, func() { s.command(domain.Stop) }).Disabled(p.stopping)
}

func (s *Screen) flags() string {
	return shortTime(s.edit.clip.Out - s.edit.clip.In)
}
