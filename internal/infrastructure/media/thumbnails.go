package media

import (
	"context"
	"errors"
	"fmt"
	"image"
	"io"
	"strconv"
	"sync"
	"time"

	"github.com/doomclouds/luming-replay/internal/domain"
)

type pixels struct{ space []byte }

func (p *pixels) Write(data []byte) (int, error) {
	n := copy(p.space, data)
	p.space = p.space[n:]
	if n != len(data) {
		return n, io.ErrShortWrite
	}
	return n, nil
}

type videoIndex struct {
	mu      sync.Mutex
	path    string
	version domain.SourceVersion
	times   timeline
}

func (v *videoIndex) locate(ctx context.Context, clip domain.Clip, target cursor) (point, error) {
	v.mu.Lock()
	cached := v.path != "" && v.path == clip.Path && v.version == clip.Version
	times := v.times
	v.mu.Unlock()
	if cached && target.at >= times.seek {
		p, err := times.choose(clip, target)
		if err == nil || !times.truncated && times.seek == 0 {
			return p, err
		}
	}
	times, err := readTimeline(ctx, clip, target.at)
	if err != nil {
		return point{}, err
	}
	v.mu.Lock()
	v.times = times
	v.path = clip.Path
	v.version = clip.Version
	v.mu.Unlock()
	return times.choose(clip, target)
}

func (e *Engine) Strip(ctx context.Context, c domain.Clip, width, count int) ([]*image.RGBA, error) {
	if !c.ValidMedia() || count < 1 || count > 16 || width < 2 || width > 240 || width*c.Height > 240*c.Width {
		return nil, domain.ErrMedia
	}
	if c.Duration > 20*time.Second {
		return e.seekStrip(ctx, c, width, count)
	}
	return decodeStrip(ctx, c, width, count)
}

func decodeStrip(ctx context.Context, c domain.Clip, width, count int) ([]*image.RGBA, error) {
	c.In, c.Out = 0, c.Duration
	cmd, rect, err := decode(ctx, c, 0, width, true)
	if err != nil {
		return nil, err
	}
	fps := float64(count) / c.Duration.Seconds()
	filter := fmt.Sprintf("fps=%.9f:start_time=0:eof_action=pass,", fps)
	cmd.Args = append(cmd.Args, "-frames:v", strconv.Itoa(count))
	cmd.Args = append(cmd.Args, rawVideo(rect, filter)...)
	frameSize := rect.Dx() * rect.Dy() * 4
	buf := make([]byte, count*frameSize)
	sink := &pixels{space: buf}
	cmd.Stdout = sink
	if err = verify(c, cmd.Run()); err != nil {
		return nil, errors.Join(ctx.Err(), err)
	}
	if len(sink.space) != 0 {
		return nil, errNoFrame
	}
	frames := make([]*image.RGBA, count)
	for i := range frames {
		end := (i + 1) * frameSize
		frames[i] = &image.RGBA{Pix: buf[i*frameSize : end : end], Stride: rect.Dx() * 4, Rect: rect}
	}
	return frames, nil
}

func (e *Engine) seekStrip(ctx context.Context, c domain.Clip, width, count int) ([]*image.RGBA, error) {
	frames := make([]*image.RGBA, count)
	for i := range count {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		at := time.Duration(2*i+1) * c.Duration / time.Duration(2*count)
		frame, err := e.Frame(ctx, c, at, width)
		if err != nil {
			return nil, err
		}
		frames[i] = frame
	}
	return frames, nil
}
