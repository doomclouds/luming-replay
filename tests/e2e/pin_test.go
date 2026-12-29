package e2e

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func (app *application) pointAt(label string) {
	app.t.Helper()
	b := app.find(label, "button").Bounds
	if b.Width < 100 || b.Height < 100 {
		app.t.Fatalf("no canvas for pin: %v", b)
	}
	event := map[string]any{"type": "click", "x": b.X + b.Width/2 + 0.18*min(b.Width, b.Height*16/9),
		"y": b.Y + b.Height/2 - 0.22*min(b.Height, b.Width*9/16)}
	app.call("input", map[string]any{"events": []any{event}})
	app.call("idle", nil)
}

func (app *application) pressWhenReady(label string) {
	app.t.Helper()
	deadline := time.Now().Add(15 * time.Second)
	for {
		target := app.find(label, "button")
		if !slices.Contains(target.States, "disabled") {
			app.act(target, "press")
			return
		}
		if time.Now().After(deadline) {
			app.t.Fatalf("timed out waiting for %q", label)
		}
		time.Sleep(40 * time.Millisecond)
	}
}

func TestNativePinAndLocales(t *testing.T) {
	f := prepare(t)
	app := f.launch(title)
	app.press("界面语言")
	app.press("English")
	app.find("Import video", "button")
	app.press("Language")
	app.press("简体中文")
	app.importVideo(syntheticClip(t, f.profile))
	for range 3 {
		app.press("下一帧")
	}
	app.requirePlayhead("00:00:03")
	app.press("标注")
	app.pointAt("在画面上标注")
	app.find("移除定位", "button")
	const note = "检查这一处的颜色"
	app.saveNote(note)
	app.checkFrame("pinned")
	app.quit()
	reopened := f.launch(title)
	reopened.openNotes(clipName)
	reopened.press("编辑 " + note)
	reopened.find("移除定位", "button")
	reopened.press("带入 Codex " + note)
	value := reopened.find("问题描述", "textField").Value
	if !strings.Contains(value, note) || !strings.Contains(value, "68%, 28%") {
		t.Fatalf("incorrect position or text in handoff: %s", value)
	}
	reopened.press("下一帧")
	reopened.requirePlayhead("00:00:04")
	reopened.pressWhenReady("生成交接包")
	reopened.find("交接包已就绪", "")
	reopened.press("下一帧")
	reopened.absent("交接包已就绪")
	reopened.quit()
	f.checkPinnedBundle(value)
}

func (f *fixture) checkPinnedBundle(value string) {
	t := f.t
	t.Helper()
	dir := filepath.Join(filepath.Dir(f.storePath()), "handoff")
	items, err := os.ReadDir(dir)
	if err != nil || len(items) != 1 {
		t.Fatalf("wrong evidence count: %v", err)
	}
	data := readManifest(t, filepath.Join(dir, items[0].Name()))
	f.checkPinnedFrame(value, data)
}

func readManifest(t *testing.T, path string) []byte {
	t.Helper()
	root, err := os.OpenRoot(path)
	if err != nil {
		t.Fatal(err)
	}
	data, readErr := root.ReadFile("evidence.json")
	if closeErr := root.Close(); closeErr != nil {
		t.Fatal(closeErr)
	}
	if readErr != nil {
		t.Fatal(readErr)
	}
	return data
}

func (f *fixture) checkPinnedFrame(value string, data []byte) {
	t := f.t
	t.Helper()
	var evidence struct {
		AtNS     int64
		Question string
		Frames   []struct{ TimeNS int64 }
	}
	if err := json.Unmarshal(data, &evidence); err != nil {
		t.Fatal(err)
	}
	want := int64(100 * time.Millisecond)
	if evidence.Question != value || evidence.AtNS != want {
		t.Fatalf("moved annotation: %v", evidence)
	}
	for _, frame := range evidence.Frames {
		if frame.TimeNS == want {
			return
		}
	}
	t.Fatal("missing marked frame")
}
