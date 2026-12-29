package e2e

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"image/jpeg"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const question = "指出变化的色块"

func readEvidence(t *testing.T, dir, name string) []byte {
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
	return data
}

func (f *fixture) verifyRecording(annotation string) string {
	t := f.t
	t.Helper()
	base := filepath.Dir(f.storePath())
	var clips []struct {
		Title, Path, Source string
		Marks               []struct{ Text string }
	}
	if err := json.Unmarshal(readEvidence(t, base, "library.json"), &clips); err != nil {
		t.Fatal(err)
	}
	if len(clips) != 1 || clips[0].Source != "window" || clips[0].Title == "" {
		t.Fatal("expected one saved window recording")
	}
	clip := clips[0]
	if len(clip.Marks) != 1 || clip.Marks[0].Text != annotation {
		t.Fatal("recording annotation missing from library")
	}
	if filepath.Base(clip.Title) != clip.Title || clip.Path != filepath.Join(base, "Recordings", clip.Title+".mp4") {
		t.Fatal("recording outside isolated library")
	}
	dir := t.TempDir()
	if err := os.Link(clip.Path, filepath.Join(dir, clipFile)); err != nil {
		t.Fatal(err)
	}
	checkVideo(t, dir)
	return clip.Title
}

func (f *fixture) verifyHandoff() {
	t := f.t
	t.Helper()
	parent := filepath.Join(filepath.Dir(f.storePath()), "handoff")
	dirs, err := os.ReadDir(parent)
	if err != nil || len(dirs) != 1 || !dirs[0].IsDir() {
		t.Fatalf("expected one handoff directory: %v", err)
	}
	dir := filepath.Join(parent, dirs[0].Name())
	summary := readEvidence(t, dir, "question.txt")
	if !bytes.Contains(summary, []byte(question)) || bytes.Contains(summary, []byte(f.profile)) {
		t.Fatal("incorrect or identifying handoff summary")
	}
	verifyManifest(t, dir)
	if out := os.Getenv("LUMING_REPLAY_EVIDENCE"); out != "" {
		root, openErr := os.OpenRoot(out)
		if openErr != nil {
			t.Fatal(openErr)
		}
		err = errors.Join(os.CopyFS(filepath.Join(root.Name(), "handoff"), os.DirFS(dir)), root.Close())
		if err != nil {
			t.Fatal(err)
		}
	}
}

type manifest struct {
	Format, Locale, Question string
	InNS, OutNS, AtNS        int64
	Frames                   []struct {
		TimeNS int64
		SHA256 string
	}
}

func (evidence manifest) check(t *testing.T) {
	t.Helper()
	if evidence.Format != "luming-replay-feedback-1" || evidence.Question != question || evidence.Locale != "zh-Hans" {
		t.Fatal("handoff identity or locale mismatch")
	}
	if len(evidence.Frames) < 2 || len(evidence.Frames) > 5 {
		t.Fatal("missing or excess handoff samples")
	}
	if evidence.InNS < 0 || evidence.AtNS < evidence.InNS || evidence.AtNS >= evidence.OutNS {
		t.Fatal("invalid handoff selection")
	}
}

func verifyManifest(t *testing.T, dir string) {
	t.Helper()
	var evidence manifest
	data := readEvidence(t, dir, "evidence.json")
	if err := json.Unmarshal(data, &evidence); err != nil {
		t.Fatal(err)
	}
	evidence.check(t)
	previous := evidence.InNS - 1
	for i, frame := range evidence.Frames {
		if frame.TimeNS <= previous || frame.TimeNS >= evidence.OutNS {
			t.Fatal("handoff times are not ordered")
		}
		verifyFrame(t, dir, i+1, frame.SHA256)
		previous = frame.TimeNS
	}
	t.Logf("verified %d handoff JPEGs", len(evidence.Frames))
}

func verifyFrame(t *testing.T, dir string, index int, digest string) {
	t.Helper()
	data := readEvidence(t, dir, fmt.Sprintf("frame-%d.jpg", index))
	if !strings.EqualFold(fmt.Sprintf("%x", sha256.Sum256(data)), digest) {
		t.Fatalf("mismatched hash for frame %d", index)
	}
	img, err := jpeg.Decode(bytes.NewReader(data))
	if err != nil || img.Bounds().Empty() {
		t.Fatalf("invalid handoff frame %d: %v", index, err)
	}
}
