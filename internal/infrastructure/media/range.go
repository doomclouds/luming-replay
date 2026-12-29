package media

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"time"

	"github.com/doomclouds/luming-replay/internal/domain"
	"github.com/doomclouds/luming-replay/internal/infrastructure/av"
)

var errNoFrame = errors.New("no video frame in the requested range")

const packetLimit = 1024

type timeline struct {
	Packets []struct {
		PTS *int64 `json:"pts"`
	} `json:"packets"`
	Streams []struct {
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

func (t timeline) points(clip domain.Clip) ([]point, error) {
	base, start, err := t.scale()
	if err != nil {
		return nil, err
	}
	points := make([]point, 0, len(t.Packets))
	for _, packet := range t.Packets {
		if packet.PTS == nil {
			continue
		}
		elapsed := float64(*packet.PTS)*base - start.Seconds()
		if elapsed < clip.In.Seconds() || elapsed >= clip.Out.Seconds() {
			continue
		}
		candidate := point{pts: *packet.PTS, at: time.Duration(math.Round(elapsed * float64(time.Second)))}
		if candidate.at < clip.In || candidate.at >= clip.Out {
			continue
		}
		points = append(points, candidate)
	}
	return points, nil
}

func neighbors(points []point, at time.Duration) (point, point) {
	previous, next := point{at: -1}, point{at: domain.MaxDuration}
	for _, candidate := range points {
		if candidate.at <= at && candidate.at > previous.at {
			previous = candidate
		}
		if candidate.at >= at && candidate.at < next.at {
			next = candidate
		}
	}
	return previous, next
}

func (t timeline) choose(clip domain.Clip, at time.Duration, selection bool) (point, error) {
	points, err := t.points(clip)
	if err != nil {
		return point{}, err
	}
	previous, next := neighbors(points, at)
	if next.at >= clip.Out {
		if previous.at < clip.In || len(t.Packets) >= packetLimit {
			return point{}, errNoFrame
		}
		return previous, nil
	}
	if selection || previous.at < 0 {
		return next, nil
	}
	return previous, nil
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
