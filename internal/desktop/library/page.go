package library

import (
	"context"

	"github.com/doomclouds/luming-replay/internal/application"
	"github.com/doomclouds/luming-replay/internal/desktop/view"
	"github.com/doomclouds/luming-replay/internal/domain"

	"github.com/egoist/mygo/ui"
)

type Page struct {
	*view.Host
	work               *application.Workspace
	record             func(string)
	open               func(domain.Clip)
	clips              []domain.Clip
	posters            map[string]*ui.Bitmap
	stopPosters        context.CancelFunc
	search, importPath string
	list, importing    bool
}

func New(host *view.Host, w *application.Workspace, record func(string), open func(domain.Clip)) *Page {
	return &Page{Host: host, work: w, record: record, open: open, clips: w.All(), posters: make(map[string]*ui.Bitmap)}
}

func (s *Page) Leave() {
	if s.stopPosters != nil {
		s.stopPosters()
		s.stopPosters = nil
	}
	s.search = ""
	s.Clear()
}

func (s *Page) Import() {
	s.Leave()
	s.importing = true
	s.list = false
}

func (s *Page) showList() {
	s.Leave()
	s.list = true
	s.importing = false
}

func (s *Page) Reset() {
	s.Leave()
	s.importing = false
	s.list = false
	s.clips = s.work.All()
	s.limitPosters()
}

func (s *Page) Invalidate(id string) { delete(s.posters, id) }
func (s *Page) Home() bool           { return !s.list && !s.importing }
func (s *Page) Importing() bool      { return s.importing }

func (s *Page) View(c *ui.Context) {
	switch {
	case s.importing:
		s.importView(c.Key("import"))
	case s.list:
		s.library(c.Key("list"))
	default:
		s.landing(c.Key("home"))
	}
}
