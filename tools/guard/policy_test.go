package main

import (
	"crypto/sha256"
	"fmt"
	"io/fs"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
)

func policyFixture() (fstest.MapFS, string) {
	readme := []byte("approved")
	roots := []byte(`["cmd/app","internal/domain","tests/ui"]`)
	manifest := fmt.Appendf(nil, `{"README.md":"%X","scripts/source-roots.json":"%x"}`,
		sha256.Sum256(readme), sha256.Sum256(roots))
	return fstest.MapFS{
		sourceManifest:            {Data: roots},
		policyManifest:            {Data: manifest},
		"README.md":               {Data: readme},
		"cmd/app/main.go":         {},
		"internal/domain/task.go": {},
		"tests/ui/window_test.go": {},
		"artifacts/build.tmp":     {},
		".git/notes.md":           {},
	}, fmt.Sprintf("%x", sha256.Sum256(manifest))
}

func TestPolicyApproved(t *testing.T) {
	repo, trusted := policyFixture()
	if err := verifyPolicy(repo, trusted); err != nil {
		t.Fatal(err)
	}
}

func TestPolicyMissingDigest(t *testing.T) {
	root := t.TempDir()
	requirePolicyError(t, checkPolicy(root, filepath.Join(root, "missing.sha256")), "read policy digest")
}

func TestPolicyChanges(t *testing.T) {
	for _, test := range []struct {
		name    string
		change  func(fstest.MapFS)
		message string
	}{
		{"edit", func(repo fstest.MapFS) {
			repo["README.md"].Data = []byte("changed")
		}, "README.md: unapproved change"},
		{"remove", func(repo fstest.MapFS) {
			delete(repo, "README.md")
		}, "README.md: missing approved file"},
		{"move", func(repo fstest.MapFS) {
			repo["docs/README.md"] = repo["README.md"]
			delete(repo, "README.md")
		}, "docs/README.md: unapproved Markdown"},
		{"tamper", func(repo fstest.MapFS) {
			repo[policyManifest].Data = []byte("{}")
		}, policyManifest + ": approval manifest differs"},
		{"link", func(repo fstest.MapFS) {
			repo["artifacts/link"] = &fstest.MapFile{Mode: fs.ModeSymlink, Data: []byte("../README.md")}
		}, "artifacts/link: unverifiable link"},
	} {
		t.Run(test.name, func(t *testing.T) {
			repo, trusted := policyFixture()
			test.change(repo)
			requirePolicyError(t, verifyPolicy(repo, trusted), test.message)
		})
	}
}

func TestPolicyAdditions(t *testing.T) {
	for name, reason := range map[string]string{
		"cmd/server/main.go":           "Go file outside the checked roots",
		".hidden/notes.MD":             "unapproved Markdown",
		"artifacts/log.MdX":            "unapproved Markdown",
		"docs/page.Markdown":           "unapproved Markdown",
		"internal/.hidden/item.mdown":  "unapproved Markdown",
		"artifacts/.cache/a.MKD":       "unapproved Markdown",
		"scripts/extra.sh":             "unapproved policy file",
		"tools/guard/extra.go":         "unapproved policy file",
		"tools/quality/extra.go":       "unapproved policy file",
		"tests/e2e/testdata/extra.go":  "unapproved policy file",
		"tools/extra.go":               "unapproved policy file",
		".golangci.yaml":               "unapproved policy file",
		".gitleaksignore":              "unapproved policy file",
		"internal/go.mod":              "unapproved dependency file",
		"go.sum":                       "unapproved dependency file",
		"go.work":                      "unapproved dependency file",
		"other/main.go":                "Go file outside the checked roots",
		"cmd/app/main.go~":             "development residue",
		"src/domain/task.go":           "Go file outside the checked roots",
		"cmd/main.go":                  "Go file outside the checked roots",
		"cmd/app-copy/main.go":         "Go file outside the checked roots",
		"internal/localstore/store.go": "Go file outside the checked roots",
		"tests/wrong/foo_test.go":      "Go file outside the checked roots",
		"tests/old.BAK":                "development residue",
	} {
		t.Run(name, func(t *testing.T) {
			repo, trusted := policyFixture()
			repo[name] = &fstest.MapFile{}
			requirePolicyError(t, verifyPolicy(repo, trusted), name+": "+reason)
		})
	}
}

func requirePolicyError(t *testing.T, err error, message string) {
	t.Helper()
	if err == nil || !strings.Contains(err.Error(), message) {
		t.Fatalf("got %v, want error containing %q", err, message)
	}
}
