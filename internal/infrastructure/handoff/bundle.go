package handoff

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json/v2"
	"errors"
	"fmt"
	"image"
	"image/jpeg"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/doomclouds/luming-replay/internal/domain"
	"github.com/doomclouds/luming-replay/internal/locales"
)

const (
	format      = "luming-replay-feedback-1"
	maxFrames   = 5
	maxWidth    = 800
	maxHeight   = 1200
	maxImage    = 1 << 20
	maxText     = 16 << 10
	maxQuestion = 1024
)

type Frames interface {
	SelectionFrame(context.Context, domain.Clip, time.Duration, int) (*image.RGBA, time.Duration, error)
}

type Bridge struct {
	dir    string
	frames Frames
}

func New(dir string, frames Frames) *Bridge {
	return &Bridge{dir: dir, frames: frames}
}

type shot struct {
	TimeNS int64  `json:"timeNs"`
	SHA256 string `json:"sha256"`
}

type evidence struct {
	Locale   string `json:"locale"`
	Format   string `json:"format"`
	InNS     int64  `json:"inNs"`
	OutNS    int64  `json:"outNs"`
	AtNS     int64  `json:"atNs"`
	Question string `json:"question"`
	Frames   []shot `json:"frames"`
}

func (e evidence) summary() string {
	text := locales.In(e.Locale)
	selection := text.HandoffTimes(time.Duration(e.InNS).String(), time.Duration(e.OutNS).String(),
		time.Duration(e.AtNS).String())
	lines := []string{text.Text(locales.HandoffWarning), selection}
	for i, frame := range e.Frames {
		lines = append(lines, text.HandoffFrame(fmt.Sprint(i+1), time.Duration(frame.TimeNS).String()))
	}
	return strings.Join(lines, "") + text.Text(locales.HandoffQuestion) + e.Question
}

func validQuestion(question string) bool {
	return utf8.ValidString(question) && strings.TrimSpace(question) != "" &&
		utf8.RuneCountInString(question) <= maxQuestion
}

func (e evidence) contains(at int64) bool {
	return e.InNS >= 0 && e.InNS <= at && at < e.OutNS
}

func (e evidence) valid() bool {
	if e.Format != format || !e.contains(e.AtNS) {
		return false
	}
	if !validQuestion(e.Question) {
		return false
	}
	if len(e.Frames) < 1 || len(e.Frames) > maxFrames {
		return false
	}
	previous := e.InNS - 1
	for _, frame := range e.Frames {
		if frame.TimeNS <= previous || frame.TimeNS >= e.OutNS {
			return false
		}
		previous = frame.TimeNS
	}
	return true
}

func frameName(index int) string {
	return fmt.Sprintf("frame-%d.jpg", index)
}

func sampleTimes(clip domain.Clip, at time.Duration) []time.Duration {
	last := clip.Out - 1
	at = min(at, last)
	return slices.Compact([]time.Duration{clip.In, clip.In + (at-clip.In)/2, at, at + (last-at)/2, last})
}

func validRange(clip domain.Clip, at time.Duration) bool {
	return clip.In >= 0 && clip.Out > clip.In && clip.Out <= clip.Duration && at >= clip.In && at <= clip.Out &&
		clip.FPS > 0 && clip.FPS <= 240
}

var drivePath = regexp.MustCompile(`^[A-Za-z]:[\\/]`)
var separators = regexp.MustCompile(`/+(\./+)*`)

func mentionsSourcePath(question, source string) bool {
	if source == "" {
		return false
	}
	if drivePath.MatchString(source) {
		question = strings.ToLower(strings.ReplaceAll(question, "\\", "/"))
		source = strings.ToLower(strings.ReplaceAll(source, "\\", "/"))
	}
	return strings.Contains(separators.ReplaceAllString(question, "/"), separators.ReplaceAllString(source, "/"))
}

func makeEvidence(clip domain.Clip, at time.Duration, feedback domain.Feedback) (evidence, error) {
	text := locales.In(feedback.Locale)
	if !validRange(clip, at) {
		return evidence{}, errors.New(text.Text(locales.HandoffInvalidRange))
	}
	e := evidence{Locale: text.Tag(), Format: format, InNS: int64(clip.In), OutNS: int64(clip.Out),
		AtNS: int64(at), Question: strings.TrimSpace(feedback.Message)}
	if !validQuestion(e.Question) || mentionsSourcePath(e.Question, clip.Path) {
		return evidence{}, errors.New(text.Text(locales.HandoffInvalidMessage))
	}
	return e, nil
}

func (b *Bridge) Bundle(ctx context.Context, clip domain.Clip, at time.Duration,
	feedback domain.Feedback) (domain.Package, error) {
	if !filepath.IsAbs(b.dir) {
		return domain.Package{}, errors.New("feedback root must be absolute")
	}
	e, err := makeEvidence(clip, at, feedback)
	if err != nil {
		return domain.Package{}, err
	}
	if err = os.MkdirAll(b.dir, 0700); err != nil {
		return domain.Package{}, err
	}
	dir, err := os.MkdirTemp(b.dir, "luming-replay-")
	if err != nil {
		return domain.Package{}, err
	}
	if err := b.export(ctx, dir, clip, e); err != nil {
		return domain.Package{}, errors.Join(err, os.RemoveAll(dir))
	}
	prompt := locales.In(e.Locale).HandoffPrompt(dir)
	return domain.Package{Dir: dir, Prompt: prompt}, nil
}

func (b *Bridge) export(ctx context.Context, dir string, clip domain.Clip, e evidence) error {
	for _, point := range sampleTimes(clip, time.Duration(e.AtNS)) {
		if err := ctx.Err(); err != nil {
			return err
		}
		if err := b.addFrame(ctx, dir, clip, point, &e); err != nil {
			return err
		}
	}
	if e.AtNS == e.OutNS {
		e.AtNS = e.Frames[len(e.Frames)-1].TimeNS
	}
	manifest, err := json.Marshal(e)
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dir, "question.txt"), []byte(e.summary()), 0600); err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, "evidence.json"), manifest, 0600)
}

func (b *Bridge) addFrame(ctx context.Context, dir string, clip domain.Clip, at time.Duration, e *evidence) error {
	width := maxWidth
	if clip.Height > 0 && clip.Width > 0 {
		width = max(2, min(maxWidth, maxHeight*clip.Width/clip.Height))
	}
	img, pts, err := b.frames.SelectionFrame(ctx, clip, at, width)
	if err != nil {
		return err
	}
	if !e.contains(int64(pts)) {
		return errors.New("video frame outside selection")
	}
	if n := len(e.Frames); n > 0 {
		last := e.Frames[n-1].TimeNS
		if int64(pts) < last {
			return errors.New("out-of-order video frame")
		}
		if int64(pts) == last {
			return nil
		}
	}
	data, err := encodeFrame(img, locales.In(e.Locale))
	if err != nil {
		return err
	}
	e.Frames = append(e.Frames, shot{TimeNS: int64(pts), SHA256: fmt.Sprintf("%x", sha256.Sum256(data))})
	return os.WriteFile(filepath.Join(dir, frameName(len(e.Frames))), data, 0600)
}

func encodeFrame(img *image.RGBA, text *locales.Messages) ([]byte, error) {
	if img == nil || img.Rect.Empty() || img.Rect.Dx() > maxWidth || img.Rect.Dy() > maxHeight {
		return nil, errors.New(text.Text(locales.HandoffInvalidSize))
	}
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: 82}); err != nil {
		return nil, err
	}
	if buf.Len() > maxImage {
		return nil, errors.New(text.Text(locales.HandoffInvalidImage))
	}
	return buf.Bytes(), nil
}
