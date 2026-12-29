package e2e

import (
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

const (
	title      = "Luming Replay"
	editor     = "本地视频路径"
	noteEditor = "标注内容"
)

func (f *fixture) storePath() string {
	f.t.Helper()
	dir, err := os.UserConfigDir()
	if err != nil {
		f.t.Fatal(err)
	}
	relative, err := filepath.Rel(f.profile, dir)
	if err != nil || !filepath.IsLocal(relative) {
		f.t.Fatalf("config directory outside test profile: %q", dir)
	}
	return filepath.Join(dir, "org.luming.replay", "library.json")
}

func (app *application) saveNote(text string) {
	app.t.Helper()
	app.fill(noteEditor, text)
	app.pressWhenReady("保存标注")
	app.find("编辑 "+text, "button")
}

func (app *application) openNotes(name string) {
	app.t.Helper()
	app.press("打开 " + name)
	app.press("标注")
}

func TestNativeClipsAcrossRestart(t *testing.T) {
	f := prepare(t)
	const original = "第一条标注"
	const changed = "修改后的标注"
	const kept = "保留另一条标注"
	first := f.launch(title)
	first.find("导入视频", "button")
	first.checkFrame("home")
	first.press("导入视频")
	first.fill(editor, syntheticClip(t, f.profile))
	first.press("导入")
	first.press("标注")
	first.saveNote(original)
	first.press("返回主页")
	first.find("打开 "+clipName, "button")
	first.quit()
	if _, err := os.Stat(f.storePath()); err != nil {
		t.Fatalf("missing library under the application ID: %v", err)
	}

	second := f.launch(title)
	second.openNotes(clipName)
	second.press("编辑 " + original)
	if got := second.find(noteEditor, "textField").Value; got != original {
		t.Fatalf("restored note: got %q, want %q", got, original)
	}
	second.saveNote(changed)
	second.absent("编辑 " + original)
	second.press("标注")
	second.saveNote(kept)
	second.quit()

	third := f.launch(title)
	third.openNotes(clipName)
	third.press("删除 " + changed)
	third.find("编辑 "+kept, "button")
	third.absent("编辑 " + changed)
	third.quit()

	last := f.launch(title)
	last.openNotes(clipName)
	last.find("编辑 "+kept, "button")
	last.absent("编辑 " + original)
	last.absent("编辑 " + changed)
	last.quit()
}

func TestNativeCorruptProfilePreserved(t *testing.T) {
	f := prepare(t)
	file := f.storePath()
	if err := os.MkdirAll(filepath.Dir(file), 0700); err != nil {
		t.Fatal(err)
	}
	original := []byte("invalid storage")
	if err := os.WriteFile(file, original, 0600); err != nil {
		t.Fatal(err)
	}
	app := f.launch(title)
	app.find("无法读取资料库，原文件已保留", "")
	for _, button := range []string{"导入视频", "录制屏幕"} {
		if !slices.Contains(app.find(button, "button").States, "disabled") {
			t.Fatalf("%q must be disabled after a storage failure", button)
		}
	}
	app.quit()
	root, err := os.OpenRoot(filepath.Dir(file))
	if err != nil {
		t.Fatal(err)
	}
	data, readErr := root.ReadFile(filepath.Base(file))
	if err = root.Close(); err != nil {
		t.Fatal(err)
	}
	if readErr != nil || !bytes.Equal(data, original) {
		t.Fatalf("corrupt profile changed after opening: %v", readErr)
	}
}
