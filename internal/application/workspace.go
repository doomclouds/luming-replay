package application

import (
	"context"
	"errors"
	"image"
	"time"

	"github.com/doomclouds/luming-replay/internal/domain"
)

type Engine interface {
	PresentedAt(context.Context, domain.Clip, time.Duration) (time.Duration, error)
	CursorFrame(context.Context, domain.Clip, time.Duration, int, int) (*image.RGBA, time.Duration, error)
	Strip(context.Context, domain.Clip, int, int) ([]*image.RGBA, error)
	Probe(context.Context, string) (domain.Clip, error)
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

type Capabilities struct{ Window, Clicks, QuickSync, MissingTools bool }

type Workspace struct {
	Capabilities Capabilities
	*Library
	Files    Files
	Recorder Recorder
	Media    Engine
	Bridge   Handoff
}

func (w *Workspace) Share(ctx context.Context, c domain.Clip, at time.Duration,
	f domain.Feedback) (domain.Package, error) {
	if err := c.Validate(); err != nil {
		return domain.Package{}, err
	}
	if at < c.In || at > c.Out {
		return domain.Package{}, errors.New("playhead outside selection")
	}
	shown, err := w.Media.PresentedAt(ctx, c, at)
	if err != nil {
		return domain.Package{}, err
	}
	return w.Bridge.Bundle(ctx, c, shown, f)
}
