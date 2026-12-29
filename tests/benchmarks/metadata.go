package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/doomclouds/luming-replay/internal/infrastructure/av"
)

type environment struct {
	CPU         string `json:"cpu_label"`
	OS          string `json:"os"`
	Arch        string `json:"arch"`
	Logical     int    `json:"logical_cpus"`
	Procs       int    `json:"gomaxprocs"`
	Go          string `json:"go"`
	GC          string `json:"gogc"`
	MemoryLimit string `json:"gomemlimit"`
	FFmpeg      string `json:"ffmpeg"`
	FFprobe     string `json:"ffprobe"`
	SourceHash  string `json:"fixture_sha256"`
}

type revision struct {
	Commit     string `json:"commit"`
	State      string `json:"state"`
	SourceHash string `json:"source_sha256"`
}

func gitRevision(ctx context.Context) revision {
	unknown := revision{Commit: "unknown", State: "unknown"}
	cmd := exec.CommandContext(ctx, "git", "--no-optional-locks", "status",
		"--porcelain=v2", "--branch", "--untracked-files=normal")
	output, err := cmd.Output()
	if err != nil {
		return unknown
	}
	rev := revision{State: "clean"}
	for line := range strings.SplitSeq(string(output), "\n") {
		if id, ok := strings.CutPrefix(line, "# branch.oid "); ok {
			rev.Commit = strings.TrimSpace(id)
		}
		if line != "" && !strings.HasPrefix(line, "# ") {
			rev.State = "dirty"
		}
	}
	if rev.Commit == "" {
		return unknown
	}
	if rev.Commit == "(initial)" {
		rev.Commit = "unborn"
	}
	return rev
}

func sourceRevision(ctx context.Context) (revision, error) {
	rev := gitRevision(ctx)
	root, err := os.OpenRoot(".")
	if err != nil {
		return revision{}, err
	}
	hash := sha256.New()
	for _, dir := range []string{"go.mod", "go.sum", "internal", "tests/benchmarks"} {
		err = fs.WalkDir(root.FS(), dir, func(path string, d fs.DirEntry, walkErr error) error {
			if walkErr != nil || d.IsDir() {
				return walkErr
			}
			if !strings.HasSuffix(path, ".go") && path != dir {
				return nil
			}
			bytes, readErr := fs.ReadFile(root.FS(), path)
			if readErr != nil {
				return readErr
			}
			_, writeErr := fmt.Fprintf(hash, "%s\x00%x\n", path, sha256.Sum256(bytes))
			return writeErr
		})
		if err != nil {
			return revision{}, errors.Join(err, root.Close())
		}
	}
	rev.SourceHash = hex.EncodeToString(hash.Sum(nil))
	return rev, root.Close()
}

func version(data []byte, err error) (string, error) {
	if err != nil {
		return "", err
	}
	first, _, _ := strings.Cut(string(data), "\n")
	fields := strings.Fields(first)
	if len(fields) < 3 || fields[1] != "version" {
		return "", errors.New("invalid FFmpeg version")
	}
	return fields[2], nil
}

func openFile(path string) (*os.File, error) {
	root, err := os.OpenRoot(filepath.Dir(path))
	if err != nil {
		return nil, err
	}
	file, err := root.Open(filepath.Base(path))
	if err = errors.Join(err, root.Close()); err != nil {
		if file != nil {
			return nil, errors.Join(err, file.Close())
		}
		return nil, err
	}
	return file, nil
}

func fileHash(path string) (string, error) {
	file, err := openFile(path)
	if err != nil {
		return "", err
	}
	hash := sha256.New()
	_, err = io.Copy(hash, file)
	return hex.EncodeToString(hash.Sum(nil)), errors.Join(err, file.Close())
}

func machine(ctx context.Context, cpu string, f fixture) (environment, error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	m := environment{CPU: cpu, OS: runtime.GOOS, Arch: runtime.GOARCH, Logical: runtime.NumCPU(),
		Procs: runtime.GOMAXPROCS(0), Go: runtime.Version(), GC: os.Getenv("GOGC"),
		MemoryLimit: os.Getenv("GOMEMLIMIT")}
	var err error
	m.FFmpeg, err = version(av.FFmpeg(ctx, "-version").Output())
	if err != nil {
		return m, err
	}
	m.FFprobe, err = version(av.FFprobe(ctx, "-version").Output())
	if err != nil {
		return m, err
	}
	m.SourceHash, err = fileHash(f.clip.Path)
	return m, err
}
