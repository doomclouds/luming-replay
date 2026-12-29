package capture

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/doomclouds/luming-replay/internal/domain"
	"github.com/doomclouds/luming-replay/internal/infrastructure/av"
	"github.com/ebitengine/purego"
)

func newDesktop() *desktop {
	return &desktop{sources: macScreens, inputs: macAudio, prepare: prepareMac}
}

type quartzAPI struct {
	displays      func(uint32, *uint32, *uint32) int32
	width, height func(uint32) uintptr
}

var loadQuartz = sync.OnceValues(func() (*quartzAPI, error) {
	lib, err := purego.Dlopen("/System/Library/Frameworks/CoreGraphics.framework/CoreGraphics",
		purego.RTLD_NOW|purego.RTLD_LOCAL)
	if err != nil {
		return nil, errors.New("cannot load CoreGraphics")
	}
	api := &quartzAPI{}
	purego.RegisterLibFunc(&api.displays, lib, "CGGetActiveDisplayList")
	purego.RegisterLibFunc(&api.width, lib, "CGDisplayPixelsWide")
	purego.RegisterLibFunc(&api.height, lib, "CGDisplayPixelsHigh")
	return api, nil
})

func (api *quartzAPI) sources(names []string) ([]domain.Source, error) {
	var ids [64]uint32
	var count uint32
	if api.displays(uint32(len(ids)), &ids[0], &count) != 0 || count == 0 || int(count) != len(names) {
		return nil, errors.New("mismatched AVFoundation and CoreGraphics displays")
	}
	screens := make([]domain.Source, 0, count)
	for i, id := range ids[:count] {
		src := domain.Source{
			Name: names[i], Kind: domain.Display, Handle: uint64(id),
			Width: int(api.width(id)), Height: int(api.height(id)),
		}
		if !src.Valid() {
			return nil, errors.New("invalid macOS screen dimensions")
		}
		screens = append(screens, src)
	}
	return screens, nil
}

func listAV(ctx context.Context) (avDevices, error) {
	ctx, cancel := context.WithTimeout(ctx, 7*time.Second)
	defer cancel()
	cmd := av.FFmpeg(ctx, "-hide_banner", "-nostdin", "-f", "avfoundation", "-list_devices", "true", "-i", "")
	data, err := cmd.CombinedOutput()
	if ctx.Err() != nil {
		return avDevices{}, ctx.Err()
	}
	devices, parseErr := parseAV(string(data))
	if parseErr != nil {
		return avDevices{}, errors.Join(parseErr, err)
	}
	return devices, nil
}

func macScreens(ctx context.Context) ([]domain.Source, error) {
	devices, err := listAV(ctx)
	if err != nil {
		return nil, err
	}
	api, err := loadQuartz()
	if err != nil {
		return nil, err
	}
	return api.sources(devices.screens)
}

func macAudio(ctx context.Context) ([]string, error) {
	devices, err := listAV(ctx)
	return devices.audio, err
}

func prepareMac(ctx context.Context, cfg domain.Capture) (input, error) {
	devices, err := listAV(ctx)
	if err != nil {
		return input{}, err
	}
	api, err := loadQuartz()
	if err != nil {
		return input{}, err
	}
	screens, err := api.sources(devices.screens)
	if err != nil {
		return input{}, err
	}
	return macInput(cfg, screens, devices)
}
