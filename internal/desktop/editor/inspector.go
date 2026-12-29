package editor

import (
	"crypto/rand"
	"fmt"
	"slices"
	"strings"

	"github.com/doomclouds/luming-replay/internal/desktop/editor/timeline"
	"github.com/doomclouds/luming-replay/internal/desktop/view"
	"github.com/doomclouds/luming-replay/internal/domain"
	"github.com/doomclouds/luming-replay/internal/locales"

	"github.com/egoist/mygo/ui"
)

func (s *Page) inspector(c *ui.Context) {
	e := &s.edit
	if e.choosing {
		s.compareList(c)
		return
	}
	if s.Busy() {
		view.Caption(c, s.T(locales.Loading))
		return
	}
	s.editTabs(c)
	if e.tab == locales.Marks {
		s.markers(c)
		return
	}
	if e.tab == locales.Handoff {
		s.handoff(c)
		return
	}
	s.effects(c)
}

func (s *Page) editTabs(c *ui.Context) {
	ui.Row(c).FillWidth().Gap(4).Height(37).Background(view.Ink).Radius(10).Padding(3).Shrink(0).Children(func() {
		for _, tab := range []locales.Key{locales.Edits, locales.Marks, locales.Handoff} {
			text := s.T(tab)
			if tab == locales.Handoff {
				text = "Codex"
			}
			b := view.Clickable(c.Key(tab), s.T(tab), func() { s.edit.tab = tab }).Grow(1).Basis(0).
				Height(31).Center().Selected(s.edit.tab == tab).Checked(s.edit.tab == tab)
			fg := view.Silver
			if s.edit.tab == tab {
				b.Background(view.InkHover)
				fg = view.White
			} else if b.Hovered() {
				b.Background(view.Surface)
			}
			b.Children(func() { view.Label(c, text, 13, fg).FontWeight(600) })
		}
	})
}

func (s *Page) effects(c *ui.Context) {
	e := &s.edit
	ui.Scroll(c.Key("effects")).FillWidth().Grow(1).MinHeight(0).Gap(14).Children(func() {
		view.Section(c, s.T(locales.Title))
		view.Field(c.Key(e.clip.ID), s.T(locales.Title), s.T(locales.Title), &e.clip.Title).FillWidth().Shrink(0)
		view.Section(c, s.T(locales.Background))
		s.backdrops(c)
		if e.clip.Style.Backdrop != domain.Original {
			s.paddingControl(c)
		}
		view.Toggle(c.Key("auto"), s.T(locales.AutoZoom), e.clip.Style.Zoom, func() {
			s.change(func(clip *domain.Clip) { clip.Style.Zoom = !clip.Style.Zoom })
		})
		if e.clip.Audio {
			view.Toggle(c.Key("mute"), s.T(locales.Mute), e.clip.Style.Muted, func() {
				s.change(func(clip *domain.Clip) { clip.Style.Muted = !clip.Style.Muted })
			})
		}
		view.Caption(c, s.T(locales.FocusInfo))
		ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(4).Children(func() {
			view.Section(c, s.T(locales.Selection))
			ui.Spacer(c)
			view.Label(c, s.selectionDuration(), 13, view.White)
			view.Tool(c, s.T(locales.ResetTrim), view.RepeatIcon, func() { s.trim(0, e.clip.Duration) })
		})
		s.sourceFile(c)
	})
}

func (s *Page) sourceFile(c *ui.Context) {
	e := &s.edit
	ui.Box(c).FillWidth().Height(1).Background(view.Edge)
	view.Label(c, fmt.Sprintf("%d × %d  ·  %.2f fps", e.clip.Width, e.clip.Height, e.clip.FPS), 13, view.Pale)
	view.Action(c, s.T(locales.Reveal), view.FolderIcon, view.Normal, func() { reveal(e.clip.Path) }).FillWidth()
	if e.confirm {
		view.Caption(c, s.T(locales.ForgetHint))
		ui.Row(c).Gap(6).Children(func() {
			view.Action(c, s.T(locales.Cancel), nil, view.Quiet, func() { e.confirm = false })
			view.Action(c, s.T(locales.ConfirmForget), nil, view.Normal, s.forget)
		})
	} else {
		view.Action(c, s.T(locales.Forget), view.TrashIcon, view.Quiet, func() { e.confirm = true }).FillWidth()
	}
}

func (s *Page) backdrops(c *ui.Context) {
	ui.Row(c).FillWidth().Height(52).Gap(8).Shrink(0).Children(func() {
		names := []locales.Key{locales.Original, locales.Dusk, locales.Lagoon, locales.Graphite}
		for i, bg := range []string{domain.Original, domain.Dusk, domain.Lagoon, domain.Graphite} {
			title := s.T(names[i])
			chosen := bg == s.edit.clip.Style.Backdrop
			b := view.Clickable(c.Key(bg), title, func() { s.setBackground(bg) }).Tooltip(title).
				Center().Grow(1).Basis(0).
				Height(50).Checked(chosen).Selected(chosen).Background(view.Ink).Border(1, view.Edge)
			if bg != domain.Original {
				b.LinearGradient(timeline.Backdrop(bg, ui.Rect{W: 54, H: 44}))
			}
			if b.Hovered() || chosen {
				b.Border(2, view.White)
			}
			if chosen {
				b.Children(func() { view.DrawIcon(c, view.TickIcon, 18, view.White) })
			}
		}
	})
}

func (s *Page) setBackground(bg string) {
	if s.edit.clip.Style.Backdrop == bg {
		return
	}
	s.change(func(c *domain.Clip) {
		c.Style.Backdrop = bg
		if bg == domain.Original {
			c.Style.Padding = 0
		} else if c.Style.Padding == 0 {
			c.Style.Padding = 7
		}
	})
}

func (s *Page) paddingControl(c *ui.Context) {
	choices := []int{3, 7, 10, 15}
	view.Segment(c.Key("padding"), []string{"3%", "7%", "10%", "15%"}, slices.Index(choices, s.edit.clip.Style.Padding),
		func(i int) { s.change(func(c *domain.Clip) { c.Style.Padding = choices[i] }) })
}

func (s *Page) focus(x, y float64) {
	if !s.canMark() {
		s.Message(locales.NoAccess)
		return
	}
	if s.edit.tab == locales.Marks && s.edit.other.ID == "" {
		s.setPin(x, y)
		return
	}
	m := domain.Mark{ID: rand.Text(), Kind: domain.Focus, X: x, Y: y, At: s.player.Snapshot().Presented}
	s.change(func(c *domain.Clip) { c.Marks = append(c.Marks[:len(c.Marks):len(c.Marks)], m); c.Style.Zoom = true })
}

func (s *Page) newMark() {
	if s.Busy() {
		return
	}
	if s.edit.other.ID != "" {
		s.compare(domain.Clip{})
	}
	s.player.Pause()
	s.edit.tab = locales.Marks
	if !s.edit.draftChanged() {
		s.edit.clearDraft()
	}
}

func (s *Page) markers(c *ui.Context) {
	e := &s.edit
	view.Section(c, s.T(locales.Playhead)+"   "+timeline.Timecode(s.player.Snapshot().Presented, e.clip.FPS))
	s.pinStatus(c)
	view.Field(c.Key("marker"), s.T(locales.NewMark), s.T(locales.MarkHint), &e.draft.Text).FillWidth().Shrink(0)
	ui.Row(c).FillWidth().Gap(6).Children(func() {
		if e.draft.ID != "" || e.draft.Pinned {
			view.Tool(c, s.T(locales.Cancel), view.CloseIcon, e.clearDraft)
		}
		view.Action(c, s.T(locales.SaveMark), view.AddIcon, view.Normal, s.saveNote).Grow(1).
			Disabled(strings.TrimSpace(e.draft.Text) == "" || !s.canMark())
	})
	ui.Scroll(c.Key("marks")).FillWidth().Grow(1).MinHeight(0).Gap(5).Children(func() {
		if len(e.clip.Marks) == 0 {
			view.Caption(c, s.T(locales.NoMarks))
		}
		for _, mark := range e.clip.Marks {
			s.markRow(c.Key(mark.ID), mark)
		}
	})
}

func (s *Page) markRow(c *ui.Context, m domain.Mark) {
	text := m.Text
	if text == "" {
		text = s.T(markLabel(m.Kind)) + " " + timeline.Timecode(m.At, s.edit.clip.FPS)
	}
	ui.Row(c).FillWidth().Height(52).Shrink(0).AlignItems(ui.Center).Gap(4).Children(func() {
		b := view.Clickable(c, locales.In(s.Locale()).EditNote(text), func() { s.editMark(m) }).Padding(7, 9).
			Tooltip(text).Grow(1).Basis(0).MinWidth(0).FillHeight().Column().Gap(2)
		if b.Hovered() || m.ID == s.edit.draft.ID {
			b.Background(view.InkHover)
		}
		b.Children(func() {
			view.Label(c, timeline.Timecode(m.At, s.edit.clip.FPS), 11, view.Accent)
			view.Label(c, text, 13, view.White).FillWidth()
		})
		if m.Text != "" {
			view.Tool(c, locales.In(s.Locale()).LinkNote(text), view.ArrowIcon, func() { s.linkMark(m) })
		}
		view.Tool(c, locales.In(s.Locale()).RemoveNote(text), view.TrashIcon, func() { s.deleteMark(m.ID) })
	})
}

func markLabel(kind string) locales.Key {
	switch kind {
	case domain.Focus:
		return locales.Focus
	case domain.Click:
		return locales.Click
	default:
		return locales.Mark
	}
}

func (s *Page) editMark(mark domain.Mark) {
	if s.edit.draftChanged() {
		s.Message(locales.Draft)
		return
	}
	s.seek(mark.At)
	s.edit.original, s.edit.draft = mark, mark
}

func (s *Page) saveNote() {
	text := strings.TrimSpace(s.edit.draft.Text)
	if !s.canMark() {
		s.Message(locales.NoAccess)
		return
	}
	if text == "" {
		s.Message(locales.InputRequired)
		return
	}
	s.commitEdit(s.noteClip(text), true)
}

func (s *Page) deleteMark(id string) {
	if s.edit.draftChanged() {
		s.Message(locales.Draft)
		return
	}
	clip := s.edit.clip.Clone()
	clip.Marks = slices.DeleteFunc(clip.Marks, func(m domain.Mark) bool { return m.ID == id })
	s.commitEdit(clip, true)
}
