package media

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"slices"
	"time"

	"github.com/doomclouds/luming-replay/internal/domain"
	"github.com/doomclouds/luming-replay/internal/infrastructure/av"
)

var errNoFrame = errors.New("no video frame in the requested range")

const packetLimit = 1024

type packet struct {
	PTS *int64 `json:"pts"`
}

type timeline struct {
	Packets   []packet `json:"packets"`
	seek      time.Duration
	truncated bool
	Streams   []struct {
		Base string `json:"time_base"`
	} `json:"streams"`
	Format struct {
		Start string `json:"start_time"`
	} `json:"format"`
}

type point struct {
	pts int64
	at  time.Duration
}

func readTimeline(ctx context.Context, clip domain.Clip, at time.Duration) (timeline, error) {
	source, err := input(clip)
	if err != nil {
		return timeline{}, err
	}
	seek := max(0, at-2*time.Second)
	interval := fmt.Sprintf("%s%%+#%d", seconds(seek), packetLimit)
	args := []string{"-v", "error", "-select_streams", "V:0", "-read_intervals", interval,
		"-show_entries", "packet=pts:stream=time_base:format=start_time", "-of", "json"}
	data, err := av.FFprobe(ctx, append(args, source...)...).Output()
	err = verify(clip, err)
	if err != nil {
		return timeline{}, fmt.Errorf("read video timestamps: %w", errors.Join(ctx.Err(), err))
	}
	var times timeline
	if err = json.Unmarshal(data, &times); err != nil {
		return timeline{}, err
	}
	times.seek = seek
	times.truncated = len(times.Packets) >= packetLimit
	times.Packets = slices.DeleteFunc(times.Packets, func(p packet) bool { return p.PTS == nil })
	slices.SortFunc(times.Packets, func(a, b packet) int { return cmp.Compare(*a.PTS, *b.PTS) })
	times.Packets = slices.CompactFunc(times.Packets, func(a, b packet) bool { return *a.PTS == *b.PTS })
	return times, nil
}

func (t timeline) scale() (float64, time.Duration, error) {
	if len(t.Streams) != 1 {
		return 0, 0, errNoFrame
	}
	base := ratio(t.Streams[0].Base, "/")
	if !(base > 0 && base <= 1) {
		return 0, 0, errors.New("invalid video time base")
	}
	if t.Format.Start == "" {
		return base, 0, nil
	}
	start, err := time.ParseDuration(t.Format.Start + "s")
	return base, start, err
}

type cursor struct {
	at    time.Duration
	step  int
	after bool
}

type window struct {
	first, last, current int
	cutBefore, cutAfter  bool
	lastAt               time.Duration
}

func (t timeline) locate(clip domain.Clip, target cursor, base, origin float64) window {
	w := window{first: -1, last: -1, current: -1, cutBefore: t.seek > clip.In, cutAfter: t.truncated}
	for i, packet := range t.Packets {
		elapsed := float64(*packet.PTS)*base - origin
		at := time.Duration(math.Round(elapsed * float64(time.Second)))
		if at <= clip.In {
			w.cutBefore = false
		}
		if at < clip.In || elapsed < clip.In.Seconds() {
			continue
		}
		if at >= clip.Out || elapsed >= clip.Out.Seconds() {
			w.cutAfter = false
			break
		}
		w.include(i, at, target)
	}
	return w
}

func (w *window) include(index int, at time.Duration, target cursor) {
	if w.first < 0 {
		w.first = index
	}
	w.last = index
	w.lastAt = at
	if target.after {
		if at >= target.at && w.current < 0 {
			w.current = index
		}
		return
	}
	if at <= target.at {
		w.current = index
	}
}

func (w window) index(target cursor) (int, error) {
	if w.first < 0 || w.cutAfter && target.at > w.lastAt {
		return 0, errNoFrame
	}
	if w.current < 0 && target.after {
		w.current = w.last
	}
	w.current = max(w.first, w.current)
	if target.step < w.first-w.current && w.cutBefore || target.step > w.last-w.current && w.cutAfter {
		return 0, errNoFrame
	}
	return w.current + max(w.first-w.current, min(w.last-w.current, target.step)), nil
}

func (t timeline) choose(clip domain.Clip, target cursor) (point, error) {
	base, start, err := t.scale()
	if err != nil {
		return point{}, err
	}
	w := t.locate(clip, target, base, start.Seconds())
	index, err := w.index(target)
	if err != nil {
		return point{}, err
	}
	pts := *t.Packets[index].PTS
	elapsed := float64(pts)*base - start.Seconds()
	return point{pts: pts, at: time.Duration(math.Round(elapsed * float64(time.Second)))}, nil
}

func checkPlaybackRange(clip domain.Clip, from time.Duration) error {
	if clip.In < 0 || from < clip.In || from >= clip.Out || clip.Out > clip.Duration {
		return domain.ErrTrim
	}
	return nil
}

func rangeFilter(start, end time.Duration) string {
	return fmt.Sprintf("select='gte(t,%.9f)*lt(t,%.9f)',setpts=PTS-%.9f/TB,",
		start.Seconds(), end.Seconds(), start.Seconds())
}

func rangeInput(source []string, start, end time.Duration) []string {
	seek := max(0, start-time.Second)
	args := []string{"-copyts", "-start_at_zero", "-ss", seconds(seek), "-t", seconds(end - seek + time.Second)}
	return append(args, source...)
}
