package application

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/doomclouds/luming-replay/internal/domain"
)

var ErrCleanup = errors.New("recording saved but cleanup failed")

type Recorder interface {
	Sources(context.Context) ([]domain.Source, error)
	Inputs(context.Context) ([]string, error)
	Record(context.Context, domain.Capture, string, <-chan domain.Command, func(domain.Progress)) (domain.Take, error)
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
	take, recordErr := w.Recorder.Record(ctx, cfg, dst, commands, progress)
	if recordErr != nil && !take.Published {
		return domain.Clip{}, recordErr
	}
	clip, err := w.ingest(ctx, dst, cfg.Source.Kind, take.Marks)
	if err != nil {
		clip.ID = ""
		return clip, fmt.Errorf("recording preserved in %s: %w", dst, errors.Join(err, recordErr))
	}
	if recordErr != nil {
		return clip, errors.Join(ErrCleanup, recordErr)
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
