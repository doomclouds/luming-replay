package domain

import (
	"errors"
	"math"
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	MaxTitle    = 160
	MaxClips    = 1000
	MaxDuration = 12 * time.Hour
)

var (
	ErrTitle = errors.New("invalid title")
	ErrSave  = errors.New("could not save recording library")
	ErrTrim  = errors.New("invalid trim range")
	ErrMedia = errors.New("invalid video format or dimensions")
	ErrLimit = errors.New("library capacity reached")
)

var ErrSourceChanged = errors.New("source video changed since import")

type SourceVersion struct {
	Size, ModifiedNS int64
	ID               string
}

type Clip struct {
	ID, Title, Path, Source string
	Version                 SourceVersion
	Created                 time.Time
	Duration                time.Duration
	Width, Height           int
	FPS                     float64
	Audio                   bool
	In, Out                 time.Duration
	Marks                   []Mark
	Style                   Style
}

func validID(id string) bool {
	return len(id) == 26 && strings.Trim(id, "ABCDEFGHIJKLMNOPQRSTUVWXYZ234567") == ""
}

func validLine(value string, limit int) bool {
	return utf8.ValidString(value) && strings.TrimSpace(value) == value &&
		!strings.ContainsAny(value, "\x00\r\n") && utf8.RuneCountInString(value) <= limit
}

func (c Clip) identity() error {
	if !validID(c.ID) || c.Created.IsZero() || !validLine(c.Source, 512) {
		return errors.New("invalid recording identity")
	}
	if c.Title == "" || !validLine(c.Title, MaxTitle) {
		return ErrTitle
	}
	if c.Path == "" || len(c.Path) > 32768 || strings.ContainsAny(c.Path, "\x00\r\n") {
		return ErrMedia
	}
	return nil
}

func (c Clip) Validate() error {
	if err := c.identity(); err != nil {
		return err
	}
	if !c.ValidMedia() {
		return ErrMedia
	}
	if c.In < 0 || c.Out <= c.In || c.Out > c.Duration || c.Out-c.In < c.MinSpan() {
		return ErrTrim
	}
	if !c.Style.valid() {
		return ErrStyle
	}
	return c.checkMarks()
}

func (c Clip) MinSpan() time.Duration {
	if c.FPS < 1 {
		return min(c.Duration, time.Second)
	}
	return min(c.Duration, time.Duration(math.Ceil(float64(time.Second)/c.FPS)))
}

func (c Clip) ValidMedia() bool {
	return c.Width >= 2 && c.Width <= 8192 && c.Height >= 2 && c.Height <= 8192 &&
		c.Width*c.Height <= 7680*4320 && c.Duration > 0 && c.Duration <= MaxDuration &&
		c.FPS >= 1.0/MaxDuration.Seconds() && c.FPS <= 240
}

func (c Clip) PreviewWidth(pixels int) int {
	if c.Height < 2 || c.Width < 2 {
		return 0
	}
	return max(2, min(pixels, c.Width, pixels*c.Width/c.Height))
}

func (c Clip) Clone() Clip {
	c.Marks = slices.Clone(c.Marks)
	return c
}

func Validate(clips []Clip) error {
	if len(clips) > MaxClips {
		return ErrLimit
	}
	ids := make(map[string]bool, len(clips))
	for _, c := range clips {
		if err := c.Validate(); err != nil {
			return err
		}
		if ids[c.ID] {
			return errors.New("duplicate recording identity")
		}
		ids[c.ID] = true
	}
	return nil
}
