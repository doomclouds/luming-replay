package storage_test

import (
	"errors"
	"os"
	"testing"

	"github.com/doomclouds/luming-replay/internal/domain"
	"github.com/doomclouds/luming-replay/internal/infrastructure/storage"
)

func TestRejectDamagedFile(t *testing.T) {
	store, root := openStore(t)
	const path = "library.json"
	for _, bad := range []string{"", "null", "[", "[{}]", "[{\"ID\":\"x\"}]", "[{\"ID\":\"x\",\"ID\":\"y\"}]"} {
		if err := root.WriteFile(path, []byte("[]"), 0600); err != nil {
			t.Fatal(err)
		}
		if _, err := store.Load(); err != nil {
			t.Fatal(err)
		}
		if err := root.WriteFile(path, []byte(bad), 0600); err != nil {
			t.Fatal(err)
		}
		if _, err := store.Load(); err == nil {
			t.Errorf("accepted %q", bad)
		}
		if err := store.Save([]domain.Clip{}); err == nil {
			t.Errorf("overwrote %q", bad)
		}
		got, readErr := root.ReadFile(path)
		if readErr != nil || string(got) != bad {
			t.Fatalf("changed original file %v", readErr)
		}
	}
}

func TestRejectStaleSave(t *testing.T) {
	store, root := openStore(t)
	if _, err := store.Load(); err != nil {
		t.Fatal(err)
	}
	const path = "library.json"
	if err := store.Save([]domain.Clip{}); err != nil {
		t.Fatal(err)
	}
	const newer = "[]\n"
	if err := root.WriteFile(path, []byte(newer), 0600); err != nil {
		t.Fatal(err)
	}
	if err := store.Save([]domain.Clip{}); err == nil {
		t.Fatal("overwrote newer file")
	}
	data, err := root.ReadFile(path)
	if err != nil || string(data) != newer {
		t.Fatal("changed file", err)
	}
}

func openStore(t *testing.T) (*storage.Store, *os.Root) {
	t.Helper()
	dir := t.TempDir()
	store, err := storage.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(errors.Join(err, store.Close()))
	}
	t.Cleanup(func() {
		if closeErr := errors.Join(root.Close(), store.Close()); closeErr != nil {
			t.Error(closeErr)
		}
	})
	return store, root
}
