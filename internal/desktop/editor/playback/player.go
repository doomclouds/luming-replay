package playback

import (
	"context"
	"image"
	"time"

	"github.com/doomclouds/luming-replay/internal/application"
	"github.com/doomclouds/luming-replay/internal/domain"
	"github.com/doomclouds/luming-replay/internal/locales"

	"github.com/egoist/mygo/ui"
)

type State struct {
	Position, Presented time.Duration
	Frame, Other        *ui.Bitmap
	Thumbs              []*ui.Bitmap
	Playing, Waiting    bool
	StripErr            error
}

type Dispatcher interface {
	Context() context.Context
	Attached() bool
	Busy() bool
	Run(func())
	Post(context.Context, func())
	Problem(error)
	ProblemAs(locales.Key, error)
}

type Player struct {
	host                            Dispatcher
	engine                          application.Engine
	slots                           chan struct{}
	clip, other                     domain.Clip
	state                           State
	primary, secondary              display
	secondAt                        time.Duration
	secondReady                     bool
	stopPlay, stopStill, stopThumbs context.CancelFunc
	steps                           int
}

type display struct {
	bitmap *ui.Bitmap
	pixels *image.RGBA
}

func (d *display) show(frame *image.RGBA) *image.RGBA {
	if d.bitmap == nil {
		d.bitmap = ui.NewBitmap(frame)
	} else {
		d.bitmap.Update(frame)
	}
	retired := d.pixels
	d.pixels = frame
	return retired
}

func New(h Dispatcher, engine application.Engine) *Player {
	return &Player{host: h, engine: engine, slots: make(chan struct{}, 2)}
}

func (p *Player) Snapshot() State {
	return p.state
}

func (p *Player) Open(clip domain.Clip) {
	p.Close()
	p.clip = clip
	p.Seek(clip.In)
	p.RetryThumbnails()
}

func (p *Player) SetClip(clip domain.Clip) {
	if p.state.Playing && clip.Style.Muted && !p.clip.Style.Muted {
		p.Pause()
	}
	p.clip = clip
}

func (p *Player) Compare(other domain.Clip) {
	if p.host.Busy() {
		return
	}
	p.other = other
	p.secondary = display{}
	p.Seek(p.state.Position)
}

func (p *Player) Close() {
	p.stopPlayback()
	p.cancelStill()
	if p.stopThumbs != nil {
		p.stopThumbs()
		p.stopThumbs = nil
	}
	p.state = State{}
	p.clip, p.other = domain.Clip{}, domain.Clip{}
	p.primary, p.secondary = display{}, display{}
}

func (p *Player) stopPlayback() {
	if p.stopPlay != nil {
		p.stopPlay()
		p.stopPlay = nil
	}
	p.state.Playing = false
}

func (p *Player) Pause() {
	if p.state.Playing {
		p.seek(p.state.Position, 0)
	}
}

func (p *Player) cancelStill() {
	if p.stopStill != nil {
		p.stopStill()
		p.stopStill = nil
	}
	p.state.Waiting = false
	p.steps = 0
}

func (p *Player) takeSlot(ctx context.Context) bool {
	select {
	case p.slots <- struct{}{}:
		return true
	case <-ctx.Done():
		return false
	}
}

func (p *Player) freeSlot() {
	<-p.slots
}

func (p *Player) RetryThumbnails() {
	if !p.host.Attached() || p.clip.Duration <= 0 {
		return
	}
	if p.stopThumbs != nil {
		p.stopThumbs()
	}
	p.state.StripErr = nil
	clip := p.clip
	ctx, cancel := context.WithCancel(p.host.Context())
	p.stopThumbs = cancel
	count := min(12, max(1, int(clip.Duration/clip.MinSpan())))
	p.host.Run(func() {
		if !p.takeSlot(ctx) {
			return
		}
		defer p.freeSlot()
		req, stop := context.WithTimeout(ctx, 30*time.Second)
		defer stop()
		thumbs, err := p.engine.Strip(req, clip, clip.PreviewWidth(160), count)
		p.host.Post(ctx, func() {
			p.state.StripErr = err
			if err != nil {
				return
			}
			p.state.Thumbs = make([]*ui.Bitmap, len(thumbs))
			for i, thumb := range thumbs {
				p.state.Thumbs[i] = ui.NewBitmap(thumb)
			}
		})
	})
}
