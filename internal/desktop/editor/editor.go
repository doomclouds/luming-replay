package editor

import (
	"context"
	"slices"
	"strings"
	"time"

	"github.com/doomclouds/luming-replay/internal/desktop/view"
	"github.com/doomclouds/luming-replay/internal/domain"
	"github.com/doomclouds/luming-replay/internal/locales"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

type editState struct {
	attached           domain.Mark
	draft, original    domain.Mark
	clip, saved, other domain.Clip
	undo, redo         []domain.Clip
	choosing, confirm  bool
	tab                locales.Key
	question           string
	feedback           domain.Package
	lastTrim           time.Time
}

func (s *Page) Unsaved() bool {
	e := &s.edit
	return e.draftChanged() || s.changed()
}

func (s *Page) changed() bool {
	a, b := s.edit.clip, s.edit.saved
	return a.Title != b.Title || a.In != b.In || a.Out != b.Out || a.Style != b.Style || !slices.Equal(a.Marks, b.Marks)
}

func (s *Page) change(update func(c *domain.Clip)) {
	if s.Busy() {
		return
	}
	s.player.Pause()
	e := &s.edit
	next := e.clip
	update(&next)
	if err := next.Validate(); err != nil {
		s.Problem(err)
		return
	}
	now := time.Now()
	trim := next.In != e.clip.In || next.Out != e.clip.Out
	if !trim || now.Sub(e.lastTrim) > 400*time.Millisecond {
		e.undo = history(e.undo, e.clip)
	}
	e.lastTrim = time.Time{}
	if trim {
		e.lastTrim = now
	}
	e.redo = nil
	e.clip = next
	s.player.SetClip(next)
	e.feedback = domain.Package{}
	s.Clear()
}

func history(items []domain.Clip, clip domain.Clip) []domain.Clip {
	const maximum = 48
	if len(items) == maximum {
		items = slices.Delete(items, 0, 1)
	}
	return append(items, clip)
}

func (s *Page) historyStep(forward bool) {
	e := &s.edit
	if s.Busy() || e.draftChanged() {
		return
	}
	src, dst := &e.undo, &e.redo
	if forward {
		src, dst = dst, src
	}
	if len(*src) == 0 {
		return
	}
	*dst = history(*dst, e.clip)
	i := len(*src) - 1
	e.clip = (*src)[i]
	s.player.SetClip(e.clip)
	*src = slices.Delete(*src, i, i+1)
	e.lastTrim = time.Time{}
	e.feedback = domain.Package{}
	e.clearDraft()
	s.seek(s.player.Snapshot().Position)
}

func (s *Page) trim(start, end time.Duration) {
	s.change(func(clip *domain.Clip) { clip.In = start; clip.Out = end })
	s.seek(max(start, min(end-1, s.player.Snapshot().Position)))
}

func (s *Page) save() {
	if s.edit.draftChanged() {
		s.saveNote()
		return
	}
	s.commitEdit(s.edit.clip, false)
}

func (s *Page) commitEdit(clip domain.Clip, marker bool) {
	if s.Busy() {
		return
	}
	s.player.Pause()
	clip.Title = strings.TrimSpace(clip.Title)
	s.Job(func(context.Context) (func(), error) {
		err := s.work.Edit(clip)
		if err != nil {
			return nil, err
		}
		return func() {
			e := &s.edit
			if marker {
				e.undo = history(e.undo, e.clip)
				e.redo = nil
				e.clearDraft()
			}
			e.clip = clip
			s.player.SetClip(clip)
			e.saved = clip
			e.lastTrim = time.Time{}
			e.feedback = domain.Package{}

			s.Message(locales.ChangesSaved)
		}, nil
	})
}

func (s *Page) Header(c *ui.Context) {
	e := &s.edit
	name := e.clip.Title
	if s.Unsaved() {
		name += "  •"
	}
	view.Label(c, name, 13, view.Silver).Grow(1).Basis(0).Tooltip(e.clip.Title)
	enabled := !e.draftChanged() && !s.Busy()
	view.Tool(c, s.T(locales.Undo), view.UndoIcon, func() { s.historyStep(false) }).
		Disabled(len(e.undo) == 0 || !enabled)
	view.Tool(c, s.T(locales.Redo), view.RedoIcon, func() { s.historyStep(true) }).
		Disabled(len(e.redo) == 0 || !enabled)
	text := locales.Compare
	if e.other.ID != "" || e.choosing {
		text = locales.EndCompare
	}
	view.Tool(c, s.T(text), view.CompareIcon, s.selectOther).Disabled(s.Busy())
	view.Action(c, s.T(locales.Save), nil, view.Normal, s.save).Disabled(!s.Unsaved() || s.Busy())
	view.Action(c, s.T(locales.Export), view.ExportIcon, view.Primary, s.startExport).Disabled(s.Busy())
}

func (s *Page) editor(c *ui.Context) {
	if c.Shortcut(ui.Cmd, ui.KeyS) && s.Unsaved() {
		s.save()
	}
	if c.Shortcut(ui.Cmd, ui.KeyZ) {
		s.historyStep(false)
	}
	if c.Shortcut(ui.Cmd|ui.Shift, ui.KeyZ) {
		s.historyStep(true)
	}
	width, _ := c.Size()
	ui.Row(c).Fill().Children(func() {
		ui.Column(c).FillHeight().Grow(1).Basis(0).MinWidth(0).Children(func() {
			if s.player.Snapshot().StripErr != nil {
				s.stripWarning(c)
			}
			if s.edit.other.ID != "" {
				s.compareBar(c)
			}
			ui.Box(c).Grow(1).Basis(0).FillWidth().MinHeight(0).Children(func() { s.viewer(c) })
		})
		if s.edit.other.ID == "" {
			ui.Column(c).Width(min(326, max(275, width*.29))).FillHeight().Shrink(0).Background(view.Sheet).
				Padding(15).Gap(14).Children(func() { s.inspector(c) })
		}
	})
}

func (s *Page) selectOther() {
	if s.Busy() {
		return
	}
	e := &s.edit
	if e.choosing || e.other.ID != "" {
		s.compare(domain.Clip{})
		return
	}
	s.player.Pause()
	s.clips = s.work.All()
	e.choosing = true
}

func (s *Page) compareBar(c *ui.Context) {
	ui.Row(c).FillWidth().Height(45).AlignItems(ui.Center).PaddingX(18).Gap(16).Children(func() {
		view.Label(c, "A    "+s.edit.clip.Title, 13, view.Accent).Grow(1).Basis(0)
		view.Label(c, "B    "+s.edit.other.Title, 13, view.Mint).Grow(1).Basis(0)
		view.Action(c, s.T(locales.EndCompare), view.CloseIcon, view.Normal, s.selectOther).Disabled(s.Busy())
	})
}

func (s *Page) compareList(c *ui.Context) {
	view.Heading(c, s.T(locales.PickCompare))
	view.Caption(c, s.T(locales.CompareInfo))
	if len(s.clips) < 2 {
		view.Caption(c, s.T(locales.OnlyOne))
	}
	ui.Scroll(c).FillWidth().Grow(1).MinHeight(0).Gap(8).Children(func() {
		for _, clip := range s.clips {
			if clip.ID == s.edit.clip.ID {
				continue
			}
			b := view.Clickable(c.Key(clip.ID), clip.Title, func() { s.compare(clip) }).
				Disabled(s.Busy()).Background(view.Surface).
				FillWidth().Height(42).Shrink(0).Center().PaddingX(10)
			if b.Hovered() {
				b.Background(view.InkHover)
			}
			b.Children(func() { view.Label(c, clip.Title, 13, view.White).FillWidth() })
		}
	})
	view.Action(c, s.T(locales.Cancel), nil, view.Quiet, s.selectOther).Disabled(s.Busy())
}

func (s *Page) forget() {
	id := s.edit.clip.ID
	s.Job(func(context.Context) (func(), error) {
		if err := s.work.Forget(id); err != nil {
			return nil, err
		}
		return func() {
			s.edit = editState{}
			s.done()
		}, nil
	})
}

func reveal(path string) { mygo.Shell.ShowItemInFolder(path) }
