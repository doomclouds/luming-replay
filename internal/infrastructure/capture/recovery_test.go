package capture

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/doomclouds/luming-replay/internal/domain"
)

func interrupted(t *testing.T, rolling bool) (string, error) {
	t.Helper()
	r, cfg := synthetic()
	cfg.Rolling = rolling
	dir := t.TempDir()
	output := filepath.Join(dir, "recording.mp4")
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()
	commands := make(chan domain.Command, 2)
	vanished := errors.New("selected source disappeared")
	var pauseSent, resumeSent bool
	_, err := r.Record(ctx, cfg, output, commands, func(p domain.Progress) {
		if p.Paused && !resumeSent {
			resumeSent = true
			r.desktop.prepare = func(context.Context, domain.Capture) (input, error) { return input{}, vanished }
			commands <- domain.Resume
			return
		}
		if p.Ready && !pauseSent {
			pauseSent = true
			commands <- domain.Pause
		}
	})
	if !errors.Is(err, vanished) {
		t.Fatalf("missing original source error: %v", err)
	}
	if _, statErr := os.Stat(output); !errors.Is(statErr, os.ErrNotExist) {
		t.Fatalf("published interrupted recording: %v", statErr)
	}
	return dir, err
}

func TestCaptureRecovery(t *testing.T) {
	dir, err := interrupted(t, false)
	root := recoveryDir(t, dir, err)
	checkCleanup(t, root, 1)
	path := filepath.Join(root, "take-00000000-0.mp4")
	if duration(t, path) <= 0 {
		t.Fatal("missing playable first segment")
	}
}

func TestRollingFailureCleanup(t *testing.T) {
	dir, err := interrupted(t, true)
	if strings.Contains(err.Error(), dir) {
		t.Fatal("rolling failure disclosed a staging path")
	}
	checkCleanup(t, dir, 0)
}

func recoveryDir(t *testing.T, dir string, err error) string {
	t.Helper()
	entries, readErr := os.ReadDir(dir)
	if readErr != nil || len(entries) != 1 || !entries[0].IsDir() {
		t.Fatalf("missing recovery directory: %v %v", entries, readErr)
	}
	path := filepath.Join(dir, entries[0].Name())
	if !strings.HasPrefix(entries[0].Name(), ".luming-replay-recovery-") || !strings.Contains(err.Error(), path) {
		t.Fatalf("missing recovery path: %v", err)
	}
	return path
}

func blockMerge(t *testing.T, dir string) {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) != 1 {
		t.Fatalf("missing active directory: %v %v", entries, err)
	}
	path := filepath.Join(dir, entries[0].Name(), "merged.mp4")
	if err = os.WriteFile(path, []byte("invalid merged output"), 0600); err != nil {
		t.Fatal(err)
	}
}

func TestCaptureMergeFailure(t *testing.T) {
	r, cfg := synthetic()
	dir := t.TempDir()
	output := filepath.Join(dir, "recording.mp4")
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()
	commands := make(chan domain.Command, 2)
	var pauseSent, resumeSent, stopSent bool
	react := func(p domain.Progress) {
		switch {
		case p.Paused && !resumeSent:
			resumeSent = true
			blockMerge(t, dir)
			commands <- domain.Resume
		case p.Ready && !pauseSent:
			pauseSent = true
			commands <- domain.Pause
		case p.Ready && !p.Paused && resumeSent && !stopSent:
			stopSent = true
			commands <- domain.Stop
		}
	}
	_, err := r.Record(ctx, cfg, output, commands, react)
	checkMergeError(t, dir, err)
}

func checkMergeError(t *testing.T, dir string, err error) {
	t.Helper()
	if err == nil || !strings.Contains(err.Error(), "merge recording") {
		t.Fatalf("expected failed merge: %v", err)
	}
	root := recoveryDir(t, dir, err)
	checkMergeFailure(t, root)
}

func checkMergeFailure(t *testing.T, root string) {
	t.Helper()
	checkCleanup(t, root, 3)
	opened, openErr := os.OpenRoot(root)
	if openErr != nil {
		t.Fatal(openErr)
	}
	merged, readErr := opened.ReadFile("merged.mp4")
	if closeErr := opened.Close(); closeErr != nil {
		t.Fatal(closeErr)
	}
	if readErr != nil || string(merged) != "invalid merged output" {
		t.Fatalf("existing merge target was changed: %v", readErr)
	}
	for _, name := range []string{"take-00000000-0.mp4", "take-00000001-0.mp4"} {
		if duration(t, filepath.Join(root, name)) <= 0 {
			t.Fatal("missing playable input", name)
		}
	}
}
