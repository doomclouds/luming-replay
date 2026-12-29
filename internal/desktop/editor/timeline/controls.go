package timeline

import (
	"fmt"
	"math"
	"time"

	"github.com/egoist/mygo/ui"
)

type controlIcon int

const (
	back controlIcon = iota
	next
	play
	pause
	mark
	start
	end
	prevMark
	nextMark
)

func View(c *ui.Context, v Model) {
	text := words(v.Locale)
	root := ui.Column(c.Key("timeline")).Fill().MinWidth(0).MinHeight(0).Clip().Background(ui.Hex("17181c"))
	zoom := ui.Local(root, v.Clip.ID, func() zoomState { return zoomState{} })
	size := root.Bounds()
	if size.W == 0 {
		size.W, size.H = c.Size()
		c.Invalidate()
	}
	root.Children(func() {
		canvas(c, v, text)
		if v.Clip.Duration > 0 {
			toolbar(c, v, text, size.W, zoom)
			drawTrack(c, v, text, size.H, zoom.window(v))
		}
	})
}

func Timecode(t time.Duration, fps float64) string {
	clock := int(t / time.Second)
	frame := max(0, int(math.Ceil(float64(t%time.Second+1)*fps/float64(time.Second)))-1)
	if clock >= 3600 {
		return fmt.Sprintf("%d:%02d:%02d:%02d", clock/3600, clock/60%60, clock%60, frame)
	}
	return fmt.Sprintf("%02d:%02d:%02d", clock/60, clock%60, frame)
}

func toolbar(c *ui.Context, v Model, text labels, width float32, zoom *zoomState) {
	ui.Row(c.Key("transport")).Shrink(0).FillWidth().Height(46).AlignItems(ui.Center).
		PaddingX(10).Background(ui.Hex("212227")).Children(func() {
		ui.Row(c).MinWidth(0).Basis(0).Grow(1).Gap(8).AlignItems(ui.Center).Children(func() {
			ui.Text(c, Timecode(v.Position, v.Clip.FPS)).SingleLine().TextColor(ui.Hex("f2f3f6")).
				FontSize(13).FontWeight(600)
			if width >= 500 {
				ui.Text(c, "/ "+Timecode(v.Clip.Duration, v.Clip.FPS)).SingleLine().
					FontSize(12).TextColor(ui.Hex("a0a2ad"))
			}
		})
		transport(c, v, text, width)
		ui.Row(c).Grow(1).Basis(0).MinWidth(0).Gap(2).AlignItems(ui.Center).Children(func() {
			ui.Spacer(c)
			zoomControls(c, v, text, zoom)
			if width >= 500 {
				button(c, start, text.setStart, "I", func() { setTrim(v, true, v.Position) })
				button(c, end, text.setEnd, "O", func() { setTrim(v, false, v.Position) })
			}
			button(c, mark, text.mark, "M", v.AddMark)
		})
	})
	shortcuts(c, v)
}

func transport(c *ui.Context, v Model, text labels, width float32) {
	ui.Row(c).AlignItems(ui.Center).Gap(3).Shrink(0).Children(func() {
		if width >= 620 {
			button(c, prevMark, text.previousMark, "Shift + ←", jump(v, false))
		}
		button(c, back, text.back, "←", step(v, -1))
		icon, label := play, text.play
		if v.Playing {
			icon, label = pause, text.pause
		}
		button(c, icon, label, "Space", v.Toggle)
		button(c, next, text.next, "→", step(v, 1))
		if width >= 620 {
			button(c, nextMark, text.nextMark, "Shift + →", jump(v, true))
		}
	})
}

func button(c *ui.Context, icon controlIcon, label, hint string, action func()) {
	key := icon
	if icon == pause {
		key = play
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
	if icon == play || icon == pause {
		button.Size(34, 34).Radius(17).Background(ui.Hex("ff6847"))
		if button.Hovered() {
			button.Background(ui.Hex("ff866b"))
		}
		color = ui.Hex("191a1e")
	}
	button.Draw(func(p *ui.Painter, r ui.Rect) {
		glyph(p, icon, r.X+r.W/2, r.Y+r.H/2, color)
	})
}

func glyph(p *ui.Painter, icon controlIcon, x, y float32, color ui.Color) {
	switch icon {
	case play:
		triangle := new(ui.Path).MoveTo(x-4, y-7).LineTo(x+7, y).LineTo(x-4, y+7).Close()
		p.FillPath(triangle, color)
	case pause:
		p.Fill(ui.Rect{X: x - 5, Y: y - 7, W: 4, H: 14}, color, 1)
		p.Fill(ui.Rect{X: x + 1, Y: y - 7, W: 4, H: 14}, color, 1)
	case mark:
		shape := new(ui.Path).MoveTo(x-6, y-7).LineTo(x+6, y-7).LineTo(x+6, y+2).
			LineTo(x, y+7).LineTo(x-6, y+2).Close()
		p.StrokePath(shape, 1.5, color)
		p.Line(x-3, y-1, x+3, y-1, 1.5, color)
		p.Line(x, y-4, x, y+2, 1.5, color)
	case back, next, start, end, prevMark, nextMark:
		arrow(p, icon, x, y, color)
	}
}

func arrow(p *ui.Painter, icon controlIcon, x, y float32, color ui.Color) {
	side := float32(1)
	if icon == back || icon == start || icon == prevMark {
		side = -1
	}
	if icon == start || icon == end {
		p.Line(x+side*5, y-7, x+side*5, y+7, 2, color)
		p.Line(x-side*3, y-7, x+side*5, y-7, 2, color)
		p.Line(x-side*3, y+7, x+side*5, y+7, 2, color)
		return
	}
	if icon == nextMark || icon == prevMark {
		p.Fill(ui.Rect{X: x + side*6 - 2, Y: y - 2, W: 4, H: 4}, color, 2)
	} else {
		p.Line(x+side*6, y-6, x+side*6, y+6, 2, color)
	}
	arrow := new(ui.Path).MoveTo(x-side*5, y-5).LineTo(x+side*1, y).LineTo(x-side*5, y+5)
	p.StrokePath(arrow, 1.8, color)
}

func step(v Model, direction int) func() {
	if v.Step == nil {
		return nil
	}
	return func() { v.Step(direction) }
}

func jump(v Model, forward bool) func() {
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

func shortcuts(c *ui.Context, v Model) {
	c.OnShortcut(0, ui.KeySpace, v.Toggle)
	c.OnShortcut(0, ui.KeyM, v.AddMark)
	c.OnShortcut(0, ui.KeyI, func() { setTrim(v, true, v.Position) })
	c.OnShortcut(0, ui.KeyO, func() { setTrim(v, false, v.Position) })
	c.OnShortcut(0, ui.KeyLeft, step(v, -1))
	c.OnShortcut(0, ui.KeyRight, step(v, 1))
	c.OnShortcut(ui.Shift, ui.KeyLeft, jump(v, false))
	c.OnShortcut(ui.Shift, ui.KeyRight, jump(v, true))
}
