package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestProfileLockRelease(t *testing.T) {
	dir := t.TempDir()
	for range 5 {
		dir = filepath.Join(dir, strings.Repeat("本机 配置", 12))
	}
	first := mustLockProfile(t, dir)
	duplicate, err := lockProfile(dir)
	if closeErr := first.Close(); closeErr != nil {
		t.Fatal(closeErr)
	}
	if duplicate != nil {
		if closeErr := duplicate.Close(); closeErr != nil {
			t.Fatal(closeErr)
		}
		t.Fatal("another process can open the same profile")
	}
	if err != nil {
		t.Fatal("contention should return the existing instance", err)
	}
	reopened := mustLockProfile(t, dir)
	if err = reopened.Close(); err != nil {
		t.Fatal(err)
	}
}

func mustLockProfile(t *testing.T, dir string) *os.File {
	t.Helper()
	lock, err := lockProfile(dir)
	if err != nil || lock == nil {
		t.Fatal("could not lock profile", err)
	}
	return lock
}

func TestProfileLockRejectsInvalidFile(t *testing.T) {
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, profileLockFile), 0700); err != nil {
		t.Fatal(err)
	}
	file, err := lockProfile(dir)
	if file != nil {
		if closeErr := file.Close(); closeErr != nil {
			t.Fatal(closeErr)
		}
		t.Fatal("directory accepted as a lock file")
	}
	if err == nil {
		t.Fatal("invalid lock file mistaken for contention")
	}
}
