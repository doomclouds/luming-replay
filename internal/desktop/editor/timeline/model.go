package timeline

import (
	"time"

	"github.com/doomclouds/luming-replay/internal/domain"

	"github.com/egoist/mygo/ui"
)

type Model struct {
	Pin       domain.Mark
	PinMode   bool
	Clip      domain.Clip
	Position  time.Duration
	Presented time.Duration
	Frame     *ui.Bitmap
	Other     *ui.Bitmap
	Thumbs    []*ui.Bitmap
	Playing   bool
	Compare   bool
	Locale    string
	Toggle    func()
	Seek      func(time.Duration)
	Step      func(int)
	Trim      func(start, end time.Duration)
	Focus     func(x, y float64)
	AddMark   func()
}
