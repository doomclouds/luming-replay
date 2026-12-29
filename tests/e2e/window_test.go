package e2e

import (
	"bytes"
	"errors"
	"image/png"
	"os"
	"path/filepath"
	"slices"
	"time"
)

type window struct {
	Title, Kind string
	Visible     bool
}

type node struct {
	Bounds                 struct{ X, Y, Width, Height float64 }
	ID, Role, Label, Value string
	States, Actions        []string
}

type result struct {
	Windows []window
	Nodes   []node
	PNG     []byte
}

func (app *application) call(method string, params any) result {
	app.t.Helper()
	if err := app.conn.SetDeadline(time.Now().Add(10 * time.Second)); err != nil {
		app.t.Fatal(err)
	}
	app.sequence++
	req := map[string]any{"id": app.sequence, "method": method, "params": params}
	if err := app.encoder.Encode(req); err != nil {
		app.t.Fatalf("%s: %v", method, err)
	}
	var reply struct {
		ID     int
		Result result
		Error  *struct{ Code, Message string }
	}
	if err := app.decoder.Decode(&reply); err != nil {
		app.t.Fatalf("%s: %v", method, err)
	}
	if reply.Error != nil || reply.ID != app.sequence {
		app.t.Fatalf("%s response %d: %+v", method, reply.ID, reply.Error)
	}
	return reply.Result
}

func (app *application) waitForWindow(title string) {
	app.t.Helper()
	deadline := time.Now().Add(15 * time.Second)
	for {
		windows := app.call("windows", nil).Windows
		if len(windows) == 1 && windows[0].Title == title &&
			windows[0].Kind == "content" && windows[0].Visible {
			return
		}
		if time.Now().After(deadline) {
			app.t.Fatalf("no visible native window %q: %+v", title, windows)
		}
		time.Sleep(50 * time.Millisecond)
	}
}

func (app *application) find(label, role string) node {
	app.t.Helper()
	deadline := time.Now().Add(15 * time.Second)
	for {
		nodes := app.call("tree", nil).Nodes
		found := app.match(nodes, label, role)
		if found.ID != "" && !slices.Contains(found.States, "offscreen") {
			return found
		}
		if time.Now().After(deadline) {
			app.t.Fatalf("missing visible %q role=%q among %d native elements", label, role, len(nodes))
		}
		time.Sleep(50 * time.Millisecond)
	}
}

func (app *application) match(nodes []node, label, role string) node {
	app.t.Helper()
	var found node
	for _, n := range nodes {
		if n.Label != label || role != "" && n.Role != role {
			continue
		}
		if found.ID != "" {
			app.t.Fatalf("ambiguous element %q with role %q", label, role)
		}
		found = n
	}
	return found
}

func (app *application) absent(label string) {
	app.t.Helper()
	app.call("idle", nil)
	for _, n := range app.call("tree", nil).Nodes {
		if n.Label == label {
			app.t.Fatalf("unexpected element %q after operation", label)
		}
	}
}

func (app *application) act(n node, action string) {
	app.t.Helper()
	if slices.Contains(n.States, "disabled") || !slices.Contains(n.Actions, action) {
		app.t.Fatalf("cannot %s %q, states=%v actions=%v", action, n.Label, n.States, n.Actions)
	}
	app.call("act", map[string]string{"id": n.ID, "action": action})
	app.call("idle", nil)
}

func (app *application) press(label string) {
	app.t.Helper()
	app.act(app.find(label, "button"), "press")
}

func (app *application) input(kind, value string) {
	app.t.Helper()
	event := map[string]string{"type": kind, kind: value}
	app.call("input", map[string]any{"events": []any{event}})
	app.call("idle", nil)
}

func (app *application) fill(label, value string) {
	app.t.Helper()
	app.act(app.find(label, "textField"), "focus")
	app.input("key", "CmdOrCtrl+A")
	app.input("text", value)
	if got := app.find(label, "textField").Value; got != value {
		app.t.Fatalf("field %q: expected %q, got %q", label, value, got)
	}
}

func (app *application) checkFrame(name string) {
	app.t.Helper()
	app.call("idle", nil)
	frame := app.call("capture", nil).PNG
	image, err := png.Decode(bytes.NewReader(frame))
	if err != nil {
		app.t.Fatalf("decode native frame: %v", err)
	}
	bounds := image.Bounds()
	if bounds.Empty() {
		app.t.Fatal("empty native frame")
	}
	app.t.Logf("native frame %s %d x %d", name, bounds.Dx(), bounds.Dy())
	if dir := os.Getenv("LUMING_REPLAY_EVIDENCE"); dir != "" {
		if err := writeFrame(dir, name, frame); err != nil {
			app.t.Fatal(err)
		}
	}
}

func writeFrame(dir, name string, frame []byte) error {
	if !filepath.IsAbs(dir) {
		return errors.New("LUMING_REPLAY_EVIDENCE must be an absolute directory")
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return err
	}
	file, err := root.OpenFile(name+".png", os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return errors.Join(err, root.Close())
	}
	_, err = file.Write(frame)
	return errors.Join(err, file.Close(), root.Close())
}
