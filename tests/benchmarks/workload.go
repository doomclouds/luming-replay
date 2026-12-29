package main

import (
	"context"
	"errors"
	"fmt"
	"image"
	"math"
	"os"
	"path/filepath"
	"time"

	"github.com/doomclouds/luming-replay/internal/domain"
	"github.com/doomclouds/luming-replay/internal/infrastructure/av"
	"github.com/doomclouds/luming-replay/internal/infrastructure/media"
)

const (
	sourceWidth   = 1920
	sourceHeight  = 1080
	previewWidth  = 1280
	previewHeight = 720
	frameCount    = 30
	batchSize     = 4096
	markCount     = 120
)

type fixture struct {
	engine *media.Engine
	clip   domain.Clip
	output string
}

func generate(ctx context.Context, dir string) (fixture, error) {
	path := filepath.Join(dir, "source.mp4")
	source := fmt.Sprintf("testsrc2=size=%dx%d:rate=%d:duration=1", sourceWidth, sourceHeight, frameCount)
	args := []string{"-v", "error", "-nostdin", "-n", "-f", "lavfi", "-i", source, "-an", "-c:v", domain.Software,
		"-preset", "veryfast", "-crf", "23", "-pix_fmt", "yuv420p", "-threads:v", "1", "-frames:v", "30", path}
	if data, err := av.FFmpeg(ctx, args...).CombinedOutput(); err != nil {
		return fixture{}, fmt.Errorf("generate synthetic video: %s: %w", data, err)
	}
	engine := media.New()
	clip, err := engine.Probe(ctx, path)
	if err != nil {
		return fixture{}, err
	}
	if clip.Width != sourceWidth || clip.Height != sourceHeight || clip.Duration != time.Second ||
		clip.FPS != frameCount || clip.Audio {
		return fixture{}, errors.New("unexpected synthetic video metadata")
	}
	return fixture{engine, clip, filepath.Join(dir, "export.mp4")}, nil
}

func cameraClip() domain.Clip {
	clip := domain.Clip{Out: time.Minute, Style: domain.Style{Zoom: true}}
	for i := range markCount {
		kind := domain.Note
		if i%2 == 0 {
			kind = domain.Click
		}
		clip.Marks = append(clip.Marks, domain.Mark{At: time.Duration(i) * time.Second / 2, Kind: kind,
			X: float64(i%11) / 10, Y: float64(i%7) / 6})
	}
	return clip
}

func cameraBatch(clip domain.Clip) float64 {
	sum := 0.0
	for i := range batchSize {
		zoom, x, y := domain.Camera(clip, time.Duration(i)*clip.Out/batchSize)
		sum += zoom + x + y
	}
	return sum
}

type operation func(context.Context, *sample) error

func cameraOperation() operation {
	clip := cameraClip()
	return func(_ context.Context, s *sample) error {
		sum := cameraBatch(clip)
		if math.IsNaN(sum) || sum <= batchSize*2 {
			return errors.New("invalid camera output")
		}
		s.Units = batchSize
		return nil
	}
}

func validFrame(frame *image.RGBA) bool {
	return frame != nil && frame.Rect == image.Rect(0, 0, previewWidth, previewHeight) &&
		frame.Stride == previewWidth*4 && len(frame.Pix) == previewWidth*previewHeight*4 && frame.Pix[3] == 255
}

func (f fixture) seek(ctx context.Context, s *sample) error {
	frame, err := f.engine.Frame(ctx, f.clip, 500*time.Millisecond, previewWidth)
	if err != nil {
		return err
	}
	if !validFrame(frame) {
		return errors.New("invalid preview frame")
	}
	s.Units = 1
	return nil
}

func (f fixture) export(ctx context.Context, s *sample) error {
	request := domain.Render{Destination: f.output, Format: "mp4", Encoder: domain.Software, Quality: 23,
		Height: previewHeight, FPS: frameCount}
	if err := f.engine.Export(ctx, f.clip, request, nil); err != nil {
		return err
	}
	info, err := os.Stat(f.output)
	if err != nil {
		return err
	}
	s.Units = 1
	s.OutputBytes = info.Size()
	return nil
}

func (f fixture) checkExport(ctx context.Context) error {
	clip, err := f.engine.Probe(ctx, f.output)
	if err != nil {
		return err
	}
	if clip.Width != previewWidth || clip.Height != previewHeight || clip.FPS != frameCount ||
		clip.Duration != time.Second {
		return errors.New("invalid exported video metadata")
	}
	return os.Remove(f.output)
}

func (f fixture) play(reuse bool) operation {
	return func(ctx context.Context, s *sample) error {
		start := time.Now()
		previous := time.Duration(-1)
		invalid := false
		var displayed *image.RGBA
		emit := func(frame *image.RGBA, at time.Duration) *image.RGBA {
			elapsed := time.Since(start).Nanoseconds()
			if !validFrame(frame) || at <= previous || at >= time.Second {
				invalid = true
			}
			previous = at
			s.ArrivalNS = append(s.ArrivalNS, elapsed)
			if reuse {
				retired := displayed
				displayed = frame
				return retired
			}
			return nil
		}
		if err := f.engine.Play(ctx, f.clip, 0, previewWidth, emit); err != nil {
			return err
		}
		s.Units = len(s.ArrivalNS)
		if invalid || s.Units == 0 || s.Units > frameCount {
			return errors.New("invalid playback frames")
		}
		return nil
	}
}
