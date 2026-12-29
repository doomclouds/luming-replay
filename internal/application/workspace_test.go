package application_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/doomclouds/luming-replay/internal/application"
	"github.com/doomclouds/luming-replay/internal/domain"
)

type recordingFixture struct {
	application.Recorder
	application.Engine
	application.Files
	marks    []domain.Mark
	recorded string
	probed   string
	probeErr error
}

func (f *recordingFixture) Recording() (string, error) {
	return "测试 录制.mp4", nil
}

func (f *recordingFixture) Name(string) string {
	return "测试 录制"
}

func (f *recordingFixture) Record(_ context.Context, _ domain.Capture, path string,
	_ <-chan domain.Command, _ func(domain.Progress)) (domain.Take, error) {
	f.recorded = path
	return domain.Take{Marks: f.marks}, nil
}

func (f *recordingFixture) Probe(_ context.Context, path string) (domain.Clip, error) {
	f.probed = path
	return domain.Clip{Path: path, Width: 640, Height: 360, FPS: 30,
		Duration: time.Second, Out: time.Second}, f.probeErr
}

func recordingWorkspace(t *testing.T, store *memoryStore, f *recordingFixture) *application.Workspace {
	t.Helper()
	return &application.Workspace{Library: openLibrary(t, store), Files: f, Recorder: f, Media: f}
}

func captureConfig() domain.Capture {
	return domain.Capture{Source: domain.Source{Kind: domain.Display, Handle: 1, Width: 640, Height: 360},
		FPS: 30, Encoder: domain.Software}
}

func TestRecordedMarks(t *testing.T) {
	mark := domain.Mark{ID: strings.Repeat("D", 26), Kind: domain.Click, At: 2 * time.Second, X: 0.75, Y: 0.5}
	f := &recordingFixture{marks: []domain.Mark{mark}}
	book := recordingWorkspace(t, &memoryStore{}, f)
	got, err := book.Record(t.Context(), captureConfig(), nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if got.Path != "测试 录制.mp4" || got.Path != f.recorded || got.Path != f.probed || got.Source != domain.Display {
		t.Fatalf("unexpected recording: %+v", got)
	}
	if !got.Style.Zoom || len(got.Marks) != 1 || got.Marks[0].At != got.Duration || f.marks[0] != mark {
		t.Fatalf("recorded marks: %+v", got.Marks)
	}
	f.marks[0].X = 0
	checkClips(t, book.Library, got)
}

func TestRecordingIngestFailure(t *testing.T) {
	cause := errors.New("cannot ingest")
	for _, tc := range []struct {
		store   *memoryStore
		fixture *recordingFixture
	}{
		{&memoryStore{writeErr: cause}, &recordingFixture{}},
		{&memoryStore{}, &recordingFixture{probeErr: cause}},
	} {
		book := recordingWorkspace(t, tc.store, tc.fixture)
		_, err := book.Record(t.Context(), captureConfig(), nil, nil)
		if !errors.Is(err, cause) || tc.fixture.recorded == "" || !strings.Contains(err.Error(), tc.fixture.recorded) {
			t.Fatalf("recording recovery path: %v", err)
		}
		checkClips(t, book.Library)
	}
}

func TestCanceledImport(t *testing.T) {
	f := &recordingFixture{}
	store := &memoryStore{}
	book := recordingWorkspace(t, store, f)
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	_, err := book.Import(ctx, "  本地 视频.mp4  ")
	if !errors.Is(err, context.Canceled) || store.writes != 0 {
		t.Fatalf("canceled import: %v", err)
	}
	checkClips(t, book.Library)
}
