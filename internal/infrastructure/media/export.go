package media

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/doomclouds/luming-replay/internal/domain"
	"github.com/doomclouds/luming-replay/internal/infrastructure/av"
)

func encoder(clip domain.Clip, req domain.Render) ([]string, error) {
	if req.Format == "gif" {
		return []string{"-an", "-loop", "0", "-f", "gif"}, nil
	}
	if req.Format != "mp4" || req.Quality < 0 || req.Quality > 51 {
		return nil, errors.New("invalid export format or quality")
	}
	args := []string{"-pix_fmt", "yuv420p", "-movflags", "+faststart", "-f", "mp4"}
	quality := strconv.Itoa(req.Quality)
	switch req.Encoder {
	case domain.Software:
		args = append(args, "-c:v", domain.Software, "-preset", "fast", "-crf", quality)
	case domain.Intel:
		args = append(args, "-c:v", domain.Intel, "-global_quality", quality)
	default:
		return nil, errors.New("unsupported encoder")
	}
	if clip.Audio && !clip.Style.Muted {
		filter := audioFilter(clip.In, clip.Out)
		return append(args, "-map", "0:a:0", "-af", filter, "-c:a", "aac", "-b:a", "192k",
			"-movie_timescale", strconv.Itoa(playbackRate)), nil
	}
	return append(args, "-an"), nil
}

func (e *Engine) Export(ctx context.Context, clip domain.Clip, req domain.Render, progress func(float64)) error {
	if !clip.ValidMedia() {
		return domain.ErrMedia
	}
	if clip.In < 0 || clip.Out <= clip.In || clip.Out > clip.Duration {
		return errors.New("invalid selection")
	}
	source, err := input(clip)
	if err != nil {
		return err
	}
	size, err := layout(clip, req)
	if err != nil {
		return err
	}
	graph, err := size.filter(clip, req.Format)
	if err != nil {
		return err
	}
	options, err := encoder(clip, req)
	if err != nil {
		return err
	}
	duration := clip.Out - clip.In
	args := []string{"-v", "error", "-nostdin", "-n", "-xerror", "-progress", "pipe:1", "-stats_period", "0.2"}
	args = append(args, rangeInput(source, clip.In, clip.Out)...)
	args = append(args, "-filter_complex_script", "pipe:0", "-map", "[video]", "-map_metadata", "-1")
	args = append(args, "-map_chapters", "-1")
	args = append(args, "-t", seconds(duration))
	args = append(args, options...)
	reporter := &progressWriter{duration: duration, fps: size.fps, report: progress}
	reporter.update(0)
	if err = publish(ctx, clip, req.Destination, renderPlan{args: args, graph: graph}, reporter); err != nil {
		return err
	}
	reporter.update(1)
	return nil
}

type renderPlan struct {
	args  []string
	graph string
}

func publish(ctx context.Context, clip domain.Clip, destination string, plan renderPlan,
	reporter *progressWriter) (err error) {
	path, err := local(destination)
	if err != nil {
		return err
	}
	if _, err = os.Lstat(path); err == nil {
		return errors.Join(domain.ErrExistingFile, os.ErrExist)
	}
	if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	dir, err := os.MkdirTemp(filepath.Dir(path), ".luming-replay-")
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, os.RemoveAll(dir)) }()
	temp := filepath.Join(dir, "output")
	if err = verify(clip, nil); err != nil {
		return err
	}
	command := av.FFmpeg(ctx, append(plan.args, "file:"+temp)...)
	command.Stdin = strings.NewReader(plan.graph)
	command.Stdout = reporter
	var diagnostics bytes.Buffer
	command.Stderr = &diagnostics
	if err = command.Run(); err != nil {
		return fmt.Errorf("export video: %s: %w", diagnostics.String(), errors.Join(ctx.Err(), verify(clip, err)))
	}
	reporter.update(0.999)
	check, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	_, err = New().Probe(check, temp)
	if err = verify(clip, err); err != nil {
		return fmt.Errorf("verify exported video: %w", err)
	}
	if err = ctx.Err(); err != nil {
		return err
	}
	err = os.Link(temp, path)
	if errors.Is(err, os.ErrExist) {
		return errors.Join(domain.ErrExistingFile, err)
	}
	return err
}

type progressWriter struct {
	duration time.Duration
	fps      float64
	report   func(float64)
	pending  string
	last     float64
}

func (p *progressWriter) update(value float64) {
	if p.report != nil {
		p.report(value)
	}
	p.last = value
}

func (p *progressWriter) Write(data []byte) (int, error) {
	p.pending += string(data)
	for {
		line, rest, ok := strings.Cut(p.pending, "\n")
		if !ok {
			return len(data), nil
		}
		p.pending = rest
		field, value, found := strings.Cut(line, "=")
		if !found || (field != "out_time_us" && field != "frame") {
			continue
		}
		number, err := strconv.ParseInt(strings.TrimSpace(value), 10, 64)
		total := float64(p.duration.Microseconds())
		if field == "frame" {
			total = p.duration.Seconds() * p.fps
		}
		fraction := min(0.99, float64(number)/total)
		if err == nil && fraction > p.last {
			p.update(fraction)
		}
	}
}
