package domain

import (
	"errors"
	"slices"
	"strings"
	"time"
)

var ErrSource = errors.New("invalid recording source")

type Source struct {
	Name                     string
	Kind                     string
	Handle                   uint64
	PID                      uint32
	Left, Top, Width, Height int
}

const (
	Window  = "window"
	Display = "display"
	Region  = "region"
)

type Rect struct {
	X, Y, Width, Height int
}

type Capture struct {
	Source  Source
	Area    Rect
	FPS     int
	Cursor  bool
	Audio   string
	Encoder string
	Rolling bool
	Clicks  bool
}

type Command int

const (
	Stop Command = iota + 1
	Pause
	Resume
	Flag
)

type Progress struct {
	Flags, Rejected int
	Finishing       bool
	Elapsed         time.Duration
	Bytes           int64
	Frames          int64
	Paused          bool
	Ready           bool
}

type Take struct {
	Published bool
	Marks     []Mark
}

func (s Source) Valid() bool {
	if s.Handle == 0 || s.Width < 2 || s.Height < 2 {
		return false
	}
	switch s.Kind {
	case Window:
		return s.PID != 0
	case Display, Region:
		return true
	default:
		return false
	}
}

func (r Rect) Fits(s Source) bool {
	return r.X >= 0 && r.Y >= 0 && r.Width >= 2 && r.Height >= 2 &&
		r.X <= s.Width-r.Width && r.Y <= s.Height-r.Height
}

func (c Capture) Validate() error {
	if !c.Source.Valid() || c.Source.Kind == Region && !c.Area.Fits(c.Source) {
		return ErrSource
	}
	if c.Encoder != Software && c.Encoder != Intel {
		return errors.New("unsupported video encoder")
	}
	if !slices.Contains([]int{24, 30, 60}, c.FPS) {
		return errors.New("unsupported recording rate")
	}
	if strings.ContainsAny(c.Audio, "\x00\r\n") || len(c.Audio) > 1024 {
		return errors.New("invalid input device")
	}
	return nil
}
