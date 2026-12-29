package desktop

import (
	"crypto/rand"
	"fmt"
	"slices"
	"strings"

	"github.com/doomclouds/luming-replay/internal/domain"
	"github.com/egoist/mygo/ui"
)

func (s *Screen) inspector(c *ui.Context) {
	e := &s.edit
	if e.choosing {
		s.compareList(c)
		return
	}
	if s.busy {
		caption(c, s.t(msgLoading))
		return
	}
	s.editTabs(c)
	if e.tab == msgMarks {
		s.markers(c)
		return
	}
	if e.tab == msgHandoff {
		s.handoff(c)
		return
	}
	s.effects(c)
}

func (s *Screen) editTabs(c *ui.Context) {
	ui.Row(c).FillWidth().Gap(4).Height(37).Background(ink).Radius(10).Padding(3).Shrink(0).Children(func() {
		for _, tab := range []phrase{msgEdits, msgMarks, msgHandoff} {
			text := s.t(tab)
			if tab == msgHandoff {
				text = "Codex"
			}
			b := clickable(c.Key(tab), s.t(tab), func() { s.edit.tab = tab }).Grow(1).Basis(0).
				Height(31).Center().Selected(s.edit.tab == tab).Checked(s.edit.tab == tab)
			fg := silver
			if s.edit.tab == tab {
				b.Background(inkHover)
				fg = white
			} else if b.Hovered() {
				b.Background(surface)
			}
			b.Children(func() { label(c, text, 13, fg).FontWeight(600) })
		}
	})
}

func (s *Screen) effects(c *ui.Context) {
	e := &s.edit
	ui.Scroll(c.Key("effects")).FillWidth().Grow(1).MinHeight(0).Gap(14).Children(func() {
		section(c, s.t(msgTitle))
		field(c.Key(e.clip.ID), s.t(msgTitle), s.t(msgTitle), &e.clip.Title).FillWidth().Shrink(0)
		section(c, s.t(msgBackground))
		s.backdrops(c)
		if e.clip.Style.Backdrop != domain.Original {
			s.paddingControl(c)
		}
		toggle(c.Key("auto"), s.t(msgAutoZoom), e.clip.Style.Zoom, func() {
			s.change(func(clip *domain.Clip) { clip.Style.Zoom = !clip.Style.Zoom })
		})
		if e.clip.Audio {
			toggle(c.Key("mute"), s.t(msgMute), e.clip.Style.Muted, func() {
				s.change(func(clip *domain.Clip) { clip.Style.Muted = !clip.Style.Muted })
			})
		}
		caption(c, s.t(msgFocusInfo))
		ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(4).Children(func() {
			section(c, s.t(msgSelection))
			ui.Spacer(c)
			label(c, s.flags(), 13, white)
			tool(c, s.t(msgResetTrim), repeatIcon, func() { s.trim(0, e.clip.Duration) })
		})
		s.sourceFile(c)
	})
}

func (s *Screen) sourceFile(c *ui.Context) {
	e := &s.edit
	ui.Box(c).FillWidth().Height(1).Background(edge)
	label(c, fmt.Sprintf("%d × %d  ·  %.2f fps", e.clip.Width, e.clip.Height, e.clip.FPS), 13, pale)
	action(c, s.t(msgReveal), folderIcon, normal, func() { reveal(e.clip.Path) }).FillWidth()
	if e.confirm {
		caption(c, s.t(msgForgetHint))
		ui.Row(c).Gap(6).Children(func() {
			action(c, s.t(msgCancel), nil, quiet, func() { e.confirm = false })
			action(c, s.t(msgConfirmForget), nil, normal, s.forget)
		})
	} else {
		action(c, s.t(msgForget), trashIcon, quiet, func() { e.confirm = true }).FillWidth()
	}
}

func (s *Screen) backdrops(c *ui.Context) {
	ui.Row(c).FillWidth().Height(52).Gap(8).Shrink(0).Children(func() {
		names := []phrase{msgOriginal, msgDusk, msgLagoon, msgGraphite}
		for i, bg := range []string{domain.Original, domain.Dusk, domain.Lagoon, domain.Graphite} {
			title := s.t(names[i])
			chosen := bg == s.edit.clip.Style.Backdrop
			b := clickable(c.Key(bg), title, func() { s.setBackground(bg) }).Tooltip(title).Center().Grow(1).Basis(0).
				Height(50).Checked(chosen).Selected(chosen).Background(ink).Border(1, edge)
			if bg != domain.Original {
				b.LinearGradient(studioBackdrop(bg, ui.Rect{W: 54, H: 44}))
			}
			if b.Hovered() || chosen {
				b.Border(2, white)
			}
			if chosen {
				b.Children(func() { drawIcon(c, tickIcon, 18, white) })
			}
		}
	})
}

func (s *Screen) setBackground(bg string) {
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

func (s *Screen) paddingControl(c *ui.Context) {
	choices := []int{3, 7, 10, 15}
	segment(c.Key("padding"), []string{"3%", "7%", "10%", "15%"}, slices.Index(choices, s.edit.clip.Style.Padding),
		func(i int) { s.change(func(c *domain.Clip) { c.Style.Padding = choices[i] }) })
}

func (e *editState) clearDraft() { e.markID = ""; e.note = ""; e.original = "" }

func (s *Screen) focus(x, y float64) {
	m := domain.Mark{ID: rand.Text(), Kind: domain.Focus, X: x, Y: y, At: s.preview.pos}
	s.change(func(c *domain.Clip) { c.Marks = append(c.Marks, m); c.Style.Zoom = true })
}

func (s *Screen) newMark() {
	s.pause()
	s.edit.tab = msgMarks
	if s.edit.note == s.edit.original {
		s.edit.clearDraft()
	}
}

func (s *Screen) markers(c *ui.Context) {
	e := &s.edit
	section(c, s.t(msgPlayhead)+"   "+studioTimecode(s.preview.pos, e.clip.FPS))
	field(c.Key("mark-field"), s.t(msgNewMark), s.t(msgMarkHint), &e.note).FillWidth().Shrink(0)
	ui.Row(c).FillWidth().Gap(6).Children(func() {
		if e.markID != "" {
			tool(c, s.t(msgCancel), closeIcon, e.clearDraft)
		}
		action(c, s.t(msgSaveMark), addIcon, normal, s.saveNote).Grow(1).Disabled(strings.TrimSpace(e.note) == "")
	})
	ui.Scroll(c.Key("marks")).FillWidth().Grow(1).MinHeight(0).Gap(5).Children(func() {
		if len(e.clip.Marks) == 0 {
			caption(c, s.t(msgNoMarks))
		}
		for _, mark := range e.clip.Marks {
			s.markRow(c.Key(mark.ID), mark)
		}
	})
}

func (s *Screen) markRow(c *ui.Context, m domain.Mark) {
	text := m.Text
	if text == "" {
		text = s.t(markLabel(m.Kind)) + " " + studioTimecode(m.At, s.edit.clip.FPS)
	}
	ui.Row(c).FillWidth().Height(52).Shrink(0).AlignItems(ui.Center).Gap(4).Children(func() {
		b := clickable(c, s.t(msgEdit)+" "+text, func() { s.editMark(m) }).Padding(7, 9).
			Tooltip(text).Grow(1).Basis(0).MinWidth(0).FillHeight().Column().Gap(2)
		if b.Hovered() || m.ID == s.edit.markID {
			b.Background(inkHover)
		}
		b.Children(func() {
			label(c, studioTimecode(m.At, s.edit.clip.FPS), 11, accent)
			label(c, text, 13, white).FillWidth()
		})
		tool(c, s.t(msgRemove)+" "+text, trashIcon, func() { s.deleteMark(m.ID) })
	})
}

func markLabel(kind string) phrase {
	switch kind {
	case domain.Focus:
		return msgFocus
	case domain.Click:
		return msgClick
	default:
		return msgMark
	}
}

func (s *Screen) editMark(mark domain.Mark) {
	if s.edit.note != s.edit.original {
		s.message(msgDraft)
		return
	}
	s.seek(mark.At)
	s.edit.markID, s.edit.note, s.edit.original = mark.ID, mark.Text, mark.Text
}

func (s *Screen) saveNote() {
	clip := s.edit.clip.Clone()
	text := strings.TrimSpace(s.edit.note)
	if text == "" {
		s.message(msgInputRequired)
		return
	}
	if s.edit.markID == "" {
		clip.Marks = append(clip.Marks, domain.Mark{ID: rand.Text(), At: s.preview.pos, Kind: domain.Note, Text: text})
	} else {
		for i, m := range clip.Marks {
			if m.ID == s.edit.markID {
				clip.Marks[i].Text = text
			}
		}
	}
	s.commitEdit(clip, true)
}

func (s *Screen) deleteMark(id string) {
	if s.edit.note != s.edit.original {
		s.message(msgDraft)
		return
	}
	clip := s.edit.clip.Clone()
	clip.Marks = slices.DeleteFunc(clip.Marks, func(m domain.Mark) bool { return m.ID == id })
	s.commitEdit(clip, true)
}
