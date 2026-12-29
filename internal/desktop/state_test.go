package desktop

import (
	"context"
	"image"
	"strconv"
	"testing"
	"time"

	"github.com/doomclouds/luming-replay/internal/domain"
	"github.com/egoist/mygo/ui"
)

func TestStopRemainsAvailable(t *testing.T) {
	s := Screen{page: recordPage, picker: captureState{commands: make(chan domain.Command, 4)}}
	for range 30 {
		s.command(domain.Flag)
	}
	s.command(domain.Stop)
	s.command(domain.Stop)
	if !s.picker.stopping {
		t.Fatal("cannot stop a busy recording")
	}
	close(s.picker.commands)
	commands := 0
	for cmd := range s.picker.commands {
		if cmd == domain.Stop {
			commands++
		}
	}
	if commands != 1 {
		t.Fatal("expected exactly one stop")
	}
}

func TestSeekInvalidatesBundle(t *testing.T) {
	s := Screen{page: editPage}
	s.edit.feedback = domain.Package{Dir: "old"}
	s.edit.clip.Duration = 4 * time.Second
	s.seek(time.Second)
	if s.edit.feedback.Dir != "" || s.preview.pos != time.Second {
		t.Fatal("stale handoff after seeking")
	}
	s.busy = true
	s.seek(3 * time.Second)
	if s.preview.pos != time.Second {
		t.Fatal("moved playhead during export")
	}
}

func TestStillFrameOwnership(t *testing.T) {
	s := Screen{}
	ctx, cancel := context.WithCancel(t.Context())
	s.preview.stopStill = cancel
	s.preview.waiting = true
	s.pause()
	if ctx.Err() != nil || !s.preview.waiting {
		t.Fatal("pause interrupted a pending seek")
	}
	s.releasePlayer()
	if ctx.Err() == nil || s.preview.waiting {
		t.Fatal("did not release pending seek")
	}
}

func TestBoundedPosters(t *testing.T) {
	s := Screen{posters: make(map[string]*ui.Bitmap)}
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
	if previewWidth(tall, 360) != 30 {
		t.Fatal("expected thumbnail bounded in both dimensions")
	}
}
