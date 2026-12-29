package capture

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/doomclouds/luming-replay/internal/domain"
	"github.com/doomclouds/luming-replay/internal/infrastructure/av"
	"github.com/ebitengine/purego"
)

func newDesktop() *desktop {
	return &desktop{sources: x11Screens, inputs: pulseInputs, prepare: prepareX11}
}

type x11API struct {
	open          func(string) uintptr
	close         func(uintptr) int32
	count         func(uintptr) int32
	root          func(uintptr, int32) uintptr
	width, height func(uintptr, int32) int32
}

var loadX11 = sync.OnceValues(func() (*x11API, error) {
	lib, err := purego.Dlopen("libX11.so.6", purego.RTLD_NOW|purego.RTLD_LOCAL)
	if err != nil {
		return nil, errors.New("libX11 is unavailable")
	}
	api := &x11API{}
	purego.RegisterLibFunc(&api.open, lib, "XOpenDisplay")
	purego.RegisterLibFunc(&api.close, lib, "XCloseDisplay")
	purego.RegisterLibFunc(&api.count, lib, "XScreenCount")
	purego.RegisterLibFunc(&api.root, lib, "XRootWindow")
	purego.RegisterLibFunc(&api.width, lib, "XDisplayWidth")
	purego.RegisterLibFunc(&api.height, lib, "XDisplayHeight")
	return api, nil
})

func x11Screens(ctx context.Context) ([]domain.Source, error) {
	name, err := localDisplay(os.Getenv("DISPLAY"), os.Getenv("XDG_SESSION_TYPE"), os.Getenv("WAYLAND_DISPLAY"))
	if err != nil {
		return nil, err
	}
	api, err := loadX11()
	if err != nil {
		return nil, err
	}
	if err = ctx.Err(); err != nil {
		return nil, err
	}
	display := api.open(name)
	if display == 0 {
		return nil, errors.New("cannot connect to the local X11 display")
	}
	defer api.close(display)
	var screens []domain.Source
	for i := int32(0); i < api.count(display); i++ {
		src := domain.Source{
			Name: name + "." + strconv.Itoa(int(i)), Kind: domain.Display, Handle: uint64(api.root(display, i)),
			Width: int(api.width(display, i)), Height: int(api.height(display, i)),
		}
		if src.Valid() {
			screens = append(screens, src)
		}
	}
	if len(screens) == 0 {
		return nil, errors.New("no local X11 screen is available")
	}
	return screens, ctx.Err()
}

func localDisplay(display, session, wayland string) (string, error) {
	if wayland != "" || session != "" && session != "x11" {
		return "", errors.New("screen recording requires an X11 session; Wayland is unsupported")
	}
	number, _, _ := strings.Cut(strings.TrimPrefix(display, ":"), ".")
	if !strings.HasPrefix(display, ":") || number == "" || strings.Trim(number, "0123456789") != "" {
		return "", errors.New("screen recording requires a local X11 display")
	}
	return ":" + number, nil
}

func pulseInputs(ctx context.Context) ([]string, error) {
	ctx, cancel := context.WithTimeout(ctx, 7*time.Second)
	defer cancel()
	cmd := av.FFmpeg(ctx, "-hide_banner", "-nostdin", "-sources", "pulse")
	data, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("enumerate PulseAudio inputs: %w", errors.Join(ctx.Err(), err))
	}
	return parsePulse(string(data))
}

func prepareX11(ctx context.Context, cfg domain.Capture) (input, error) {
	screens, err := x11Screens(ctx)
	if err != nil {
		return input{}, err
	}
	var audio []string
	if cfg.Audio != "" {
		audio, err = pulseInputs(ctx)
		if err != nil {
			return input{}, err
		}
	}
	return x11Input(cfg, screens, audio)
}
