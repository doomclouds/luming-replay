package application_test

import (
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/doomclouds/luming-replay/internal/application"
	"github.com/doomclouds/luming-replay/internal/domain"
)

type memoryStore struct {
	clips             []domain.Clip
	readErr, writeErr error
	writes            int
}

func (m *memoryStore) Load() ([]domain.Clip, error) {
	return m.clips, m.readErr
}

func (m *memoryStore) Save(clips []domain.Clip) error {
	m.writes++
	if m.writeErr != nil {
		return m.writeErr
	}
	m.clips = clips
	return nil
}

func sampleClip() domain.Clip {
	return domain.Clip{
		ID: strings.Repeat("A", 26), Title: "演示", Path: "demo.mp4", Source: "import", Created: time.Unix(1, 0),
		Width: 640, Height: 360, FPS: 30, Duration: 2 * time.Second, Out: 2 * time.Second,
		Style: domain.Style{Backdrop: domain.Original},
		Marks: []domain.Mark{{ID: strings.Repeat("B", 26), Kind: domain.Note, At: time.Second, Text: "开始"}},
	}
}

func openLibrary(t *testing.T, store *memoryStore) *application.Library {
	t.Helper()
	book, err := application.New(store)
	if err != nil {
		t.Fatal(err)
	}
	return book
}

func checkClips(t *testing.T, book *application.Library, want ...domain.Clip) {
	t.Helper()
	got := book.All()
	if len(got) != len(want) || len(got) > 0 && !reflect.DeepEqual(got, want) {
		t.Fatalf("library: got %+v, want %+v", got, want)
	}
}

func TestFailedWriteKeepsClips(t *testing.T) {
	store := &memoryStore{}
	book := openLibrary(t, store)
	saved := sampleClip()
	if err := book.Add(saved); err != nil {
		t.Fatal(err)
	}
	draft := saved.Clone()
	draft.Title = "新标题"
	draft.Marks[0].Text = "未保存"
	another := sampleClip()
	another.ID = strings.Repeat("C", 26)
	store.writeErr = errors.New("write failed")
	for _, write := range []func() error{
		func() error { return book.Add(another) },
		func() error { return book.Edit(draft) },
		func() error { return book.Forget(saved.ID) },
	} {
		if err := write(); !errors.Is(err, store.writeErr) {
			t.Fatalf("write failure: %v", err)
		}
		checkClips(t, book, saved)
		checkClips(t, openLibrary(t, store), saved)
	}
	if draft.Marks[0].Text != "未保存" {
		t.Fatal("lost draft")
	}
	store.writeErr = nil
	if err := book.Edit(draft); err != nil {
		t.Fatal(err)
	}
	checkClips(t, openLibrary(t, store), draft)
}

func TestClipIdentity(t *testing.T) {
	store := &memoryStore{}
	book := openLibrary(t, store)
	original := sampleClip()
	other := sampleClip()
	other.ID = strings.Repeat("C", 26)
	for _, c := range []domain.Clip{original, other} {
		if err := book.Add(c); err != nil {
			t.Fatal(err)
		}
	}
	duplicate := original.Clone()
	duplicate.Title = "新名字"
	if book.Add(duplicate) == nil {
		t.Fatal("accepted duplicate ID")
	}
	checkMediaIdentity(t, book, original)
	if store.writes != 2 {
		t.Fatal("invalid operation reached storage")
	}
	checkClips(t, book, other, original)
	if err := book.Forget(original.ID); err != nil {
		t.Fatal(err)
	}
	if !errors.Is(book.Edit(duplicate), application.ErrMissing) ||
		!errors.Is(book.Forget(original.ID), application.ErrMissing) {
		t.Fatal("accepted stale ID")
	}
	checkClips(t, book, other)
	checkClips(t, openLibrary(t, store), other)
}

func checkMediaIdentity(t *testing.T, book *application.Library, original domain.Clip) {
	t.Helper()
	for _, change := range []func(*domain.Clip){
		func(c *domain.Clip) { c.Path = "other.mp4" },
		func(c *domain.Clip) { c.Duration++ },
		func(c *domain.Clip) { c.Version.Size++ },
		func(c *domain.Clip) { c.Source = domain.Display },
		func(c *domain.Clip) { c.Created = c.Created.Add(time.Second) },
		func(c *domain.Clip) { c.Width++ },
		func(c *domain.Clip) { c.Height++ },
		func(c *domain.Clip) { c.FPS++ },
		func(c *domain.Clip) { c.Audio = !c.Audio },
	} {
		changed := original.Clone()
		change(&changed)
		if err := book.Edit(changed); err == nil {
			t.Errorf("accepted changed media: %+v", changed)
		}
	}
}

func TestEditEquivalentCreationTime(t *testing.T) {
	original := sampleClip()
	original.Created = time.Now()
	book := openLibrary(t, &memoryStore{clips: []domain.Clip{original}})
	draft := original.Clone()
	draft.Created = draft.Created.UTC()
	draft.Title = "新标题"
	if err := book.Edit(draft); err != nil {
		t.Fatal(err)
	}
	checkClips(t, book, draft)
}

func TestClipIsolation(t *testing.T) {
	original := sampleClip()
	store := &memoryStore{clips: []domain.Clip{original.Clone()}}
	book := openLibrary(t, store)
	store.clips[0].Marks[0].Text = "加载后修改"
	checkClips(t, book, original)
	other := sampleClip()
	other.ID = strings.Repeat("C", 26)
	if err := book.Add(other); err != nil {
		t.Fatal(err)
	}
	other.Marks[0].Text = "添加后修改"
	expected := sampleClip()
	expected.ID = other.ID
	checkClips(t, book, expected, original)
	draft := book.All()[1]
	draft.Marks[0].Text = "编辑"
	checkClips(t, book, expected, original)
	if err := book.Edit(draft); err != nil {
		t.Fatal(err)
	}
	confirmed := draft.Clone()
	draft.Marks[0].Text = "编辑后修改"
	snapshot := book.All()
	snapshot[0].Title = "外部修改"
	snapshot[1].Marks[0].Text = "外部修改"
	checkClips(t, book, expected, confirmed)
	checkClips(t, openLibrary(t, store), expected, confirmed)
	store.clips[0].Marks[0].Text = "存储修改"
	store.clips[1].Marks[0].Text = "存储修改"
	checkClips(t, book, expected, confirmed)
}

func TestReadOnlyLibrary(t *testing.T) {
	c := sampleClip()
	for _, store := range []*memoryStore{
		{readErr: errors.New("read failed")},
		{clips: []domain.Clip{c, c}},
	} {
		book, err := application.New(store)
		if err == nil || !book.ReadOnly() || !errors.Is(book.Add(c), application.ErrReadOnly) || store.writes != 0 {
			t.Fatalf("unreadable library accepted write: %v", err)
		}
		checkClips(t, book)
	}
}
