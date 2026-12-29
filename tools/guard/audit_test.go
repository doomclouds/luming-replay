package main

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestAuditRejectsUnapprovedInput(t *testing.T) {
	home, repo := t.TempDir(), t.TempDir()
	t.Setenv("MYGO_POLICY_DIR", home)
	if err := os.Mkdir(filepath.Join(repo, "scripts"), 0700); err != nil {
		t.Fatal(err)
	}
	mod := "example.org/fixture"
	module := "module " + mod + "\n"
	roots := `["cmd/app"]`
	save(t, filepath.Join(repo, sourceManifest), roots)
	manifest := fmt.Sprintf(`{"go.mod":"%x","scripts/source-roots.json":"%x"}`,
		sha256.Sum256([]byte(module)), sha256.Sum256([]byte(roots)))
	key := fmt.Sprintf("%x", sha256.Sum256([]byte(mod)))[:24]
	save(t, filepath.Join(repo, "go.mod"), module)
	save(t, filepath.Join(repo, "scripts", "approved.json"), manifest)
	if err := audit(repo); err == nil {
		t.Fatal("trusted a project with no external approval")
	}
	save(t, filepath.Join(home, key+".sha256"), fmt.Sprintf("%x", sha256.Sum256([]byte(manifest))))
	if err := audit(repo); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(repo, "tools"), 0700); err != nil {
		t.Fatal(err)
	}
	extra := filepath.Join(repo, "tools", "extra.go")
	save(t, extra, "package main")
	if err := audit(repo); err == nil {
		t.Fatal("unapproved checker added")
	}
	if err := os.Remove(extra); err != nil {
		t.Fatal(err)
	}
	save(t, filepath.Join(repo, "go.mod"), module+"go 1.27.3\n")
	if err := audit(repo); err == nil {
		t.Fatal("ignored dependency changes")
	}
}

func save(t *testing.T, path, text string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(text), 0600); err != nil {
		t.Fatal(err)
	}
}
