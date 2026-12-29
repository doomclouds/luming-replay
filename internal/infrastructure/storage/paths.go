package storage

import (
	"crypto/rand"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/doomclouds/luming-replay/internal/domain"
)

type Files struct{ Base string }

func validate(clips []domain.Clip) error {
	if clips == nil {
		return errors.New("missing recording list")
	}
	for _, c := range clips {
		if !filepath.IsAbs(c.Path) {
			return errors.New("recording path must be absolute")
		}
	}
	return domain.Validate(clips)
}

func (f Files) Recording() (string, error) {
	path := filepath.Join(f.Base, "Recordings")
	if err := os.MkdirAll(path, 0700); err != nil {
		return "", err
	}
	return filepath.Join(path, stamp()+".mp4"), nil
}

func (f Files) ExportPath(ext string) string {
	if ext != "gif" {
		ext = "mp4"
	}
	return filepath.Join(f.Base, stamp()+"."+ext)
}

func stamp() string {
	return "Luming Replay " + time.Now().Format("2006-01-02 15.04.05") + " " + rand.Text()[:5]
}

func (f Files) Name(path string) string {
	name := filepath.Base(path)
	title := strings.TrimSpace(strings.TrimSuffix(name, filepath.Ext(name)))
	if title == "" {
		return "Luming Replay"
	}
	runes := []rune(title)
	return strings.TrimSpace(string(runes[:min(len(runes), domain.MaxTitle)]))
}
