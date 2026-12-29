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
	if _, err := times.choose(clip, 500*time.Millisecond, true); err != nil {
		t.Fatal(err)
	}
	for len(times.Packets) < packetLimit {
		times.Packets = append(times.Packets, times.Packets[0])
	}
	if _, err := times.choose(clip, 500*time.Millisecond, true); !errors.Is(err, errNoFrame) {
		t.Fatalf("reported a false final frame: %v", err)
	}
}
