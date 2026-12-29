package desktop

import (
	"github.com/doomclouds/luming-replay/internal/application"
	"github.com/doomclouds/luming-replay/internal/desktop/editor"
	"github.com/doomclouds/luming-replay/internal/desktop/library"
	"github.com/doomclouds/luming-replay/internal/desktop/recording"
	"github.com/doomclouds/luming-replay/internal/desktop/view"
	"github.com/doomclouds/luming-replay/internal/domain"
	"github.com/doomclouds/luming-replay/internal/locales"

	"github.com/egoist/mygo/ui"
)

type pageID int

const (
	homePage pageID = iota
	capturePage
	editPage
)

type Screen struct {
	*view.Host
	page      pageID
	work      *application.Workspace
	menu      bool
	library   *library.Page
	recording *recording.Page
	editor    *editor.Page
}

func New(work *application.Workspace) *Screen {
	s := &Screen{Host: view.NewHost(), work: work}
	s.library = library.New(s.Host, work, s.record, s.open)
	s.recording = recording.New(s.Host, work, s.open)
	s.editor = editor.New(s.Host, work, s.home)
	return s
}

func (s *Screen) Close() {
	s.recording.Leave()
	s.editor.Close()
	s.library.Leave()
	s.Host.Close()
}

func (s *Screen) record(kind string) {
	if s.Busy() || s.work.ReadOnly() || s.work.Capabilities.MissingTools {
		return
	}
	s.switchTo(capturePage)
	s.recording.Pick(kind)
}

func (s *Screen) open(clip domain.Clip) {
	s.switchTo(editPage)
	s.editor.Open(clip, s.recording.EncoderName())
}

func (s *Screen) home() {
	if !s.canLeave() {
		return
	}
	s.switchTo(homePage)
	s.library.Reset()
}

func (s *Screen) switchTo(dest pageID) {
	switch s.page {
	case editPage:
		s.library.Invalidate(s.editor.ID())
		s.editor.Close()
	case capturePage:
		s.recording.Leave()
	case homePage:
		s.library.Leave()
	}
	s.page = dest
	s.menu = false
	s.Clear()
	if s.Window() != nil {
		s.Window().Invalidate()
	}
}

func (s *Screen) back() {
	if s.Busy() || s.recording.Running() {
		return
	}
	if s.page == editPage && s.editor.Back() {
		return
	}
	s.home()
}

func (s *Screen) View(c *ui.Context) {
	if s.Locale() != c.Locale() {
		s.editor.LanguageChanged()
		s.SetLocale(c.Locale())
	}
	if c.Shortcut(0, ui.KeyEscape) {
		if s.menu {
			s.menu = false
		} else {
			s.back()
		}
	}
	ui.Column(c.Key("root")).Fill().Background(view.Ink).Children(func() {
		s.header(c)
		if s.menu {
			s.languages(c)
		}
		if s.work.ReadOnly() {
			s.Banner(c, s.T(locales.Broken))
		} else if s.work.Capabilities.MissingTools {
			s.Banner(c, s.T(locales.ToolsAtLaunch))
		}
		s.Feedback(c)
		ui.Column(c.Key(s.page)).Grow(1).Basis(0).MinHeight(0).FillWidth().Clip().Children(func() { s.content(c) })
	})
}

func (s *Screen) content(c *ui.Context) {
	switch s.page {
	case homePage:
		s.library.View(c)
	case capturePage:
		s.recording.View(c)
	case editPage:
		s.editor.View(c)
	}
}
