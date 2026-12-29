package recording

import (
	"testing"

	"github.com/doomclouds/luming-replay/internal/desktop/view"
	"github.com/doomclouds/luming-replay/internal/domain"

	"github.com/egoist/mygo/ui"
)

func TestStopRemainsAvailable(t *testing.T) {
	s := Page{Host: view.NewHost(), picker: captureState{commands: make(chan domain.Command, 4)}}
	for range 30 {
		s.command(domain.Flag)
	}
	s.command(domain.Stop)
	s.command(domain.Stop)
	if !s.picker.stopping {
		t.Fatal("cannot stop a busy recording")
	}
	close(s.picker.commands)
	commands := 0
	for cmd := range s.picker.commands {
		if cmd == domain.Stop {
			commands++
		}
	}
	if commands != 1 {
		t.Fatal("expected exactly one stop")
	}
}

func TestSameTitleSources(t *testing.T) {
	a := domain.Source{Handle: 2, PID: 503, Name: "editor", Width: 100, Height: 100}
	b := a
	b.Handle = 4
	an, ai := sourceCaption(a, true)
	bn, bi := sourceCaption(b, true)
	if an == bn || ai == bi {
		t.Fatal("indistinguishable targets")
	}
	original, _ := sourceCaption(a, false)
	if original != a.Name {
		t.Fatal("unexpected name for unique target")
	}
}

func TestFlagFeedback(t *testing.T) {
	h := view.NewHost()
	defer h.Close()
	h.SetLocale("zh-Hans")
	s := Page{Host: h, picker: captureState{commands: make(chan domain.Command, 3)}}
	win := ui.NewTester(h.Feedback, 480, 152)
	s.command(domain.Flag)
	s.command(domain.Flag)
	if len(s.picker.commands) != 1 {
		t.Fatal("more than one unacknowledged marker")
	}
	win.Frame()
	if win.HasText("已标记") {
		t.Fatal("reported a marker before capture confirmed it")
	}
	s.recordProgress(domain.Progress{Rejected: 1})
	win.Frame()
	if !win.HasText("标记未写入") {
		t.Fatal("rejection lost")
	}
	s.command(domain.Flag)
	if len(s.picker.commands) != 2 {
		t.Fatal("new marker blocked after rejection")
	}
	s.recordProgress(domain.Progress{Rejected: 1, Flags: 1})
	win.Frame()
	if !win.HasText("已标记") {
		t.Fatal("no positive acknowledgement")
	}
}
