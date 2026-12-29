package recording

import (
	"github.com/doomclouds/luming-replay/internal/application"
	"github.com/doomclouds/luming-replay/internal/desktop/view"
	"github.com/doomclouds/luming-replay/internal/domain"

	"github.com/egoist/mygo/ui"
)

type Page struct {
	*view.Host
	work   *application.Workspace
	open   func(domain.Clip)
	picker captureState
	search string
}

func New(host *view.Host, w *application.Workspace, open func(domain.Clip)) *Page {
	cfg := domain.Capture{FPS: 30, Encoder: domain.Software, Cursor: true, Clicks: w.Capabilities.Clicks}
	return &Page{Host: host, work: w, open: open, picker: captureState{cfg: cfg}}
}

func (s *Page) Running() bool       { return s.picker.commands != nil }
func (s *Page) EncoderName() string { return s.picker.cfg.Encoder }

func (s *Page) Leave() {
	s.unregister()
	cfg := s.picker.cfg
	cfg.Source = domain.Source{}
	cfg.Audio = ""
	s.picker = captureState{cfg: cfg}
	s.search = ""
}

func (s *Page) View(c *ui.Context) {
	if s.Running() {
		s.recording(c.Key("capture"))
		return
	}
	s.sources(c.Key("setup"))
}
