package capture

import (
	"context"
	"encoding/csv"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/doomclouds/luming-replay/internal/domain"
	"github.com/doomclouds/luming-replay/internal/infrastructure/av"
)

const (
	window      = 30 * time.Second
	segmentTime = 2 * time.Second
)

type clip struct {
	name     string
	duration time.Duration
}

func (s *session) prefix() string {
	return fmt.Sprintf("take-%08d-", s.index)
}

func (s *session) outputArgs() []string {
	if !s.cfg.Rolling {
		return []string{"-f", "mp4", s.prefix() + "0.mp4"}
	}
	args := []string{"-g", strconv.Itoa(2 * s.cfg.FPS), "-bf", "0", "-force_key_frames", "expr:gte(t,n_forced*2)"}
	if s.cfg.Encoder == domain.Intel {
		args = append(args, "-forced_idr", "1")
	}
	return append(args, "-f", "segment", "-segment_format", "mp4", "-segment_time", "2", "-reset_timestamps", "1",
		"-segment_list_type", "csv", "-segment_list_size", "17", "-segment_list", s.prefix()+"index.csv",
		s.prefix()+"%08d.mp4")
}

func (s *session) retainedDuration() time.Duration {
	var duration time.Duration
	for _, file := range s.clips {
		duration += file.duration
	}
	return duration
}

func (s *session) prune() error {
	cut := s.completed.Elapsed + s.current.Elapsed - window
	for len(s.marks) > 0 && s.marks[0].At < cut {
		s.marks = s.marks[1:]
	}
	threshold := s.retainedDuration() + s.current.Elapsed - window
	for len(s.clips) > 0 && s.clips[0].duration <= threshold {
		old := s.clips[0]
		if err := s.root.Remove(old.name); err != nil {
			return err
		}
		s.clips = s.clips[1:]
		threshold -= old.duration
	}
	if s.current.Elapsed <= window {
		return nil
	}
	return s.pruneCurrent()
}

func (s *session) pruneCurrent() error {
	files, err := fs.ReadDir(s.root.FS(), ".")
	if err != nil {
		return err
	}
	for _, file := range files {
		name := file.Name()
		if strings.HasPrefix(name, s.prefix()) && strings.HasSuffix(name, ".mp4") {
			if err := s.removeOld(name); err != nil {
				return err
			}
		}
	}
	return nil
}

func (s *session) removeOld(name string) error {
	part := strings.TrimSuffix(strings.TrimPrefix(name, s.prefix()), ".mp4")
	n, err := strconv.Atoi(part)
	if err != nil {
		return err
	}
	end := time.Duration(n+1) * segmentTime
	if end <= s.current.Elapsed-window {
		return s.root.Remove(name)
	}
	return nil
}

func (s *session) collect() error {
	if s.current.Frames <= 0 {
		return errors.New("no frames recorded")
	}
	s.current.Elapsed = time.Duration(s.current.Frames) * time.Second / time.Duration(s.cfg.FPS)
	if !s.cfg.Rolling {
		s.clips = append(s.clips, clip{s.prefix() + "0.mp4", s.current.Elapsed})
		return nil
	}
	if err := s.prune(); err != nil {
		return err
	}
	data, err := s.root.ReadFile(s.prefix() + "index.csv")
	if err != nil {
		return err
	}
	rows, err := csv.NewReader(strings.NewReader(string(data))).ReadAll()
	if err != nil {
		return err
	}
	for _, row := range rows {
		if err = s.addClip(row); err != nil {
			return err
		}
	}
	return s.root.Remove(s.prefix() + "index.csv")
}

func (s *session) addClip(row []string) error {
	if len(row) != 3 || !strings.HasPrefix(row[0], s.prefix()) || !strings.HasSuffix(row[0], ".mp4") {
		return errors.New("invalid recording segment")
	}
	start, err := time.ParseDuration(row[1] + "s")
	if err != nil {
		return err
	}
	end, err := time.ParseDuration(row[2] + "s")
	if err != nil {
		return err
	}
	if end <= start {
		return errors.New("invalid recording segment duration")
	}
	if _, err = s.root.Stat(row[0]); errors.Is(err, os.ErrNotExist) && end <= s.current.Elapsed-window {
		return nil
	}
	if err != nil {
		return err
	}
	s.clips = append(s.clips, clip{row[0], end - start})
	return nil
}

func (s *session) output(ctx context.Context) (string, time.Duration, error) {
	if len(s.clips) == 0 {
		return "", 0, errors.New("no recorded segments")
	}
	duration := s.retainedDuration()
	offset := time.Duration(0)
	if s.cfg.Rolling {
		offset = max(s.completed.Elapsed+s.current.Elapsed-min(duration, window), 0)
	}
	if len(s.clips) == 1 && (!s.cfg.Rolling || duration <= window) {
		return s.clips[0].name, offset, nil
	}
	name, err := s.merge(ctx, duration)
	return name, offset, err
}

func (s *session) publish(ctx context.Context, path string) (domain.Take, error) {
	s.current.Ready = false
	s.current.Paused = false
	s.current.Finishing = true
	s.notify()
	name, offset, err := s.output(ctx)
	if err != nil {
		return domain.Take{}, err
	}
	if err = s.verify(ctx, name); err != nil {
		return domain.Take{}, err
	}
	if err = ctx.Err(); err != nil {
		return domain.Take{}, err
	}
	if err = os.Link(filepath.Join(s.dir, name), path); err != nil {
		return domain.Take{}, err
	}
	take := domain.Take{}
	for _, mark := range s.marks {
		if mark.At >= offset {
			mark.At -= offset
			take.Marks = append(take.Marks, mark)
		}
	}
	return take, nil
}

func (s *session) verify(ctx context.Context, name string) error {
	ctx, cancel := context.WithTimeout(ctx, 12*time.Second)
	defer cancel()
	cmd := av.FFprobe(ctx, "-v", "error", "-select_streams", "v:0", "-show_entries", "stream=duration,nb_frames",
		"-of", "csv=p=0", name)
	cmd.Dir = s.dir
	data, err := cmd.Output()
	if err != nil {
		return fmt.Errorf("verify recording: %w", errors.Join(ctx.Err(), err))
	}
	duration, frames, ok := strings.Cut(strings.TrimSpace(string(data)), ",")
	d, err := time.ParseDuration(duration + "s")
	n, parseErr := strconv.ParseInt(frames, 10, 64)
	if !ok || err != nil || parseErr != nil || d <= 0 || n <= 0 {
		return errors.New("invalid video stream")
	}
	return nil
}

func (s *session) merge(ctx context.Context, duration time.Duration) (string, error) {
	playlist := make([]string, 0, len(s.clips))
	for _, file := range s.clips {
		playlist = append(playlist, "file "+file.name+"\n")
	}
	if _, err := s.root.Lstat("merged.mp4"); !errors.Is(err, os.ErrNotExist) {
		return "", errors.New("merge recording: destination already exists or is unavailable")
	}
	if _, err := s.root.Lstat("clips.txt"); !errors.Is(err, os.ErrNotExist) {
		return "", errors.New("merge recording: playlist already exists or is unavailable")
	}
	s.merging = true
	if err := s.root.WriteFile("clips.txt", []byte(strings.Join(playlist, "")), 0600); err != nil {
		return "", fmt.Errorf("merge recording: %w", err)
	}
	args := []string{"-hide_banner", "-loglevel", "error", "-xerror", "-nostdin", "-n", "-f", "concat",
		"-safe", "1", "-i", "clips.txt"}
	if s.cfg.Rolling && duration > window {
		args = append(args, "-ss", fmt.Sprintf("%.6f", (duration-window).Seconds()), "-t", "30")
		args = append(args, encoding(s.cfg)...)
	} else {
		args = append(args, "-c", "copy")
	}
	ctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()
	cmd := av.FFmpeg(ctx, append(args, "-movflags", "+faststart", "merged.mp4")...)
	cmd.Dir = s.dir
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("merge recording: %w", errors.Join(ctx.Err(), err))
	}
	return "merged.mp4", nil
}
