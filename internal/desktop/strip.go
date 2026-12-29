package desktop

import "github.com/egoist/mygo/ui"

func (s *Screen) stripWarning(c *ui.Context) {
	ui.Row(c).FillWidth().Height(40).Shrink(0).PaddingX(12).AlignItems(ui.Center).Children(func() {
		label(c, s.t(msgThumbs), 13, silver).Tooltip(s.preview.stripErr.Error())
		ui.Spacer(c)
		action(c, s.t(msgRetry), repeatIcon, quiet, func() {
			s.preview.stopThumbs()
			s.preview.stripErr = nil
			s.filmstrip()
		})
	})
}
