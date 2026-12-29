package desktop

import (
	"context"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/doomclouds/luming-replay/internal/domain"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

type captureState struct {
	kind        string
	cfg         domain.Capture
	list        []domain.Source
	inputs      []string
	advanced    bool
	audioPicker bool
	commands    chan domain.Command
	progress    domain.Progress
	stopping    bool
	waitPause   bool
	stopBound   bool
	pauseBound  bool
	bounds      mygo.Rectangle
}

func (s *Screen) pick(kind string) {
	if s.busy || s.work.ReadOnly() {
		return
	}
	s.goTo(sourcePage)
	p := &s.picker
	p.kind = kind
	p.cfg.Source = domain.Source{}
	p.audioPicker = false
	p.list = nil
	s.job(func(ctx context.Context) (func(), error) {
		ctx, cancel := context.WithTimeout(ctx, 8*time.Second)
		defer cancel()
		all, err := s.work.Recorder.Sources(ctx)
		if err != nil {
			return nil, err
		}
		return func() {
			for _, item := range all {
				if (item.Kind == domain.Window) == (kind == domain.Window) {
					p.list = append(p.list, item)
				}
			}
			if len(p.list) > 0 && kind != domain.Window {
				s.selectSource(p.list[0])
			}
		}, nil
	})
}

func (s *Screen) selectSource(src domain.Source) {
	src.Kind = s.picker.kind
	s.picker.cfg.Source = src
	if src.Kind == domain.Region {
		s.picker.cfg.Area = domain.Rect{X: src.Width / 8, Y: src.Height / 8,
			Width: src.Width * 3 / 8 * 2, Height: src.Height * 3 / 8 * 2}
	}
}

func (s *Screen) sources(c *ui.Context) {
	ui.Column(c).Fill().Padding(22, 28, 24, 28).Gap(16).Children(func() {
		ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(8).Children(func() {
			text := msgSelectSource
			if s.picker.kind == domain.Window {
				text = msgWindowPick
			}
			heading(c, s.t(text))
			ui.Spacer(c)
			tool(c, s.t(msgRefresh), repeatIcon, func() { s.pick(s.picker.kind) }).Disabled(s.busy)
		})
		ui.Row(c).FillWidth().Grow(1).Basis(0).MinHeight(0).Gap(16).Children(func() {
			s.sourcePanel(c)
			ui.Column(c.Key("setup")).Width(318).Shrink(0).FillHeight().Radius(15).
				Background(sheet).Padding(18).Gap(14).Children(func() {
				s.recordOptions(c)
				s.recordButton(c)
			})
		})
	})
}

func (s *Screen) sourcePanel(c *ui.Context) {
	ui.Column(c).Grow(1).Basis(0).MinWidth(0).FillHeight().Background(sheet).Radius(15).
		Padding(18).Gap(13).Children(func() {
		p := &s.picker
		if p.kind == domain.Window {
			field(c, s.t(msgSearchWindow), s.t(msgSearchWindow), &s.search).FillWidth().AutoFocus()
		}
		ui.Scroll(c.Key("sources")).FillWidth().Basis(0).Grow(1).MinHeight(0).Gap(5).Children(func() {
			s.sourceList(c)
		})
		if p.kind == domain.Region && p.cfg.Source.Valid() {
			section(c, s.t(msgAreaPick))
			ui.Column(c).FillWidth().Height(180).Shrink(0).Children(func() {
				areaView(c, p.cfg.Source, &p.cfg.Area, s.english)
			})
		}
	})
}

func (s *Screen) sourceRow(c *ui.Context, src domain.Source) {
	selected := src.Handle == s.picker.cfg.Source.Handle
	icon := paneIcon
	if src.Kind != domain.Window {
		icon = monitorIcon
	}
	b := clickable(c, src.Name, func() { s.selectSource(src) }).Tooltip(src.Name).
		FillWidth().Height(59).Padding(0, 14).Shrink(0).Selected(selected).Checked(selected)
	if selected {
		b.Background(ui.Hex("3c2b29")).Border(1, accent)
	} else if b.Hovered() {
		b.Background(surface)
	}
	b.Children(func() {
		ui.Row(c).Fill().Gap(12).AlignItems(ui.Center).Children(func() {
			drawIcon(c, icon, 21, silver)
			ui.Column(c).Gap(3).Grow(1).MinWidth(0).Children(func() {
				label(c, src.Name, 14, white).FontWeight(560).FillWidth()
				label(c, fmt.Sprintf("%d × %d", src.Width, src.Height), 12, pale)
			})
			if selected {
				drawIcon(c, checkIcon, 20, accent)
			}
		})
	})
}

func (s *Screen) recordOptions(c *ui.Context) {
	p := &s.picker
	cfg := &p.cfg
	ui.Scroll(c.Key("recordsetup")).FillWidth().Grow(1).Basis(0).MinHeight(0).Gap(12).Children(func() {
		section(c, s.t(msgMode))
		segment(c.Key("mode"), []string{s.t(msgFull), s.t(msgRolling)}, boolIndex(cfg.Rolling),
			func(i int) { cfg.Rolling = i == 1 })
		tip := msgLiveInfo
		if cfg.Rolling {
			tip = msgRollInfo
		}
		caption(c, s.t(tip))
		s.audioPicker(c)
		toggle(c.Key("cursor"), s.t(msgOverlays), cfg.Cursor, func() { cfg.Cursor = !cfg.Cursor })
		if s.work.Capabilities.Clicks {
			toggle(c.Key("zoom"), s.t(msgZoomClicks), cfg.Clicks, func() { cfg.Clicks = !cfg.Clicks })
		}
		action(c, s.t(msgAdvanced)+"   ·   "+strconv.Itoa(cfg.FPS)+" fps", nil, normal,
			func() { p.advanced = !p.advanced }).FillWidth()
		if p.advanced {
			segment(c.Key("fps"), []string{"24 fps", "30 fps", "60 fps"}, slices.Index([]int{24, 30, 60}, cfg.FPS),
				func(i int) { cfg.FPS = []int{24, 30, 60}[i] })
			s.encoder(c, &cfg.Encoder)
		}
	})
}

func boolIndex(enabled bool) int {
	if enabled {
		return 1
	}
	return 0
}

func (s *Screen) encoder(c *ui.Context, value *string) {
	if !s.work.Capabilities.QuickSync {
		return
	}
	section(c, s.t(msgEncoder))
	segment(c.Key("encoder"), []string{s.t(msgCPU), s.t(msgHardware)}, boolIndex(*value == domain.Intel),
		func(i int) { *value = []string{domain.Software, domain.Intel}[i] })
}

func (s *Screen) audioPicker(c *ui.Context) {
	p := &s.picker
	name := p.cfg.Audio
	if name == "" {
		name = s.t(msgNoSound)
	}
	section(c, s.t(msgSound))
	b := clickable(c, s.t(msgChooseSound), s.loadInputs).Disabled(s.busy).FillWidth().
		Background(surface).Height(37).Shrink(0).Padding(0, 12)
	b.Children(func() {
		ui.Row(c).Fill().AlignItems(ui.Center).Gap(8).Children(func() {
			drawIcon(c, micIcon, 17, silver)
			label(c, name, 13, white).Grow(1)
			drawIcon(c, arrowIcon, 14, pale)
		})
	})
	if !p.audioPicker {
		return
	}
	for _, input := range append([]string{""}, p.inputs...) {
		text := input
		if text == "" {
			text = s.t(msgNoSound)
		}
		b := clickable(c.Key(input), text, func() { p.cfg.Audio = input; p.audioPicker = false }).
			FillWidth().Height(34).Shrink(0).Padding(7).Tooltip(text)
		if b.Hovered() {
			b.Background(surface)
		}
		b.Children(func() { label(c, text, 13, white).FillWidth() })
	}
	if len(p.inputs) == 0 {
		caption(c, s.t(msgNoInput))
	}
}

func (s *Screen) loadInputs() {
	p := &s.picker
	if p.audioPicker {
		p.audioPicker = false
		return
	}
	s.job(func(ctx context.Context) (func(), error) {
		names, err := s.work.Recorder.Inputs(ctx)
		return func() { p.inputs = names; p.audioPicker = true }, err
	})
}

func (s *Screen) recordButton(c *ui.Context) {
	cfg := s.picker.cfg
	label(c, cfg.Source.Name, 12, pale).FillWidth().Tooltip(cfg.Source.Name)
	action(c, s.t(msgStart), playIcon, primary, s.startRecording).Height(44).FillWidth().
		Disabled(s.busy || cfg.Validate() != nil || s.work.ReadOnly())
}

func (s *Screen) sourceList(c *ui.Context) {
	p := &s.picker
	shown := 0
	for _, src := range p.list {
		if !strings.Contains(strings.ToLower(src.Name), strings.ToLower(s.search)) {
			continue
		}
		shown++
		s.sourceRow(c.Key(src.Handle), src)
	}
	switch {
	case s.busy && len(p.list) == 0:
		caption(c, s.t(msgLoading))
	case len(p.list) == 0:
		caption(c, s.t(msgNoWindows))
	case shown == 0:
		caption(c, s.t(msgNoResults))
	}
}
