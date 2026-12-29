package e2e

import (
	"context"
	"crypto/rand"
	"os/exec"
	"path/filepath"
	"regexp"
	"testing"
	"time"
)

func startSource(t *testing.T) (*childProcess, string) {
	t.Helper()
	token := rand.Text()
	if !regexp.MustCompile(`^[A-Z2-7]{26}$`).MatchString(token) {
		t.Fatal("invalid synthetic window token")
	}
	name := "Luming Replay Fixture " + token
	ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
	cmd := exec.CommandContext(ctx, "ffplay", "-hide_banner", "-loglevel", "error", "-nostats", "-an", "-sn",
		"-x", "640", "-y", "360", "-f", "lavfi", "-i", syntheticVideo, "-window_title")
	cmd.Args = append(cmd.Args, name)
	source := startProcess(t, cmd, cancel, "SDL_RENDER_DRIVER=software", "SDL_AUDIODRIVER=dummy")
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		window, err := visibleWindow(source.cmd.Process)
		if err != nil {
			t.Fatal(err)
		}
		if window != 0 {
			return source, name
		}
		select {
		case err := <-source.exit:
			source.exit = nil
			t.Fatalf("source exited before showing the window: %v", err)
		case <-time.After(50 * time.Millisecond):
		}
	}
	t.Fatal("no visible synthetic window")
	return nil, ""
}

func TestSyntheticWindow(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	setProfile(t, dir)
	source, _ := startSource(t)
	source.quit()
}

func (app *application) recordSource(source *childProcess, name string) {
	t := app.t
	t.Helper()
	app.press("录制窗口")
	app.fill("搜索窗口", name)
	app.press(name)
	window, err := visibleWindow(source.cmd.Process)
	if err != nil || window == 0 {
		t.Fatalf("isolated source is no longer visible: %v", err)
	}
	app.press("开始录制")
	app.find("停止录制", "button")
	app.find("录制中", "")
	select {
	case err := <-source.exit:
		source.exit = nil
		t.Fatalf("synthetic window closed during recording: %v", err)
	case <-time.After(3 * time.Second):
	}
	app.press("停止录制")
	app.find("标注", "button")
	source.quit()
}

func TestNativeCaptureAndExport(t *testing.T) {
	f := prepare(t)
	source, name := startSource(t)
	app := f.launch(title)
	app.recordSource(source, name)
	app.checkFrame("editor")
	app.press("标注")
	const annotation = "窗口中的移动色块"
	app.saveNote(annotation)
	app.checkFrame("annotation")
	app.press("导出")
	app.fill("导出路径", filepath.Join(f.profile, clipFile))
	app.press("开始导出")
	app.find("导出完成", "")
	app.checkFrame("export")
	checkVideo(t, f.profile)
	app.press("返回编辑器")
	app.press("交给 Codex")
	app.fill("问题描述", question)
	app.pressWhenReady("生成交接包")
	app.find("交接包已就绪", "")
	app.checkFrame("handoff")
	app.quit()
	f.verifyHandoff()
	recording := f.verifyRecording(annotation)
	reopened := f.launch(title)
	reopened.openNotes(recording)
	reopened.find("编辑 "+annotation, "button")
	reopened.quit()
}
