package main

import (
	"errors"
	"fmt"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/doomclouds/luming-replay/tools/internal/project"
)

func programs() []string {
	names := project.Programs()
	if runtime.GOOS == "windows" {
		for i := range names {
			names[i] += ".exe"
		}
	}
	return names
}

func destination() string {
	return filepath.Join("bin", runtime.GOOS+"-"+runtime.GOARCH)
}

func validStageName(name string) bool {
	suffix, ok := strings.CutPrefix(name, "delivery-")
	if !ok || suffix == "" {
		return false
	}
	for _, c := range suffix {
		if !strings.ContainsRune("abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789-_", c) {
			return false
		}
	}
	return true
}

func main() {
	log.SetFlags(0)
	if len(os.Args) != 2 || !validStageName(os.Args[1]) {
		log.Fatal("expected delivery directory name")
	}
	root, err := os.OpenRoot("artifacts")
	if err != nil {
		log.Fatal(err)
	}
	if err = errors.Join(publish(root, os.Args[1], root.Rename), root.Close()); err != nil {
		log.Fatal(err)
	}
}

func publish(root *os.Root, stage string, rename func(string, string) error) error {
	if !validStageName(stage) {
		return errors.New("invalid delivery directory")
	}
	lock := ".publish-" + programs()[0]
	if err := root.Mkdir(lock, 0700); err != nil {
		return fmt.Errorf("lock %s: %w", lock, err)
	}
	var moves [][2]string
	err := replacePrograms(root, stage, func(from, to string) error {
		if moveErr := rename(from, to); moveErr != nil {
			return moveErr
		}
		moves = append(moves, [2]string{to, from})
		return nil
	})
	if err != nil {
		var rollback error
		for i := len(moves) - 1; i >= 0; i-- {
			rollback = errors.Join(rollback, rename(moves[i][0], moves[i][1]))
		}
		if rollback != nil {
			return errors.Join(err, fmt.Errorf("rollback failed, retained %s and %s: %w", stage, lock, rollback))
		}
	} else {
		for _, move := range moves[:len(moves)-len(programs())] {
			err = errors.Join(err, root.Remove(move[0]))
		}
	}
	return errors.Join(err, root.Remove(lock))
}

func replacePrograms(root *os.Root, stage string, move func(string, string) error) error {
	if err := validateStage(root, stage); err != nil {
		return err
	}
	if err := ensureDestination(root); err != nil {
		return err
	}
	var existing []string
	for _, name := range programs() {
		target := filepath.Join(destination(), name)
		err := checkTarget(root, target)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return err
		}
		existing = append(existing, name)
	}
	for _, name := range existing {
		if err := move(filepath.Join(destination(), name), filepath.Join(stage, "old-"+name)); err != nil {
			return err
		}
	}
	for _, name := range programs() {
		if err := move(filepath.Join(stage, name), filepath.Join(destination(), name)); err != nil {
			return err
		}
	}
	return nil
}

func ensureDestination(root *os.Root) error {
	for _, dir := range []string{"bin", destination()} {
		err := root.Mkdir(dir, 0755)
		if err != nil && !errors.Is(err, os.ErrExist) {
			return err
		}
		if err = checkDirectory(root, dir); err != nil {
			return err
		}
	}
	return nil
}

func checkDirectory(root *os.Root, dir string) error {
	info, err := root.Lstat(dir)
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return fmt.Errorf("%s must be a directory", dir)
	}
	return nil
}

func validateStage(root *os.Root, stage string) error {
	if err := checkDirectory(root, stage); err != nil {
		return err
	}
	entries, err := fs.ReadDir(root.FS(), stage)
	if err != nil {
		return err
	}
	if len(entries) != len(programs()) {
		return fmt.Errorf("%s: expected exactly %d programs", stage, len(programs()))
	}
	for _, name := range programs() {
		if err = checkFile(root, filepath.Join(stage, name)); err != nil {
			return err
		}
	}
	return nil
}

func checkFile(root *os.Root, name string) error {
	info, err := root.Lstat(name)
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("%s must be a regular file", name)
	}
	return nil
}

func checkTarget(root *os.Root, target string) error {
	if err := checkFile(root, target); err != nil {
		return err
	}
	if runtime.GOOS != "windows" {
		return nil
	}
	file, err := root.OpenFile(target, os.O_RDWR, 0)
	if err != nil {
		return err
	}
	return file.Close()
}
