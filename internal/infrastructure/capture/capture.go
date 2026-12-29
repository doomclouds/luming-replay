package capture

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/doomclouds/luming-replay/internal/domain"
)

type desktop struct {
	sources func(context.Context) ([]domain.Source, error)
	inputs  func(context.Context) ([]string, error)
	prepare func(context.Context, domain.Capture) (input, error)
	pointer func(domain.Capture) (float64, float64, bool)
}

type input struct {
	args   []string
	filter string
	audio  string
}

type Recorder struct {
	desktop *desktop
}

func New() *Recorder {
	return &Recorder{desktop: newDesktop()}
}

func (r *Recorder) Sources(ctx context.Context) ([]domain.Source, error) {
	return r.desktop.sources(ctx)
}

func (r *Recorder) Inputs(ctx context.Context) ([]string, error) {
	return r.desktop.inputs(ctx)
}

func parseInputs(log string) ([]string, bool) {
	var names []string
	listed := false
	for line := range strings.SplitSeq(log, "\n") {
		if !strings.Contains(line, "[dshow @") {
			continue
		}
		if strings.Contains(line, "(video)") || strings.Contains(line, "(audio)") ||
			strings.Contains(line, "No audio devices") {
			listed = true
		}
		name, audio := strings.CutSuffix(strings.TrimSpace(line), `" (audio)`)
		if !audio {
			continue
		}
		_, value, ok := strings.Cut(name, `"`)
		if ok && value != "" {
			names = append(names, value)
		}
	}
	return names, listed
}

func checkAudio(names []string, selected string) error {
	index := slices.Index(names, selected)
	if index < 0 || slices.Contains(names[index+1:], selected) {
		return errors.New("selected audio input is unavailable or ambiguous")
	}
	return nil
}

func (r *Recorder) prepare(ctx context.Context, cfg domain.Capture) (input, error) {
	if err := cfg.Validate(); err != nil {
		return input{}, err
	}
	if r.desktop.pointer == nil {
		if err := checkScreenOptions(cfg); err != nil {
			return input{}, err
		}
	}
	return r.desktop.prepare(ctx, cfg)
}

func checkScreenOptions(cfg domain.Capture) error {
	switch {
	case cfg.Source.Kind == domain.Window:
		return errors.New("window recording is unavailable on this platform")
	case cfg.Clicks:
		return errors.New("click tracking is unavailable on this platform")
	case cfg.Encoder == domain.Intel:
		return errors.New("recording with Intel Quick Sync requires Windows")
	default:
		return nil
	}
}

func sourceFilter(cfg domain.Capture) string {
	source := cfg.Source
	key := "hmonitor"
	if source.Kind == domain.Window {
		key = "hwnd"
	}
	filter := fmt.Sprintf("gfxcapture=%s=%d:max_framerate=%d:capture_cursor=%t:display_border=1:width=-2:height=-2",
		key, source.Handle, cfg.FPS, cfg.Cursor)
	if source.Kind == domain.Region {
		area := cfg.Area
		filter += fmt.Sprintf(":crop_left=%d:crop_top=%d:crop_right=%d:crop_bottom=%d",
			area.X, area.Y, source.Width-area.X-area.Width, source.Height-area.Y-area.Height)
	}
	return filter + ",hwdownload,format=bgra"
}

func encoding(cfg domain.Capture) []string {
	if cfg.Encoder == domain.Intel {
		return []string{"-c:v", domain.Intel, "-preset", "fast", "-global_quality", "22", "-pix_fmt", "nv12"}
	}
	return []string{"-c:v", domain.Software, "-preset", "veryfast", "-crf", "18", "-pix_fmt", "yuv420p"}
}

func (s *session) args(source input) []string {
	cfg := s.cfg
	args := []string{"-hide_banner", "-loglevel", "error", "-xerror", "-abort_on", "empty_output",
		"-nostats", "-progress", "pipe:1", "-stats_period", "0.2", "-n"}
	args = append(args, source.args...)
	args = append(args, "-filter_complex", source.filter+",fps="+strconv.Itoa(cfg.FPS)+"[v]", "-map", "[v]")
	args = append(args, encoding(cfg)...)
	if source.audio != "" {
		args = append(args, "-map", source.audio, "-c:a", "aac", "-shortest")
	}
	return append(args, s.outputArgs()...)
}

func (r *Recorder) Record(ctx context.Context, cfg domain.Capture, output string,
	events <-chan domain.Command, report func(domain.Progress)) (take domain.Take, err error) {
	if output == "" || strings.HasPrefix(output, "//") || strings.HasPrefix(output, `\\`) {
		return take, errors.New("expected a local output path")
	}
	path, err := filepath.Abs(output)
	if err != nil {
		return take, err
	}
	if _, statErr := os.Lstat(path); !errors.Is(statErr, os.ErrNotExist) {
		return take, errors.New("output already exists or is unavailable")
	}
	prefix := ".luming-replay-recovery-"
	if cfg.Rolling {
		prefix = ".luming-replay-"
	}
	dir, err := os.MkdirTemp(filepath.Dir(path), prefix)
	if err != nil {
		return take, err
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return take, errors.Join(err, os.RemoveAll(dir))
	}
	s := session{recorder: r, cfg: cfg, dir: dir, root: root, events: events, report: report}
	defer func() { err = s.cleanup(err) }()
	if err = s.record(ctx); err != nil {
		return take, err
	}
	return s.publish(ctx, path)
}
