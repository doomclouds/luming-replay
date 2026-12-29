package main

import (
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/doomclouds/luming-replay/tools/internal/project"
)

type fixture struct {
	data []string
	repo fstest.MapFS
	root string
}

func coverageFixture(t *testing.T) (fstest.MapFS, string, string) {
	t.Helper()
	f := fixture{root: t.TempDir(), repo: fstest.MapFS{overlaySource: {}}}
	for i, target := range project.Targets() {
		f.data = append(f.data, "@"+target)
		for _, entry := range project.Entries() {
			f.addPackage(t, entry, []string{"main.go"})
		}
		src := []string{"model.go"}
		if i == 0 {
			src = append(src, "model_windows.go")
		}
		f.addPackage(t, "internal/domain", src)
		f.addPackage(t, "tests/ui", []string{"view_test.go"})
		f.addPackage(t, "tools/quality", []string{"main.go"})
	}
	f.data = append(f.data, "@end", "")
	return f.repo, f.root, strings.Join(f.data, "\n")
}

func (f *fixture) addPackage(t *testing.T, dir string, names []string) {
	t.Helper()
	pkg := packageFiles{Dir: filepath.Join(f.root, dir), ImportPath: modulePrefix + dir, GoFiles: names}
	if dir == "tests/ui" {
		pkg.GoFiles = nil
		pkg.TestGoFiles = []string{"view_test.go"}
		pkg.XTestGoFiles = []string{"view_external_test.go"}
	}
	if dir == "internal/domain" {
		pkg.CgoFiles = []string{"model_cgo.go"}
	}
	for _, list := range [][]string{pkg.GoFiles, pkg.CgoFiles, pkg.TestGoFiles, pkg.XTestGoFiles} {
		for _, name := range list {
			f.repo[dir+"/"+name] = &fstest.MapFile{}
		}
	}
	raw, err := json.MarshalIndent(pkg, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	f.data = append(f.data, string(raw))
}

func TestSourceCoverage(t *testing.T) {
	repo, root, input := coverageFixture(t)
	for _, text := range []string{input, strings.ReplaceAll(input, "\n", "\r\n")} {
		if err := checkCoverage(repo, root, strings.NewReader(text)); err != nil {
			t.Fatal(err)
		}
	}
}

func TestCoverageRejectsIncompleteInput(t *testing.T) {
	repo, root, input := coverageFixture(t)
	header := "@" + project.Targets()[0] + "\n"
	for _, sample := range []string{
		"", strings.TrimSuffix(input, "@end\n"), input + "unexpected\n",
		strings.Replace(input, header, "@"+project.Targets()[1]+"\n", 1),
		strings.Replace(input, header, header+"{}\n", 1),
		strings.Replace(input, header, header+"{\"Dir\":\n", 1),
		strings.Replace(input, modulePrefix+project.DesktopEntry, modulePrefix+"cmd/other", 1),
		strings.Replace(input, "model_windows.go", "other.go", 1),
	} {
		if err := checkCoverage(repo, root, strings.NewReader(sample)); err == nil {
			t.Fatal("accepted malformed or incomplete coverage input")
		}
	}
}

func TestCoverageRejectsUnlistedFiles(t *testing.T) {
	repo, root, input := coverageFixture(t)
	for _, name := range []string{
		"internal/domain/.hidden.go", "tests/ui/_local_test.go", "cmd/app/extra_freebsd.go",
		"tools/quality/extra_arm.go", "tests/e2e/testdata/other.go", "internal/.ignored/source.go",
	} {
		repo[name] = &fstest.MapFile{}
		err := checkCoverage(repo, root, strings.NewReader(input))
		if err == nil || !strings.Contains(err.Error(), name) {
			t.Fatalf("%s: %v", name, err)
		}
		delete(repo, name)
	}
}

func TestCoverageRejectsForeignFiles(t *testing.T) {
	repo, root, input := coverageFixture(t)
	for _, sample := range []string{
		strings.Replace(input, modulePrefix+"internal/domain", "foreign/internal/domain", 1),
		strings.Replace(input, "model_windows.go", "../model.go", 1),
		strings.Replace(input, "model_windows.go", ".hidden.go", 1),
		strings.Replace(input, "model_windows.go", "model.go", 1),
		strings.Replace(input, "model_windows.go", "model_missing.go", 1),
		strings.Replace(input, "model_windows.go", "model\\\\wd.go", 1),
		strings.Replace(input, "internal/domain", "internal/unrelated", 1),
	} {
		if err := checkCoverage(repo, root, strings.NewReader(sample)); err == nil {
			t.Fatal("accepted invalid source or directory")
		}
	}
}
