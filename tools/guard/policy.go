package main

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
)

const policyManifest = "scripts/approved.json"

func checkPolicy(root, anchorPath string) error {
	anchor, err := readPolicyDigest(anchorPath)
	if err != nil {
		return fmt.Errorf("read policy digest: %w", err)
	}
	repo, err := os.OpenRoot(root)
	if err != nil {
		return err
	}
	return errors.Join(verifyPolicy(repo.FS(), anchor), repo.Close())
}

func readPolicyDigest(anchorPath string) (string, error) {
	directory, err := os.OpenRoot(filepath.Dir(anchorPath))
	if err != nil {
		return "", err
	}
	data, err := directory.ReadFile(filepath.Base(anchorPath))
	return strings.TrimSpace(string(data)), errors.Join(err, directory.Close())
}

func verifyPolicy(repo fs.FS, trusted string) error {
	approved, err := readApprovals(repo, trusted)
	if err != nil {
		return err
	}
	roots, err := sourceRoots(repo, approved)
	if err != nil {
		return err
	}
	return scanPolicy(repo, roots, approved)
}

func scanPolicy(repo fs.FS, roots []string, approved map[string]string) error {
	err := fs.WalkDir(repo, ".", func(name string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if name == ".git" && entry.IsDir() {
			return fs.SkipDir
		}
		if entry.Type()&fs.ModeSymlink != 0 {
			return fmt.Errorf("%s: unverifiable link", name)
		}
		if entry.IsDir() {
			return nil
		}
		if !entry.Type().IsRegular() {
			return fmt.Errorf("%s: expected a regular file", name)
		}
		return checkPolicyFile(repo, name, approved, roots)
	})
	if err != nil {
		return err
	}
	for name := range approved {
		return fmt.Errorf("%s: missing approved file", name)
	}
	return nil
}

func readApprovals(repo fs.FS, trusted string) (map[string]string, error) {
	manifest, err := fs.ReadFile(repo, policyManifest)
	if err != nil {
		return nil, err
	}
	if !strings.EqualFold(fmt.Sprintf("%x", sha256.Sum256(manifest)), trusted) {
		return nil, fmt.Errorf("%s: approval manifest differs from the trusted digest", policyManifest)
	}
	var approved map[string]string
	if err = json.Unmarshal(manifest, &approved); err != nil {
		return nil, fmt.Errorf("%s: %w", policyManifest, err)
	}
	if len(approved) == 0 {
		return nil, fmt.Errorf("%s: empty approval manifest", policyManifest)
	}
	return approved, nil
}

const sourceManifest = "scripts/source-roots.json"

func sourceRoots(repo fs.FS, approved map[string]string) ([]string, error) {
	data, err := fs.ReadFile(repo, sourceManifest)
	if err != nil {
		return nil, err
	}
	if !strings.EqualFold(fmt.Sprintf("%x", sha256.Sum256(data)), approved[sourceManifest]) {
		return nil, errors.New("unapproved source roots")
	}
	var roots []string
	if err = json.Unmarshal(data, &roots); err != nil {
		return nil, err
	}
	if len(roots) == 0 {
		return nil, errors.New("empty source roots")
	}
	for _, r := range roots {
		top, _, ok := strings.Cut(r, "/")
		if !ok || !fs.ValidPath(r) || !slices.Contains([]string{"cmd", "internal", "tests"}, top) {
			return nil, fmt.Errorf("invalid source root %q", r)
		}
	}
	return roots, nil
}

func checkPolicyFile(repo fs.FS, name string, approved map[string]string, roots []string) error {
	extension := strings.ToLower(path.Ext(name))
	expected, listed := approved[name]
	if !listed {
		switch extension {
		case ".md", ".mdx", ".markdown", ".mdown", ".mkd":
			return fmt.Errorf("%s: unapproved Markdown", name)
		}
		return checkUnlistedFile(name, extension, roots)
	}
	data, err := fs.ReadFile(repo, name)
	if err != nil {
		return err
	}
	if !strings.EqualFold(fmt.Sprintf("%x", sha256.Sum256(data)), expected) {
		return fmt.Errorf("%s: unapproved change", name)
	}
	delete(approved, name)
	return nil
}

func checkUnlistedFile(name, extension string, roots []string) error {
	lower := strings.ToLower(name)
	if strings.HasPrefix(lower, "artifacts/") || name == policyManifest {
		return nil
	}
	residue := []string{".tmp", ".bak", ".orig", ".rej", ".patch", ".diff"}
	if slices.Contains(residue, extension) || strings.HasSuffix(name, "~") {
		return fmt.Errorf("%s: development residue", name)
	}
	if slices.Contains([]string{"go.mod", "go.sum", "go.work"}, path.Base(lower)) {
		return fmt.Errorf("%s: unapproved dependency file", name)
	}
	if isPolicyPath(lower) {
		return fmt.Errorf("%s: unapproved policy file", name)
	}
	if extension == ".go" && !allowedGoPath(name, roots) {
		return fmt.Errorf("%s: Go file outside the checked roots", name)
	}
	return nil
}

func allowedGoPath(name string, roots []string) bool {
	for _, root := range roots {
		if strings.HasPrefix(name, root+"/") {
			return true
		}
	}
	return false
}

func isPolicyPath(name string) bool {
	for _, prefix := range []string{"scripts/", "tools/", "tests/e2e/testdata/", "tests/e2e/overlay.json",
		".golangci.", ".gitleaks"} {
		if strings.HasPrefix(name, prefix) {
			return true
		}
	}
	return false
}
