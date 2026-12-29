package application_test

import (
	"context"
	"errors"
	"reflect"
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
	marks     []domain.Mark
	recorded  string
	probed    string
	probeErr  error
	recordErr error
	published bool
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
	return domain.Take{Published: f.published, Marks: f.marks}, f.recordErr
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
	if err := recordWithMarks(t, nil); err != nil {
		t.Fatal(err)
	}
}

func TestPublishedRecordingCleanupFailure(t *testing.T) {
	cause := errors.New("segment locked")
	err := recordWithMarks(t, cause)
	if !errors.Is(err, application.ErrCleanup) || !errors.Is(err, cause) {
		t.Fatalf("cleanup failure: %v", err)
	}
}

func recordWithMarks(t *testing.T, cause error) error {
	t.Helper()
	mark := domain.Mark{ID: strings.Repeat("D", 26), Kind: domain.Click, At: 2 * time.Second, X: 0.75, Y: 0.5}
	f := &recordingFixture{published: true, marks: []domain.Mark{mark}, recordErr: cause}
	store := &memoryStore{}
	book := recordingWorkspace(t, store, f)
	got, err := book.Record(t.Context(), captureConfig(), nil, nil)
	if store.writes != 1 || got.ID == "" {
		t.Fatalf("registered %d times, ID %q", store.writes, got.ID)
	}
	if got.Path != "测试 录制.mp4" || got.Path != f.recorded || got.Path != f.probed || got.Source != domain.Display {
		t.Fatalf("unexpected recording: %+v", got)
	}
	if f.marks[0] != mark {
		t.Fatal("mutated the recorder's marks")
	}
	mark.At = got.Duration
	if !got.Style.Zoom || !reflect.DeepEqual(got.Marks, []domain.Mark{mark}) {
		t.Fatalf("recorded marks: %+v", got.Marks)
	}
	f.marks[0].X = 0
	checkClips(t, book.Library, got)
	checkClips(t, openLibrary(t, store), got)
	return err
}

func TestUnpublishedRecordingFailure(t *testing.T) {
	cause := errors.New("link failed")
	f := &recordingFixture{recordErr: cause}
	store := &memoryStore{}
	book := recordingWorkspace(t, store, f)
	got, err := book.Record(t.Context(), captureConfig(), nil, nil)
	if !reflect.DeepEqual(err, cause) || got.ID != "" || f.probed != "" || store.writes != 0 {
		t.Fatalf("unpublished recording reached library: %+v, %v", got, err)
	}
	checkClips(t, book.Library)
}

func TestRecordingIngestFailure(t *testing.T) {
	cause := errors.New("cannot ingest")
	for _, tc := range []struct {
		store   *memoryStore
		fixture *recordingFixture
	}{
		{&memoryStore{writeErr: cause}, &recordingFixture{published: true}},
		{&memoryStore{}, &recordingFixture{published: true, probeErr: cause}},
	} {
		for _, cleanup := range []error{nil, errors.New("segment locked")} {
			tc.fixture.recordErr = cleanup
			book := recordingWorkspace(t, tc.store, tc.fixture)
			got, err := book.Record(t.Context(), captureConfig(), nil, nil)
			checkRecovery(t, got, err, tc.fixture.recorded, cause)
			if cleanup != nil && !errors.Is(err, cleanup) {
				t.Fatalf("lost cleanup error: %v", err)
			}
			checkClips(t, book.Library)
			checkClips(t, openLibrary(t, tc.store))
		}
	}
}

func checkRecovery(t *testing.T, got domain.Clip, err error, path string, cause error) {
	t.Helper()
	if got.ID != "" || !errors.Is(err, cause) || errors.Is(err, application.ErrCleanup) {
		t.Fatalf("invalid registration result: %+v, %v", got, err)
	}
	if path == "" || !strings.Contains(err.Error(), path) {
		t.Fatalf("missing recording recovery path: %v", err)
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
