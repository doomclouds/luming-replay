package application

import (
	"errors"
	"slices"
	"sync"

	"github.com/doomclouds/luming-replay/internal/domain"
)

type Store interface {
	Load() ([]domain.Clip, error)
	Save([]domain.Clip) error
}

type Library struct {
	write sync.Mutex
	mu    sync.RWMutex
	store Store
	clips []domain.Clip
}

var (
	ErrReadOnly = errors.New("recording library unavailable")
	ErrMissing  = errors.New("recording not found")
)

func New(store Store) (*Library, error) {
	items, err := store.Load()
	if err != nil {
		return &Library{}, err
	}
	if err = domain.Validate(items); err != nil {
		return &Library{}, err
	}
	return &Library{store: store, clips: copyClips(items)}, nil
}

func copyClips(items []domain.Clip) []domain.Clip {
	result := make([]domain.Clip, len(items))
	for i, c := range items {
		result[i] = c.Clone()
	}
	return result
}

func (l *Library) ReadOnly() bool { return l.store == nil }

func (l *Library) All() []domain.Clip {
	l.mu.RLock()
	defer l.mu.RUnlock()
	return copyClips(l.clips)
}

func (l *Library) Add(clip domain.Clip) error {
	l.write.Lock()
	defer l.write.Unlock()
	return l.persist(append([]domain.Clip{clip.Clone()}, l.clips...))
}

func (l *Library) Edit(clip domain.Clip) error {
	l.write.Lock()
	defer l.write.Unlock()
	next := slices.Clone(l.clips)
	for i, previous := range next {
		if previous.ID != clip.ID {
			continue
		}
		if !sameMedia(previous, clip) {
			return errors.New("attempted to replace the source video")
		}
		next[i] = clip.Clone()
		return l.persist(next)
	}
	return ErrMissing
}

func sameMedia(a, b domain.Clip) bool {
	return a.Path == b.Path && a.Version == b.Version && a.Source == b.Source && a.Created.Equal(b.Created) &&
		a.Duration == b.Duration && a.Width == b.Width && a.Height == b.Height && a.FPS == b.FPS && a.Audio == b.Audio
}

func (l *Library) Forget(id string) error {
	l.write.Lock()
	defer l.write.Unlock()
	i := slices.IndexFunc(l.clips, func(c domain.Clip) bool { return c.ID == id })
	if i < 0 {
		return ErrMissing
	}
	return l.persist(slices.Delete(slices.Clone(l.clips), i, i+1))
}

func (l *Library) persist(next []domain.Clip) error {
	if l.ReadOnly() {
		return ErrReadOnly
	}
	if err := domain.Validate(next); err != nil {
		return err
	}
	if err := l.store.Save(copyClips(next)); err != nil {
		return errors.Join(domain.ErrSave, err)
	}
	l.mu.Lock()
	l.clips = next
	l.mu.Unlock()
	return nil
}
