package desktop

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/doomclouds/luming-replay/internal/domain"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

type exportState struct {
	req      domain.Render
	progress float64
	done     bool
}

func (s *Screen) startExport() {
	if s.busy {
		return
	}
	s.pause()
	s.output = exportState{req: domain.Render{
		Destination: s.work.Files.ExportPath("mp4"), Format: "mp4", Quality: 18, Encoder: s.picker.cfg.Encoder,
	}}
	s.goTo(exportPage)
}

func (s *Screen) exportView(c *ui.Context) {
	ui.Column(c).Fill().Padding(22).AlignItems(ui.Center).Justify(ui.Center).Children(func() {
		ui.Row(c).FillWidth().MaxWidth(1020).HeightPercent(90).AlignItems(ui.Center).Gap(24).Children(func() {
			s.exportPreview(c)
			ui.Column(c).Width(360).FillHeight().Radius(16).Padding(20).Background(sheet).Gap(12).Children(func() {
				switch {
				case s.output.done:
					s.success(c)
				case s.busy:
					s.exportProgress(c)
				default:
					s.exportOptions(c)
				}
			})
		})
	})
}

func (s *Screen) exportPreview(c *ui.Context) {
	ui.Column(c).Grow(1).Basis(0).MinWidth(0).FillHeight().Justify(ui.Center).Gap(12).Children(func() {
		label(c, s.edit.clip.Title, 19, white).FillWidth().FontWeight(620)
		ui.Box(c).FillWidth().HeightPercent(60).Draw(func(p *ui.Painter, r ui.Rect) {
			if s.preview.frame == nil {
				return
			}
			v := studioModel{Frame: s.preview.frame, Clip: s.edit.clip, Position: s.preview.pos}
			studioLayout(r, v, false).paint(p, v.Frame, v.Clip.Style.Backdrop)
		})
		caption(c, s.t(msgSelection)+"   "+s.flags()+"    ·    "+strings.ToUpper(s.output.req.Format))
	})
}

func (s *Screen) exportOptions(c *ui.Context) {
	req := &s.output.req
	heading(c, s.t(msgExportTitle))
	ui.Scroll(c.Key("output")).FillWidth().Grow(1).MinHeight(0).Basis(0).Gap(12).Children(func() {
		section(c, s.t(msgFormat))
		segment(c.Key("format"), []string{"MP4", "GIF"}, boolIndex(req.Format == "gif"), s.format)
		section(c, s.t(msgResolution))
		sizes := []int{0, 720, 1080}
		segment(c.Key("height"), []string{s.t(msgFullSize), "720p", "1080p"}, slices.Index(sizes, req.Height),
			func(i int) { req.Height = sizes[i] })
		if req.Format == "mp4" {
			section(c, s.t(msgVideoQuality))
			segment(c.Key("quality"), []string{s.t(msgHigh), s.t(msgSmall)}, boolIndex(req.Quality > 20),
				func(i int) { req.Quality = []int{18, 25}[i] })
			s.encoder(c, &req.Encoder)
		}
		section(c, s.t(msgPath))
		ui.Row(c).FillWidth().Gap(6).AlignItems(ui.Center).Children(func() {
			field(c, s.t(msgPath), s.t(msgPath), &req.Destination).Tooltip(req.Destination).Grow(1).Basis(0)
			tool(c, s.t(msgChooseFile), folderIcon, s.saveDialog)
		})
		caption(c, s.t(msgExportHint))
	})
	action(c, s.t(msgStartExport), exportIcon, primary, s.export).FillWidth().Height(42)
}

func (s *Screen) format(i int) {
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

func (s *Screen) saveDialog() {
	req := &s.output.req
	path, err := mygo.Dialog.Save(mygo.SaveDialogOptions{
		Parent: s.window, Title: s.t(msgExport), DefaultPath: req.Destination,
		Filters: []mygo.FileFilter{{Name: strings.ToUpper(req.Format), Extensions: []string{req.Format}}},
	})
	if err != nil {
		s.problem(err)
		return
	}
	if path != "" {
		req.Destination = path
	}
}

func (s *Screen) export() {
	clip, req := s.edit.clip.Clone(), s.output.req
	if !strings.HasSuffix(strings.ToLower(req.Destination), "."+req.Format) {
		s.message(msgPathRequired)
		return
	}
	s.output.progress = 0
	s.job(func(ctx context.Context) (func(), error) {
		err := s.work.Media.Export(ctx, clip, req, func(step float64) {
			s.post(ctx, func() { s.output.progress = step })
		})
		if err != nil {
			return nil, err
		}
		return func() { s.output.done = true }, nil
	})
}

func (s *Screen) exportProgress(c *ui.Context) {
	ui.Spacer(c)
	heading(c, s.t(msgExporting))
	label(c, fmt.Sprintf("%.0f%%", s.output.progress*100), 36, white).FontWeight(650)
	ui.Box(c).FillWidth().Height(5).Radius(3).Background(edge).Children(func() {
		ui.Box(c).WidthPercent(float32(s.output.progress * 100)).FillHeight().Radius(3).Background(accent)
	})
	action(c, s.t(msgCancel), nil, normal, s.cancelJob).FillWidth()
	ui.Spacer(c)
}

func (s *Screen) success(c *ui.Context) {
	ui.Spacer(c)
	drawIcon(c, checkIcon, 36, mint)
	heading(c, s.t(msgExportSuccess))
	caption(c, s.output.req.Destination).Selectable()
	action(c, s.t(msgReveal), folderIcon, primary, func() { reveal(s.output.req.Destination) }).FillWidth()
	action(c, s.t(msgEditor), backIcon, normal, s.back).FillWidth()
	ui.Spacer(c)
}
