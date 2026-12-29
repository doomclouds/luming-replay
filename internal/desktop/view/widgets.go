package view

import (
	"fmt"
	"time"

	"github.com/doomclouds/luming-replay/internal/domain"
	"github.com/doomclouds/luming-replay/internal/locales"

	"github.com/egoist/mygo/ui"
)

var (
	Ink      = ui.Hex("15161a")
	Sheet    = ui.Hex("1e1f24")
	Surface  = ui.Hex("28292f")
	Edge     = ui.Hex("383940")
	InkHover = ui.Hex("34353e")
	White    = ui.Hex("f5f5f8")
	Silver   = ui.Hex("b6b7c1")
	Pale     = ui.Hex("9597a5")
	Accent   = ui.Hex("ff704f")
	Mint     = ui.Hex("73ddbe")
)

type ButtonTone int

const (
	Quiet ButtonTone = iota
	Normal
	Primary
	Active
)

func Label(c *ui.Context, value string, size float32, color ui.Color) ui.Element {
	return ui.Text(c, value).FontSize(size).TextColor(color).SingleLine().MinWidth(0)
}

func Heading(c *ui.Context, value string) ui.Element {
	return Label(c, value, 20, White).FontWeight(650)
}

func Caption(c *ui.Context, value string) ui.Element {
	return ui.Text(c, value).FontSize(13).LineHeight(1.48).TextColor(Silver).MinWidth(0)
}

func DrawIcon(c *ui.Context, art *ui.SVG, size float32, fg ui.Color) {
	if art != nil {
		ui.Icon(c, art).Size(size, size).Shrink(0).TextColor(fg)
	}
}

func Clickable(c *ui.Context, name string, click func()) ui.Element {
	b := ui.ButtonBase(c).Label(name).Cursor(ui.CursorPointer).Radius(9).Disabled(click == nil)
	if click != nil {
		b.OnClick(click)
	} else {
		b.Opacity(0.48)
	}
	if b.FocusVisible() {
		b.Border(1.5, Accent)
	}
	return b
}

func paintButton(b ui.Element, tone ButtonTone) ui.Color {
	fg := White
	switch tone {
	case Quiet:
		fg = Silver
	case Normal:
		b.Background(Surface).Border(1, Edge)
	case Primary:
		b.Background(Accent)
		fg = ui.Hex("201610")
	case Active:
		b.Background(Edge)
	}
	if b.Hovered() || b.Pressed() {
		if tone == Primary {
			b.Background(ui.Hex("ff866b"))
		} else {
			b.Background(InkHover)
			fg = White
		}
	}
	if b.Pressed() {
		b.Scale(0.98, 0.98)
	}
	if b.FocusVisible() {
		b.Border(1.5, White)
	}
	return fg
}

func Action(c *ui.Context, text string, art *ui.SVG, tone ButtonTone, click func()) ui.Element {
	b := Clickable(c, text, click).Height(36).Shrink(0).Padding(0, 13).Center()
	fg := paintButton(b, tone)
	b.Children(func() {
		ui.Row(c).AlignItems(ui.Center).Gap(7).Children(func() {
			DrawIcon(c, art, 16, fg)
			Label(c, text, 13.5, fg).FontWeight(600)
		})
	})
	return b
}

func Tool(c *ui.Context, tip string, art *ui.SVG, click func()) ui.Element {
	b := Clickable(c, tip, click).Size(34, 34).Shrink(0).Center().Tooltip(tip)
	fg := paintButton(b, Quiet)
	b.Children(func() { DrawIcon(c, art, 18, fg) })
	return b
}

func Field(c *ui.Context, name, hint string, value *string) ui.Element {
	f := ui.TextInputBase(c, value).Label(name).Placeholder(hint).Height(40).Radius(9).FontSize(14).
		Background(Ink).TextColor(White).Padding(9, 11).Border(1, Edge).MinWidth(0)
	if f.Focused() {
		f.Border(1.4, Accent)
	}
	return f
}

func Section(c *ui.Context, name string) {
	Label(c, name, 13, Silver).FontWeight(550)
}

func Segment(c *ui.Context, names []string, current int, change func(int)) {
	ui.Row(c).Background(Ink).Padding(4).Radius(10).Gap(3).Height(40).FillWidth().Shrink(0).Children(func() {
		for i, name := range names {
			b := Clickable(c.Key(i), name, func() { change(i) }).Selected(i == current).Checked(i == current).
				Grow(1).Basis(0).MinWidth(0).Height(32).Center()
			color := Silver
			if i == current {
				b.Background(InkHover)
				color = White
			} else if b.Hovered() {
				b.Background(Surface)
			}
			b.Children(func() { Label(c, name, 13, color).FontWeight(550) })
		}
	})
}

func Toggle(c *ui.Context, name string, on bool, change func()) {
	b := Clickable(c, name, change).Selected(on).Checked(on).Height(30).Shrink(0).FillWidth()
	b.Children(func() {
		ui.Row(c).Fill().AlignItems(ui.Center).Gap(10).Children(func() {
			Label(c, name, 14, White).Grow(1)
			track := ui.Row(c).Size(34, 20).Radius(10).Background(Edge).Padding(3)
			if on {
				track.Background(Accent).Justify(ui.End)
			}
			track.Children(func() { ui.Box(c).Size(14, 14).Radius(7).Background(White) })
		})
	})
}

func (s *Host) Banner(c *ui.Context, text string) {
	ui.Row(c).FillWidth().Padding(10, 18).Background(ui.Hex("432b28")).Children(func() {
		Label(c, text, 14, ui.Hex("ffb19a"))
	})
}

func (s *Host) Feedback(c *ui.Context) {
	if s.notice == "" {
		return
	}
	if s.failure == nil {
		left := time.Until(s.until)
		if left <= 0 {
			s.Clear()
			return
		}
		c.After(left)
	}
	ui.Column(c.Key("notice")).FillWidth().Background(Sheet).Padding(4, 18).Shrink(0).Children(func() {
		ui.Row(c).AlignItems(ui.Center).Gap(9).FillWidth().Children(func() {
			color := Mint
			if s.failure != nil {
				color = Accent
			}
			Label(c, s.notice, 14, color).Grow(1)
			if s.failure != nil {
				Action(c, s.T(locales.Detail), nil, Quiet, func() { s.detail = !s.detail })
			}
			Tool(c, s.T(locales.Close), CloseIcon, s.Clear)
		})
		if s.failure != nil && s.detail {
			ui.Scroll(c.Key("error")).FillWidth().MaxHeight(70).Children(func() {
				Caption(c, s.failure.Error()).Selectable()
			})
		}
	})
}

func ShortTime(d time.Duration) string {
	seconds := int(d / time.Second)
	if seconds >= 3600 {
		return fmt.Sprintf("%d:%02d:%02d", seconds/3600, seconds/60%60, seconds%60)
	}
	return fmt.Sprintf("%02d:%02d", seconds/60, seconds%60)
}

func BoolIndex(enabled bool) int {
	if enabled {
		return 1
	}
	return 0
}

func (s *Host) Encoder(c *ui.Context, value *string, enabled bool) {
	if !enabled {
		return
	}
	Section(c, s.T(locales.Encoder))
	Segment(c.Key("encoder"), []string{s.T(locales.SoftwareEncoder), s.T(locales.Hardware)},
		BoolIndex(*value == domain.Intel),
		func(i int) { *value = []string{domain.Software, domain.Intel}[i] })
}
