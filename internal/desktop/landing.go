package desktop

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/doomclouds/luming-replay/internal/domain"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/ui"
)

type choice struct {
	kind                string
	title, desc, access phrase
	art                 *ui.SVG
	tint                string
}

var sources = []choice{
	{domain.Display, msgEntire, msgDisplayHint, msgRecordDisplay, displayArt, "3f2e37"},
	{domain.Window, msgWindow, msgWindowHint, msgRecordWindow, windowArt, "2c2c47"},
	{domain.Region, msgRegion, msgRegionHint, msgRecordRegion, regionArt, "1c3539"},
}

func (s *Screen) landing(c *ui.Context) {
	_, h := c.Size()
	parent := ui.Column(c).Fill().AlignItems(ui.Center).Padding(0, 34)
	if files := parent.DroppedFiles(); len(files) == 1 && !s.work.ReadOnly() {
		s.importPath = files[0]
		s.goTo(importPage)
		c.Invalidate()
	}
	if parent.FileDragOver() {
		parent.Background(surface).Border(2, accent)
	}
	parent.Children(func() {
		ui.Column(c).Fill().MaxWidth(924).Children(func() {
			ui.Spacer(c)
			ui.Row(c).FillWidth().AlignItems(ui.Center).Children(func() {
				label(c, s.t(msgRecordTitle), 29, white).FontWeight(680)
				ui.Spacer(c)
				drawIcon(c, lockIcon, 15, pale)
				label(c, s.t(msgPrivacy), 13, pale).MarginX(6)
			})
			ui.Row(c).Height(min(218, h*0.285)).FillWidth().MarginY(22).Gap(16).Children(func() {
				for _, source := range sources {
					if source.kind != domain.Window || s.work.Capabilities.Window {
						s.tile(c.Key(source.kind), source)
					}
				}
			})
			ui.Spacer(c)
			s.recent(c)
			ui.Spacer(c)
		})
	})
}

func (s *Screen) tile(c *ui.Context, src choice) {
	b := clickable(c, s.t(src.access), func() { s.pick(src.kind) }).Grow(1).Basis(0).FillHeight().MinWidth(0).
		Radius(17).Border(1, edge).Disabled(s.work.ReadOnly()).Column().Center().Gap(6)
	end := sheet
	if b.Hovered() || b.FocusVisible() {
		b.Border(1.5, accent)
		end = surface
	}
	b.Gradient(ui.Hex(src.tint), end, 170)
	b.Children(func() {
		ui.Image(c, src.art).Width(155).Height(94).Fit(ui.Contain).Shrink(1)
		label(c, s.t(src.title), 18, white).FontWeight(620)
		label(c, s.t(src.desc), 13, silver)
	})
}

func (s *Screen) recent(c *ui.Context) {
	ui.Row(c).AlignItems(ui.Center).FillWidth().Height(34).Gap(10).Children(func() {
		heading(c, s.t(msgRecent))
		ui.Spacer(c)
		if len(s.clips) > 0 {
			action(c, s.t(msgViewAll), arrowIcon, quiet, func() { s.goTo(libraryPage) })
		}
	})
	_, h := c.Size()
	height := min(float32(194), h*0.26)
	ui.Column(c).FillWidth().Height(height).MarginY(14).Children(func() {
		if len(s.clips) == 0 {
			s.empty(c)
			return
		}
		s.startPosters()
		count := min(3, len(s.clips))
		ui.Row(c).Fill().Gap(16).Children(func() {
			for _, clip := range s.clips[:count] {
				s.card(c.Key(clip.ID), clip)
			}
			for j := count; j < 3; j++ {
				ui.Box(c).Grow(1).Basis(0)
			}
		})
	})
}

func (s *Screen) empty(c *ui.Context) {
	ui.Column(c).Fill().Radius(15).Background(sheet).Border(1, surface).Center().Gap(7).Children(func() {
		drawIcon(c, filmIcon, 27, pale)
		label(c, s.t(msgEmpty), 15, white).FontWeight(600)
		caption(c, s.t(msgEmptyHint))
	})
}

func (s *Screen) card(c *ui.Context, clip domain.Clip) {
	b := clickable(c, s.t(msgOpen)+" "+clip.Title, func() { s.open(clip) }).
		Grow(1).MinWidth(0).Basis(0).FillHeight().Column().Gap(6).Tooltip(clip.Title)
	b.Children(func() {
		box := ui.Box(c).Grow(1).Basis(0).FillWidth().MinHeight(0).Background(sheet).Radius(11).Center().Clip()
		if b.Hovered() {
			box.Border(1, accent)
		}
		box.Children(func() {
			if image := s.posters[clip.ID]; image != nil {
				ui.Image(c, image).Fill().Fit(ui.Cover).Radius(10)
			} else {
				drawIcon(c, filmIcon, 28, silver)
			}
			label(c, shortTime(clip.Duration), 12, white).Absolute().Right(8).Bottom(7).
				Background(ink.Alpha(.85)).Radius(5).Padding(2, 6)
		})
		label(c, clip.Title, 14, white).FontWeight(600).FillWidth()
		label(c, s.description(clip), 12, pale).FillWidth()
	})
}

func shortTime(d time.Duration) string {
	seconds := int(d / time.Second)
	if seconds >= 3600 {
		return fmt.Sprintf("%d:%02d:%02d", seconds/3600, seconds/60%60, seconds%60)
	}
	return fmt.Sprintf("%02d:%02d", seconds/60, seconds%60)
}

func (s *Screen) description(clip domain.Clip) string {
	date := i18n.FormatDate(s.locale, clip.Created.Local(), i18n.DateOptions{Skeleton: "MMMdHm"})
	return fmt.Sprintf("%s   ·   %d × %d", date, clip.Width, clip.Height)
}

func (s *Screen) limitPosters() {
	keep := make(map[string]*ui.Bitmap, 3)
	for _, clip := range s.clips[:min(3, len(s.clips))] {
		if poster := s.posters[clip.ID]; poster != nil {
			keep[clip.ID] = poster
		}
	}
	s.posters = keep
}

func (s *Screen) startPosters() {
	if s.stopPosters != nil || s.window == nil {
		return
	}
	s.limitPosters()
	ctx, cancel := context.WithCancel(s.ctx)
	s.stopPosters = cancel
	pending := make([]domain.Clip, 0, 3)
	for _, clip := range s.clips[:min(len(s.clips), 3)] {
		if s.posters[clip.ID] == nil {
			pending = append(pending, clip)
		}
	}
	s.run(func() {
		for _, clip := range pending {
			if ctx.Err() != nil {
				return
			}
			snap, stop := context.WithTimeout(ctx, 5*time.Second)
			out, _, err := s.work.Media.SelectionFrame(snap, clip, clip.In, previewWidth(clip, 360))
			stop()
			if err == nil {
				s.post(ctx, func() { s.posters[clip.ID] = ui.NewBitmap(out) })
			}
		}
	})
}

func (s *Screen) library(c *ui.Context) {
	ui.Column(c).Fill().Padding(30, 40).Gap(18).Children(func() {
		ui.Row(c).FillWidth().AlignItems(ui.Center).Children(func() {
			heading(c, s.t(msgLibrary))
			ui.Spacer(c)
			field(c.Key("search"), s.t(msgSearchClips), s.t(msgSearchClips), &s.search).Width(260)
		})
		ui.Scroll(c).Grow(1).Basis(0).FillWidth().Gap(7).Children(func() {
			found := false
			for _, clip := range s.clips {
				if strings.Contains(strings.ToLower(clip.Title), strings.ToLower(s.search)) {
					s.libraryRow(c.Key(clip.ID), clip)
					found = true
				}
			}
			if !found {
				caption(c, s.t(msgNoResults))
			}
		})
	})
}

func (s *Screen) libraryRow(c *ui.Context, clip domain.Clip) {
	b := clickable(c, s.t(msgOpen)+" "+clip.Title, func() { s.open(clip) }).FillWidth().
		Height(70).Shrink(0).Padding(0, 18).Background(sheet)
	if b.Hovered() {
		b.Background(surface)
	}
	b.Children(func() {
		ui.Row(c).Fill().AlignItems(ui.Center).Gap(16).Children(func() {
			drawIcon(c, filmIcon, 22, pale)
			ui.Column(c).Grow(1).MinWidth(0).Gap(5).Children(func() {
				label(c, clip.Title, 15, white)
				label(c, s.description(clip), 12, pale)
			})
			label(c, shortTime(clip.Duration), 13, silver)
			drawIcon(c, arrowIcon, 17, silver)
		})
	})
}

func (s *Screen) browse() {
	paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{Parent: s.window, Title: s.t(msgImportVideo),
		Filters: []mygo.FileFilter{{Name: "Video", Extensions: []string{"mp4", "mov", "mkv", "webm"}}}})
	if err != nil {
		s.problem(err)
		return
	}
	if len(paths) > 0 {
		s.importPath = paths[0]
	}
}

func (s *Screen) importView(c *ui.Context) {
	ui.Column(c).Fill().Center().Padding(32).Children(func() {
		ui.Column(c).FillWidth().MaxWidth(630).Background(sheet).Padding(30).Radius(18).Gap(16).Children(func() {
			heading(c, s.t(msgImportVideo))
			caption(c, s.t(msgDropHint))
			ui.Row(c).FillWidth().Gap(9).AlignItems(ui.Center).Children(func() {
				field(c, s.t(msgVideoPath), s.t(msgVideoPath), &s.importPath).AutoFocus().Grow(1).Disabled(s.busy)
				action(c, s.t(msgChooseFile), folderIcon, normal, s.browse).Disabled(s.busy)
			})
			ui.Row(c).FillWidth().Justify(ui.End).Gap(10).Children(func() {
				action(c, s.t(msgCancel), nil, quiet, s.back).Disabled(s.busy)
				name := msgImport
				if s.busy {
					name = msgLoading
				}
				action(c, s.t(name), arrowIcon, primary, s.importFile).Disabled(s.busy)
			})
		})
	})
	if c.Shortcut(0, ui.KeyEnter) {
		s.importFile()
	}
}

func (s *Screen) importFile() {
	path := strings.TrimSpace(s.importPath)
	if path == "" {
		s.message(msgPathRequired)
		return
	}
	s.job(func(ctx context.Context) (func(), error) {
		clip, err := s.work.Import(ctx, path)
		if err != nil {
			return nil, err
		}
		return func() { s.importPath = ""; s.open(clip) }, nil
	})
}
