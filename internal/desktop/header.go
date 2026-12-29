package desktop

import (
	"github.com/doomclouds/luming-replay/internal/desktop/view"
	"github.com/doomclouds/luming-replay/internal/locales"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

func (s *Screen) header(c *ui.Context) {
	bar := c.TitleBar()
	ui.Row(c.Key("titlebar")).FillWidth().Height(max(54, bar.Height)).AlignItems(ui.Center).
		Padding(0, bar.Right+12, 0, bar.Left+18).Gap(10).Shrink(0).DragWindow().
		Background(view.Ink).BorderWidth(0, 0, 1, 0).BorderColor(view.Surface).Children(func() {
		if s.showBack() {
			key := locales.Home
			if s.editor.Exporting() {
				key = locales.Back
			}
			view.Tool(c, s.T(key), view.BackIcon, s.back)
		}
		ui.Image(c, view.Logo).Size(25, 25).Shrink(0)
		view.Label(c, "Luming Replay", 16, view.White).FontWeight(680)
		if s.page == editPage && !s.editor.Exporting() {
			s.editor.Header(c)
		} else {
			ui.Spacer(c)
		}
		if s.page == homePage && !s.library.Importing() {
			s.importButton(c)
		}
		if !s.recording.Running() {
			view.Tool(c, s.T(locales.Language), view.GlobeIcon, func() { s.menu = !s.menu })
		}
	})
}

func (s *Screen) showBack() bool {
	return (s.page != homePage || !s.library.Home()) && !s.recording.Running()
}

func (s *Screen) importButton(c *ui.Context) {
	b := view.Action(c, s.T(locales.ImportVideo), view.ImportIcon, view.Normal, func() { s.library.Import() })
	b.Disabled(s.work.ReadOnly() || s.work.Capabilities.MissingTools || s.Busy())
}

func (s *Screen) languages(c *ui.Context) {
	ui.Row(c.Key("languages")).FillWidth().Height(50).Padding(0, 24).AlignItems(ui.Center).
		Gap(6).Justify(ui.End).Background(view.Sheet).Children(func() {
		view.Section(c, s.T(locales.Language))
		for i, tag := range append([]string{""}, locales.Languages()...) {
			name := s.T(locales.System)
			if tag != "" {
				name = locales.In(tag).Text(locales.LanguageName)
			}
			tone := view.Quiet
			if tag == s.Locale() {
				tone = view.Active
			}
			view.Action(c.Key(i), name, nil, tone, func() {
				mygo.App.SetLocale(tag)
				s.menu = false
				s.Clear()
			})
		}
	})
}
