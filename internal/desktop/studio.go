package desktop

import (
	"time"

	"github.com/doomclouds/luming-replay/internal/domain"
	"github.com/egoist/mygo/ui"
)

type studioModel struct {
	Clip     domain.Clip
	Position time.Duration
	Frame    *ui.Bitmap
	Other    *ui.Bitmap
	Thumbs   []*ui.Bitmap
	Playing  bool
	Compare  bool
	English  bool
	Toggle   func()
	Seek     func(time.Duration)
	Trim     func(start, end time.Duration)
	Focus    func(x, y float64)
	AddMark  func()
}
