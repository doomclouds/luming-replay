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
	MaxMarks    = 512
	MaxLength   = 480
	MaxFocus    = 60
	MaxClips    = 1000
	MaxDuration = 12 * time.Hour
)

var (
	ErrTitle  = errors.New("invalid title")
	ErrSource = errors.New("invalid recording source")
	ErrTrim   = errors.New("invalid trim range")
	ErrMark   = errors.New("invalid marker")
	ErrStyle  = errors.New("invalid presentation style")
	ErrMedia  = errors.New("invalid video format or dimensions")
	ErrLimit  = errors.New("library capacity reached")
	ErrFocus  = errors.New("too many camera positions")
)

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

func validID(id string) bool {
	return len(id) == 26 && strings.Trim(id, "ABCDEFGHIJKLMNOPQRSTUVWXYZ234567") == ""
}

func validLine(value string, limit int) bool {
	return utf8.ValidString(value) && strings.TrimSpace(value) == value &&
		!strings.ContainsAny(value, "\x00\r\n") && utf8.RuneCountInString(value) <= limit
}

func (m Mark) valid(d time.Duration) bool {
	if !validID(m.ID) || m.At < 0 || m.At > d || !validLine(m.Text, MaxLength) {
		return false
	}
	return slices.Contains([]string{Note, Click, Focus}, m.Kind) &&
		m.X >= 0 && m.X <= 1 && m.Y >= 0 && m.Y <= 1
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

func (s Style) valid() bool {
	if s.Padding < 0 || s.Padding > 15 {
		return false
	}
	switch s.Backdrop {
	case Original:
		return s.Padding == 0
	case Dusk, Lagoon, Graphite:
		return true
	default:
		return false
	}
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

func smooth(x float64) float64 {
	x = max(0, min(1, x))
	return x * x * (3 - 2*x)
}

func (c Clip) contains(at time.Duration) bool { return at >= c.In && at <= c.Out }

func Camera(c Clip, at time.Duration) (zoom, x, y float64) {
	var weight float64
	if !c.Style.Zoom || !c.contains(at) {
		return 1, 0.5, 0.5
	}
	for _, m := range c.Marks {
		if m.Kind == Note || !c.contains(m.At) {
			continue
		}
		delta := at - m.At
		if delta <= -350*time.Millisecond || delta >= 1250*time.Millisecond {
			continue
		}
		dt := delta.Seconds()
		w := smooth((dt+0.35)/0.35) * smooth((1.25-dt)/0.45)
		x += m.X * w
		y += m.Y * w
		weight += w
	}
	if weight == 0 {
		return 1, 0.5, 0.5
	}
	zoom = 1 + 0.65*math.Min(1, weight)
	edge := 0.5 / zoom
	return zoom, max(edge, min(1-edge, x/weight)), max(edge, min(1-edge, y/weight))
}
