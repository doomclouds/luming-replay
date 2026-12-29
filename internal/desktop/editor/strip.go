package editor

import (
	"github.com/doomclouds/luming-replay/internal/desktop/view"
	"github.com/doomclouds/luming-replay/internal/locales"

	"github.com/egoist/mygo/ui"
)

func (s *Page) stripWarning(c *ui.Context) {
	ui.Row(c).FillWidth().Height(40).Shrink(0).PaddingX(12).AlignItems(ui.Center).Children(func() {
		view.Label(c, s.T(locales.Thumbs), 13, view.Silver).Tooltip(s.player.Snapshot().StripErr.Error())
		ui.Spacer(c)
		view.Action(c, s.T(locales.Retry), view.RepeatIcon, view.Quiet, func() {
			s.player.RetryThumbnails()
		})
	})
}
