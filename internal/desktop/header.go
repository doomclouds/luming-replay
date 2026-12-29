package desktop

import (
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

func (s *Screen) header(c *ui.Context) {
	bar := c.TitleBar()
	ui.Row(c.Key("titlebar")).FillWidth().Height(max(54, bar.Height)).AlignItems(ui.Center).
		Padding(0, bar.Right+12, 0, bar.Left+18).Gap(10).Shrink(0).DragWindow().
		Background(ink).BorderWidth(0, 0, 1, 0).BorderColor(surface).Children(func() {
		if s.page != homePage && s.page != recordPage {
			key := msgHome
			if s.page == exportPage {
				key = msgBack
			}
			tool(c, s.t(key), backIcon, s.back)
		}
		ui.Image(c, logo).Size(25, 25).Shrink(0)
		label(c, "Luming Replay", 16, white).FontWeight(680)
		if s.page == editPage {
			s.editorHeader(c)
			return
		}
		ui.Spacer(c)
		if s.page == homePage || s.page == libraryPage {
			s.importButton(c)
		}
		if s.page != recordPage {
			tool(c, s.t(msgLanguage), globeIcon, func() { s.menu = !s.menu })
		}
	})
}

func (s *Screen) importButton(c *ui.Context) {
	b := action(c, s.t(msgImportVideo), importIcon, normal, func() { s.goTo(importPage) })
	b.Disabled(s.work.ReadOnly() || s.busy)
}

func (s *Screen) languages(c *ui.Context) {
	ui.Row(c.Key("languages")).FillWidth().Height(50).Padding(0, 24).AlignItems(ui.Center).
		Gap(6).Justify(ui.End).Background(sheet).Children(func() {
		section(c, s.t(msgLanguage))
		for i, tag := range []string{"", "zh-Hans", "en"} {
			name := []string{s.t(msgSystem), "简体中文", "English"}[i]
			tone := quiet
			if tag == s.locale {
				tone = active
			}
			action(c.Key(i), name, nil, tone, func() {
				mygo.App.SetLocale(tag)
				s.menu = false
				s.clear()
			})
		}
	})
}
