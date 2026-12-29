package e2e

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"testing"
	"time"
)

type fixture struct {
	t       *testing.T
	profile string
}

type childProcess struct {
	t    *testing.T
	cmd  *exec.Cmd
	exit chan error
}

type application struct {
	*childProcess
	conn     net.Conn
	encoder  *json.Encoder
	decoder  *json.Decoder
	sequence int
}

var buildApplication func() (string, error)

func TestMain(m *testing.M) {
	var directory string
	buildApplication = sync.OnceValues(func() (string, error) {
		var err error
		directory, err = os.MkdirTemp("", "luming-replay-e2e-")
		if err != nil {
			return "", err
		}
		build := exec.Command("go", "install", "-overlay=tests/e2e/overlay.json", "./cmd/app")
		build.Dir = "../.."
		build.Env = append(os.Environ(), "GOBIN="+directory, "GOPROXY=off", "GOSUMDB=off")
		build.Stdout, build.Stderr = os.Stdout, os.Stderr
		return directory, build.Run()
	})
	code := m.Run()
	if directory != "" {
		if err := os.RemoveAll(directory); err != nil {
			if _, writeErr := fmt.Fprintln(os.Stderr, err); writeErr != nil {
				os.Exit(1)
			}
			os.Exit(1)
		}
	}
	os.Exit(code)
}

func prepare(t *testing.T) *fixture {
	t.Helper()
	directory, err := buildApplication()
	if err != nil {
		t.Fatalf("build automation app: %v", err)
	}
	t.Chdir(directory)
	profile := filepath.Join(t.TempDir(), "配置 空间")
	if err := os.Mkdir(profile, 0700); err != nil {
		t.Fatal(err)
	}
	setProfile(t, profile)
	t.Setenv("MYGO_LOCALE", "zh-Hans")
	return &fixture{t: t, profile: profile}
}

func setProfile(t *testing.T, profile string) {
	t.Helper()
	keys := []string{"HOME", "USERPROFILE", "APPDATA", "LOCALAPPDATA",
		"XDG_CONFIG_HOME", "XDG_DATA_HOME", "XDG_CACHE_HOME"}
	for _, key := range keys {
		t.Setenv(key, profile)
	}
}

func startProcess(t *testing.T, cmd *exec.Cmd, cancel context.CancelFunc, env ...string) *childProcess {
	t.Helper()

	cmd.Env = append(os.Environ(), env...)
	cmd.Stderr = os.Stderr
	if err := cmd.Start(); err != nil {
		cancel()
		t.Fatal(err)
	}
	process := &childProcess{t: t, cmd: cmd, exit: make(chan error, 1)}
	go func() { process.exit <- cmd.Wait() }()
	t.Cleanup(func() {
		cancel()
		if process.exit != nil {
			if err := <-process.exit; err != nil {
				t.Logf("cleaning up child process: %v", err)
			}
		}
	})
	t.Logf("started %s pid=%d", filepath.Base(cmd.Path), cmd.Process.Pid)
	return process
}

func (f *fixture) launch(title string) *application {
	t := f.t
	t.Helper()
	socket := "window-" + rand.Text() + ".sock"
	ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
	cmd := exec.CommandContext(ctx, "./app")
	app := &application{childProcess: startProcess(t, cmd, cancel, "MYGO_AUTOMATION="+socket)}
	t.Cleanup(func() {
		if app.conn != nil {
			if err := app.conn.Close(); err != nil {
				t.Error(err)
			}
		}
	})
	app.connect(socket)
	app.waitForWindow(title)
	return app
}

func (app *application) connect(socket string) {
	app.t.Helper()
	deadline := time.Now().Add(15 * time.Second)
	for {
		conn, err := net.DialTimeout("unix", socket, time.Second)
		if err == nil {
			app.conn = conn
			app.encoder, app.decoder = json.NewEncoder(conn), json.NewDecoder(conn)
			return
		}
		if time.Now().After(deadline) {
			app.t.Fatalf("waiting for MyGo automation: %v", err)
		}
		select {
		case exitErr := <-app.exit:
			app.exit = nil
			app.t.Fatalf("application exited before opening its window: %v", exitErr)
		case <-time.After(40 * time.Millisecond):
		}
	}
}

func (app *application) quit() {
	app.t.Helper()
	if err := app.conn.Close(); err != nil {
		app.t.Fatal(err)
	}
	app.conn = nil
	app.childProcess.quit()
}

func (process *childProcess) quit() {
	process.t.Helper()
	if err := requestClose(process.cmd.Process); err != nil {
		process.t.Fatal(err)
	}
	select {
	case err := <-process.exit:
		process.exit = nil
		if err != nil {
			process.t.Fatalf("process exit: %v", err)
		}
		process.t.Logf("closed pid=%d", process.cmd.Process.Pid)
	case <-time.After(10 * time.Second):
		process.t.Fatal("child process did not exit")
	}
}
