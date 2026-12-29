package integration_test

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"image"
	"image/jpeg"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/doomclouds/luming-replay/internal/application"
	"github.com/doomclouds/luming-replay/internal/domain"
)

type evidence struct {
	Format, Locale, Question string
	InNS, OutNS, AtNS        int64
	Frames                   []struct {
		TimeNS int64
		SHA256 string
	}
}

func TestHandoffAtDisplayedFrame(t *testing.T) {
	path := video(t)
	withWorkspace(t, t.TempDir(), func(w *application.Workspace) {
		clip := importVideo(t, w, path)
		pkg, err := w.Share(t.Context(), clip, 999*time.Millisecond,
			domain.Feedback{Locale: "en", Message: "Check this frame"})
		if err != nil {
			t.Fatal(err)
		}
		var proof evidence
		if err = json.Unmarshal(read(t, filepath.Join(pkg.Dir, "evidence.json")), &proof); err != nil {
			t.Fatal(err)
		}
		at := 950 * time.Millisecond
		if proof.AtNS != int64(at) {
			t.Fatalf("expected 950ms not following 1s frame: %+v", proof)
		}
		for i, sample := range proof.Frames {
			if sample.TimeNS == int64(at) {
				checkFrame(t, read(t, filepath.Join(pkg.Dir, fmt.Sprintf("frame-%d.jpg", i+1))), at)
				return
			}
		}
		t.Fatal("missing displayed frame")
	})
}

func TestLocalHandoff(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "本地 资料库")
	path := video(t)
	withWorkspace(t, dir, func(w *application.Workspace) {
		c := importVideo(t, w, path)
		c.In, c.Out = 500*time.Millisecond, 1500*time.Millisecond
		if err := w.Edit(c); err != nil {
			t.Fatal(err)
		}
	})
	withWorkspace(t, dir, func(w *application.Workspace) {
		c := w.All()[0]
		feedback := domain.Feedback{Message: "颜色何时改变？", Locale: "zh-Hans"}
		if _, err := w.Share(t.Context(), c, c.In-1, feedback); err == nil {
			t.Fatal("shared a time outside the selection")
		}
		ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
		defer cancel()
		pkg, err := w.Share(ctx, c, time.Second, feedback)
		if err != nil {
			t.Fatal(err)
		}
		if filepath.Dir(pkg.Dir) != filepath.Join(dir, "交接 资料") || !strings.Contains(pkg.Prompt, pkg.Dir) {
			t.Fatalf("invalid local package: %+v", pkg)
		}
		checkEvidence(t, pkg.Dir, path, feedback)
	})
}

func checkEvidence(t *testing.T, dir, path string, feedback domain.Feedback) {
	t.Helper()
	manifest := read(t, filepath.Join(dir, "evidence.json"))
	var e evidence
	if err := json.Unmarshal(manifest, &e); err != nil {
		t.Fatal(err)
	}
	if e.Format != "luming-replay-feedback-1" || e.Locale != feedback.Locale || e.Question != feedback.Message {
		t.Fatalf("manifest metadata: %+v", e)
	}
	if e.InNS != 500000000 || e.OutNS != 1500000000 || e.AtNS != 1000000000 {
		t.Fatalf("selection: %+v", e)
	}
	if bytes.Contains(manifest, []byte(path)) {
		t.Fatal("manifest exposes the original path")
	}
	checkSummary(t, dir, path, e)
}

func checkSummary(t *testing.T, dir, path string, e evidence) {
	t.Helper()
	summary := string(read(t, filepath.Join(dir, "question.txt")))
	if !strings.Contains(summary, e.Question) || !strings.Contains(summary, "[500ms, 1.5s)") ||
		strings.Contains(summary, path) {
		t.Fatalf("summary: %s", summary)
	}
	checkFrames(t, dir, summary, e)
}

func checkFrames(t *testing.T, dir, summary string, e evidence) {
	t.Helper()
	times := []time.Duration{
		500 * time.Millisecond, 750 * time.Millisecond, time.Second, 1250 * time.Millisecond, 1450 * time.Millisecond,
	}
	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) != len(times)+2 || len(e.Frames) != len(times) {
		t.Fatalf("unexpected package contents: %v: %v", entries, err)
	}
	for i, frame := range e.Frames {
		if frame.TimeNS != int64(times[i]) || !strings.Contains(summary, times[i].String()) {
			t.Fatalf("frame %d timestamp: %+v", i+1, frame)
		}
		data := read(t, filepath.Join(dir, fmt.Sprintf("frame-%d.jpg", i+1)))
		if fmt.Sprintf("%x", sha256.Sum256(data)) != frame.SHA256 {
			t.Fatalf("frame %d digest mismatch", i+1)
		}
		checkFrame(t, data, times[i])
	}
}

func checkFrame(t *testing.T, data []byte, at time.Duration) {
	t.Helper()
	img, err := jpeg.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	if img.Bounds() != image.Rect(0, 0, 800, 450) {
		t.Fatalf("unexpected frame size: %v", img.Bounds())
	}
	red, _, blue, _ := img.At(400, 225).RGBA()
	if at < time.Second && red < 55000 || at >= time.Second && blue < 55000 {
		t.Fatalf("wrong color at %s: red %d blue %d", at, red, blue)
	}
}
