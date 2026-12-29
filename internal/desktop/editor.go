package desktop

import (
	"context"
	"slices"
	"strings"
	"time"

	"github.com/doomclouds/luming-replay/internal/domain"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

type editState struct {
	clip, saved, other               domain.Clip
	undo, redo                       []domain.Clip
	choosing, confirm                bool
	tab                              phrase
	markID, note, original, question string
	feedback                         domain.Package
	lastTrim                         time.Time
}

func (s *Screen) open(clip domain.Clip) {
	s.releasePlayer()
	s.clips = s.work.All()
	s.edit = editState{clip: clip.Clone(), saved: clip.Clone(), tab: msgEdits}
	s.goTo(editPage)
	s.seek(clip.In)
	s.filmstrip()
}

func (s *Screen) unsaved() bool {
	e := &s.edit
	return e.note != e.original || s.changed()
}

func (s *Screen) changed() bool {
	a, b := s.edit.clip, s.edit.saved
	return a.Title != b.Title || a.In != b.In || a.Out != b.Out || a.Style != b.Style || !slices.Equal(a.Marks, b.Marks)
}

func (s *Screen) change(update func(c *domain.Clip)) {
	if s.busy {
		return
	}
	s.pause()
	e := &s.edit
	next := e.clip.Clone()
	update(&next)
	if err := next.Validate(); err != nil {
		s.problem(err)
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
	e.feedback = domain.Package{}
	s.clear()
}

func history(items []domain.Clip, clip domain.Clip) []domain.Clip {
	const maximum = 48
	if len(items) == maximum {
		items = slices.Delete(items, 0, 1)
	}
	return append(items, clip.Clone())
}

func (s *Screen) historyStep(forward bool) {
	e := &s.edit
	if s.busy || e.note != e.original {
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
	*src = slices.Delete(*src, i, i+1)
	e.lastTrim = time.Time{}
	e.feedback = domain.Package{}
	e.clearDraft()
	s.seek(s.preview.pos)
}

func (s *Screen) trim(start, end time.Duration) {
	s.change(func(clip *domain.Clip) { clip.In = start; clip.Out = end })
	s.seek(max(start, min(end-1, s.preview.pos)))
}

func (s *Screen) save() {
	if s.edit.note != s.edit.original {
		s.saveNote()
		return
	}
	s.commitEdit(s.edit.clip.Clone(), false)
}

func (s *Screen) commitEdit(clip domain.Clip, marker bool) {
	if s.busy {
		return
	}
	s.pause()
	clip.Title = strings.TrimSpace(clip.Title)
	s.job(func(context.Context) (func(), error) {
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
			delete(s.posters, clip.ID)
			e.saved = clip.Clone()
			e.lastTrim = time.Time{}
			e.feedback = domain.Package{}
			s.clips = s.work.All()
			s.message(msgChangesSaved)
		}, nil
	})
}

func (s *Screen) editorHeader(c *ui.Context) {
	e := &s.edit
	name := e.clip.Title
	if s.unsaved() {
		name += "  •"
	}
	label(c, name, 13, silver).Grow(1).Basis(0).Tooltip(e.clip.Title)
	enabled := e.note == e.original && !s.busy
	tool(c, s.t(msgUndo), undoIcon, func() { s.historyStep(false) }).Disabled(len(e.undo) == 0 || !enabled)
	tool(c, s.t(msgRedo), redoIcon, func() { s.historyStep(true) }).Disabled(len(e.redo) == 0 || !enabled)
	text := msgCompare
	if e.other.ID != "" || e.choosing {
		text = msgEndCompare
	}
	tool(c, s.t(text), compareIcon, s.selectOther).Disabled(s.busy)
	action(c, s.t(msgSave), nil, normal, s.save).Disabled(!s.unsaved() || s.busy)
	action(c, s.t(msgExport), exportIcon, primary, s.startExport).Disabled(s.busy)
}

func (s *Screen) editor(c *ui.Context) {
	if c.Shortcut(ui.Cmd, ui.KeyS) && s.unsaved() {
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
			if s.preview.stripErr != nil {
				s.stripWarning(c)
			}
			if s.edit.other.ID != "" {
				s.compareBar(c)
			}
			ui.Box(c).Grow(1).Basis(0).FillWidth().MinHeight(0).Children(func() { s.viewer(c) })
		})
		if s.edit.other.ID == "" {
			ui.Column(c).Width(min(326, max(275, width*.29))).FillHeight().Shrink(0).Background(sheet).
				Padding(15).Gap(14).Children(func() { s.inspector(c) })
		}
	})
}

func (s *Screen) selectOther() {
	e := &s.edit
	if e.choosing || e.other.ID != "" {
		s.compare(domain.Clip{})
		return
	}
	s.pause()
	e.choosing = true
}

func (s *Screen) compareBar(c *ui.Context) {
	ui.Row(c).FillWidth().Height(45).AlignItems(ui.Center).PaddingX(18).Gap(16).Children(func() {
		label(c, "A    "+s.edit.clip.Title, 13, accent).Grow(1).Basis(0)
		label(c, "B    "+s.edit.other.Title, 13, mint).Grow(1).Basis(0)
		action(c, s.t(msgEndCompare), closeIcon, normal, s.selectOther)
	})
}

func (s *Screen) compareList(c *ui.Context) {
	heading(c, s.t(msgPickCompare))
	caption(c, s.t(msgCompareInfo))
	if len(s.clips) < 2 {
		caption(c, s.t(msgOnlyOne))
	}
	ui.Scroll(c).FillWidth().Grow(1).MinHeight(0).Gap(8).Children(func() {
		for _, clip := range s.clips {
			if clip.ID == s.edit.clip.ID {
				continue
			}
			b := clickable(c.Key(clip.ID), clip.Title, func() { s.compare(clip) }).Background(surface).
				FillWidth().Height(42).Shrink(0).Center().PaddingX(10)
			if b.Hovered() {
				b.Background(inkHover)
			}
			b.Children(func() { label(c, clip.Title, 13, white).FillWidth() })
		}
	})
	action(c, s.t(msgCancel), nil, quiet, s.selectOther)
}

func (s *Screen) forget() {
	id := s.edit.clip.ID
	s.job(func(context.Context) (func(), error) {
		if err := s.work.Forget(id); err != nil {
			return nil, err
		}
		return func() {
			delete(s.posters, id)
			s.edit = editState{}
			s.home()
		}, nil
	})
}

func reveal(path string) { mygo.Shell.ShowItemInFolder(path) }
