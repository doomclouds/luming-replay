package recording

import (
	"context"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/doomclouds/luming-replay/internal/desktop/view"
	"github.com/doomclouds/luming-replay/internal/domain"
	"github.com/doomclouds/luming-replay/internal/locales"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

type captureState struct {
	titles      map[string]int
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
	flagPending bool
	stopBound   bool
	pauseBound  bool
	bounds      mygo.Rectangle
}

func (s *Page) Pick(kind string) {
	if s.Busy() || s.work.ReadOnly() {
		return
	}
	s.Clear()
	p := &s.picker
	p.kind = kind
	p.cfg.Source = domain.Source{}
	p.audioPicker = false
	p.list = nil
	p.titles = make(map[string]int)
	s.Job(func(ctx context.Context) (func(), error) {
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
					p.titles[item.Name]++
				}
			}
			if len(p.list) > 0 && kind != domain.Window {
				s.selectSource(p.list[0])
			}
		}, nil
	})
}

func (s *Page) selectSource(src domain.Source) {
	src.Kind = s.picker.kind
	s.picker.cfg.Source = src
	if src.Kind == domain.Region {
		s.picker.cfg.Area = domain.Rect{X: src.Width / 8, Y: src.Height / 8,
			Width: src.Width * 3 / 8 * 2, Height: src.Height * 3 / 8 * 2}
	}
}

func (s *Page) sources(c *ui.Context) {
	ui.Column(c).Fill().Padding(22, 28, 24, 28).Gap(16).Children(func() {
		ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(8).Children(func() {
			text := locales.SelectSource
			if s.picker.kind == domain.Window {
				text = locales.WindowPick
			}
			view.Heading(c, s.T(text))
			ui.Spacer(c)
			view.Tool(c, s.T(locales.Refresh), view.RepeatIcon, func() { s.Pick(s.picker.kind) }).Disabled(s.Busy())
		})
		ui.Row(c).FillWidth().Grow(1).Basis(0).MinHeight(0).Gap(16).Children(func() {
			s.sourcePanel(c)
			ui.Column(c.Key("setup")).Width(318).Shrink(0).FillHeight().Radius(15).
				Background(view.Sheet).Padding(18).Gap(14).Children(func() {
				s.recordOptions(c)
				s.recordButton(c)
			})
		})
	})
}

func (s *Page) sourcePanel(c *ui.Context) {
	ui.Column(c).Grow(1).Basis(0).MinWidth(0).FillHeight().Background(view.Sheet).Radius(15).
		Padding(18).Gap(13).Children(func() {
		p := &s.picker
		if p.kind == domain.Window {
			view.Field(c, s.T(locales.SearchWindow), s.T(locales.SearchWindow), &s.search).FillWidth().AutoFocus()
		}
		ui.Scroll(c.Key("sources")).FillWidth().Basis(0).Grow(1).MinHeight(0).Gap(5).Children(func() {
			s.sourceList(c)
		})
		if p.kind == domain.Region && p.cfg.Source.Valid() {
			view.Section(c, s.T(locales.AreaPick))
			ui.Column(c).FillWidth().Height(180).Shrink(0).Children(func() {
				areaView(c, p.cfg.Source, &p.cfg.Area, s.Locale())
			})
		}
	})
}

func (s *Page) sourceRow(c *ui.Context, src domain.Source) {
	selected := src.Handle == s.picker.cfg.Source.Handle
	icon := view.PaneIcon
	if src.Kind != domain.Window {
		icon = view.MonitorIcon
	}
	name, info := sourceCaption(src, s.picker.titles[src.Name] > 1)
	b := view.Clickable(c, name, func() { s.selectSource(src) }).Tooltip(name).
		FillWidth().Height(59).Padding(0, 14).Shrink(0).Selected(selected).Checked(selected)
	if selected {
		b.Background(ui.Hex("3c2b29")).Border(1, view.Accent)
	} else if b.Hovered() {
		b.Background(view.Surface)
	}
	b.Children(func() {
		ui.Row(c).Fill().Gap(12).AlignItems(ui.Center).Children(func() {
			view.DrawIcon(c, icon, 21, view.Silver)
			ui.Column(c).Gap(3).Grow(1).MinWidth(0).Children(func() {
				view.Label(c, src.Name, 14, view.White).FontWeight(560).FillWidth()
				view.Label(c, info, 12, view.Pale).Tooltip(info)
			})
			if selected {
				view.DrawIcon(c, view.CheckIcon, 20, view.Accent)
			}
		})
	})
}

func (s *Page) recordOptions(c *ui.Context) {
	p := &s.picker
	cfg := &p.cfg
	ui.Scroll(c.Key("recordsetup")).FillWidth().Grow(1).Basis(0).MinHeight(0).Gap(12).Children(func() {
		view.Section(c, s.T(locales.Mode))
		view.Segment(c.Key("mode"), []string{s.T(locales.Full), s.T(locales.Rolling)}, view.BoolIndex(cfg.Rolling),
			func(i int) { cfg.Rolling = i == 1 })
		tip := locales.LiveInfo
		if cfg.Rolling {
			tip = locales.RollInfo
		}
		view.Caption(c, s.T(tip))
		s.audioPicker(c)
		view.Toggle(c.Key("cursor"), s.T(locales.Overlays), cfg.Cursor, func() { cfg.Cursor = !cfg.Cursor })
		if s.work.Capabilities.Clicks {
			view.Toggle(c.Key("zoom"), s.T(locales.ZoomClicks), cfg.Clicks, func() { cfg.Clicks = !cfg.Clicks })
		}
		view.Action(c, locales.In(s.Locale()).AdvancedRate(strconv.Itoa(cfg.FPS)), nil, view.Normal,
			func() { p.advanced = !p.advanced }).FillWidth()
		if p.advanced {
			view.Segment(c.Key("fps"), []string{"24 fps", "30 fps", "60 fps"}, slices.Index([]int{24, 30, 60}, cfg.FPS),
				func(i int) { cfg.FPS = []int{24, 30, 60}[i] })
			s.Encoder(c, &cfg.Encoder, s.work.Capabilities.QuickSync)
		}
	})
}

func (s *Page) audioPicker(c *ui.Context) {
	p := &s.picker
	name := p.cfg.Audio
	if name == "" {
		name = s.T(locales.NoSound)
	}
	view.Section(c, s.T(locales.Sound))
	b := view.Clickable(c, s.T(locales.ChooseSound), s.loadInputs).Disabled(s.Busy()).FillWidth().
		Background(view.Surface).Height(37).Shrink(0).Padding(0, 12)
	b.Children(func() {
		ui.Row(c).Fill().AlignItems(ui.Center).Gap(8).Children(func() {
			view.DrawIcon(c, view.MicIcon, 17, view.Silver)
			view.Label(c, name, 13, view.White).Grow(1)
			view.DrawIcon(c, view.ArrowIcon, 14, view.Pale)
		})
	})
	if !p.audioPicker {
		return
	}
	for _, input := range append([]string{""}, p.inputs...) {
		text := input
		if text == "" {
			text = s.T(locales.NoSound)
		}
		b := view.Clickable(c.Key(input), text, func() { p.cfg.Audio = input; p.audioPicker = false }).
			FillWidth().Height(34).Shrink(0).Padding(7).Tooltip(text)
		if b.Hovered() {
			b.Background(view.Surface)
		}
		b.Children(func() { view.Label(c, text, 13, view.White).FillWidth() })
	}
	if len(p.inputs) == 0 {
		view.Caption(c, s.T(locales.NoInput))
	}
}

func (s *Page) loadInputs() {
	p := &s.picker
	if p.audioPicker {
		p.audioPicker = false
		return
	}
	s.Job(func(ctx context.Context) (func(), error) {
		names, err := s.work.Recorder.Inputs(ctx)
		return func() { p.inputs = names; p.audioPicker = true }, err
	})
}

func (s *Page) recordButton(c *ui.Context) {
	cfg := s.picker.cfg
	view.Label(c, cfg.Source.Name, 12, view.Pale).FillWidth().Tooltip(cfg.Source.Name)
	view.Action(c, s.T(locales.Start), view.PlayIcon, view.Primary, s.startRecording).Height(44).FillWidth().
		Disabled(s.Busy() || cfg.Validate() != nil || s.work.ReadOnly())
}

func (s *Page) sourceList(c *ui.Context) {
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
	case s.Busy() && len(p.list) == 0:
		view.Caption(c, s.T(locales.Loading))
	case len(p.list) == 0:
		view.Caption(c, s.T(locales.NoWindows))
	case shown == 0:
		view.Caption(c, s.T(locales.NoResults))
	}
}

func sourceCaption(src domain.Source, duplicate bool) (string, string) {
	size := fmt.Sprintf("%d × %d", src.Width, src.Height)
	if !duplicate {
		return src.Name, size
	}
	detail := fmt.Sprintf("PID %d · (%d, %d) · #%X", src.PID, src.Left, src.Top, src.Handle)
	return src.Name + " · " + detail, size + " · " + detail
}
