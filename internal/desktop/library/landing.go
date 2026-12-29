package library

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/doomclouds/luming-replay/internal/desktop/view"
	"github.com/doomclouds/luming-replay/internal/domain"
	"github.com/doomclouds/luming-replay/internal/locales"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/ui"
)

type choice struct {
	kind                string
	title, desc, access locales.Key
	art                 *ui.SVG
	tint                string
}

var sources = []choice{
	{domain.Display, locales.Entire, locales.DisplayHint, locales.RecordDisplay, displayArt, "3f2e37"},
	{domain.Window, locales.Window, locales.WindowHint, locales.RecordWindow, windowArt, "2c2c47"},
	{domain.Region, locales.Region, locales.RegionHint, locales.RecordRegion, regionArt, "1c3539"},
}

func (s *Page) landing(c *ui.Context) {
	_, h := c.Size()
	parent := ui.Column(c).Fill().AlignItems(ui.Center).Padding(0, 34)
	if files := parent.DroppedFiles(); len(files) == 1 && !s.work.ReadOnly() && !s.work.Capabilities.MissingTools {
		s.importPath = files[0]
		s.Import()
		c.Invalidate()
	}
	if parent.FileDragOver() {
		parent.Background(view.Surface).Border(2, view.Accent)
	}
	parent.Children(func() {
		ui.Column(c).Fill().MaxWidth(924).Children(func() {
			ui.Spacer(c)
			ui.Row(c).FillWidth().AlignItems(ui.Center).Children(func() {
				view.Label(c, s.T(locales.RecordTitle), 29, view.White).FontWeight(680)
				ui.Spacer(c)
				view.DrawIcon(c, view.LockIcon, 15, view.Pale)
				view.Label(c, s.T(locales.Privacy), 13, view.Pale).MarginX(6)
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

func (s *Page) tile(c *ui.Context, src choice) {
	b := view.Clickable(c, s.T(src.access), func() { s.record(src.kind) }).Grow(1).Basis(0).FillHeight().MinWidth(0).
		Radius(17).Border(1, view.Edge).Disabled(s.work.ReadOnly() || s.work.Capabilities.MissingTools).
		Column().Center().Gap(6)
	end := view.Sheet
	if b.Hovered() || b.FocusVisible() {
		b.Border(1.5, view.Accent)
		end = view.Surface
	}
	b.Gradient(ui.Hex(src.tint), end, 170)
	b.Children(func() {
		ui.Image(c, src.art).Width(155).Height(94).Fit(ui.Contain).Shrink(1)
		view.Label(c, s.T(src.title), 18, view.White).FontWeight(620)
		view.Label(c, s.T(src.desc), 13, view.Silver)
	})
}

func (s *Page) recent(c *ui.Context) {
	ui.Row(c).AlignItems(ui.Center).FillWidth().Height(34).Gap(10).Children(func() {
		view.Heading(c, s.T(locales.Recent))
		ui.Spacer(c)
		if len(s.clips) > 0 {
			view.Action(c, s.T(locales.ViewAll), view.ArrowIcon, view.Quiet, func() { s.showList() })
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

func (s *Page) empty(c *ui.Context) {
	ui.Column(c).Fill().Radius(15).Background(view.Sheet).Border(1, view.Surface).Center().Gap(7).Children(func() {
		view.DrawIcon(c, view.FilmIcon, 27, view.Pale)
		view.Label(c, s.T(locales.Empty), 15, view.White).FontWeight(600)
		view.Caption(c, s.T(locales.EmptyHint))
	})
}

func (s *Page) card(c *ui.Context, clip domain.Clip) {
	b := view.Clickable(c, locales.In(s.Locale()).OpenClip(clip.Title), func() { s.open(clip) }).
		Grow(1).MinWidth(0).Basis(0).FillHeight().Column().Gap(6).Tooltip(clip.Title)
	b.Children(func() {
		box := ui.Box(c).Grow(1).Basis(0).FillWidth().MinHeight(0).Background(view.Sheet).Radius(11).Center().Clip()
		if b.Hovered() {
			box.Border(1, view.Accent)
		}
		box.Children(func() {
			if image := s.posters[clip.ID]; image != nil {
				ui.Image(c, image).Fill().Fit(ui.Cover).Radius(10)
			} else {
				view.DrawIcon(c, view.FilmIcon, 28, view.Silver)
			}
			view.Label(c, view.ShortTime(clip.Duration), 12, view.White).Absolute().Right(8).Bottom(7).
				Background(view.Ink.Alpha(.85)).Radius(5).Padding(2, 6)
		})
		view.Label(c, clip.Title, 14, view.White).FontWeight(600).FillWidth()
		view.Label(c, s.description(clip), 12, view.Pale).FillWidth()
	})
}

func (s *Page) description(clip domain.Clip) string {
	date := i18n.FormatDate(s.Locale(), clip.Created.Local(), i18n.DateOptions{Skeleton: "MMMdHm"})
	return fmt.Sprintf("%s   ·   %d × %d", date, clip.Width, clip.Height)
}

func (s *Page) limitPosters() {
	keep := make(map[string]*ui.Bitmap, 3)
	for _, clip := range s.clips[:min(3, len(s.clips))] {
		if poster := s.posters[clip.ID]; poster != nil {
			keep[clip.ID] = poster
		}
	}
	s.posters = keep
}

func (s *Page) startPosters() {
	if s.stopPosters != nil || s.Window() == nil {
		return
	}
	s.limitPosters()
	ctx, cancel := context.WithCancel(s.Context())
	s.stopPosters = cancel
	pending := make([]domain.Clip, 0, 3)
	for _, clip := range s.clips[:min(len(s.clips), 3)] {
		if s.posters[clip.ID] == nil {
			pending = append(pending, clip)
		}
	}
	s.Run(func() {
		for _, clip := range pending {
			if ctx.Err() != nil {
				return
			}
			snap, stop := context.WithTimeout(ctx, 5*time.Second)
			out, _, err := s.work.Media.SelectionFrame(snap, clip, clip.In, clip.PreviewWidth(360))
			stop()
			if err == nil {
				s.Post(ctx, func() { s.posters[clip.ID] = ui.NewBitmap(out) })
			}
		}
	})
}

func (s *Page) library(c *ui.Context) {
	ui.Column(c).Fill().Padding(30, 40).Gap(18).Children(func() {
		ui.Row(c).FillWidth().AlignItems(ui.Center).Children(func() {
			view.Heading(c, s.T(locales.Library))
			ui.Spacer(c)
			view.Field(c.Key("search"), s.T(locales.SearchClips), s.T(locales.SearchClips), &s.search).Width(260)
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
				view.Caption(c, s.T(locales.NoResults))
			}
		})
	})
}

func (s *Page) libraryRow(c *ui.Context, clip domain.Clip) {
	b := view.Clickable(c, locales.In(s.Locale()).OpenClip(clip.Title), func() { s.open(clip) }).FillWidth().
		Height(70).Shrink(0).Padding(0, 18).Background(view.Sheet)
	if b.Hovered() {
		b.Background(view.Surface)
	}
	b.Children(func() {
		ui.Row(c).Fill().AlignItems(ui.Center).Gap(16).Children(func() {
			view.DrawIcon(c, view.FilmIcon, 22, view.Pale)
			ui.Column(c).Grow(1).MinWidth(0).Gap(5).Children(func() {
				view.Label(c, clip.Title, 15, view.White)
				view.Label(c, s.description(clip), 12, view.Pale)
			})
			view.Label(c, view.ShortTime(clip.Duration), 13, view.Silver)
			view.DrawIcon(c, view.ArrowIcon, 17, view.Silver)
		})
	})
}

func (s *Page) browse() {
	paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{Parent: s.Window(), Title: s.T(locales.ImportVideo),
		Filters: []mygo.FileFilter{{Name: "Video", Extensions: []string{"mp4", "mov", "mkv", "webm"}}}})
	if err != nil {
		s.Problem(err)
		return
	}
	if len(paths) > 0 {
		s.importPath = paths[0]
	}
}

func (s *Page) importView(c *ui.Context) {
	ui.Column(c).Fill().Center().Padding(32).Children(func() {
		ui.Column(c).FillWidth().MaxWidth(630).Background(view.Sheet).Padding(30).Radius(18).Gap(16).Children(func() {
			view.Heading(c, s.T(locales.ImportVideo))
			view.Caption(c, s.T(locales.DropHint))
			ui.Row(c).FillWidth().Gap(9).AlignItems(ui.Center).Children(func() {
				view.Field(c, s.T(locales.VideoPath), s.T(locales.VideoPath), &s.importPath).
					AutoFocus().Grow(1).Disabled(s.Busy())
				view.Action(c, s.T(locales.ChooseFile), view.FolderIcon, view.Normal, s.browse).Disabled(s.Busy())
			})
			ui.Row(c).FillWidth().Justify(ui.End).Gap(10).Children(func() {
				view.Action(c, s.T(locales.Cancel), nil, view.Quiet, s.Reset).Disabled(s.Busy())
				name := locales.Import
				if s.Busy() {
					name = locales.Loading
				}
				view.Action(c, s.T(name), view.ArrowIcon, view.Primary, s.importFile).Disabled(s.Busy())
			})
		})
	})
	if c.Shortcut(0, ui.KeyEnter) {
		s.importFile()
	}
}

func (s *Page) importFile() {
	path := strings.TrimSpace(s.importPath)
	if path == "" {
		s.Message(locales.PathRequired)
		return
	}
	s.Job(func(ctx context.Context) (func(), error) {
		clip, err := s.work.Import(ctx, path)
		if err != nil {
			return nil, err
		}
		return func() { s.importPath = ""; s.open(clip) }, nil
	})
}
