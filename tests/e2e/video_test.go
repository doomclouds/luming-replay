package e2e

import (
	"context"
	"encoding/json"
	"os/exec"
	"path/filepath"
	"strconv"
	"testing"
	"time"
)

const (
	sampleWidth    = 64
	sampleHeight   = 36
	frameSize      = sampleWidth * sampleHeight * 3
	syntheticVideo = "testsrc2=size=640x360:rate=30"
	clipName       = "合成 短片"
	clipFile       = clipName + ".mp4"
)

func mediaCommand(t *testing.T, cmd *exec.Cmd) []byte {
	t.Helper()
	data, err := cmd.Output()
	if err != nil {
		t.Fatalf("%s failed: %v", filepath.Base(cmd.Path), err)
	}
	return data
}

func syntheticClip(t *testing.T, dir string) string {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "ffmpeg", "-nostdin", "-hide_banner", "-loglevel", "error",
		"-f", "lavfi", "-i", syntheticVideo, "-t", "3", "-an", "-c:v", "libx264", "-threads", "1",
		"-pix_fmt", "yuv420p", clipFile)
	cmd.Dir = dir
	mediaCommand(t, cmd)
	return filepath.Join(dir, clipFile)
}

func TestSyntheticClip(t *testing.T) {
	dir := t.TempDir()
	syntheticClip(t, dir)
	checkVideo(t, dir)
}

func checkVideo(t *testing.T, dir string) {
	t.Helper()
	var probe struct {
		Streams []struct {
			Width, Height int
			Duration      string
			Frames        string `json:"nb_read_frames"`
		}
	}
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()
	probeCmd := exec.CommandContext(ctx, "ffprobe", "-v", "error", "-protocol_whitelist", "file",
		"-select_streams", "v:0",
		"-count_frames", "-show_entries", "stream=width,height,duration,nb_read_frames", "-of", "json", clipFile)
	probeCmd.Dir = dir
	data := mediaCommand(t, probeCmd)
	if err := json.Unmarshal(data, &probe); err != nil {
		t.Fatal(err)
	}
	if len(probe.Streams) != 1 {
		t.Fatalf("missing video stream: %+v", probe)
	}
	stream := probe.Streams[0]
	duration, err := strconv.ParseFloat(stream.Duration, 64)
	if err != nil || duration < 1 {
		t.Fatalf("short or invalid video: %+v", stream)
	}
	frames, err := strconv.Atoi(stream.Frames)
	if err != nil || frames < 10 || stream.Width < 320 || stream.Height < 180 {
		t.Fatalf("invalid video: %+v", stream)
	}
	t.Logf("video %dx%d, %.2fs, %d decoded frames", stream.Width, stream.Height, duration, frames)
	decode := exec.CommandContext(ctx, "ffmpeg", "-nostdin", "-loglevel", "error", "-protocol_whitelist", "file",
		"-i", clipFile,
		"-an", "-vf", "fps=5,scale=64:36", "-frames:v", "20", "-pix_fmt", "rgb24", "-f", "rawvideo", "-")
	decode.Dir = dir
	checkMotion(t, mediaCommand(t, decode))
}

func hasColorBars(frame []byte) bool {
	const stripes = 6
	matches := 0
	for y := 5; y < sampleHeight-5; y++ {
		for col := range stripes {
			x := (2*col + 1) * sampleWidth / (2 * stripes)
			i := 3 * (y*sampleWidth + x)
			mask := 0
			for channel := range 3 {
				if frame[i+channel] > 128 {
					mask |= 1 << channel
				}
			}
			if mask == col+1 {
				matches++
			}
		}
	}
	return matches*4 >= stripes*(sampleHeight-10)*3
}

func checkMotion(t *testing.T, samples []byte) {
	t.Helper()
	if len(samples) < 5*frameSize || len(samples)%frameSize != 0 {
		t.Fatalf("unexpected decoded bytes: %d", len(samples))
	}
	first := samples[:frameSize]
	if !hasColorBars(first) {
		t.Fatal("video does not show the synthetic window pattern")
	}
	var changed int
	for offset := frameSize; offset < len(samples); offset += frameSize {
		var differences int
		for i, value := range samples[offset : offset+frameSize] {
			delta := int(value) - int(first[i])
			if delta > 40 || delta < -40 {
				differences++
			}
		}
		changed = max(changed, differences)
	}
	if changed < 100 {
		t.Fatalf("static video: only %d channels changed", changed)
	}
	t.Logf("motion in %d channels across %d sampled frames", changed, len(samples)/frameSize)
}
