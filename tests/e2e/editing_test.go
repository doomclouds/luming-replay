package e2e

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"testing"
	"time"
)

const (
	workbenchName = "镜像演示"
	workbenchFile = workbenchName + ".mp4"
	workbenchNote = "核对镜像位置"
)

func workbenchClip(t *testing.T, dir string) string {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "ffmpeg", "-nostdin", "-hide_banner", "-loglevel", "error",
		"-f", "lavfi", "-i", "testsrc2=size=640x360:rate=25", "-t", "8", "-an", "-vf", "hflip",
		"-c:v", "libx264", "-threads", "1", "-pix_fmt", "yuv420p", workbenchFile)
	cmd.Dir = dir
	mediaCommand(t, cmd)
	return filepath.Join(dir, workbenchFile)
}

func (app *application) importVideo(path string) {
	app.t.Helper()
	app.press("导入视频")
	app.fill(editor, path)
	app.press("导入")
	app.find("添加焦点", "button")
	app.find("播放位置", "slider")
}

func (app *application) playhead() string {
	app.t.Helper()
	timecode := regexp.MustCompile(`^[0-9]{2}:[0-9]{2}:[0-9]{2}$`)
	for _, element := range app.call("tree", nil).Nodes {
		if element.Role == "text" && timecode.MatchString(element.Label) {
			return element.Label
		}
	}
	app.t.Fatal("missing playhead timecode")
	return ""
}

func (app *application) playAndPause() {
	app.t.Helper()
	before := app.playhead()
	app.press("播放")
	app.find("暂停", "button")
	deadline := time.Now().Add(5 * time.Second)
	for app.playhead() == before {
		if time.Now().After(deadline) {
			app.t.Fatalf("playhead stalled at %s", before)
		}
		time.Sleep(20 * time.Millisecond)
	}
	app.press("暂停")
	app.find("播放", "button")
	paused := app.playhead()
	time.Sleep(160 * time.Millisecond)
	if after := app.playhead(); after != paused || paused <= before {
		app.t.Fatalf("playback %s → %s → %s did not advance and pause", before, paused, after)
	}
}

func (app *application) requirePlayhead(want string) {
	app.t.Helper()
	app.find(want, "text")
	if got := app.playhead(); got != want {
		app.t.Fatalf("playhead %s, want %s", got, want)
	}
}

func (app *application) seekFrames() {
	app.t.Helper()
	app.requirePlayhead("00:00:00")
	app.press("放大时间轴")
	app.find("缩小时间轴", "button")
	app.checkFrame("workbench-zoom")
	app.act(app.find("播放位置", "slider"), "focus")
	for range 4 {
		app.input("key", "Right")
	}
	app.requirePlayhead("00:00:04")
	for range 3 {
		app.input("key", "Left")
	}
	app.requirePlayhead("00:00:01")
	app.press("设为入点")
	app.press("下一帧")
	app.requirePlayhead("00:00:02")
	app.press("显示完整时间轴")
	app.requirePlayhead("00:00:02")
}

func (app *application) compareClips() {
	app.t.Helper()
	for i := range 3 {
		app.press("版本对比")
		app.press(clipName)
		app.find("A    "+workbenchName, "text")
		app.find("B    "+clipName, "text")
		app.find("B · 原片", "image")
		app.absent("画面")
		app.playAndPause()
		if i == 0 {
			app.checkFrame("workbench-compare")
		}
		app.input("key", "Escape")
		app.find("版本对比", "button")
		app.absent("B · 原片")
		app.find("添加焦点", "button")
	}
}

func (app *application) checkBackdrop() {
	app.t.Helper()
	for _, label := range []string{"暮光", "10%"} {
		if !slices.Contains(app.find(label, "button").States, "checked") {
			app.t.Fatalf("missing checked state on %s", label)
		}
	}
}

func (f *fixture) checkSavedEdits() {
	t := f.t
	t.Helper()
	var clips []struct {
		Title string
		In    time.Duration
		Style struct {
			Backdrop string
			Padding  int
		}
	}
	data, err := os.ReadFile(f.storePath())
	if err != nil {
		t.Fatal(err)
	}
	if err = json.Unmarshal(data, &clips); err != nil {
		t.Fatal(err)
	}
	for _, clip := range clips {
		if clip.Title != workbenchName {
			continue
		}
		if clip.Style.Backdrop != "dusk" || clip.Style.Padding != 10 || clip.In != 40*time.Millisecond {
			t.Fatalf("saved edits differ from the selected settings: %+v", clip)
		}
		return
	}
	t.Fatal("edited clip missing from library")
}

func (app *application) editMarker() {
	app.t.Helper()
	app.press("标注")
	app.saveNote(workbenchNote)
	app.press("撤销")
	app.absent("编辑 " + workbenchNote)
	app.press("重做")
	app.find("编辑 "+workbenchNote, "button")
	app.checkFrame("workbench-marker")
}

func TestNativeWorkbench(t *testing.T) {
	f := prepare(t)
	app := f.launch(title)
	app.importVideo(syntheticClip(t, f.profile))
	app.press("返回主页")
	app.importVideo(workbenchClip(t, f.profile))
	app.checkFrame("workbench-start")
	app.seekFrames()
	app.playAndPause()
	app.press("暮光")
	app.press("10%")
	app.checkBackdrop()
	app.checkFrame("workbench-single")
	app.compareClips()
	app.editMarker()
	app.quit()
	f.checkSavedEdits()
	reopened := f.launch(title)
	reopened.press("打开 " + workbenchName)
	reopened.find("添加焦点", "button")
	reopened.checkBackdrop()
	reopened.requirePlayhead("00:00:01")
	reopened.checkFrame("workbench-restored")
	reopened.press("标注")
	reopened.find("编辑 "+workbenchNote, "button")
	reopened.quit()
}
