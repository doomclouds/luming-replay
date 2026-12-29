package domain

import "errors"

var ErrExistingFile = errors.New("destination already exists")

const (
	Software = "libx264"
	Intel    = "h264_qsv"
)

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
