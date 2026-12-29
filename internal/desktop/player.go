package desktop

import (
	"context"
	"errors"
	"image"
	"time"

	"github.com/doomclouds/luming-replay/internal/domain"
	"github.com/egoist/mygo/ui"
)

type previewState struct {
	frame, other     *ui.Bitmap
	front, alternate *image.RGBA
	thumbs           []*ui.Bitmap
	pos              time.Duration
	playing          bool
	stop             context.CancelFunc
	stopThumbs       context.CancelFunc
	stopStill        context.CancelFunc
	waiting          bool
}

func (s *Screen) releasePlayer() {
	s.pause()
	s.cancelStill()
	if s.preview.stopThumbs != nil {
		s.preview.stopThumbs()
	}
	s.preview = previewState{}
}

func (s *Screen) pause() {
	if s.preview.stop != nil {
		s.preview.stop()
		s.preview.stop = nil
	}
	s.preview.playing = false
}

func (s *Screen) cancelStill() {
	if s.preview.stopStill != nil {
		s.preview.stopStill()
		s.preview.stopStill = nil
	}
	s.preview.waiting = false
}

func (s *Screen) seek(at time.Duration) {
	if s.busy {
		return
	}
	s.pause()
	s.cancelStill()
	s.edit.feedback = domain.Package{}
	clip := s.edit.clip
	at = min(max(0, at), clip.Duration)
	s.preview.pos = at
	if s.window == nil {
		return
	}
	ctx, cancel := context.WithCancel(s.ctx)
	s.preview.stopStill = cancel
	s.preview.waiting = true
	s.still(ctx, clip, at, false)
	if other := s.edit.other; other.ID != "" {
		s.still(ctx, other, s.secondPosition(), true)
	}
}

func (s *Screen) secondPosition() time.Duration {
	other := s.edit.other
	return max(other.In, min(other.Out-1, other.In+s.preview.pos-s.edit.clip.In))
}

func (s *Screen) still(ctx context.Context, clip domain.Clip, at time.Duration, second bool) {
	s.run(func() {
		select {
		case <-ctx.Done():
			return
		case <-time.After(30 * time.Millisecond):
		}
		if !s.takeSlot(ctx) {
			return
		}
		defer s.freeSlot()
		snap, cancel := context.WithTimeout(ctx, 12*time.Second)
		defer cancel()
		frame, err := s.work.Media.Frame(snap, clip, at, previewWidth(clip, 1280))
		s.post(ctx, func() { s.applyStill(frame, at, second, err) })
	})
}

func (s *Screen) applyStill(frame *image.RGBA, at time.Duration, second bool, err error) {
	if !second {
		s.preview.waiting = false
	}
	if err != nil {
		if second {
			s.preview.other = nil
			s.preview.alternate = nil
		} else {
			s.preview.frame = nil
			s.preview.front = nil
		}
		s.problem(err)
		if !errors.Is(err, domain.ErrSourceChanged) {
			s.notice = s.t(msgPreviewFail)
		}
		return
	}
	s.bitmap(frame, at, second)
}
func (s *Screen) takeSlot(ctx context.Context) bool {
	select {
	case s.decoders <- struct{}{}:
		return true
	case <-ctx.Done():
		return false
	}
}

func (s *Screen) freeSlot() { <-s.decoders }

func previewWidth(clip domain.Clip, pixels int) int {
	return max(2, min(pixels, clip.Width, pixels*clip.Width/clip.Height))
}

func (s *Screen) bitmap(frame *image.RGBA, at time.Duration, second bool) *image.RGBA {
	ptr := &s.preview.frame
	pixels := &s.preview.front
	if second {
		ptr = &s.preview.other
		pixels = &s.preview.alternate
	} else {
		s.preview.pos = at
	}
	if *ptr == nil {
		*ptr = ui.NewBitmap(frame)
	} else {
		(*ptr).Update(frame)
	}
	retired := *pixels
	*pixels = frame
	return retired
}

func (s *Screen) filmstrip() {
	if s.window == nil {
		return
	}
	clip := s.edit.clip
	ctx, cancel := context.WithCancel(s.ctx)
	s.preview.stopThumbs = cancel
	count := min(12, max(1, int(clip.Duration/clip.MinSpan())))
	s.preview.thumbs = make([]*ui.Bitmap, count)
	s.run(func() {
		for i := range count {
			if ctx.Err() != nil {
				return
			}
			snap, stop := context.WithTimeout(ctx, 6*time.Second)
			at := time.Duration(2*i+1) * clip.Duration / time.Duration(2*count)
			thumb, err := s.work.Media.Frame(snap, clip, at, previewWidth(clip, 160))
			stop()
			if err != nil {
				return
			}
			s.post(ctx, func() { s.preview.thumbs[i] = ui.NewBitmap(thumb) })
		}
	})
}

func (s *Screen) togglePlay() {
	if s.preview.playing {
		s.pause()
		return
	}
	if s.window == nil || s.busy {
		return
	}
	s.pause()
	s.cancelStill()
	s.edit.feedback = domain.Package{}
	clip, other := s.edit.clip, s.edit.other
	if s.preview.pos < clip.In || s.preview.pos >= clip.Out {
		s.preview.pos = clip.In
	}
	start := s.preview.pos
	ctx, cancel := context.WithCancel(s.ctx)
	s.preview.stop = cancel
	s.preview.playing = true
	if other.ID != "" {
		if s.secondPosition() >= other.Out-other.MinSpan() {
			s.still(ctx, other, other.Out-1, true)
		} else {
			s.playStream(ctx, other, s.secondPosition(), true)
		}
	}
	s.playStream(ctx, clip, start, false)
}

func (s *Screen) playStream(ctx context.Context, clip domain.Clip, start time.Duration, second bool) {
	s.run(func() {
		if !s.takeSlot(ctx) {
			return
		}
		defer s.freeSlot()
		err := s.work.Media.Play(ctx, clip, start, previewWidth(clip, 1120), s.presenter(ctx, clip, start, second))
		s.post(ctx, func() {
			if err != nil {
				s.pause()
				s.problem(err)
				return
			}
			if !second {
				s.pause()
				s.preview.pos = clip.Out
			}
		})
	})
}

func (s *Screen) playAudio(ctx context.Context, clip domain.Clip, start time.Duration) {
	if !clip.Audio || clip.Style.Muted {
		return
	}
	s.workers.Go(func() {
		err := playSound(ctx, s.work.Media, clip, start)
		if err != nil {
			s.post(ctx, func() { s.problem(err) })
		}
	})
}

func (s *Screen) compare(other domain.Clip) {
	s.edit.choosing = false
	s.edit.other = other
	s.preview.other = nil
	s.preview.alternate = nil
	s.seek(s.preview.pos)
}

func (s *Screen) viewer(c *ui.Context) {
	e, p := &s.edit, &s.preview
	v := studioModel{
		Clip: e.clip, Position: p.pos, Frame: p.frame, Other: p.other, Thumbs: p.thumbs, Playing: p.playing,
		Compare: e.other.ID != "", English: s.english, Toggle: s.togglePlay, Seek: s.seek,
		Trim: s.trim, Focus: s.focus, AddMark: s.newMark,
	}
	studioView(c, v)
}

func (s *Screen) presenter(ctx context.Context, clip domain.Clip, start time.Duration,
	second bool) func(*image.RGBA, time.Duration) *image.RGBA {
	retired := make(chan *image.RGBA, 1)
	first := true
	return func(frame *image.RGBA, at time.Duration) *image.RGBA {
		if first && !second {
			s.playAudio(ctx, clip, start)
			first = false
		}
		s.post(ctx, func() { retired <- s.bitmap(frame, at, second) })
		select {
		case <-ctx.Done():
			return nil
		case ready := <-retired:
			return ready
		}
	}
}
