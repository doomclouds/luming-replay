package capture

import (
	"context"
	"errors"
	"fmt"
	"os"
	"runtime"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/doomclouds/luming-replay/internal/domain"
	"github.com/doomclouds/luming-replay/internal/infrastructure/av"
	"github.com/ebitengine/purego"
)

type bounds struct {
	left, top, right, bottom int32
}

type monitorInfo struct {
	size   uint32
	screen bounds
	_      bounds
	_      uint32
	device [32]uint16
}

type point struct {
	x, y int32
}

type winAPI struct {
	monitorList        func(uintptr, uintptr, uintptr, *sourceList) int32
	monitorInfo        func(uintptr, *monitorInfo) int32
	windowList         func(uintptr, *sourceList) int32
	visible, minimized func(uintptr) int32
	owner              func(uintptr, uint32) uintptr
	style              func(uintptr, int32) uintptr
	processID          func(uintptr, *uint32) uint32
	title              func(uintptr, *uint16, int32) int32
	frame              func(uintptr, uint32, *bounds, uint32) int32
	cloaked            func(uintptr, uint32, *uint32, uint32) int32
	foreground         func() uintptr
	cursor             func(*point) int32
	button             func(int32) int16
	dpi                func(int) int
}

var loadWinAPI = sync.OnceValue(func() *winAPI {
	api := &winAPI{}
	user := syscall.NewLazyDLL("user32.dll").Handle()
	dwm := syscall.NewLazyDLL("dwmapi.dll").Handle()
	purego.RegisterLibFunc(&api.monitorList, user, "EnumDisplayMonitors")
	purego.RegisterLibFunc(&api.monitorInfo, user, "GetMonitorInfoW")
	purego.RegisterLibFunc(&api.windowList, user, "EnumWindows")
	purego.RegisterLibFunc(&api.visible, user, "IsWindowVisible")
	purego.RegisterLibFunc(&api.minimized, user, "IsIconic")
	purego.RegisterLibFunc(&api.owner, user, "GetWindow")
	purego.RegisterLibFunc(&api.style, user, "GetWindowLongPtrW")
	purego.RegisterLibFunc(&api.processID, user, "GetWindowThreadProcessId")
	purego.RegisterLibFunc(&api.title, user, "GetWindowTextW")
	purego.RegisterLibFunc(&api.frame, dwm, "DwmGetWindowAttribute")
	purego.RegisterLibFunc(&api.cloaked, dwm, "DwmGetWindowAttribute")
	purego.RegisterLibFunc(&api.foreground, user, "GetForegroundWindow")
	purego.RegisterLibFunc(&api.cursor, user, "GetPhysicalCursorPos")
	purego.RegisterLibFunc(&api.button, user, "GetAsyncKeyState")
	purego.RegisterLibFunc(&api.dpi, user, "SetThreadDpiAwarenessContext")
	return api
})

func newDesktop() *desktop {
	api := loadWinAPI()
	return &desktop{sources: api.sources, prepare: api.prepare, inputs: windowsInputs, pointer: api.pointer}
}

func windowsInputs(ctx context.Context) ([]string, error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	cmd := av.FFmpeg(ctx, "-hide_banner", "-nostdin", "-f", "dshow", "-list_devices", "true", "-i", "dummy")
	data, err := cmd.CombinedOutput()
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	names, listed := parseInputs(string(data))
	if !listed && err != nil {
		return nil, fmt.Errorf("enumerate audio inputs: %w", err)
	}
	return names, nil
}

func (api *winAPI) prepare(ctx context.Context, cfg domain.Capture) (input, error) {
	if err := api.validate(ctx, cfg.Source); err != nil {
		return input{}, err
	}
	video := input{filter: sourceFilter(cfg)}
	if cfg.Audio == "" {
		return video, nil
	}
	names, err := windowsInputs(ctx)
	if err != nil {
		return input{}, err
	}
	if err = checkAudio(names, cfg.Audio); err != nil {
		return input{}, err
	}
	video.args = []string{"-thread_queue_size", "128", "-f", "dshow", "-i", "audio=" + cfg.Audio}
	video.audio = "0:a:0"
	return video, nil
}

type sourceList struct {
	ctx   context.Context
	api   *winAPI
	items []domain.Source
}

var (
	monitorCallback = syscall.NewCallback(addMonitor)
	windowCallback  = syscall.NewCallback(addWindow)
)

func addMonitor(handle, _, _ uintptr, list *sourceList) uintptr {
	if list.ctx.Err() != nil {
		return 0
	}
	if monitor, ok := list.api.monitor(handle); ok {
		list.items = append(list.items, monitor)
	}
	return 1
}

func addWindow(handle uintptr, list *sourceList) uintptr {
	if list.ctx.Err() != nil {
		return 0
	}
	if window, ok := list.api.window(handle); ok {
		list.items = append(list.items, window)
	}
	return 1
}

func (api *winAPI) sources(ctx context.Context) ([]domain.Source, error) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	previous := api.dpi(-4)
	if previous == 0 {
		return nil, errors.New("cannot read physical display bounds")
	}
	defer api.dpi(previous)
	list := &sourceList{ctx: ctx, api: api}
	if api.monitorList(0, 0, monitorCallback, list) == 0 || api.windowList(windowCallback, list) == 0 {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		return nil, errors.New("cannot enumerate displays and windows")
	}
	return list.items, ctx.Err()
}

func (box bounds) source(handle uintptr, kind string) domain.Source {
	return domain.Source{
		Handle: uint64(handle), Kind: kind, Left: int(box.left), Top: int(box.top),
		Width: int(box.right) - int(box.left), Height: int(box.bottom) - int(box.top),
	}
}

func (api *winAPI) monitor(handle uintptr) (domain.Source, bool) {
	info := monitorInfo{size: 104}
	if api.monitorInfo(handle, &info) == 0 {
		return domain.Source{}, false
	}
	source := info.screen.source(handle, domain.Display)
	source.Name = strings.TrimPrefix(syscall.UTF16ToString(info.device[:]), `\\.\`)
	return source, source.Width > 0 && source.Height > 0
}

func (api *winAPI) visibleWindow(handle uintptr) bool {
	var hidden uint32
	return api.visible(handle) != 0 && api.minimized(handle) == 0 && api.owner(handle, 4) == 0 &&
		api.style(handle, -20)&0x80 == 0 && api.cloaked(handle, 14, &hidden, 4) == 0 && hidden == 0
}

func (api *winAPI) window(handle uintptr) (domain.Source, bool) {
	var pid uint32
	if api.processID(handle, &pid) == 0 || pid == 0 || int(pid) == os.Getpid() || !api.visibleWindow(handle) {
		return domain.Source{}, false
	}
	var title [512]uint16
	var box bounds
	if api.title(handle, &title[0], int32(len(title))) == 0 || api.frame(handle, 9, &box, 16) != 0 {
		return domain.Source{}, false
	}
	source := box.source(handle, domain.Window)
	source.Name = syscall.UTF16ToString(title[:])
	source.PID = pid
	return source, source.Width > 0 && source.Height > 0
}

func (api *winAPI) validate(ctx context.Context, source domain.Source) error {
	if source.Kind == domain.Window {
		current, ok := api.window(uintptr(source.Handle))
		if !ok || current.PID != source.PID || current.Name != source.Name {
			return errors.New("window is no longer available, select it again")
		}
		return ctx.Err()
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	previous := api.dpi(-4)
	if previous == 0 {
		return errors.New("cannot read physical display bounds")
	}
	defer api.dpi(previous)
	current, ok := api.monitor(uintptr(source.Handle))
	source.Kind = domain.Display
	if !ok || current != source {
		return errors.New("display changed, select it again")
	}
	return ctx.Err()
}

func (api *winAPI) pointer(cfg domain.Capture) (float64, float64, bool) {
	source := cfg.Source
	if source.Kind == domain.Window {
		if api.foreground() != uintptr(source.Handle) {
			return 0, 0, false
		}
		current, ok := api.window(uintptr(source.Handle))
		if !ok || current.PID != source.PID {
			return 0, 0, false
		}
		source = current
	}
	var pos point
	if api.cursor(&pos) == 0 {
		return 0, 0, false
	}
	x, y, inside := position(cfg, source, pos)
	if !inside || api.button(1) >= 0 {
		return 0, 0, false
	}
	return x, y, true
}

func position(cfg domain.Capture, source domain.Source, pos point) (float64, float64, bool) {
	x, y := int(pos.x)-source.Left, int(pos.y)-source.Top
	width, height := source.Width, source.Height
	if source.Kind == domain.Region {
		x -= cfg.Area.X
		y -= cfg.Area.Y
		width, height = cfg.Area.Width, cfg.Area.Height
	}
	if x < 0 || x >= width || y < 0 || y >= height {
		return 0, 0, false
	}
	return float64(x) / float64(width), float64(y) / float64(height), true
}
