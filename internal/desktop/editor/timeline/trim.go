package timeline

import (
	"time"

	"github.com/egoist/mygo/ui"
)

type trimDrag struct {
	held  bool
	value time.Duration
}

func setTrim(v Model, start bool, value time.Duration) {
	if v.Trim == nil {
		return
	}
	a, b := v.Clip.In, v.Clip.Out
	if start {
		a = max(0, min(value, b-v.Clip.MinSpan()))
	} else {
		b = max(a+v.Clip.MinSpan(), min(value, v.Clip.Duration))
	}
	if a != v.Clip.In || b != v.Clip.Out {
		v.Trim(a, b)
	}
}

func (track *track) handle(c *ui.Context, width float32, label string, start bool) time.Duration {
	v := track.v
	clip := v.Clip
	window := track.window
	lo, hi, value := clip.In+clip.MinSpan(), clip.Duration, clip.Out
	if start {
		lo, hi, value = 0, clip.Out-clip.MinSpan(), clip.In
	}
	if !window.contains(value) {
		return value
	}
	handle := ui.Box(c.Key(start)).Absolute().Top(24).Bottom(22).Width(gripWidth / 2).
		Focusable().Role(ui.RoleSlider).Label(label).Cursor(ui.CursorResizeEW).Tooltip(label)
	drag := ui.Local(handle, clip.ID, func() trimDrag { return trimDrag{} })
	dx, _, held := handle.Dragged()
	if !drag.held {
		drag.value = value
	}
	if held && width > gripWidth {
		offset := time.Duration(float64(dx) * float64(window.span) / float64(width-gripWidth))
		drag.value = max(lo, min(hi, drag.value+offset))
		value = drag.value
	}
	if drag.held && !held {
		setTrim(v, start, drag.value)
	}
	drag.held = held
	share := max(0, min(1, float32(float64(value-window.left)/float64(window.span))))
	offset := -gripWidth * share
	if !start {
		offset += gripWidth / 2
	}
	handle.LeftPercent(100*share).MarginStart(offset).
		Range(lo.Seconds(), hi.Seconds(), value.Seconds()).Step(clip.MinSpan().Seconds())
	handle.OnShortcut(0, ui.KeyLeft, func() { setTrim(v, start, value-clip.MinSpan()) })
	handle.OnShortcut(0, ui.KeyRight, func() { setTrim(v, start, value+clip.MinSpan()) })
	handle.OnShortcut(0, ui.KeyHome, func() { setTrim(v, start, lo) })
	handle.OnShortcut(0, ui.KeyEnd, func() { setTrim(v, start, hi) })
	gripDraw(handle, held)
	return value
}

func gripDraw(handle ui.Element, held bool) {
	fill := ui.Hex("ff6847")
	if held || handle.Hovered() {
		fill = ui.Hex("ff916e")
	}
	handle.Draw(func(p *ui.Painter, r ui.Rect) {
		x := r.X + r.W/2
		p.Fill(ui.Rect{X: x - 5, Y: r.Y, W: 10, H: r.H}, fill, 3)
		p.Fill(ui.Rect{X: x - 1, Y: r.Y + r.H/2 - 5, W: 2, H: 10}, ui.Hex("602019"), 1)
	})
}
