package desktop

import (
	"github.com/egoist/mygo/ui"
	"time"
)

var (
	ink      = ui.Hex("15161a")
	sheet    = ui.Hex("1e1f24")
	surface  = ui.Hex("28292f")
	edge     = ui.Hex("383940")
	inkHover = ui.Hex("34353e")
	white    = ui.Hex("f5f5f8")
	silver   = ui.Hex("b6b7c1")
	pale     = ui.Hex("9597a5")
	accent   = ui.Hex("ff704f")
	mint     = ui.Hex("73ddbe")
)

type buttonTone int

const (
	quiet buttonTone = iota
	normal
	primary
	active
)

func label(c *ui.Context, value string, size float32, color ui.Color) ui.Element {
	return ui.Text(c, value).FontSize(size).TextColor(color).SingleLine().MinWidth(0)
}

func heading(c *ui.Context, value string) ui.Element {
	return label(c, value, 20, white).FontWeight(650)
}

func caption(c *ui.Context, value string) ui.Element {
	return ui.Text(c, value).FontSize(13).LineHeight(1.48).TextColor(silver).MinWidth(0)
}

func drawIcon(c *ui.Context, art *ui.SVG, size float32, fg ui.Color) {
	if art != nil {
		ui.Icon(c, art).Size(size, size).Shrink(0).TextColor(fg)
	}
}

func clickable(c *ui.Context, name string, click func()) ui.Element {
	b := ui.ButtonBase(c).Label(name).Cursor(ui.CursorPointer).Radius(9).Disabled(click == nil)
	if click != nil {
		b.OnClick(click)
	} else {
		b.Opacity(0.48)
	}
	if b.FocusVisible() {
		b.Border(1.5, accent)
	}
	return b
}

func paintButton(b ui.Element, tone buttonTone) ui.Color {
	fg := white
	switch tone {
	case quiet:
		fg = silver
	case normal:
		b.Background(surface).Border(1, edge)
	case primary:
		b.Background(accent)
		fg = ui.Hex("201610")
	case active:
		b.Background(edge)
	}
	if b.Hovered() || b.Pressed() {
		if tone == primary {
			b.Background(ui.Hex("ff866b"))
		} else {
			b.Background(inkHover)
			fg = white
		}
	}
	if b.Pressed() {
		b.Scale(0.98, 0.98)
	}
	if b.FocusVisible() {
		b.Border(1.5, white)
	}
	return fg
}

func action(c *ui.Context, text string, art *ui.SVG, tone buttonTone, click func()) ui.Element {
	b := clickable(c, text, click).Height(36).Shrink(0).Padding(0, 13).Center()
	fg := paintButton(b, tone)
	b.Children(func() {
		ui.Row(c).AlignItems(ui.Center).Gap(7).Children(func() {
			drawIcon(c, art, 16, fg)
			label(c, text, 13.5, fg).FontWeight(600)
		})
	})
	return b
}

func tool(c *ui.Context, tip string, art *ui.SVG, click func()) ui.Element {
	b := clickable(c, tip, click).Size(34, 34).Shrink(0).Center().Tooltip(tip)
	fg := paintButton(b, quiet)
	b.Children(func() { drawIcon(c, art, 18, fg) })
	return b
}

func field(c *ui.Context, name, hint string, value *string) ui.Element {
	f := ui.TextInputBase(c, value).Label(name).Placeholder(hint).Height(40).Radius(9).FontSize(14).
		Background(ink).TextColor(white).Padding(9, 11).Border(1, edge).MinWidth(0)
	if f.Focused() {
		f.Border(1.4, accent)
	}
	return f
}

func section(c *ui.Context, name string) {
	label(c, name, 13, silver).FontWeight(550)
}

func segment(c *ui.Context, names []string, current int, change func(int)) {
	ui.Row(c).Background(ink).Padding(4).Radius(10).Gap(3).Height(40).FillWidth().Shrink(0).Children(func() {
		for i, name := range names {
			b := clickable(c.Key(i), name, func() { change(i) }).Selected(i == current).Checked(i == current).
				Grow(1).Basis(0).MinWidth(0).Height(32).Center()
			color := silver
			if i == current {
				b.Background(inkHover)
				color = white
			} else if b.Hovered() {
				b.Background(surface)
			}
			b.Children(func() { label(c, name, 13, color).FontWeight(550) })
		}
	})
}

func toggle(c *ui.Context, name string, on bool, change func()) {
	b := clickable(c, name, change).Selected(on).Checked(on).Height(30).Shrink(0).FillWidth()
	b.Children(func() {
		ui.Row(c).Fill().AlignItems(ui.Center).Gap(10).Children(func() {
			label(c, name, 14, white).Grow(1)
			track := ui.Row(c).Size(34, 20).Radius(10).Background(edge).Padding(3)
			if on {
				track.Background(accent).Justify(ui.End)
			}
			track.Children(func() { ui.Box(c).Size(14, 14).Radius(7).Background(white) })
		})
	})
}

func (s *Screen) banner(c *ui.Context, text string) {
	ui.Row(c).FillWidth().Padding(10, 18).Background(ui.Hex("432b28")).Children(func() {
		label(c, text, 14, ui.Hex("ffb19a"))
	})
}

func (s *Screen) feedback(c *ui.Context) {
	if s.failure == nil {
		left := time.Until(s.until)
		if left <= 0 {
			s.clear()
			return
		}
		c.After(left)
	}
	ui.Column(c.Key("notice")).FillWidth().Background(sheet).Padding(4, 18).Shrink(0).Children(func() {
		ui.Row(c).AlignItems(ui.Center).Gap(9).FillWidth().Children(func() {
			color := mint
			if s.failure != nil {
				color = accent
			}
			label(c, s.notice, 14, color).Grow(1)
			if s.failure != nil {
				action(c, s.t(msgDetail), nil, quiet, func() { s.detail = !s.detail })
			}
			tool(c, s.t(msgClose), closeIcon, s.clear)
		})
		if s.failure != nil && s.detail {
			ui.Scroll(c.Key("error")).FillWidth().MaxHeight(70).Children(func() {
				caption(c, s.failure.Error()).Selectable()
			})
		}
	})
}
