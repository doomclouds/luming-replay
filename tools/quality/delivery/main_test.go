package main

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/doomclouds/luming-replay/tools/internal/project"
)

const stageName = "delivery-test"

func allPrograms() int {
	return (1 << len(programs())) - 1
}

func lastProgram() string {
	return programs()[len(programs())-1]
}

func fixture(t *testing.T, previous int) *os.Root {
	t.Helper()
	root, err := os.OpenRoot(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if closeErr := root.Close(); closeErr != nil {
			t.Error(closeErr)
		}
	})
	for _, dir := range []string{"bin", destination(), stageName} {
		if err = root.Mkdir(dir, 0700); err != nil {
			t.Fatal(err)
		}
	}
	for i, name := range programs() {
		if err = root.WriteFile(filepath.Join(stageName, name), []byte("new "+name), 0700); err != nil {
			t.Fatal(err)
		}
		if previous&(1<<i) != 0 {
			if err = root.WriteFile(filepath.Join(destination(), name), []byte("old "+name), 0700); err != nil {
				t.Fatal(err)
			}
		}
	}
	if err = root.WriteFile("bin/other-platform", []byte("keep"), 0600); err != nil {
		t.Fatal(err)
	}
	return root
}

func checkPrograms(t *testing.T, root *os.Root, present int, prefix string) {
	t.Helper()
	for i, name := range programs() {
		data, err := root.ReadFile(filepath.Join(destination(), name))
		if present&(1<<i) == 0 && errors.Is(err, os.ErrNotExist) {
			continue
		}
		if present&(1<<i) == 0 || err != nil || string(data) != prefix+name {
			t.Fatalf("unexpected %s: %q, %v", name, data, err)
		}
	}
	if data, err := root.ReadFile("bin/other-platform"); err != nil || string(data) != "keep" {
		t.Fatal("unrelated artifact was changed")
	}
}

func fullStack() bool { return project.FullStack }

func TestDeliverPrograms(t *testing.T) {
	count := 1
	if fullStack() {
		count++
	}
	if len(programs()) != count {
		t.Fatalf("unexpected number of programs: %d", len(programs()))
	}
	for previous := range allPrograms() + 1 {
		root := fixture(t, previous)
		if err := publish(root, stageName, root.Rename); err != nil {
			t.Fatal(err)
		}
		checkPrograms(t, root, allPrograms(), "new ")
		if err := root.Remove(stageName); err != nil {
			t.Fatal(err)
		}
	}
}

func TestBuildFailure(t *testing.T) {
	root := fixture(t, allPrograms())
	if err := root.Remove(filepath.Join(stageName, lastProgram())); err != nil {
		t.Fatal(err)
	}
	if err := publish(root, stageName, root.Rename); err == nil {
		t.Fatal("accepted incomplete build")
	}
	checkPrograms(t, root, allPrograms(), "old ")
}

func TestPublishFailure(t *testing.T) {
	for previous := range allPrograms() + 1 {
		root := fixture(t, previous)
		rename := func(from, to string) error {
			if from == filepath.Join(stageName, lastProgram()) {
				return os.ErrPermission
			}
			return root.Rename(from, to)
		}
		if err := publish(root, stageName, rename); !errors.Is(err, os.ErrPermission) {
			t.Fatal(err)
		}
		checkPrograms(t, root, previous, "old ")
	}
}

func TestRollbackFailure(t *testing.T) {
	root := fixture(t, allPrograms())
	rename := func(from, to string) error {
		if from == filepath.Join(stageName, lastProgram()) || from == filepath.Join(stageName, "old-"+programs()[0]) {
			return os.ErrPermission
		}
		return root.Rename(from, to)
	}
	if err := publish(root, stageName, rename); !errors.Is(err, os.ErrPermission) {
		t.Fatal(err)
	}
	data, err := root.ReadFile(filepath.Join(stageName, "old-"+programs()[0]))
	if err != nil || string(data) != "old "+programs()[0] {
		t.Fatal("failed rollback lost the backup")
	}
	checkPrograms(t, root, allPrograms()&^1, "old ")
	if _, err = root.Stat(".publish-" + programs()[0]); err != nil {
		t.Fatal("missing recovery lock", err)
	}
}

func TestDeliveryLock(t *testing.T) {
	root := fixture(t, allPrograms())
	if err := root.Mkdir(".publish-"+programs()[0], 0700); err != nil {
		t.Fatal(err)
	}
	if err := publish(root, stageName, root.Rename); !errors.Is(err, os.ErrExist) {
		t.Fatal(err)
	}
	checkPrograms(t, root, allPrograms(), "old ")
}

func TestOccupiedTarget(t *testing.T) {
	root := fixture(t, allPrograms())
	if runtime.GOOS != "windows" {
		target := filepath.Join(destination(), lastProgram())
		if err := errors.Join(root.Remove(target), root.Mkdir(target, 0700)); err != nil {
			t.Fatal(err)
		}
		if err := publish(root, stageName, root.Rename); err == nil {
			t.Fatal("replaced a directory")
		}
		info, err := root.Lstat(target)
		if err != nil || !info.IsDir() {
			t.Fatal("lost the original directory")
		}
		if err = root.Remove(target); err != nil {
			t.Fatal(err)
		}
		checkPrograms(t, root, allPrograms()>>1, "old ")
		return
	}
	t.Chdir(root.Name())
	file, err := os.Open(filepath.Join(destination(), lastProgram()))
	if err != nil {
		t.Fatal(err)
	}
	failure := publish(root, stageName, root.Rename)
	if err = file.Close(); err != nil {
		t.Fatal(err)
	}
	if failure == nil {
		t.Fatal("replaced an occupied program")
	}
	checkPrograms(t, root, allPrograms(), "old ")
}

func TestInvalidStage(t *testing.T) {
	root := fixture(t, allPrograms())
	for _, name := range []string{"", "delivery-", "delivery-../bin", "delivery-test/sub", "delivery-test\\sub"} {
		if err := publish(root, name, root.Rename); err == nil {
			t.Fatalf("accepted stage %q", name)
		}
	}
	if err := root.WriteFile(filepath.Join(stageName, "unexpected"), []byte("extra"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := publish(root, stageName, root.Rename); err == nil {
		t.Fatal("accepted extra program")
	}
	checkPrograms(t, root, allPrograms(), "old ")
}

func TestUnsafeDestination(t *testing.T) {
	root := fixture(t, 0)
	if err := root.Remove(destination()); err != nil {
		t.Fatal(err)
	}
	if err := root.WriteFile(destination(), []byte("keep"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := publish(root, stageName, root.Rename); err == nil {
		t.Fatal("accepted a file as the destination directory")
	}
	if data, err := root.ReadFile(destination()); err != nil || string(data) != "keep" {
		t.Fatal("destination file was changed")
	}
}
