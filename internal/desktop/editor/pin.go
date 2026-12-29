package editor

import (
	"crypto/rand"
	"fmt"
	"strings"
	"time"

	"github.com/doomclouds/luming-replay/internal/desktop/editor/timeline"
	"github.com/doomclouds/luming-replay/internal/desktop/view"
	"github.com/doomclouds/luming-replay/internal/domain"
	"github.com/doomclouds/luming-replay/internal/locales"

	"github.com/egoist/mygo/ui"
)

func (e *editState) draftChanged() bool { return e.draft != e.original }
func (e *editState) clearDraft()        { e.draft = domain.Mark{}; e.original = domain.Mark{} }
func (e *editState) canPin() bool       { return e.draft.ID == "" || e.draft.Kind == domain.Note }

func (s *Page) setPin(x, y float64) {
	if !s.canMark() {
		return
	}
	if !s.edit.canPin() {
		s.Message(locales.PinNew)
		return
	}
	m := &s.edit.draft
	m.At = s.player.Snapshot().Presented
	m.X, m.Y, m.Pinned = x, y, true
}

func (e *editState) unpin() {
	e.draft.Pinned = false
	e.draft.X, e.draft.Y = 0, 0
	e.draft.At = e.original.At
}

func (s *Page) noteClip(text string) domain.Clip {
	clip := s.edit.clip.Clone()
	m := s.edit.draft
	m.Text = text
	if m.ID == "" {
		m.ID = rand.Text()
		m.Kind = domain.Note
		if !m.Pinned {
			m.At = s.player.Snapshot().Presented
		}
		clip.Marks = append(clip.Marks, m)
		return clip
	}
	for i, mark := range clip.Marks {
		if mark.ID == m.ID {
			clip.Marks[i] = m
			break
		}
	}
	return clip
}
func (s *Page) pinStatus(c *ui.Context) {
	e := &s.edit
	if !e.canPin() {
		return
	}
	if !e.draft.Pinned {
		view.Caption(c, s.T(locales.PinHint))
		return
	}
	ui.Row(c).AlignItems(ui.Center).FillWidth().Gap(6).Children(func() {
		text := timeline.Timecode(e.draft.At, e.clip.FPS) + "   ·   " + coordinates(e.draft)
		view.Action(c, text, view.FlagIcon, view.Normal, func() { s.seek(e.draft.At) }).Grow(1)
		view.Tool(c, s.T(locales.Unpin), view.CloseIcon, e.unpin)
	})
}

func coordinates(p domain.Mark) string {
	return fmt.Sprintf("%.0f%%, %.0f%%", 100*p.X, 100*p.Y)
}

func (s *Page) linkMark(m domain.Mark) {
	e := &s.edit
	if e.draftChanged() {
		s.Message(locales.Draft)
		return
	}
	if strings.TrimSpace(e.question) != "" {
		s.Message(locales.QuestionBusy)
		return
	}
	if m.At < e.clip.In || m.At >= e.clip.Out {
		s.Message(locales.Outside)
		return
	}
	s.seek(m.At)
	e.attached = m
	e.question = m.Text
	if m.Pinned {
		e.question = locales.In(s.Locale()).PinPrompt(m.Text, coordinates(m))
	}
	e.tab = locales.Handoff
}

func (s *Page) visiblePin() domain.Mark {
	e := &s.edit
	if s.player.Snapshot().Waiting || s.player.Snapshot().Playing || e.tab != locales.Marks || e.other.ID != "" {
		return domain.Mark{}
	}
	return e.pinAt(s.player.Snapshot().Presented)
}

func (e *editState) pinAt(at time.Duration) domain.Mark {
	if e.draft.Pinned && at == e.draft.At {
		return e.draft
	}
	for i := len(e.clip.Marks) - 1; i >= 0; i-- {
		m := e.clip.Marks[i]
		if m.Pinned && m.ID != e.draft.ID && m.At == at {
			return m
		}
	}
	return domain.Mark{}
}
