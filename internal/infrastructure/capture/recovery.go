package capture

import (
	"errors"
	"fmt"
	"os"
)

func (s *session) cleanup(cause error) error {
	if cause != nil && !s.cfg.Rolling {
		retain, err := s.recoverSegments()
		if retain || err != nil {
			return fmt.Errorf("recording data retained in %s: %w", s.dir, errors.Join(cause, err, s.root.Close()))
		}
	}
	return errors.Join(cause, s.root.Close(), os.RemoveAll(s.dir))
}

func (s *session) recoverSegments() (bool, error) {
	if s.merging {
		if err := errors.Join(s.removeArtifact("clips.txt"), s.removeArtifact("merged.mp4")); err != nil {
			return true, err
		}
	}
	name := s.prefix() + "0.mp4"
	if len(s.clips) > 0 && s.clips[len(s.clips)-1].name == name {
		return true, nil
	}
	file, err := s.root.Lstat(name)
	if errors.Is(err, os.ErrNotExist) {
		return len(s.clips) > 0, nil
	}
	if err != nil {
		return false, err
	}
	const mp4HeaderSize = 48
	if !file.Mode().IsRegular() || file.Size() <= mp4HeaderSize {
		return len(s.clips) > 0, s.root.Remove(name)
	}
	if err = s.root.Link(name, name+".partial"); err != nil {
		return true, err
	}
	return true, s.root.Remove(name)
}

func (s *session) removeArtifact(name string) error {
	err := s.root.Remove(name)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	return err
}
