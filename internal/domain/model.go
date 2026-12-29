package domain

import (
	"errors"
	"time"
)

var ErrSourceChanged = errors.New("source video changed since import")

type SourceVersion struct {
	Size, ModifiedNS int64
	ID               string
}

type Source struct {
	Name                     string
	Kind                     string
	Handle                   uint64
	PID                      uint32
	Left, Top, Width, Height int
}

const (
	Window   = "window"
	Display  = "display"
	Region   = "region"
	Software = "libx264"
	Intel    = "h264_qsv"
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
	Finishing bool
	Elapsed   time.Duration
	Bytes     int64
	Frames    int64
	Paused    bool
	Ready     bool
}

type Take struct {
	Marks []Mark
}

const (
	Note  = "note"
	Focus = "focus"
	Click = "click"
)

type Mark struct {
	ID   string
	At   time.Duration
	Kind string
	Text string
	X, Y float64
}

type Style struct {
	Backdrop string
	Padding  int
	Zoom     bool
	Muted    bool
}

const (
	Original = "original"
	Dusk     = "dusk"
	Lagoon   = "lagoon"
	Graphite = "graphite"
)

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

type Render struct {
	Destination string
	Height      int
	FPS         int
	Format      string
	Encoder     string
	Quality     int
}

type Feedback struct {
	Message, Locale string
}

type Package struct {
	Dir, Prompt string
}
