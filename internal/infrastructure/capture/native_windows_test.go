package capture

import (
	"testing"

	"github.com/doomclouds/luming-replay/internal/domain"
	"github.com/ebitengine/purego"
)

func TestNativeMonitorCallback(t *testing.T) {
	api := &winAPI{monitorInfo: func(_ uintptr, info *monitorInfo) int32 {
		info.screen = bounds{left: -1920, top: -120, right: 0, bottom: 960}
		return 1
	}}
	list := &sourceList{ctx: t.Context(), api: api}
	var callback func(uintptr, uintptr, uintptr, *sourceList) uintptr
	purego.RegisterFunc(&callback, monitorCallback)
	if callback(7, 0, 0, list) != 1 || len(list.items) != 1 {
		t.Fatal("monitor callback failed")
	}
	source := list.items[0]
	cfg := domain.Capture{Source: source, Area: domain.Rect{X: 40, Y: 30, Width: 120, Height: 80}}
	cfg.Source.Kind = domain.Region
	x, y, ok := position(cfg, cfg.Source, point{x: -1820, y: -50})
	if !ok || x != 0.5 || y != 0.5 {
		t.Fatalf("unexpected normalized point: %f %f %v", x, y, ok)
	}
	if _, _, inside := position(cfg, cfg.Source, point{x: -1760, y: -50}); inside {
		t.Fatal("right boundary must be outside the region")
	}
}
