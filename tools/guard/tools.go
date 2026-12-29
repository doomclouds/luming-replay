package main

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

type pin struct {
	Path   string            `json:"path"`
	Hashes map[string]string `json:"sha256"`
}

func verifyTools(home string, full bool, root *os.Root) error {
	config, err := root.ReadFile("scripts/tools.json")
	if err != nil {
		return err
	}
	var pins map[string]pin
	if err = json.Unmarshal(config, &pins); err != nil {
		return err
	}
	names := []string{"go", "gofmt", "golangci-lint"}
	if full {
		names = append(names, "govulncheck", "gitleaks", "cc")
	}
	for _, name := range names {
		if err = pins[name].verify(home, name); err != nil {
			return err
		}
	}
	return nil
}

func (p pin) verify(home, name string) error {
	platform := runtime.GOOS + "/" + runtime.GOARCH
	expected := p.Hashes[platform]
	if name == "cc" && runtime.GOOS == "darwin" {
		digest, err := readPolicyDigest(filepath.Join(os.Getenv("MYGO_POLICY_DIR"), "clang.sha256"))
		if err != nil {
			return err
		}
		expected = digest
	}
	if len(expected) != sha256.Size*2 {
		return fmt.Errorf("missing approved SHA256 for %s on %s", name, platform)
	}
	resolved, err := filepath.EvalSymlinks(p.binary(home, name))
	if err != nil {
		return err
	}
	root, err := os.OpenRoot(filepath.Dir(resolved))
	if err != nil {
		return err
	}
	return errors.Join(checkBinary(root, filepath.Base(resolved), expected), root.Close())
}

func (p pin) binary(home, name string) string {
	switch {
	case runtime.GOOS == "windows":
		return filepath.Join(home, p.Path) + ".exe"
	case name == "cc" && runtime.GOOS == "darwin":
		return os.Getenv("MYGO_CC_PATH")
	case name == "cc":
		return "/usr/bin/cc"
	default:
		return filepath.Join(home, p.Path)
	}
}

func checkBinary(root *os.Root, file, expected string) error {
	f, err := root.Open(file)
	if err != nil {
		return err
	}
	h := sha256.New()
	_, err = io.Copy(h, f)
	if err = errors.Join(err, f.Close()); err != nil {
		return err
	}
	if !strings.EqualFold(fmt.Sprintf("%x", h.Sum(nil)), expected) {
		return fmt.Errorf("unapproved binary: %s", file)
	}
	return nil
}
