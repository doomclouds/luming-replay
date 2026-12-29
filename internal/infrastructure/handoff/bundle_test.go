package handoff_test

import (
	"context"
	"encoding/json/v2"
	"errors"
	"image"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/doomclouds/luming-replay/internal/domain"
	"github.com/doomclouds/luming-replay/internal/infrastructure/handoff"
)

type recorder struct {
	times  []time.Duration
	points []time.Duration
	fail   bool
}

func (r *recorder) SelectionFrame(_ context.Context, clip domain.Clip, at time.Duration,
	width int) (*image.RGBA, time.Duration, error) {
	if at < clip.In || at >= clip.Out || width > 800 {
		return nil, 0, errors.New("outside share boundary")
	}
	r.times = append(r.times, at)
	if r.fail && len(r.times) > 1 {
		return nil, 0, errors.New("capture failed")
	}
	if len(r.points) > 0 {
		index, _ := slices.BinarySearch(r.points, at)
		at = r.points[min(index, len(r.points)-1)]
	}
	return image.NewRGBA(image.Rect(0, 0, 24, 18)), at, nil
}

func sample() domain.Clip {
	return domain.Clip{Path: "private-video.mp4", Title: "private-title", Source: "private-source",
		Duration: 10 * time.Second, In: 2 * time.Second, Out: 8 * time.Second, FPS: 25,
		Marks: []domain.Mark{{At: time.Second, Text: "private-note"}}}
}

func bundle(t *testing.T, parent string, frames *recorder, clip domain.Clip, locale string) domain.Package {
	t.Helper()
	feedback := domain.Feedback{Locale: locale, Message: "Why does this flash?"}
	result, err := handoff.New(parent, frames).Bundle(t.Context(), clip, clip.Out-(clip.Out-clip.In)/2, feedback)
	if err != nil {
		t.Fatal(err)
	}
	return result
}

func read(t *testing.T, dir, name string) string {
	t.Helper()
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	data, err := root.ReadFile(name)
	if closeErr := root.Close(); closeErr != nil {
		t.Fatal(closeErr)
	}
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func TestBundleScope(t *testing.T) {
	parent := t.TempDir()
	clip := sample()
	frames := &recorder{}
	result := bundle(t, parent, frames, clip, "zh-Hans")
	if len(frames.times) != 5 || !slices.Contains(frames.times, 5*time.Second) {
		t.Fatal(frames.times)
	}
	if !strings.Contains(result.Prompt, "只读") || strings.Contains(result.Prompt, "private") {
		t.Fatal(result.Prompt)
	}
	text := checkPackage(t, result)
	clip.Out = clip.In + time.Nanosecond
	short := &recorder{}
	second := bundle(t, parent, short, clip, "en")
	if len(short.times) != 1 || second.Dir == result.Dir || !strings.Contains(second.Prompt, "Review only") {
		t.Fatal(short.times, second)
	}
	if read(t, result.Dir, "question.txt") != text {
		t.Fatal("overwritten package")
	}
}

func checkPackage(t *testing.T, result domain.Package) string {
	t.Helper()
	entries, err := os.ReadDir(result.Dir)
	if err != nil || len(entries) != 7 {
		t.Fatal(entries, err)
	}
	for _, entry := range entries {
		data := read(t, result.Dir, entry.Name())
		if strings.Contains(data, "private") || len(data) > 1<<20 {
			t.Fatal(entry.Name())
		}
	}
	text := read(t, result.Dir, "question.txt")
	if !strings.Contains(text, "5s") || !strings.Contains(text, "Why does this flash?") {
		t.Fatal(text)
	}
	return text
}

func TestHalfOpenFrameRange(t *testing.T) {
	clip := sample()
	clip.In += time.Millisecond
	clip.Out = clip.In + 120*time.Millisecond
	points := []time.Duration{2040 * time.Millisecond, 2080 * time.Millisecond, 2120 * time.Millisecond}
	frames := &recorder{points: points}
	feedback := domain.Feedback{Locale: "en", Message: "Issue"}
	bridge := handoff.New(t.TempDir(), frames)
	result, err := bridge.Bundle(t.Context(), clip, clip.Out, feedback)
	if err != nil {
		t.Fatal(err)
	}
	checkFrameTimes(t, result, points)
	clip.Out = clip.In + time.Millisecond
	if _, err = bridge.Bundle(t.Context(), clip, clip.In, feedback); err == nil {
		t.Fatal("selected an out-of-range frame")
	}
}

func checkFrameTimes(t *testing.T, result domain.Package, want []time.Duration) {
	t.Helper()
	var manifest struct {
		Frames []struct {
			TimeNS int64 `json:"timeNs"`
		} `json:"frames"`
	}
	if err := json.Unmarshal([]byte(read(t, result.Dir, "evidence.json")), &manifest); err != nil {
		t.Fatal(err)
	}
	got := make([]time.Duration, len(manifest.Frames))
	for i, frame := range manifest.Frames {
		got[i] = time.Duration(frame.TimeNS)
	}
	if !slices.Equal(got, want) {
		t.Fatal(got, want)
	}
	entries, err := os.ReadDir(result.Dir)
	if err != nil || len(entries) != len(want)+2 {
		t.Fatal(entries, err)
	}
}

func TestFrameBoundary(t *testing.T) {
	clip := sample()
	clip.In += time.Millisecond
	clip.Out = clip.In + 13*time.Millisecond
	points := []time.Duration{clip.In + time.Millisecond, clip.In + 9*time.Millisecond}
	result := bundle(t, t.TempDir(), &recorder{points: points}, clip, "en")
	checkFrameTimes(t, result, points)
	summary := read(t, result.Dir, "question.txt")
	for _, point := range points {
		if !strings.Contains(summary, point.String()) {
			t.Fatal(summary)
		}
	}
	for _, bad := range []time.Duration{clip.In - 1, clip.Out} {
		parent := t.TempDir()
		bridge := handoff.New(parent, &recorder{points: []time.Duration{bad}})
		if _, err := bridge.Bundle(t.Context(), clip, clip.In, domain.Feedback{Message: "Issue"}); err == nil {
			t.Fatal("accepted PTS", bad)
		}
		entries, err := os.ReadDir(parent)
		if err != nil || len(entries) != 0 {
			t.Fatal(entries, err)
		}
	}
}

func TestSourcePathSpelling(t *testing.T) {
	clip := sample()
	clip.Path = `C:\素材 目录\A.mp4`
	parent := t.TempDir()
	frames := &recorder{}
	bridge := handoff.New(parent, frames)
	for _, message := range []string{
		"问题出在 c:/素材 目录/a.MP4",
		"请看「C:/./素材 目录//./a.mp4」",
		`C:\素材 目录/.\A.mp4`,
	} {
		if _, err := bridge.Bundle(t.Context(), clip, clip.In, domain.Feedback{Message: message}); err == nil {
			t.Fatal("accepted source path", message)
		}
	}
	entries, err := os.ReadDir(parent)
	if err != nil || len(entries) != 0 || len(frames.times) != 0 {
		t.Fatal(entries, err)
	}
}

func TestUnrelatedPathsPreserved(t *testing.T) {
	clip := sample()
	clip.Path = "/素材/A.mp4"
	message := `请对比 /素材/a.mp4 与 C:\素材\A.mp4，保留 ./ 原文。`
	result, err := handoff.New(t.TempDir(), &recorder{}).Bundle(t.Context(), clip, clip.In,
		domain.Feedback{Message: message})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(read(t, result.Dir, "question.txt"), message) {
		t.Fatal("changed question")
	}
}

func TestBundleFailure(t *testing.T) {
	parent := t.TempDir()
	clip := sample()
	bridge := handoff.New(parent, &recorder{fail: true})
	for _, feedback := range []domain.Feedback{{Message: clip.Path}, {Message: "   "}, {Message: "capture error"}} {
		if _, err := bridge.Bundle(t.Context(), clip, clip.In, feedback); err == nil {
			t.Fatal("invalid export succeeded")
		}
	}
	entries, err := os.ReadDir(parent)
	if err != nil || len(entries) != 0 {
		t.Fatal(entries, err)
	}
}
