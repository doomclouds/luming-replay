package library

import (
	"image"
	"strconv"
	"testing"

	"github.com/doomclouds/luming-replay/internal/domain"

	"github.com/egoist/mygo/ui"
)

func TestBoundedPosters(t *testing.T) {
	s := Page{posters: make(map[string]*ui.Bitmap)}
	bitmap := ui.NewBitmap(image.NewRGBA(image.Rect(0, 0, 4, 4)))
	for i := range 400 {
		c := domain.Clip{ID: strconv.Itoa(i)}
		s.clips = append(s.clips, c)
		s.posters[c.ID] = bitmap
	}
	s.limitPosters()
	if len(s.posters) != 3 || s.posters["0"] != bitmap || s.posters["3"] != nil {
		t.Fatal("offscreen thumbnails retained")
	}
	tall := domain.Clip{Width: 180, Height: 2160}
	if tall.PreviewWidth(360) != 30 {
		t.Fatal("expected thumbnail bounded in both dimensions")
	}
}
