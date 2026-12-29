package desktop

import (
	"fmt"
	"time"

	"github.com/egoist/mygo/ui"
)

type studioIcon int

const (
	studioBack studioIcon = iota
	studioNext
	studioPlay
	studioPause
	studioMark
	studioStart
	studioEnd
	studioPrevMark
	studioNextMark
)

func studioView(c *ui.Context, v studioModel) {
	text := studioWords(v.English)
	root := ui.Column(c.Key("studio")).Fill().MinWidth(0).MinHeight(0).Clip().Background(ui.Hex("17181c"))
	zoom := ui.Local(root, v.Clip.ID, func() studioZoom { return studioZoom{} })
	size := root.Bounds()
	if size.W == 0 {
		size.W, size.H = c.Size()
		c.Invalidate()
	}
	root.Children(func() {
		studioCanvas(c, v, text)
		if v.Clip.Duration > 0 {
			studioToolbar(c, v, text, size.W, zoom)
			studioTimeline(c, v, text, size.H, zoom.window(v))
		}
	})
}

func studioTimecode(t time.Duration, fps float64) string {
	clock := int(t / time.Second)
	frame := int(float64(t%time.Second) * fps / float64(time.Second))
	if clock >= 3600 {
		return fmt.Sprintf("%d:%02d:%02d:%02d", clock/3600, clock/60%60, clock%60, frame)
	}
	return fmt.Sprintf("%02d:%02d:%02d", clock/60, clock%60, frame)
}

func studioToolbar(c *ui.Context, v studioModel, text studioLabels, width float32, zoom *studioZoom) {
	ui.Row(c.Key("transport")).Shrink(0).FillWidth().Height(46).AlignItems(ui.Center).
		PaddingX(10).Background(ui.Hex("212227")).Children(func() {
		ui.Row(c).MinWidth(0).Basis(0).Grow(1).Gap(8).AlignItems(ui.Center).Children(func() {
			ui.Text(c, studioTimecode(v.Position, v.Clip.FPS)).SingleLine().TextColor(ui.Hex("f2f3f6")).
				FontSize(13).FontWeight(600)
			if width >= 500 {
				ui.Text(c, "/ "+studioTimecode(v.Clip.Duration, v.Clip.FPS)).SingleLine().
					FontSize(12).TextColor(ui.Hex("a0a2ad"))
			}
		})
		studioTransport(c, v, text, width)
		ui.Row(c).Grow(1).Basis(0).MinWidth(0).Gap(2).AlignItems(ui.Center).Children(func() {
			ui.Spacer(c)
			studioZoomControls(c, v, text, zoom)
			if width >= 500 {
				studioButton(c, studioStart, text.setStart, "I", func() { studioSetTrim(v, true, v.Position) })
				studioButton(c, studioEnd, text.setEnd, "O", func() { studioSetTrim(v, false, v.Position) })
			}
			studioButton(c, studioMark, text.mark, "M", v.AddMark)
		})
	})
	studioShortcuts(c, v)
}

func studioTransport(c *ui.Context, v studioModel, text studioLabels, width float32) {
	ui.Row(c).AlignItems(ui.Center).Gap(3).Shrink(0).Children(func() {
		if width >= 620 {
			studioButton(c, studioPrevMark, text.previousMark, "Shift + ←", studioJump(v, false))
		}
		studioButton(c, studioBack, text.back, "←", func() { studioStep(v, false) })
		icon, label := studioPlay, text.play
		if v.Playing {
			icon, label = studioPause, text.pause
		}
		studioButton(c, icon, label, "Space", v.Toggle)
		studioButton(c, studioNext, text.next, "→", func() { studioStep(v, true) })
		if width >= 620 {
			studioButton(c, studioNextMark, text.nextMark, "Shift + →", studioJump(v, true))
		}
	})
}

func studioButton(c *ui.Context, icon studioIcon, label, hint string, action func()) {
	key := icon
	if icon == studioPause {
		key = studioPlay
	}
	button := ui.ButtonBase(c.Key(key)).Label(label).Tooltip(label+"   "+hint).
		Size(31, 31).Radius(8).Shrink(0).Disabled(action == nil).Cursor(ui.CursorPointer).OnClick(action)
	color := ui.Hex("e6e7ee")
	if button.Hovered() {
		button.Background(ui.Hex("393b43"))
	}
	if action == nil {
		color = ui.Hex("676974")
	}
	if icon == studioPlay || icon == studioPause {
		button.Size(34, 34).Radius(17).Background(ui.Hex("ff6847"))
		if button.Hovered() {
			button.Background(ui.Hex("ff866b"))
		}
		color = ui.Hex("191a1e")
	}
	button.Draw(func(p *ui.Painter, r ui.Rect) {
		studioGlyph(p, icon, r.X+r.W/2, r.Y+r.H/2, color)
	})
}

func studioGlyph(p *ui.Painter, icon studioIcon, x, y float32, color ui.Color) {
	switch icon {
	case studioPlay:
		triangle := new(ui.Path).MoveTo(x-4, y-7).LineTo(x+7, y).LineTo(x-4, y+7).Close()
		p.FillPath(triangle, color)
	case studioPause:
		p.Fill(ui.Rect{X: x - 5, Y: y - 7, W: 4, H: 14}, color, 1)
		p.Fill(ui.Rect{X: x + 1, Y: y - 7, W: 4, H: 14}, color, 1)
	case studioMark:
		shape := new(ui.Path).MoveTo(x-6, y-7).LineTo(x+6, y-7).LineTo(x+6, y+2).
			LineTo(x, y+7).LineTo(x-6, y+2).Close()
		p.StrokePath(shape, 1.5, color)
		p.Line(x-3, y-1, x+3, y-1, 1.5, color)
		p.Line(x, y-4, x, y+2, 1.5, color)
	case studioBack, studioNext, studioStart, studioEnd, studioPrevMark, studioNextMark:
		studioArrow(p, icon, x, y, color)
	}
}

func studioArrow(p *ui.Painter, icon studioIcon, x, y float32, color ui.Color) {
	side := float32(1)
	if icon == studioBack || icon == studioStart || icon == studioPrevMark {
		side = -1
	}
	if icon == studioStart || icon == studioEnd {
		p.Line(x+side*5, y-7, x+side*5, y+7, 2, color)
		p.Line(x-side*3, y-7, x+side*5, y-7, 2, color)
		p.Line(x-side*3, y+7, x+side*5, y+7, 2, color)
		return
	}
	if icon == studioNextMark || icon == studioPrevMark {
		p.Fill(ui.Rect{X: x + side*6 - 2, Y: y - 2, W: 4, H: 4}, color, 2)
	} else {
		p.Line(x+side*6, y-6, x+side*6, y+6, 2, color)
	}
	arrow := new(ui.Path).MoveTo(x-side*5, y-5).LineTo(x+side*1, y).LineTo(x-side*5, y+5)
	p.StrokePath(arrow, 1.8, color)
}

func studioStep(v studioModel, forward bool) {
	if v.Seek == nil {
		return
	}
	delta := v.Clip.MinSpan()
	if !forward {
		delta = -delta
	}
	v.Seek(max(0, min(v.Clip.Duration, v.Position+delta)))
}

func studioJump(v studioModel, forward bool) func() {
	sign := time.Duration(1)
	if !forward {
		sign = -1
	}
	distance := v.Clip.Duration + 1
	for _, mark := range v.Clip.Marks {
		delta := (mark.At - v.Position) * sign
		if delta > 0 && delta < distance {
			distance = delta
		}
	}
	if distance > v.Clip.Duration || v.Seek == nil {
		return nil
	}
	return func() { v.Seek(v.Position + distance*sign) }
}

func studioShortcuts(c *ui.Context, v studioModel) {
	c.OnShortcut(0, ui.KeySpace, v.Toggle)
	c.OnShortcut(0, ui.KeyM, v.AddMark)
	c.OnShortcut(0, ui.KeyI, func() { studioSetTrim(v, true, v.Position) })
	c.OnShortcut(0, ui.KeyO, func() { studioSetTrim(v, false, v.Position) })
	c.OnShortcut(0, ui.KeyLeft, func() { studioStep(v, false) })
	c.OnShortcut(0, ui.KeyRight, func() { studioStep(v, true) })
	c.OnShortcut(ui.Shift, ui.KeyLeft, studioJump(v, false))
	c.OnShortcut(ui.Shift, ui.KeyRight, studioJump(v, true))
}
