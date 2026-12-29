package e2e

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

func (f *fixture) launchDuplicate() {
	t := f.t
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "./app")
	cmd.Env = append(os.Environ(), "MYGO_AUTOMATION=duplicate.sock", "XDG_RUNTIME_DIR="+t.TempDir())
	cmd.Stderr = os.Stderr
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	if err := cmd.Wait(); err != nil {
		t.Fatalf("duplicate process should exit cleanly: %v, context: %v", err, ctx.Err())
	}
	t.Logf("duplicate exited normally pid=%d", cmd.Process.Pid)
}

func TestNativeSingleInstance(t *testing.T) {
	f := prepare(t)
	draft := syntheticClip(t, f.profile)
	first := f.launch(title)
	first.press("导入视频")
	first.fill(editor, draft)
	f.launchDuplicate()
	first.waitForWindow(title)
	if got := first.find(editor, "textField").Value; got != draft {
		t.Fatalf("draft after relaunch: got %q, want %q", got, draft)
	}
	first.press("导入")
	first.find("标注", "button")
	first.press("返回主页")
	first.find("打开 "+clipName, "button")
	first.quit()

	t.Setenv("MYGO_LOCALE", "en")
	reopened := f.launch(title)
	reopened.find("Import video", "button")
	reopened.find("Open "+clipName, "button")
	reopened.checkFrame("home-en")
	reopened.quit()
}

func TestNativeIndependentProfiles(t *testing.T) {
	f := prepare(t)
	draft := filepath.Join(f.profile, "尚未导入.mp4")
	first := f.launch(title)
	first.press("导入视频")
	first.fill(editor, draft)

	profile := t.TempDir()
	setProfile(t, profile)
	other := (&fixture{t: t, profile: profile}).launch(title)
	other.press("导入视频")
	if got := other.find(editor, "textField").Value; got != "" {
		t.Fatalf("profile inherited another window's draft: %q", got)
	}
	other.fill(editor, syntheticClip(t, profile))
	other.press("导入")
	other.find("标注", "button")
	other.press("返回主页")
	other.find("打开 "+clipName, "button")
	first.waitForWindow(title)
	first.absent("打开 " + clipName)
	if got := first.find(editor, "textField").Value; got != draft {
		t.Fatalf("draft changed after opening another profile: %q", got)
	}
	other.quit()
	first.quit()
	setProfile(t, f.profile)
	reopened := f.launch(title)
	reopened.find("导入视频", "button")
	reopened.absent("打开 " + clipName)
	reopened.quit()
}
