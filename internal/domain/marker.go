package domain

import (
	"errors"
	"slices"
	"time"
)

const (
	MaxMarks  = 512
	MaxFocus  = 60
	MaxLength = 480
)

var (
	ErrMark  = errors.New("invalid marker")
	ErrFocus = errors.New("too many camera positions")
)

const (
	Note  = "note"
	Focus = "focus"
	Click = "click"
)

type Mark struct {
	Pinned bool
	ID     string
	At     time.Duration
	Kind   string
	Text   string
	X, Y   float64
}

func (m Mark) valid(d time.Duration) bool {
	if !validID(m.ID) || m.At < 0 || m.At > d || !validLine(m.Text, MaxLength) {
		return false
	}
	return m.kindValid() &&
		m.X >= 0 && m.X <= 1 && m.Y >= 0 && m.Y <= 1
}

func (m Mark) kindValid() bool {
	if m.Pinned {
		return m.Kind == Note && m.Text != ""
	}
	return slices.Contains([]string{Note, Click, Focus}, m.Kind)
}

func (c Clip) checkMarks() error {
	if len(c.Marks) > MaxMarks {
		return ErrMark
	}
	ids := make(map[string]bool, len(c.Marks))
	focus := 0
	for _, m := range c.Marks {
		if ids[m.ID] || !m.valid(c.Duration) {
			return ErrMark
		}
		ids[m.ID] = true
		if m.Kind != Note {
			focus++
		}
	}
	if focus > MaxFocus {
		return ErrFocus
	}
	return nil
}
