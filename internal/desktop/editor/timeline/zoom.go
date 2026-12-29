package timeline

import (
	"fmt"
	"strings"
	"time"

	"github.com/doomclouds/luming-replay/internal/domain"

	"github.com/egoist/mygo/ui"
)

type zoomState struct {
	level int
	left  time.Duration
}

type timeWindow struct {
	left, span time.Duration
}

func (w timeWindow) contains(at time.Duration) bool {
	return at >= w.left && at <= w.left+w.span
}

func (w timeWindow) x(box ui.Rect, at time.Duration) float32 {
	return timeX(box, at-w.left, w.span)
}

func (z *zoomState) span(clip domain.Clip) time.Duration {
	minimum := min(clip.Duration, max(time.Second, 16*clip.MinSpan()))
	return max(minimum, clip.Duration>>(2*z.level))
}

func (z *zoomState) window(v Model) timeWindow {
	span := z.span(v.Clip)
	if v.Position < z.left || v.Position > z.left+span {
		z.left = v.Position - span/2
	}
	z.left = max(0, min(z.left, v.Clip.Duration-span))
	return timeWindow{left: z.left, span: span}
}

func (z *zoomState) change(v Model, level int) {
	z.level = max(0, level)
	z.left = v.Position - z.span(v.Clip)/2
}

func zoomControls(c *ui.Context, v Model, text labels, z *zoomState) {
	span := z.window(v).span
	minimum := max(time.Second, 16*v.Clip.MinSpan())
	if v.Clip.Duration <= minimum {
		return
	}
	ui.Row(c.Key("scale")).AlignItems(ui.Center).Shrink(0).Height(28).Radius(7).
		Background(ui.Hex("292a31")).Children(func() {
		zoomButton(c, text.zoomOut, "−", 22, func() { z.change(v, z.level-1) }).Disabled(z.level == 0)
		ratio := float64(v.Clip.Duration) / float64(span)
		value := strings.TrimRight(strings.TrimRight(fmt.Sprintf("%.2f", ratio), "0"), ".") + "×"
		label := text.reset + " · " + text.span + " " + Timecode(span, v.Clip.FPS)
		zoomButton(c, text.reset, value, 38, func() { z.change(v, 0) }).Disabled(z.level == 0).Tooltip(label)
		zoomButton(c, text.zoomIn, "+", 22, func() { z.change(v, z.level+1) }).Disabled(span <= minimum)
	})
}

func zoomButton(c *ui.Context, label, caption string, width float32, fn func()) ui.Element {
	b := ui.ButtonBase(c).Label(label).Tooltip(label).Center().Size(width, 28).Radius(7).Shrink(0).
		Cursor(ui.CursorPointer).OnClick(fn)
	color := ui.Hex("e8e9ee")
	if b.Hovered() {
		b.Background(ui.Hex("3c3e49"))
	}
	size := float32(15)
	if width > 22 {
		size = 10
		color = ui.Hex("ff896d")
	}
	b.Children(func() {
		ui.Text(c, caption).FontSize(size).FontWeight(600).TextColor(color).SingleLine()
	})
	return b
}
