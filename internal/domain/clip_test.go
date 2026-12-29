package domain_test

import (
	"errors"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/doomclouds/luming-replay/internal/domain"
)

func clip() domain.Clip {
	return domain.Clip{
		ID: strings.Repeat("A", 26), Title: "演示", Created: time.Unix(1, 0), Path: "demo.mp4",
		Width: 1920, Height: 1080, FPS: 25, Duration: 4 * time.Second, Out: 4 * time.Second,
		Style: domain.Style{Backdrop: domain.Original},
		Marks: []domain.Mark{{ID: strings.Repeat("B", 26), At: time.Second, Kind: domain.Note, Text: "开始"}},
	}
}

func TestClipBoundaries(t *testing.T) {
	c := clip()
	c.Title = strings.Repeat("界", domain.MaxTitle)
	c.Marks[0].Text = strings.Repeat("点", domain.MaxLength)
	c.Marks[0].At = domain.MaxDuration
	c.Width, c.Height, c.FPS = 7680, 4320, 240
	c.Duration, c.Out = domain.MaxDuration, domain.MaxDuration
	c.In = c.Out - c.MinSpan()
	c.Style = domain.Style{Backdrop: domain.Dusk, Padding: 15}
	if err := c.Validate(); err != nil {
		t.Fatal(err)
	}
	c.In++
	if err := c.Validate(); !errors.Is(err, domain.ErrTrim) {
		t.Fatalf("one nanosecond short of a frame: %v", err)
	}
	c = clip()
	c.Width, c.Height, c.Duration, c.Out = 2, 2, time.Nanosecond, time.Nanosecond
	c.Marks[0].At = 0
	if err := c.Validate(); err != nil {
		t.Fatal(err)
	}
	checkInvalidClips(t)
}

func TestFrameSpan(t *testing.T) {
	c := clip()
	c.FPS = 30
	c.In, c.Out = 66666667*time.Nanosecond, 100*time.Millisecond
	if c.MinSpan() != 33333334*time.Nanosecond || !errors.Is(c.Validate(), domain.ErrTrim) {
		t.Fatal("accepted an empty selection between consecutive frames")
	}
	c.Out++
	if err := c.Validate(); err != nil {
		t.Fatal(err)
	}
	c.FPS = 1 / domain.MaxDuration.Seconds()
	c.In, c.Out = 0, c.Duration
	if err := c.Validate(); err != nil {
		t.Fatal(err)
	}
	c.FPS = math.Nextafter(c.FPS, 0)
	if !errors.Is(c.Validate(), domain.ErrMedia) {
		t.Fatal("accepted a rate below one frame in the maximum duration")
	}
}

func checkInvalidClips(t *testing.T) {
	t.Helper()
	for _, tc := range []struct {
		name   string
		change func(*domain.Clip)
		want   error
	}{
		{"empty title", func(c *domain.Clip) { c.Title = "" }, domain.ErrTitle},
		{"long title", func(c *domain.Clip) { c.Title = strings.Repeat("界", domain.MaxTitle+1) }, domain.ErrTitle},
		{"padded title", func(c *domain.Clip) { c.Title = " 前后 " }, domain.ErrTitle},
		{"invalid UTF8", func(c *domain.Clip) { c.Title = "\xff" }, domain.ErrTitle},
		{"null", func(c *domain.Clip) { c.Title = "\x00" }, domain.ErrTitle},
		{"newline", func(c *domain.Clip) { c.Title = "换\n行" }, domain.ErrTitle},
		{"invalid path", func(c *domain.Clip) { c.Path = "a\rb" }, domain.ErrMedia},
		{"zero duration", func(c *domain.Clip) { c.Duration = 0 }, domain.ErrMedia},
		{"too long", func(c *domain.Clip) { c.Duration = domain.MaxDuration + 1 }, domain.ErrMedia},
		{"too narrow", func(c *domain.Clip) { c.Width = 1 }, domain.ErrMedia},
		{"too wide", func(c *domain.Clip) { c.Width, c.Height = 8193, 2 }, domain.ErrMedia},
		{"pixel count", func(c *domain.Clip) { c.Width, c.Height = 7680, 4321 }, domain.ErrMedia},
		{"overflow", func(c *domain.Clip) { c.Width, c.Height = math.MaxInt, math.MaxInt }, domain.ErrMedia},
		{"zero rate", func(c *domain.Clip) { c.FPS = 0 }, domain.ErrMedia},
		{"high rate", func(c *domain.Clip) { c.FPS = 241 }, domain.ErrMedia},
		{"nan rate", func(c *domain.Clip) { c.FPS = math.NaN() }, domain.ErrMedia},
		{"negative start", func(c *domain.Clip) { c.In = -1 }, domain.ErrTrim},
		{"past end", func(c *domain.Clip) { c.Out++ }, domain.ErrTrim},
		{"empty selection", func(c *domain.Clip) { c.In = c.Out }, domain.ErrTrim},
		{"reversed", func(c *domain.Clip) { c.In = c.Out + 1 }, domain.ErrTrim},
		{"mark before video", func(c *domain.Clip) { c.Marks[0].At = -1 }, domain.ErrMark},
		{"mark after video", func(c *domain.Clip) { c.Marks[0].At = c.Duration + 1 }, domain.ErrMark},
		{"long mark", func(c *domain.Clip) {
			c.Marks[0].Text = strings.Repeat("点", domain.MaxLength+1)
		}, domain.ErrMark},
		{"invalid point", func(c *domain.Clip) { c.Marks[0].X = math.NaN() }, domain.ErrMark},
		{"outside frame", func(c *domain.Clip) { c.Marks[0].Y = 1.01 }, domain.ErrMark},
		{"unknown marker", func(c *domain.Clip) { c.Marks[0].Kind = "other" }, domain.ErrMark},
		{"original with padding", func(c *domain.Clip) { c.Style.Padding = 1 }, domain.ErrStyle},
		{"too much padding", func(c *domain.Clip) {
			c.Style = domain.Style{Backdrop: domain.Lagoon, Padding: 16}
		}, domain.ErrStyle},
	} {
		c := clip()
		tc.change(&c)
		if err := c.Validate(); !errors.Is(err, tc.want) {
			t.Errorf("%s: got %v, want %v", tc.name, err, tc.want)
		}
	}
}

func TestUniqueClips(t *testing.T) {
	one, two := clip(), clip()
	two.ID = strings.Repeat("C", 26)
	if err := domain.Validate([]domain.Clip{one, two}); err != nil {
		t.Fatal(err)
	}
	two.ID, two.Title = one.ID, "另一段"
	if domain.Validate([]domain.Clip{one, two}) == nil {
		t.Fatal("duplicate clip ID accepted")
	}
	for _, id := range []string{"invalid", strings.Repeat("a", 26), strings.Repeat("A", 25) + "1"} {
		two.ID = id
		if domain.Validate([]domain.Clip{one, two}) == nil {
			t.Errorf("invalid clip ID accepted: %q", id)
		}
	}
	one.Marks = append(one.Marks, one.Marks[0])
	if !errors.Is(one.Validate(), domain.ErrMark) {
		t.Fatal("duplicate mark ID accepted")
	}
	if !errors.Is(domain.Validate(make([]domain.Clip, domain.MaxClips+1)), domain.ErrLimit) {
		t.Fatal("library limit not enforced")
	}
}

func TestMarkerLimits(t *testing.T) {
	c := clip()
	c.Marks = nil
	for i := range domain.MaxMarks {
		const alphabet = "ABCDEFGHIJKLMNOPQRSTUVWXYZ234567"
		id := strings.Repeat("A", 24) + string([]byte{alphabet[i/32], alphabet[i%32]})
		kind := domain.Note
		if i < domain.MaxFocus {
			kind = domain.Focus
		}
		c.Marks = append(c.Marks, domain.Mark{ID: id, Kind: kind})
	}
	if err := c.Validate(); err != nil {
		t.Fatal(err)
	}
	c.Marks[domain.MaxFocus].Kind = domain.Click
	if !errors.Is(c.Validate(), domain.ErrFocus) {
		t.Fatal("clicks and focus marks must share a limit")
	}
	c.Marks = append(c.Marks, domain.Mark{ID: strings.Repeat("Z", 26), Kind: domain.Note})
	if !errors.Is(c.Validate(), domain.ErrMark) {
		t.Fatal("mark count limit not enforced")
	}
}

func TestCaptureRegion(t *testing.T) {
	cfg := domain.Capture{
		Source: domain.Source{Handle: 1, Kind: domain.Region, Width: 1920, Height: 1080, Left: -1920},
		Area:   domain.Rect{X: 1918, Y: 1078, Width: 2, Height: 2}, Encoder: domain.Software, FPS: 30,
	}
	if err := cfg.Validate(); err != nil {
		t.Fatal(err)
	}
	for _, area := range []domain.Rect{
		{X: -1, Width: 2, Height: 2}, {Width: 1, Height: 2}, {Width: 2, Height: 1},
		{X: 1919, Width: 2, Height: 2}, {Y: 1079, Width: 2, Height: 2},
		{X: math.MaxInt, Width: 2, Height: 2}, {Y: math.MaxInt, Width: 2, Height: 2},
	} {
		cfg.Area = area
		if !errors.Is(cfg.Validate(), domain.ErrSource) {
			t.Errorf("accepted invalid area: %+v", area)
		}
	}
	cfg.Source.Kind = domain.Window
	if !errors.Is(cfg.Validate(), domain.ErrSource) {
		t.Fatal("accepted window without a process ID")
	}
}

func FuzzClip(f *testing.F) {
	f.Add("录制", int64(0), int64(time.Second), int64(0))
	f.Add(" ", int64(-1), int64(0), int64(-1))
	f.Add("\xff", int64(math.MinInt64), int64(math.MaxInt64), int64(math.MaxInt64))
	f.Fuzz(func(t *testing.T, title string, start, end, at int64) {
		c := clip()
		c.Title, c.In, c.Out = title, time.Duration(start), time.Duration(end)
		c.Marks[0].At = time.Duration(at)
		if c.Validate() != nil {
			return
		}
		if err := domain.Validate([]domain.Clip{c}); err != nil {
			t.Fatal(err)
		}
		if domain.Validate([]domain.Clip{c, c}) == nil {
			t.Fatal("accepted duplicate")
		}
		if c.In < 0 || c.Out > c.Duration || c.Out-c.In < 40*time.Millisecond || at < 0 || at > int64(c.Duration) {
			t.Fatal("accepted invalid temporal bounds")
		}
		clone := c.Clone()
		clone.Marks[0].Text = "修改"
		if c.Marks[0].Text != "开始" {
			t.Fatal("clone mutated source")
		}
	})
}
