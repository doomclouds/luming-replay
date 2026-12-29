package storage

import (
	"bytes"
	"crypto/rand"
	"encoding/json"
	jsonv2 "encoding/json/v2"
	"errors"
	"io"
	"os"
	"path/filepath"
	"sync"

	"github.com/doomclouds/luming-replay/internal/domain"
)

const filename = "library.json"
const limit = 32 << 20

type Store struct {
	root     *os.Root
	mu       sync.Mutex
	snapshot []byte
	loaded   bool
}

func Open(dir string) (*Store, error) {
	if !filepath.IsAbs(dir) {
		return nil, errors.New("absolute path required")
	}
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, err
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, err
	}
	return &Store{root: root}, nil
}

func (s *Store) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.root.Close()
}

func (s *Store) read() ([]byte, error) {
	info, err := s.root.Lstat(filename)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() || info.Size() == 0 || info.Size() > limit {
		return nil, errors.New("invalid recording library")
	}
	file, err := s.root.Open(filename)
	if err != nil {
		return nil, err
	}
	data, err := io.ReadAll(io.LimitReader(file, limit+1))
	return data, errors.Join(err, file.Close())
}

func (s *Store) Load() ([]domain.Clip, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.loaded = false
	data, err := s.read()
	if err != nil {
		return nil, err
	}
	clips := make([]domain.Clip, 0)
	if data != nil {
		if err = jsonv2.Unmarshal(data, &clips, jsonv2.RejectUnknownMembers(true),
			json.FormatDurationAsNano(true)); err != nil {
			return nil, err
		}
	}
	if err = validate(clips); err != nil {
		return nil, err
	}
	s.snapshot = data
	s.loaded = true
	return clips, nil
}

func (s *Store) Save(clips []domain.Clip) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.loaded {
		return errors.New("read the library before writing")
	}
	if err := validate(clips); err != nil {
		return err
	}
	data, err := jsonv2.Marshal(clips, json.FormatDurationAsNano(true))
	if err != nil {
		return err
	}
	if len(data) > limit {
		return domain.ErrLimit
	}
	old, err := s.read()
	if err != nil {
		return err
	}
	if !bytes.Equal(old, s.snapshot) {
		return errors.New("recording library was changed by another process")
	}
	if err = s.replace(data); err != nil {
		return err
	}
	s.snapshot = data
	return nil
}

func (s *Store) replace(data []byte) error {
	path := ".clip-" + rand.Text()
	file, err := s.root.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	if _, err = file.Write(data); err == nil {
		err = file.Sync()
	}
	if err = errors.Join(err, file.Close()); err == nil {
		err = s.root.Rename(path, filename)
	}
	if err != nil {
		return errors.Join(err, s.root.Remove(path))
	}
	return nil
}
