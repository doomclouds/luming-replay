package ui_test

import (
	"crypto/rand"
	"errors"
	"testing"
	"time"

	"github.com/doomclouds/luming-replay/internal/application"
	"github.com/doomclouds/luming-replay/internal/desktop"
	"github.com/doomclouds/luming-replay/internal/domain"
	"github.com/egoist/mygo/ui"
)

type memory struct {
	clips []domain.Clip
	fail  bool
}

func (m *memory) Load() ([]domain.Clip, error) { return m.clips, nil }
func (m *memory) Save(clips []domain.Clip) error {
	if m.fail {
		return errors.New("read-only volume")
	}
	m.clips = clips
	return nil
}

func fixture() *memory {
	return &memory{clips: []domain.Clip{{
		ID: rand.Text(), Path: "source.mp4", Title: "测试片段", Created: time.Now(),
		Duration: 5 * time.Second, Out: 5 * time.Second, FPS: 30, Width: 1280, Height: 720,
		Style: domain.Style{Backdrop: domain.Original},
	}}}
}

func window(t *testing.T, store *memory, width, height int) *ui.Tester {
	t.Helper()
	library, err := application.New(store)
	if err != nil {
		t.Fatal(err)
	}
	s := desktop.New(&application.Workspace{Library: library, Capabilities: application.Capabilities{Window: true}})
	t.Cleanup(s.Close)
	win := ui.NewTester(s.View, width, height)
	win.SetLocale("zh-Hans")
	win.Frame()
	return win
}

func click(t *testing.T, w *ui.Tester, label string) {
	t.Helper()
	if err := w.Click(label); err != nil {
		t.Fatal(err)
	}
}

func TestMarkerEditing(t *testing.T) {
	store := fixture()
	w := window(t, store, 1080, 726)
	click(t, w, "打开 测试片段")
	click(t, w, "标注")
	click(t, w, "标注内容")
	w.Type("这里")
	click(t, w, "保存标注")
	click(t, w, "编辑 这里")
	click(t, w, "标注内容")
	w.Key(ui.Cmd, ui.KeyA)
	w.Type("这里停顿")
	click(t, w, "保存标注")
	saved := store.clips[0].Marks
	if len(saved) != 1 || saved[0].Text != "这里停顿" {
		t.Fatalf("edit lost: %v", saved)
	}
	click(t, w, "返回主页")
	again := window(t, store, 840, 600)
	click(t, again, "打开 测试片段")
	click(t, again, "标注")
	click(t, again, "删除 这里停顿")
	if len(store.clips[0].Marks) != 0 {
		t.Fatal("delete was not persisted")
	}
}

func TestSaveFailureKeepsDraft(t *testing.T) {
	store := fixture()
	store.fail = true
	w := window(t, store, 840, 600)
	click(t, w, "打开 测试片段")
	click(t, w, "标注")
	click(t, w, "标注内容")
	w.Type("帧停留")
	click(t, w, "保存标注")
	if !w.HasText("资料库保存失败，你的更改已保留。") || len(store.clips[0].Marks) != 0 {
		t.Fatal("missing error or published bad edit")
	}
	store.fail = false
	click(t, w, "保存标注")
	if !w.HasText("帧停留") || len(store.clips[0].Marks) != 1 {
		t.Fatal("retry lost draft")
	}
}

func TestWorkbenchLanguages(t *testing.T) {
	store := fixture()
	w := window(t, store, 840, 600)
	for _, text := range []string{"整个屏幕", "应用窗口", "自选区域", "导入视频"} {
		if !w.HasText(text) {
			t.Fatal(text)
		}
	}
	w.SetLocale("en")
	w.Frame()
	for _, text := range []string{"Entire screen", "One window", "Custom area", "Import video"} {
		if !w.HasText(text) {
			t.Fatal(text)
		}
	}
	click(t, w, "Open 测试片段")
	if box, ok := w.Find("Dusk"); !ok || box.H < 40 || box.W < 40 {
		t.Fatalf("swatch size: %v", box)
	}
	click(t, w, "Dusk")
	click(t, w, "Save")
	if store.clips[0].Style.Backdrop != domain.Dusk || store.clips[0].Title != "测试片段" {
		t.Fatal("language changed recording data or lost edits")
	}
}

func TestNonDestructiveHistory(t *testing.T) {
	store := fixture()
	w := window(t, store, 930, 630)
	click(t, w, "打开 测试片段")
	click(t, w, "暮光")
	click(t, w, "撤销")
	if !w.HasText("智能缩放") || store.clips[0].Style.Padding != 0 {
		t.Fatal("original was changed")
	}
	click(t, w, "重做")
	click(t, w, "保存")
	if store.clips[0].Style.Backdrop != domain.Dusk {
		t.Fatal("redo was not applied")
	}
	w.Scroll(810, 510, 0, 400)
	w.Frame()
	click(t, w, "从资料库移除")
	w.Scroll(810, 510, 0, 400)
	w.Frame()
	click(t, w, "确认移除")
	if len(store.clips) != 0 || !w.HasText("还没有录制") {
		t.Fatal("remove did not return to an empty library")
	}
}
