package media

import (
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/doomclouds/luming-replay/internal/domain"
)

func TestTruncatedPacketWindow(t *testing.T) {
	var times timeline
	if err := json.Unmarshal([]byte(`{"streams":[{"time_base":"1/30"}],"packets":[{"pts":1}]}`), &times); err != nil {
		t.Fatal(err)
	}
	clip := domain.Clip{Out: time.Second}
	target := cursor{at: 500 * time.Millisecond, after: true}
	if _, err := times.choose(clip, target); err != nil {
		t.Fatal(err)
	}
	for len(times.Packets) < packetLimit {
		times.Packets = append(times.Packets, times.Packets[0])
	}
	times.truncated = true
	if _, err := times.choose(clip, target); !errors.Is(err, errNoFrame) {
		t.Fatalf("reported a false final frame: %v", err)
	}
	if _, err := times.choose(clip, cursor{at: target.at}); !errors.Is(err, errNoFrame) {
		t.Fatalf("used an unconfirmed cached frame: %v", err)
	}
}

func TestCachedCursorWindow(t *testing.T) {
	var times timeline
	data := []byte(`{"streams":[{"time_base":"1/30"}],"packets":[{"pts":300},{"pts":301},{"pts":304}]}`)
	if err := json.Unmarshal(data, &times); err != nil {
		t.Fatal(err)
	}
	times.seek = 10 * time.Second
	times.truncated = true
	clip := domain.Clip{Path: "cached", In: 9 * time.Second, Out: 15 * time.Second}
	index := videoIndex{path: clip.Path, times: times}
	target := cursor{at: 10 * time.Second, step: 1}
	p, err := index.locate(t.Context(), clip, target)
	if err != nil || p.pts != 301 {
		t.Fatalf("cached neighbor: %+v: %v", p, err)
	}
	p, err = index.locate(t.Context(), clip, cursor{at: p.at, step: 1})
	if err != nil || p.pts != 304 {
		t.Fatalf("cached VFR neighbor: %+v: %v", p, err)
	}
}
