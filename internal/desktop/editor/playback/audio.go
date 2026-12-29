package playback

import (
	"context"
	"errors"
	"io"
	"time"

	"github.com/doomclouds/luming-replay/internal/domain"

	"github.com/egoist/mygo/audio"
)

type soundSource interface {
	Sound(context.Context, domain.Clip, time.Duration, func([]float32) error) error
}

type soundDecoder struct {
	ctx     context.Context
	blocks  chan []float32
	pending []float32
}

func (*soundDecoder) SampleRate() int { return 48000 }
func (*soundDecoder) Channels() int   { return 2 }
func (*soundDecoder) Len() int64      { return -1 }

func (*soundDecoder) SetPosition(int64) error {
	return errors.New("restart the audio stream to seek")
}

func (d *soundDecoder) enqueue(samples []float32) error {
	if len(samples) == 0 || len(samples)%2 != 0 {
		return errors.New("invalid stereo audio block")
	}
	select {
	case <-d.ctx.Done():
		return d.ctx.Err()
	case d.blocks <- samples:
		return nil
	}
}

func (d *soundDecoder) Read(dst []float32) (int, error) {
	if err := d.ctx.Err(); err != nil {
		return 0, err
	}
	if len(d.pending) == 0 {
		select {
		case <-d.ctx.Done():
			return 0, d.ctx.Err()
		case d.pending = <-d.blocks:
			if len(d.pending) == 0 {
				return 0, io.EOF
			}
		}
	}
	n := copy(dst[:len(dst)/2*2], d.pending)
	d.pending = d.pending[n:]
	return n, nil
}

func playSound(ctx context.Context, src soundSource, clip domain.Clip, from time.Duration) error {
	if !clip.Audio || clip.Style.Muted {
		return nil
	}
	ctx, cancel := context.WithTimeout(ctx, clip.Out-from+5*time.Second)
	defer cancel()
	decoder := &soundDecoder{ctx: ctx, blocks: make(chan []float32, 1)}
	result := make(chan error, 1)
	go func() {
		result <- src.Sound(ctx, clip, from, decoder.enqueue)
		close(decoder.blocks)
	}()
	decoder.pending = <-decoder.blocks
	if len(decoder.pending) == 0 || ctx.Err() != nil {
		return errors.Join(ctx.Err(), <-result)
	}
	player := audio.NewPlayer(decoder)
	ended := make(chan struct{})
	unsubscribe := player.OnEnd(func() { close(ended) })
	defer unsubscribe()
	player.Play()
	select {
	case <-ctx.Done():
	case <-ended:
	}
	player.Close()
	return errors.Join(ctx.Err(), <-result)
}
