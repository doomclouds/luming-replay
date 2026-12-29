package editor

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/doomclouds/luming-replay/internal/desktop/editor/timeline"
	"github.com/doomclouds/luming-replay/internal/desktop/view"
	"github.com/doomclouds/luming-replay/internal/domain"
	"github.com/doomclouds/luming-replay/internal/locales"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

type exportState struct {
	req      domain.Render
	progress float64
	done     bool
}

func (s *Page) startExport() {
	if s.Busy() {
		return
	}
	s.player.Pause()
	at := s.player.Snapshot().Position
	if at < s.edit.clip.In || at >= s.edit.clip.Out {
		s.seek(s.edit.clip.In)
	}
	s.output = exportState{req: domain.Render{
		Destination: s.work.Files.ExportPath("mp4"), Format: "mp4", Quality: 18, Encoder: s.encoder,
	}}
	s.exporting = true
	s.Clear()
}

func (s *Page) exportView(c *ui.Context) {
	ui.Column(c).Fill().Padding(22).AlignItems(ui.Center).Justify(ui.Center).Children(func() {
		ui.Row(c).FillWidth().MaxWidth(1020).HeightPercent(90).AlignItems(ui.Center).Gap(24).Children(func() {
			s.exportPreview(c)
			ui.Column(c).Width(360).FillHeight().Radius(16).Padding(20).Background(view.Sheet).Gap(12).Children(func() {
				switch {
				case s.output.done:
					s.success(c)
				case s.Busy():
					s.exportProgress(c)
				default:
					s.exportOptions(c)
				}
			})
		})
	})
}

func (s *Page) exportPreview(c *ui.Context) {
	ui.Column(c).Grow(1).Basis(0).MinWidth(0).FillHeight().Justify(ui.Center).Gap(12).Children(func() {
		view.Label(c, s.edit.clip.Title, 19, view.White).FillWidth().FontWeight(620)
		ui.Box(c).FillWidth().HeightPercent(60).Draw(func(p *ui.Painter, r ui.Rect) {
			snap := s.player.Snapshot()
			if snap.Frame == nil || snap.Waiting {
				return
			}
			timeline.Preview(p, r, s.edit.clip, snap.Frame, snap.Position)
		})
		view.Caption(c, s.T(locales.Selection)+"   "+s.selectionDuration()+"    ·    "+
			strings.ToUpper(s.output.req.Format))
	})
}

func (s *Page) exportOptions(c *ui.Context) {
	req := &s.output.req
	view.Heading(c, s.T(locales.ExportTitle))
	ui.Scroll(c.Key("output")).FillWidth().Grow(1).MinHeight(0).Basis(0).Gap(12).Children(func() {
		view.Section(c, s.T(locales.Format))
		view.Segment(c.Key("format"), []string{"MP4", "GIF"}, view.BoolIndex(req.Format == "gif"), s.format)
		view.Section(c, s.T(locales.Resolution))
		sizes := []int{0, 720, 1080}
		view.Segment(c.Key("height"), []string{s.T(locales.FullSize), "720p", "1080p"}, slices.Index(sizes, req.Height),
			func(i int) { req.Height = sizes[i] })
		if req.Format == "mp4" {
			view.Section(c, s.T(locales.VideoQuality))
			view.Segment(c.Key("quality"), []string{s.T(locales.High), s.T(locales.Small)},
				view.BoolIndex(req.Quality > 20),
				func(i int) { req.Quality = []int{18, 25}[i] })
			s.Encoder(c, &req.Encoder, s.work.Capabilities.QuickSync)
		}
		view.Section(c, s.T(locales.Path))
		ui.Row(c).FillWidth().Gap(6).AlignItems(ui.Center).Children(func() {
			view.Field(c, s.T(locales.Path), s.T(locales.Path), &req.Destination).
				Tooltip(req.Destination).Grow(1).Basis(0)
			view.Tool(c, s.T(locales.ChooseFile), view.FolderIcon, s.saveDialog)
		})
		view.Caption(c, s.T(locales.ExportHint))
	})
	view.Action(c, s.T(locales.StartExport), view.ExportIcon, view.Primary, s.export).FillWidth().Height(42)
}

func (s *Page) format(i int) {
	req := &s.output.req
	ext := []string{"mp4", "gif"}[i]
	if req.Format == ext {
		return
	}
	req.Destination = strings.TrimSuffix(req.Destination, "."+req.Format) + "." + ext
	req.Format = ext
	req.FPS = 0
	if ext == "gif" {
		req.FPS = 15
	}
}

func (s *Page) saveDialog() {
	req := &s.output.req
	path, err := mygo.Dialog.Save(mygo.SaveDialogOptions{
		Parent: s.Window(), Title: s.T(locales.Export), DefaultPath: req.Destination,
		Filters: []mygo.FileFilter{{Name: strings.ToUpper(req.Format), Extensions: []string{req.Format}}},
	})
	if err != nil {
		s.Problem(err)
		return
	}
	if path != "" {
		req.Destination = path
	}
}

func (s *Page) export() {
	clip, req := s.edit.clip.Clone(), s.output.req
	if !strings.HasSuffix(strings.ToLower(req.Destination), "."+req.Format) {
		s.Clear()
		s.Flash(locales.In(s.Locale()).InvalidDestination(req.Format))
		return
	}
	s.output.progress = 0
	s.Job(func(ctx context.Context) (func(), error) {
		err := s.work.Media.Export(ctx, clip, req, func(step float64) {
			s.Post(ctx, func() { s.output.progress = step })
		})
		if err != nil {
			return nil, err
		}
		return func() { s.output.done = true }, nil
	})
}

func (s *Page) exportProgress(c *ui.Context) {
	ui.Spacer(c)
	view.Heading(c, s.T(locales.Exporting))
	view.Label(c, fmt.Sprintf("%.0f%%", s.output.progress*100), 36, view.White).FontWeight(650)
	ui.Box(c).FillWidth().Height(5).Radius(3).Background(view.Edge).Children(func() {
		ui.Box(c).WidthPercent(float32(s.output.progress * 100)).FillHeight().Radius(3).Background(view.Accent)
	})
	view.Action(c, s.T(locales.Cancel), nil, view.Normal, s.CancelJob).FillWidth()
	ui.Spacer(c)
}

func (s *Page) success(c *ui.Context) {
	ui.Spacer(c)
	view.DrawIcon(c, view.CheckIcon, 36, view.Mint)
	view.Heading(c, s.T(locales.ExportSuccess))
	view.Caption(c, s.output.req.Destination).Selectable()
	view.Action(c, s.T(locales.Reveal), view.FolderIcon, view.Primary, func() { reveal(s.output.req.Destination) }).
		FillWidth()
	view.Action(c, s.T(locales.Editor), view.BackIcon, view.Normal, func() { s.Back() }).FillWidth()
	ui.Spacer(c)
}
