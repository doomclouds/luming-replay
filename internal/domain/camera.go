package domain

import (
	"errors"
	"math"
	"time"
)

var ErrStyle = errors.New("invalid presentation style")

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
