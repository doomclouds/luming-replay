package media

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image"
	"io"
	"math"
	"os/exec"
	"strconv"
	"time"

	"github.com/doomclouds/luming-replay/internal/domain"
	"github.com/doomclouds/luming-replay/internal/infrastructure/av"
)

func seconds(value time.Duration) string {
	return strconv.FormatFloat(value.Seconds(), 'f', 6, 64)
}

func decode(ctx context.Context, clip domain.Clip, at time.Duration, width int,
	selection bool) (*exec.Cmd, image.Rectangle, error) {
	if !clip.ValidMedia() || width < 2 || width > 8192 {
		return nil, image.Rectangle{}, errors.New("invalid preview dimensions or rate")
	}
	height := max(2, int(math.Round(float64(width*clip.Height)/float64(clip.Width))))
	clip.Width, clip.Height = width, height
	if !clip.ValidMedia() || at < 0 || at > clip.Duration {
		return nil, image.Rectangle{}, errors.New("invalid preview size or position")
	}
	source, err := input(clip)
	if err != nil {
		return nil, image.Rectangle{}, err
	}
	args := []string{"-v", "error", "-nostdin"}
	if selection {
		args = append(args, rangeInput(source, at, clip.Out)...)
	} else {
		seek := max(0, at-time.Second)
		args = append(args, "-copyts", "-ss", seconds(seek), "-t", seconds(at-seek+time.Second))
		args = append(args, source...)
	}
	args = append(args, "-map", "0:V:0", "-an", "-sn", "-dn")
	return av.FFmpeg(ctx, args...), image.Rect(0, 0, width, height), nil
}

func rawVideo(rect image.Rectangle, filter string) []string {
	scale := fmt.Sprintf("scale=%d:%d:flags=bicubic", rect.Dx(), rect.Dy())
	return []string{"-vf", filter + scale, "-pix_fmt", "rgba", "-threads:v", "1", "-f", "rawvideo", "pipe:1"}
}

func (e *Engine) Frame(ctx context.Context, clip domain.Clip, at time.Duration, width int) (*image.RGBA, error) {
	clip.In, clip.Out = 0, clip.Duration
	frame, _, err := e.frame(ctx, clip, at, width, false)
	return frame, err
}

func (e *Engine) SelectionFrame(ctx context.Context, clip domain.Clip, at time.Duration,
	width int) (*image.RGBA, time.Duration, error) {
	if at < clip.In || at >= clip.Out || clip.In < 0 || clip.Out > clip.Duration {
		return nil, 0, domain.ErrTrim
	}
	return e.frame(ctx, clip, at, width, true)
}

func (e *Engine) frame(ctx context.Context, clip domain.Clip, at time.Duration, width int,
	selection bool) (*image.RGBA, time.Duration, error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	if at < 0 || at > clip.Duration || !clip.ValidMedia() {
		return nil, 0, domain.ErrMedia
	}
	times, err := e.index.read(ctx, clip, at)
	if err != nil {
		return nil, 0, err
	}
	position, err := times.choose(clip, at, selection)
	if err != nil {
		return nil, 0, err
	}
	command, rect, err := decode(ctx, clip, position.at, width, false)
	if err != nil {
		return nil, 0, err
	}
	command.Args = append(command.Args, "-fps_mode", "passthrough", "-frames:v", "1")
	command.Args = append(command.Args, rawVideo(rect, fmt.Sprintf("select='eq(pts,%d)',", position.pts))...)
	frame := image.NewRGBA(rect)
	sink := &pixels{space: frame.Pix}
	command.Stdout = sink
	err = verify(clip, command.Run())
	if err != nil {
		return nil, 0, fmt.Errorf("decode frame: %w", errors.Join(ctx.Err(), err))
	}
	if len(sink.space) != 0 {
		return nil, 0, errNoFrame
	}
	return frame, position.at, nil
}

func (e *Engine) Play(ctx context.Context, clip domain.Clip, start time.Duration, width int,
	emit func(*image.RGBA, time.Duration) *image.RGBA) error {
	if start < clip.In || start >= clip.Out || clip.Out > clip.Duration || emit == nil {
		return errors.New("invalid playback range or callback")
	}
	ctx, cancel := context.WithTimeout(ctx, clip.Out-start+10*time.Second)
	defer cancel()
	command, rect, err := decode(ctx, clip, start, width, true)
	if err != nil {
		return err
	}
	fps := min(clip.FPS, 30)
	count := int(math.Ceil(math.Nextafter((clip.Out-start).Seconds()*fps, math.Inf(-1))))
	command.Args = append(command.Args, "-frames:v", strconv.Itoa(count))
	filter := rangeFilter(start, clip.Out) + fmt.Sprintf("fps=%.8f:start_time=0:eof_action=pass,", fps)
	command.Args = append(command.Args, rawVideo(rect, filter)...)
	pipe, err := command.StdoutPipe()
	if err != nil {
		return err
	}
	var diagnostics bytes.Buffer
	command.Stderr = &diagnostics
	if err = command.Start(); err != nil {
		return verify(clip, err)
	}
	stream := playback{rect: rect, start: start, fps: fps, emit: emit, clip: clip}
	err = stream.read(ctx, pipe)
	if err != nil {
		cancel()
	}
	if waitErr := command.Wait(); waitErr != nil {
		err = fmt.Errorf("play video: %s: %w", diagnostics.String(), errors.Join(err, waitErr))
	}
	return verify(clip, err)
}

type playback struct {
	clip  domain.Clip
	rect  image.Rectangle
	start time.Duration
	fps   float64
	emit  func(*image.RGBA, time.Duration) *image.RGBA
}

func (p playback) buffer(frame *image.RGBA) *image.RGBA {
	stride := p.rect.Dx() * 4
	if frame == nil || frame.Rect != p.rect || frame.Stride != stride || len(frame.Pix) != stride*p.rect.Dy() {
		return image.NewRGBA(p.rect)
	}
	return frame
}

func (p playback) readPixels(ctx context.Context, pipe io.Reader, frame *image.RGBA, first bool) error {
	_, err := io.ReadFull(pipe, frame.Pix)
	if first && errors.Is(err, io.EOF) {
		return errors.Join(ctx.Err(), errNoFrame)
	}
	if first && err == nil {
		return verify(p.clip, nil)
	}
	if err != nil && !errors.Is(err, io.EOF) {
		return errors.Join(ctx.Err(), err)
	}
	return err
}

func (p playback) read(ctx context.Context, pipe io.Reader) error {
	var origin time.Time
	var frame *image.RGBA
	interval := time.Duration(float64(time.Second) / p.fps)
	for index := 0; ; index++ {
		if err := ctx.Err(); err != nil {
			return err
		}
		frame = p.buffer(frame)
		err := p.readPixels(ctx, pipe, frame, index == 0)
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return err
		}
		if index == 0 {
			origin = time.Now()
		}
		offset := time.Duration(float64(index) * float64(time.Second) / p.fps)
		if time.Since(origin) >= offset+interval {
			continue
		}
		if err = waitUntil(ctx, origin.Add(offset)); err != nil {
			return err
		}
		frame = p.emit(frame, p.start+offset)
	}
}

func waitUntil(ctx context.Context, deadline time.Time) error {
	timer := time.NewTimer(time.Until(deadline))
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return ctx.Err()
	}
}
