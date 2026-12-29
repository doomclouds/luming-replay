package desktop

import (
	"strconv"

	"github.com/doomclouds/luming-replay/internal/domain"
	"github.com/egoist/mygo/ui"
)

func areaView(c *ui.Context, src domain.Source, area *domain.Rect, english bool) {
	if area == nil || src.Width < 2 || src.Height < 2 {
		return
	}
	*area = areaClamp(src, *area)
	text := areaWords(english)
	ui.Row(c.Key(src.Handle)).Fill().MinWidth(0).MinHeight(0).Gap(12).AlignItems(ui.Center).Children(func() {
		areaDiagram(c, src, area, text)
		ui.Column(c).Width(146).Shrink(0).Gap(8).Children(func() {
			areaFields(c, src, area, text)
			areaPresets(c, src, area, text)
		})
	})
}

func areaClamp(src domain.Source, r domain.Rect) domain.Rect {
	r.X = max(0, min(r.X, src.Width-2))
	r.Y = max(0, min(r.Y, src.Height-2))
	r.Width = max(2, min(r.Width, src.Width-r.X)) &^ 1
	r.Height = max(2, min(r.Height, src.Height-r.Y)) &^ 1
	return r
}

func areaPresets(c *ui.Context, src domain.Source, area *domain.Rect, text areaLabels) {
	all := areaClamp(src, domain.Rect{Width: src.Width, Height: src.Height})
	scale := min(src.Width/32, src.Height/18)
	wide := domain.Rect{Width: scale * 32, Height: scale * 18}
	wide.X, wide.Y = (src.Width-wide.Width)/2, (src.Height-wide.Height)/2
	ui.Row(c).Gap(6).FillWidth().Children(func() {
		areaPreset(c, text.full, text.full, all, area)
		areaPreset(c, "16:9", text.ratio, wide, area)
	})
}

func areaPreset(c *ui.Context, caption, label string, r domain.Rect, area *domain.Rect) {
	b := ui.ButtonBase(c.Key(caption)).Label(label).Tooltip(label).Disabled(r.Width == 0).
		Height(28).Grow(1).Basis(0).MinWidth(0).Radius(7).Center().Cursor(ui.CursorPointer).
		OnClick(func() { *area = r })
	bg, fg := ui.Hex("31333c"), ui.Hex("d4d7e1")
	if b.Hovered() {
		bg = ui.Hex("42454f")
	}
	if *area == r {
		bg, fg = ui.Hex("482d29"), ui.Hex("ff967e")
	}
	b.Background(bg).Children(func() {
		ui.Text(c, caption).SingleLine().FontWeight(600).FontSize(12).TextColor(fg)
	})
}

func areaFields(c *ui.Context, src domain.Source, area *domain.Rect, text areaLabels) {
	pixels := [4]*int{&area.X, &area.Y, &area.Width, &area.Height}
	for row := range 2 {
		ui.Row(c).FillWidth().Gap(6).Children(func() {
			for col := range 2 {
				i := row*2 + col
				field := areaPixel{src: src, area: area, value: pixels[i], index: i}
				field.input(c, text)
			}
		})
	}
}

type areaPixel struct {
	src   domain.Source
	area  *domain.Rect
	value *int
	index int
}

type areaDraft struct {
	shown int
	value string
}

func (p areaPixel) set(n int, draft *areaDraft) {
	*p.value = n
	*p.area = areaClamp(p.src, *p.area)
	draft.shown = *p.value
}

func (p areaPixel) input(c *ui.Context, text areaLabels) {
	box := ui.Column(c.Key(p.index)).Grow(1).Basis(0).MinWidth(0).Gap(3)
	draft := ui.Local(box, "draft", func() areaDraft { return areaDraft{} })
	box.Children(func() {
		ui.Text(c, text.fields[p.index]).FontSize(11).TextColor(ui.Hex("b1b4c0"))
		field := ui.TextInputBase(c, &draft.value).Label(text.hints[p.index]).Height(29).
			FillWidth().MinWidth(0).PaddingX(7).Radius(6).FontSize(13).FontWeight(550).
			TextColor(ui.Hex("f5f5f7")).Background(ui.Hex("1b1c21")).InputMethod(false)
		if !field.Focused() || draft.shown != *p.value {
			draft.shown = *p.value
			draft.value = strconv.Itoa(*p.value)
		}
		p.bind(field, draft, text)
	})
}

func (p areaPixel) bind(field ui.Element, draft *areaDraft, text areaLabels) {
	restore := func() { draft.value = strconv.Itoa(*p.value) }
	field.OnChange(func() {
		if n, err := strconv.Atoi(draft.value); err == nil {
			p.set(n, draft)
		}
	}).OnSubmit(restore).OnShortcut(0, ui.KeyEscape, restore)
	step := 1
	if p.index >= 2 {
		step = 2
	}
	field.OnShortcut(0, ui.KeyUp, func() { p.set(*p.value+step, draft); restore() })
	field.OnShortcut(0, ui.KeyDown, func() { p.set(*p.value-step, draft); restore() })
	border := ui.Hex("3a3b44")
	if field.Focused() {
		border = ui.Hex("ff6847")
		if draft.value != strconv.Itoa(*p.value) {
			field.Tooltip(text.invalid)
			border = ui.Hex("e5b266")
		}
	}
	field.Border(1, border)
}
