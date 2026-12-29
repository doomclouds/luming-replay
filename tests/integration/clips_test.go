package integration_test

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/doomclouds/luming-replay/internal/application"
	"github.com/doomclouds/luming-replay/internal/domain"
	"github.com/doomclouds/luming-replay/internal/infrastructure/av"
	"github.com/doomclouds/luming-replay/internal/infrastructure/handoff"
	"github.com/doomclouds/luming-replay/internal/infrastructure/media"
	"github.com/doomclouds/luming-replay/internal/infrastructure/storage"
)

func withWorkspace(t *testing.T, dir string, action func(*application.Workspace)) {
	t.Helper()
	store, err := storage.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if closeErr := store.Close(); closeErr != nil {
			t.Error(closeErr)
		}
	}()
	book, err := application.New(store)
	if err != nil {
		t.Fatal(err)
	}
	engine := media.New()
	action(&application.Workspace{Library: book, Files: storage.Files{Base: dir}, Media: engine,
		Bridge: handoff.New(filepath.Join(dir, "交接 资料"), engine)})
}

func video(t *testing.T) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "原始 视频")
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "演示 片段.mp4")
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
	defer cancel()
	source := "color=red:s=320x180:r=20:d=2,drawbox=c=blue:t=fill:enable='gte(t,1)'"
	args := []string{"-v", "error", "-nostdin", "-n", "-f", "lavfi", "-i", source, "-c:v", "libx264", path}
	if output, err := av.FFmpeg(ctx, args...).CombinedOutput(); err != nil {
		t.Fatalf("synthetic input: %s: %v", output, err)
	}
	return path
}

func read(t *testing.T, path string) []byte {
	t.Helper()
	root, err := os.OpenRoot(filepath.Dir(path))
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if closeErr := root.Close(); closeErr != nil {
			t.Error(closeErr)
		}
	}()
	data, err := root.ReadFile(filepath.Base(path))
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func importVideo(t *testing.T, w *application.Workspace, path string) domain.Clip {
	t.Helper()
	c, err := w.Import(t.Context(), "  "+path+"  ")
	if err != nil {
		t.Fatal(err)
	}
	if c.Path != path || c.Source != "import" || c.Title != "演示 片段" || c.Duration != 2*time.Second || c.FPS != 20 {
		t.Fatalf("imported clip: %+v", c)
	}
	return c
}

func checkSaved(t *testing.T, w *application.Workspace, want domain.Clip) {
	t.Helper()
	clips := w.All()
	if len(clips) != 1 {
		t.Fatalf("unexpected clip count: %d", len(clips))
	}
	got := clips[0]
	if !got.Created.Equal(want.Created) || !slices.Equal(got.Marks, want.Marks) {
		t.Fatalf("unexpected creation time or marks: %+v", got)
	}
	got.Created, got.Marks = want.Created, want.Marks
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("persisted clips: got %+v, want %+v", clips, want)
	}
}

func TestClipsAcrossRestart(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "本地 资料库")
	path := video(t)
	original := read(t, path)
	var c domain.Clip
	withWorkspace(t, dir, func(w *application.Workspace) {
		c = importVideo(t, w, path)
	})
	withWorkspace(t, dir, func(w *application.Workspace) {
		checkSaved(t, w, c)
		c.Title = "已编辑 演示"
		c.In, c.Out = 500*time.Millisecond, 1500*time.Millisecond
		c.Style = domain.Style{Backdrop: domain.Dusk, Padding: 10, Zoom: true}
		c.Marks = []domain.Mark{
			{ID: strings.Repeat("A", 26), Kind: domain.Note, At: 750 * time.Millisecond, Text: "观察颜色"},
			{ID: strings.Repeat("B", 26), Kind: domain.Focus, At: time.Second, X: 0.75, Y: 0.25},
		}
		if err := w.Edit(c); err != nil {
			t.Fatal(err)
		}
	})
	withWorkspace(t, dir, func(w *application.Workspace) {
		checkSaved(t, w, c)
		if err := w.Forget(c.ID); err != nil {
			t.Fatal(err)
		}
	})
	withWorkspace(t, dir, func(w *application.Workspace) {
		if len(w.All()) != 0 || !bytes.Equal(read(t, path), original) {
			t.Fatal("removal persisted incorrectly or changed original video")
		}
	})
}

func TestStaleWorkspace(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "本地 资料库")
	var saved domain.Clip
	withWorkspace(t, dir, func(w *application.Workspace) {
		saved = importVideo(t, w, video(t))
	})
	newer := saved.Clone()
	newer.Title = "先保存的版本"
	withWorkspace(t, dir, func(stale *application.Workspace) {
		withWorkspace(t, dir, func(w *application.Workspace) {
			if err := w.Edit(newer); err != nil {
				t.Fatal(err)
			}
		})
		draft := saved.Clone()
		draft.Title = "过时修改"
		if stale.Edit(draft) == nil || stale.Forget(saved.ID) == nil {
			t.Fatal("overwrote a newer revision")
		}
		checkSaved(t, stale, saved)
	})
	withWorkspace(t, dir, func(w *application.Workspace) {
		checkSaved(t, w, newer)
	})
}
