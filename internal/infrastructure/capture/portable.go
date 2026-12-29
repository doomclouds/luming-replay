package capture

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/doomclouds/luming-replay/internal/domain"
)

func selectedScreen(cfg domain.Capture, screens []domain.Source) (domain.Rect, error) {
	source := cfg.Source
	source.Kind = domain.Display
	if !slices.Contains(screens, source) {
		return domain.Rect{}, errors.New("display changed, select it again")
	}
	area := domain.Rect{Width: source.Width, Height: source.Height}
	if cfg.Source.Kind == domain.Region {
		area = cfg.Area
	}
	area.Width -= area.Width % 2
	area.Height -= area.Height % 2
	return area, nil
}

func cursorFlag(enabled bool) string {
	if enabled {
		return "1"
	}
	return "0"
}

func x11Input(cfg domain.Capture, screens []domain.Source, audio []string) (input, error) {
	area, err := selectedScreen(cfg, screens)
	if err != nil {
		return input{}, err
	}
	target := fmt.Sprintf("%s+%d,%d", cfg.Source.Name, area.X, area.Y)
	size := fmt.Sprintf("%dx%d", area.Width, area.Height)
	video := input{
		args: []string{"-thread_queue_size", "128", "-f", "x11grab", "-framerate", strconv.Itoa(cfg.FPS),
			"-video_size", size, "-draw_mouse", cursorFlag(cfg.Cursor), "-i", target},
		filter: "[0:v]setsar=1",
	}
	if cfg.Audio == "" {
		return video, nil
	}
	if err = checkAudio(audio, cfg.Audio); err != nil {
		return input{}, err
	}
	video.args = append(video.args, "-thread_queue_size", "128", "-f", "pulse", "-i", cfg.Audio)
	video.audio = "1:a:0"
	return video, nil
}

func parsePulse(log string) ([]string, error) {
	var names []string
	found := false
	for line := range strings.SplitSeq(log, "\n") {
		line = strings.TrimSpace(line)
		if line == "Auto-detected sources for pulse:" {
			found = true
			continue
		}
		if !found {
			continue
		}
		name, _, ok := strings.Cut(strings.TrimPrefix(line, "* "), " [")
		if ok && name != "" && name != "default" && !strings.ContainsAny(name, " \t\r\x00") {
			names = append(names, name)
		}
	}
	if !found || strings.Contains(log, "Cannot list sources:") {
		return nil, errors.New("cannot enumerate PulseAudio inputs")
	}
	return names, nil
}

type avDevices struct {
	screens []string
	audio   []string
	indices []int
}

func parseAV(log string) (avDevices, error) {
	var devices avDevices
	var section string
	for line := range strings.SplitSeq(log, "\n") {
		prefix, value, ok := strings.Cut(strings.TrimSpace(line), "] ")
		if !ok || !strings.HasPrefix(strings.ToLower(prefix), "[avfoundation") {
			continue
		}
		switch value {
		case "AVFoundation video devices:", "AVFoundation audio devices:":
			section = value
		default:
			if err := devices.add(section, value); err != nil {
				return avDevices{}, err
			}
		}
	}
	if section != "AVFoundation audio devices:" {
		return avDevices{}, errors.New("cannot enumerate AVFoundation devices")
	}
	return devices, nil
}

func (d *avDevices) add(section, line string) error {
	number, name, ok := strings.Cut(strings.TrimPrefix(line, "["), "] ")
	if !ok || name == "" || !strings.HasPrefix(line, "[") {
		return nil
	}
	index, err := strconv.Atoi(number)
	if err != nil || index < 0 {
		return errors.New("invalid AVFoundation device index")
	}
	if section == "AVFoundation audio devices:" {
		d.audio = append(d.audio, name)
		d.indices = append(d.indices, index)
	}
	if section == "AVFoundation video devices:" && strings.HasPrefix(name, "Capture screen ") {
		if name != "Capture screen "+strconv.Itoa(len(d.screens)) {
			return errors.New("ambiguous AVFoundation screen selection")
		}
		d.screens = append(d.screens, name)
	}
	return nil
}

func macInput(cfg domain.Capture, screens []domain.Source, devices avDevices) (input, error) {
	area, err := selectedScreen(cfg, screens)
	if err != nil {
		return input{}, err
	}
	if !slices.Contains(devices.screens, cfg.Source.Name) {
		return input{}, errors.New("selected AVFoundation screen is unavailable")
	}
	audio := "none"
	video := input{}
	if cfg.Audio != "" {
		if err = checkAudio(devices.audio, cfg.Audio); err != nil {
			return input{}, err
		}
		audio = strconv.Itoa(devices.indices[slices.Index(devices.audio, cfg.Audio)])
		video.audio = "0:a:0"
	}
	video.args = []string{"-thread_queue_size", "128", "-f", "avfoundation", "-framerate", strconv.Itoa(cfg.FPS),
		"-capture_cursor", cursorFlag(cfg.Cursor), "-pixel_format", "bgra", "-i", cfg.Source.Name + ":" + audio}
	video.filter = fmt.Sprintf("[0:v]scale=%d:%d,crop=%d:%d:%d:%d:exact=1,setsar=1",
		cfg.Source.Width, cfg.Source.Height, area.Width, area.Height, area.X, area.Y)
	return video, nil
}
