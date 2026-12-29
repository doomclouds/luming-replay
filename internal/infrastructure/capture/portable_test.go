package capture

import (
	"context"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/doomclouds/luming-replay/internal/domain"
	"github.com/doomclouds/luming-replay/internal/infrastructure/av"
)

func TestX11Input(t *testing.T) {
	_, cfg := synthetic()
	cfg.Source.Name = ":4.1"
	screens := []domain.Source{cfg.Source}
	cfg.Source.Kind = domain.Region
	cfg.Area = domain.Rect{X: 5, Y: 7, Width: 119, Height: 85}
	cfg.Cursor = false
	video, err := x11Input(cfg, screens, nil)
	if err != nil || video.audio != "" || strings.Contains(strings.Join(video.args, " "), "pulse") {
		t.Fatal("unexpected audio", err)
	}
	if !strings.Contains(strings.Join(video.args, " "), "-video_size 118x84 -draw_mouse 0 -i :4.1+5,7") {
		t.Fatal(video.args)
	}
	cfg.Source.Handle++
	if _, err = x11Input(cfg, screens, nil); err == nil {
		t.Fatal("stale display accepted")
	}
}

func TestPulseInput(t *testing.T) {
	_, cfg := synthetic()
	cfg.Source.Name = ":4.1"
	screens := []domain.Source{cfg.Source}
	names, err := parsePulse(`Auto-detected sources for pulse:
* alsa_input.usb [Microphone] (audio)
  alsa_output.monitor [Loopback] (audio)`)
	if err != nil || !slices.Equal(names, []string{"alsa_input.usb", "alsa_output.monitor"}) {
		t.Fatal(names, err)
	}
	cfg.Audio = names[1]
	video, err := x11Input(cfg, screens, names)
	if err != nil || video.audio != "1:a:0" || video.args[len(video.args)-1] != cfg.Audio {
		t.Fatal("incorrect PulseAudio mapping", err)
	}

}

const avListing = `[AVFoundation indev @ 0x0] AVFoundation video devices:
[AVFoundation indev @ 0x0] [0] Camera
[AVFoundation indev @ 0x0] [1] Capture screen 0
[AVFoundation indev @ 0x0] [2] Capture screen 1
[AVFoundation indev @ 0x0] AVFoundation audio devices:
[AVFoundation indev @ 0x0] [0] Mic
[AVFoundation indev @ 0x0] [1] USB`

func TestAVFoundationInput(t *testing.T) {
	devices, err := parseAV(avListing)
	if err != nil || !slices.Equal(devices.screens, []string{"Capture screen 0", "Capture screen 1"}) {
		t.Fatal(devices, err)
	}
	_, cfg := synthetic()
	cfg.Source.Name = devices.screens[1]
	screens := []domain.Source{cfg.Source}
	video, err := macInput(cfg, screens, devices)
	if err != nil || video.audio != "" || video.args[len(video.args)-1] != "Capture screen 1:none" {
		t.Fatal("invalid video-only AVFoundation arguments", err)
	}
	cfg.Audio = "USB"
	video, err = macInput(cfg, screens, devices)
	if err != nil || video.audio != "0:a:0" || video.args[len(video.args)-1] != "Capture screen 1:1" {
		t.Fatal("invalid AVFoundation audio selection", err)
	}
}

func TestRejectCamera(t *testing.T) {
	devices, err := parseAV(avListing)
	if err != nil {
		t.Fatal(err)
	}
	_, cfg := synthetic()
	cfg.Source.Name = "Camera"
	if _, err = macInput(cfg, []domain.Source{cfg.Source}, devices); err == nil {
		t.Fatal("camera accepted as a display")
	}
	if _, err = parseAV(strings.Replace(avListing, "Camera", "Capture screen 0", 1)); err == nil {
		t.Fatal("ambiguous screen name accepted")
	}
}

func TestMacRegionFilter(t *testing.T) {
	devices, err := parseAV(avListing)
	if err != nil {
		t.Fatal(err)
	}
	_, cfg := synthetic()
	cfg.Source.Name = devices.screens[0]
	screens := []domain.Source{cfg.Source}
	cfg.Source.Kind = domain.Region
	cfg.Area = domain.Rect{X: 5, Y: 7, Width: 119, Height: 85}
	video, err := macInput(cfg, screens, devices)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	cmd := av.FFmpeg(ctx, "-v", "error", "-f", "lavfi", "-i", "testsrc2=size=256x192:rate=30:duration=0.1",
		"-filter_complex", video.filter+",fps=30[v]", "-map", "[v]", "-c:v", "libx264",
		"-pix_fmt", "yuv420p", "-f", "null", "-")
	if data, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("region filter failed: %v %s", err, data)
	}
}

func TestScreenOnlyOptions(t *testing.T) {
	r, cfg := synthetic()
	for _, option := range []domain.Capture{
		{Source: domain.Source{Kind: domain.Window, Handle: 1, PID: 1, Width: 128, Height: 96},
			FPS: 30, Encoder: domain.Software},
		{Source: cfg.Source, FPS: 30, Encoder: domain.Software, Clicks: true},
		{Source: cfg.Source, FPS: 30, Encoder: domain.Intel},
	} {
		if _, err := r.prepare(t.Context(), option); err == nil {
			t.Fatal("unsupported option accepted", option)
		}
	}
}
