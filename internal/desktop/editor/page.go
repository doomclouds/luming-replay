package editor

import (
	"time"

	"github.com/doomclouds/luming-replay/internal/application"
	"github.com/doomclouds/luming-replay/internal/desktop/editor/playback"
	"github.com/doomclouds/luming-replay/internal/desktop/editor/timeline"
	"github.com/doomclouds/luming-replay/internal/desktop/view"
	"github.com/doomclouds/luming-replay/internal/domain"
	"github.com/doomclouds/luming-replay/internal/locales"

	"github.com/egoist/mygo/ui"
)

type Page struct {
	*view.Host
	work      *application.Workspace
	player    *playback.Player
	done      func()
	edit      editState
	exporting bool
	output    exportState
	encoder   string
	clips     []domain.Clip
}

func New(h *view.Host, w *application.Workspace, done func()) *Page {
	return &Page{Host: h, work: w, player: playback.New(h, w.Media), done: done}
}

func (s *Page) Open(clip domain.Clip, encoder string) {
	s.edit = editState{clip: clip, saved: clip, tab: locales.Edits}
	s.encoder = encoder
	s.exporting = false
	s.player.Open(clip)
}

func (s *Page) Close() {
	s.player.Close()
	s.edit = editState{}
	s.clips = nil
	s.output = exportState{}
	s.exporting = false
}

func (s *Page) LanguageChanged() { s.edit.feedback = domain.Package{} }
func (s *Page) ID() string       { return s.edit.clip.ID }
func (s *Page) Exporting() bool  { return s.exporting }

func (s *Page) Back() bool {
	if s.Busy() {
		return true
	}
	if s.exporting {
		s.exporting = false
		s.Clear()
		return true
	}
	if s.edit.choosing || s.edit.other.ID != "" {
		s.compare(domain.Clip{})
		return true
	}
	return false
}

func (s *Page) View(c *ui.Context) {
	if s.exporting {
		s.exportView(c.Key("export"))
		return
	}
	s.editor(c.Key("editor"))
}

func (s *Page) seek(at time.Duration) {
	if s.Busy() {
		return
	}
	s.edit.feedback = domain.Package{}
	s.player.Seek(at)
}

func (s *Page) compare(other domain.Clip) {
	if s.Busy() {
		return
	}
	s.edit.choosing = false
	s.edit.other = other
	s.edit.feedback = domain.Package{}
	s.player.Compare(other)
	s.clips = nil
}

func (s *Page) selectionDuration() string {
	return view.ShortTime(s.edit.clip.Out - s.edit.clip.In)
}

func (s *Page) canMark() bool {
	snap := s.player.Snapshot()
	return !snap.Playing && !snap.Waiting && !s.Busy() && (snap.Frame != nil || s.Window() == nil)
}

func (s *Page) viewer(c *ui.Context) {
	e := &s.edit
	snap := s.player.Snapshot()
	pin := s.visiblePin()
	v := timeline.Model{
		Clip: e.clip, Position: snap.Position, Presented: snap.Presented,
		Frame: snap.Frame, Other: snap.Other, Thumbs: snap.Thumbs,
		Playing: snap.Playing, Compare: e.other.ID != "", Locale: s.Locale(),
		Pin:     pin,
		PinMode: e.tab == locales.Marks && e.other.ID == "",
		Toggle:  func() { e.feedback = domain.Package{}; s.player.Toggle() },
		Step:    func(n int) { e.feedback = domain.Package{}; s.player.Step(n) },
		Seek:    s.seek, Trim: s.trim, Focus: s.focus, AddMark: s.newMark,
	}
	timeline.View(c, v)
}
