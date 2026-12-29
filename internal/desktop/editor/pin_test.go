package editor

import (
	"context"
	"crypto/rand"
	"strings"
	"testing"
	"time"

	"github.com/doomclouds/luming-replay/internal/application"
	"github.com/doomclouds/luming-replay/internal/desktop/view"
	"github.com/doomclouds/luming-replay/internal/domain"
	"github.com/doomclouds/luming-replay/internal/locales"
)

func TestCompareWhileSaving(t *testing.T) {
	s := newEditor(t, "en")
	other := s.edit.clip
	other.ID = rand.Text()
	s.compare(other)
	s.Job(func(context.Context) (func(), error) {
		s.compare(domain.Clip{})
		s.newMark()
		if s.edit.other.ID != other.ID || s.edit.tab != locales.Edits {
			t.Fatal("editor changed while player was busy")
		}
		return nil, nil
	})
	s.compare(domain.Clip{})
	if s.edit.other.ID != "" {
		t.Fatal("comparison still active after save")
	}
}

func TestPinHandoff(t *testing.T) {
	s := newEditor(t, "zh-Hans")
	s.edit.tab = locales.Marks

	s.seek(3 * time.Second)
	s.focus(0.28, 0.65)
	if !s.Unsaved() {
		t.Fatal("pin discarded without notice")
	}
	s.seek(6 * time.Second)
	note := s.noteClip("复查这一帧").Marks[0]
	if !note.Pinned || note.At != 3*time.Second || coordinates(note) != "28%, 65%" {
		t.Fatal("marker position followed the playhead")
	}
	s.edit.clearDraft()
	s.edit.clip.Marks = []domain.Mark{note}
	s.linkMark(note)
	if s.player.Snapshot().Presented != note.At || s.edit.tab != locales.Handoff ||
		!strings.Contains(s.edit.question, "28%, 65%") {
		t.Fatal("wrong marker time or source coordinates")
	}
	if s.visiblePin().Pinned {
		t.Fatal("unexpected overlay outside the marker tab")
	}
	s.edit.tab = locales.Marks
	if !s.visiblePin().Pinned {
		t.Fatal("missing pin on its source frame")
	}
}

func TestPinKeepsExistingQuestion(t *testing.T) {
	s := newEditor(t, "zh-Hans")
	s.edit.tab = locales.Marks

	note := domain.Mark{At: s.edit.clip.In, Text: "pin"}
	s.edit.question = "保留原有问题"
	s.linkMark(note)
	if s.edit.question != "保留原有问题" || s.edit.tab != locales.Marks {
		t.Fatal("question overwritten")
	}
}

func TestExcludeOutsideMarker(t *testing.T) {
	s := newEditor(t, "en")
	s.edit.tab = locales.Marks

	s.linkMark(domain.Mark{At: s.edit.clip.Out, Text: "outside"})
	if s.edit.question != "" || s.edit.tab == locales.Handoff {
		t.Fatal("attached text outside the selection")
	}
}

func newEditor(t *testing.T, language string) *Page {
	t.Helper()
	host := view.NewHost()
	host.SetLocale(language)
	page := New(host, &application.Workspace{}, nil)
	page.Open(domain.Clip{ID: rand.Text(), Title: "demo", Created: time.Now(), Path: "demo.mp4",
		Width: 640, Height: 360,
		FPS: 25, In: time.Second, Out: 9 * time.Second, Duration: 10 * time.Second,
		Style: domain.Style{Backdrop: domain.Original}},
		domain.Software)
	t.Cleanup(func() { page.Close(); host.Close() })
	return page
}

func TestIssueTimeRetained(t *testing.T) {
	s := newEditor(t, "zh-Hans")
	mark := domain.Mark{ID: rand.Text(), At: 3 * time.Second, Kind: domain.Note, Text: "片段",
		X: 0.28, Y: 0.65, Pinned: true}
	s.edit.clip.Marks = []domain.Mark{mark}
	s.linkMark(mark)
	s.seek(8 * time.Second)
	if s.questionTime() != mark.At || s.player.Snapshot().Position != 8*time.Second {
		t.Fatal("lost marker context")
	}
	s.edit.clip.In = 5 * time.Second
	s.bundle()
	if s.edit.feedback.Dir != "" {
		t.Fatal("shared an excluded frame")
	}
}

func TestSeekInvalidatesBundle(t *testing.T) {
	s := newEditor(t, "en")
	s.edit.feedback = domain.Package{Dir: "first"}
	s.seek(2 * time.Second)
	if s.edit.feedback.Dir != "" || s.player.Snapshot().Position != 2*time.Second {
		t.Fatal("stale handoff after seeking")
	}
	s.Job(func(context.Context) (func(), error) {
		s.seek(4 * time.Second)
		if s.player.Snapshot().Position != 2*time.Second {
			t.Fatal("moved playhead during export")
		}
		return nil, nil
	})
}

func TestHistoryIsolatesMarksOnWrite(t *testing.T) {
	page := newEditor(t, "en")
	clip := page.edit.clip
	clip.Marks = []domain.Mark{{ID: rand.Text(), Text: "saved", Kind: domain.Note, At: time.Second}}
	page.Open(clip, domain.Software)
	page.setBackground(domain.Dusk)
	if &page.edit.clip.Marks[0] != &page.edit.saved.Marks[0] {
		t.Fatal("style changes copied unchanged markers")
	}
	page.editMark(clip.Marks[0])
	updated := page.noteClip("updated")
	if page.edit.saved.Marks[0].Text != "saved" || updated.Marks[0].Text != "updated" {
		t.Fatal("editing a new draft changed previous snapshots")
	}
}
