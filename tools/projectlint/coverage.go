package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/doomclouds/luming-replay/tools/internal/project"
)

const overlaySource = "tests/e2e/testdata/automation.go"

type packageFiles struct {
	Dir, ImportPath                              string
	GoFiles, CgoFiles, TestGoFiles, XTestGoFiles []string
}

type sourceSet map[string]bool

func checkCoverage(repo fs.FS, root string, input io.Reader) error {
	scanner := bufio.NewScanner(input)
	scanner.Buffer(make([]byte, 1024), 4<<20)
	files := sourceSet{}
	header := nextHeader(scanner)
	for _, target := range project.Targets() {
		if header != "@"+target {
			return fmt.Errorf("coverage: expected %s, received %q", target, header)
		}
		var err error
		header, err = files.readTarget(scanner, root)
		if err != nil {
			return fmt.Errorf("coverage %s: %w", target, err)
		}
	}
	if header != "@end" || scanner.Scan() {
		return errors.New("coverage: missing end marker or unexpected data")
	}
	if err := scanner.Err(); err != nil {
		return err
	}
	return files.check(repo)
}

func (files sourceSet) readTarget(scanner *bufio.Scanner, root string) (string, error) {
	var data []string
	for scanner.Scan() {
		line := scanner.Text()
		if strings.HasPrefix(line, "@") {
			return line, files.decode(root, strings.NewReader(strings.Join(data, "\n")))
		}
		data = append(data, line)
	}
	return "", errors.Join(errors.New("incomplete coverage report"), scanner.Err())
}

func (files sourceSet) decode(root string, data io.Reader) error {
	reader := json.NewDecoder(data)
	reader.DisallowUnknownFields()
	seen := map[string]bool{}
	for {
		var pkg packageFiles
		err := reader.Decode(&pkg)
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return err
		}
		if seen[pkg.ImportPath] {
			return fmt.Errorf("duplicate package %q", pkg.ImportPath)
		}
		seen[pkg.ImportPath] = true
		if err = files.add(root, pkg); err != nil {
			return err
		}
	}
	for _, entry := range project.Entries() {
		if !seen[modulePrefix+entry] {
			return fmt.Errorf("missing entry point %s", entry)
		}
	}
	return nil
}

func (files sourceSet) add(root string, pkg packageFiles) error {
	dir, ok := strings.CutPrefix(pkg.ImportPath, modulePrefix)
	prefix, _, nested := strings.Cut(dir, "/")
	if !ok || !nested || !fs.ValidPath(dir) || !slices.Contains(sourceRoots(), prefix) {
		return fmt.Errorf("invalid package %q", pkg.ImportPath)
	}
	rel, err := filepath.Rel(root, pkg.Dir)
	if err != nil || filepath.ToSlash(rel) != dir || !filepath.IsAbs(pkg.Dir) {
		return fmt.Errorf("unexpected directory %q for %s", pkg.Dir, pkg.ImportPath)
	}
	names := slices.Concat(pkg.GoFiles, pkg.CgoFiles, pkg.TestGoFiles, pkg.XTestGoFiles)
	if len(names) == 0 {
		return fmt.Errorf("empty package %s", pkg.ImportPath)
	}
	return files.addNames(dir, names)
}

func (files sourceSet) addNames(dir string, names []string) error {
	seen := map[string]bool{}
	for _, name := range names {
		if path.Base(name) != name || path.Ext(name) != ".go" || strings.Contains(name, "\\") ||
			strings.HasPrefix(name, ".") || strings.HasPrefix(name, "_") || seen[name] {
			return fmt.Errorf("invalid source %s/%s", dir, name)
		}
		seen[name] = true
		files[dir+"/"+name] = true
	}
	return nil
}

func (files sourceSet) check(repo fs.FS) error {
	for _, dir := range sourceRoots() {
		if err := fs.WalkDir(repo, dir, files.visit); err != nil {
			return err
		}
	}
	for name := range files {
		if _, err := fs.Stat(repo, name); err != nil {
			return fmt.Errorf("coverage: listed source %s: %w", name, err)
		}
	}
	return nil
}

func (files sourceSet) visit(name string, entry fs.DirEntry, err error) error {
	if err != nil {
		return err
	}
	if entry.Type()&fs.ModeSymlink != 0 {
		return fmt.Errorf("coverage: unexpected symlink %s", name)
	}
	if !entry.IsDir() && path.Ext(name) == ".go" && name != overlaySource && !files[name] {
		return fmt.Errorf("%s: Go source not covered by any supported target", name)
	}
	return nil
}
