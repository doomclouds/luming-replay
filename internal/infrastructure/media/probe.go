package media

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/doomclouds/luming-replay/internal/domain"
	"github.com/doomclouds/luming-replay/internal/infrastructure/av"
)

type Engine struct{ index videoIndex }

func ToolsAvailable() bool {
	ctx := context.Background()
	return av.FFprobe(ctx).Err == nil && av.FFmpeg(ctx).Err == nil
}

func New() *Engine {
	return &Engine{}
}

const containers = "mov,matroska,gif"

func local(path string) (string, error) {
	if path == "" || strings.HasPrefix(path, "//") || strings.HasPrefix(path, "\\\\") {
		return "", errors.New("expected a local file path")
	}
	absolute, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	if len(filepath.VolumeName(absolute)) > 2 {
		return "", errors.New("expected a local file path")
	}
	return absolute, nil
}

type metadata struct {
	Streams []stream `json:"streams"`
	Format  struct {
		Duration string `json:"duration"`
	} `json:"format"`
}

type stream struct {
	Type        string `json:"codec_type"`
	Width       int    `json:"width"`
	Height      int    `json:"height"`
	Duration    string `json:"duration"`
	Average     string `json:"avg_frame_rate"`
	Rate        string `json:"r_frame_rate"`
	Aspect      string `json:"sample_aspect_ratio"`
	Disposition struct {
		Cover int `json:"attached_pic"`
	} `json:"disposition"`
	SideData []struct {
		Rotation float64 `json:"rotation"`
	} `json:"side_data_list"`
}

func ratio(value, separator string) float64 {
	left, right, ok := strings.Cut(value, separator)
	if !ok {
		return 0
	}
	numerator, first := strconv.ParseFloat(left, 64)
	denominator, second := strconv.ParseFloat(right, 64)
	if first != nil || second != nil || numerator <= 0 || denominator <= 0 {
		return 0
	}
	return numerator / denominator
}

func (s stream) size() (int, int) {
	width, height := s.Width, s.Height
	if aspect := ratio(s.Aspect, ":"); aspect > 0 {
		width = int(math.Round(float64(width) * aspect))
	}
	for _, data := range s.SideData {
		if math.Mod(math.Abs(data.Rotation), 180) == 90 {
			return height, width
		}
	}
	return width, height
}

func (m metadata) clip(path string) (domain.Clip, error) {
	clip := domain.Clip{Path: path}
	var video stream
	for _, s := range m.Streams {
		if s.Type == "audio" {
			clip.Audio = true
		}
		if s.Type == "video" && s.Disposition.Cover == 0 && video.Type == "" {
			video = s
		}
	}
	if video.Type == "" {
		return domain.Clip{}, errors.New("no video track")
	}
	clip.Width, clip.Height = video.size()
	clip.FPS = cmp.Or(ratio(video.Average, "/"), ratio(video.Rate, "/"))
	duration, err := time.ParseDuration(video.Duration + "s")
	if err != nil {
		duration, err = time.ParseDuration(m.Format.Duration + "s")
	}
	clip.Duration, clip.Out = duration, duration
	if err != nil || !clip.ValidMedia() {
		return domain.Clip{}, domain.ErrMedia
	}
	return clip, nil
}

func (e *Engine) Probe(ctx context.Context, path string) (domain.Clip, error) {
	source, err := readSource(path)
	if err != nil {
		return domain.Clip{}, err
	}
	entries := "stream=codec_type,width,height,sample_aspect_ratio,avg_frame_rate,r_frame_rate,duration:" +
		"stream_disposition=attached_pic:stream_side_data=rotation:format=duration"
	options := []string{"-v", "error", "-show_entries", entries, "-of", "json"}
	command := av.FFprobe(ctx, append(options, source.args...)...)
	data, err := command.Output()
	err = verify(domain.Clip{Path: path, Version: source.version}, err)
	if err != nil {
		return domain.Clip{}, fmt.Errorf("probe video: %w", errors.Join(ctx.Err(), err))
	}
	var result metadata
	if err = json.Unmarshal(data, &result); err != nil {
		return domain.Clip{}, err
	}
	clip, err := result.clip(path)
	clip.Version = source.version
	return clip, err
}
