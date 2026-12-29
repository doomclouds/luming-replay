package capture

import (
	"context"
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"

	"github.com/doomclouds/luming-replay/internal/domain"
)

func TestPublishedAfterCleanupFailure(t *testing.T) {
	r, cfg := synthetic()
	dir := t.TempDir()
	output := filepath.Join(dir, "recording.mp4")
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	commands := make(chan domain.Command, 2)
	var locked *os.File
	var lockErr error
	stopSent := false
	take, err := r.Record(ctx, cfg, output, commands, func(p domain.Progress) {
		switch {
		case p.Finishing && locked == nil && lockErr == nil:
			locked, lockErr = lockSegment(dir)
		case p.Ready && !stopSent:
			stopSent = true
			commands <- domain.Flag
			commands <- domain.Stop
		}
	})
	checkLock(t, locked, lockErr)
	if err == nil || !take.Published || len(take.Marks) != 1 {
		t.Fatalf("lost committed recording on cleanup failure: %+v %v", take, err)
	}
	if duration(t, output) <= 0 {
		t.Fatal("failed to access saved video")
	}
}

func checkLock(t *testing.T, locked *os.File, lockErr error) {
	t.Helper()
	if lockErr != nil || locked == nil {
		t.Fatalf("failed to lock capture input: %v", lockErr)
	}
	if closeErr := locked.Close(); closeErr != nil {
		t.Fatal(closeErr)
	}
}

func lockSegment(dir string) (*os.File, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	if len(entries) != 1 {
		return nil, os.ErrNotExist
	}
	path := filepath.Join(dir, entries[0].Name(), "take-00000000-0.mp4")
	name, err := syscall.UTF16PtrFromString(path)
	if err != nil {
		return nil, err
	}
	handle, err := syscall.CreateFile(name, syscall.GENERIC_READ, syscall.FILE_SHARE_READ, nil,
		syscall.OPEN_EXISTING, 0, 0)
	if err != nil {
		return nil, err
	}
	return os.NewFile(uintptr(handle), path), nil
}
