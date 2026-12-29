package application

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"image"
	"slices"
	"strings"
	"time"

	"github.com/doomclouds/luming-replay/internal/domain"
)

type Recorder interface {
	Sources(context.Context) ([]domain.Source, error)
	Inputs(context.Context) ([]string, error)
	Record(context.Context, domain.Capture, string, <-chan domain.Command, func(domain.Progress)) (domain.Take, error)
}

type Engine interface {
	Strip(context.Context, domain.Clip, int, int) ([]*image.RGBA, error)
	Probe(context.Context, string) (domain.Clip, error)
	Frame(context.Context, domain.Clip, time.Duration, int) (*image.RGBA, error)
	SelectionFrame(context.Context, domain.Clip, time.Duration, int) (*image.RGBA, time.Duration, error)
	Play(context.Context, domain.Clip, time.Duration, int, func(*image.RGBA, time.Duration) *image.RGBA) error
	Sound(context.Context, domain.Clip, time.Duration, func([]float32) error) error
	Export(context.Context, domain.Clip, domain.Render, func(float64)) error
}

type Files interface {
	Recording() (string, error)
	ExportPath(string) string
	Name(string) string
}

type Handoff interface {
	Bundle(context.Context, domain.Clip, time.Duration, domain.Feedback) (domain.Package, error)
}

type Capabilities struct{ Window, Clicks, QuickSync bool }

type Workspace struct {
	Capabilities Capabilities
	*Library
	Files    Files
	Recorder Recorder
	Media    Engine
	Bridge   Handoff
}

func (w *Workspace) Record(ctx context.Context, cfg domain.Capture, commands <-chan domain.Command,
	progress func(domain.Progress)) (domain.Clip, error) {
	if w.ReadOnly() {
		return domain.Clip{}, ErrReadOnly
	}
	if err := cfg.Validate(); err != nil {
		return domain.Clip{}, err
	}
	dst, err := w.Files.Recording()
	if err != nil {
		return domain.Clip{}, err
	}
	take, err := w.Recorder.Record(ctx, cfg, dst, commands, progress)
	if err != nil {
		return domain.Clip{}, err
	}
	clip, err := w.ingest(ctx, dst, cfg.Source.Kind, take.Marks)
	if err != nil {
		return clip, fmt.Errorf("recording preserved in %s: %w", dst, err)
	}
	return clip, nil
}

func (w *Workspace) Import(ctx context.Context, path string) (domain.Clip, error) {
	if w.ReadOnly() {
		return domain.Clip{}, ErrReadOnly
	}
	return w.ingest(ctx, strings.TrimSpace(path), "import", nil)
}

func (w *Workspace) ingest(ctx context.Context, path, source string, marks []domain.Mark) (domain.Clip, error) {
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	c, err := w.Media.Probe(ctx, path)
	if err != nil {
		return domain.Clip{}, err
	}
	c.ID = rand.Text()
	c.Title = w.Files.Name(path)
	c.Source = source
	c.Created = time.Now()
	c.Style = domain.Style{Backdrop: domain.Original}
	c.Marks = slices.Clone(marks)
	for i, m := range c.Marks {
		c.Marks[i].At = min(c.Duration, m.At)
		if m.Kind == domain.Click {
			c.Style.Zoom = true
		}
	}
	if ctx.Err() != nil {
		return domain.Clip{}, ctx.Err()
	}
	return c, w.Add(c)
}

func (w *Workspace) Share(ctx context.Context, c domain.Clip, at time.Duration,
	f domain.Feedback) (domain.Package, error) {
	if err := c.Validate(); err != nil {
		return domain.Package{}, err
	}
	if at < c.In || at > c.Out {
		return domain.Package{}, errors.New("playhead outside selection")
	}
	return w.Bridge.Bundle(ctx, c, at, f)
}
