package media

import (
	"errors"
	"fmt"
	"math"
	"strings"

	"github.com/doomclouds/luming-replay/internal/domain"
)

type canvas struct {
	width, height int
	inset         int
	fps           float64
}

func layout(clip domain.Clip, req domain.Render) (canvas, error) {
	height := req.Height
	if height == 0 {
		height = clip.Height
	}
	if height < 2 || height > 8192 || clip.Style.Padding < 0 || clip.Style.Padding > 15 {
		return canvas{}, errors.New("invalid render size or padding")
	}
	width := max(2, 2*int(math.Round(float64(height*clip.Width)/float64(2*clip.Height))))
	height = 2 * ((height + 1) / 2)
	fps := float64(req.FPS)
	if fps == 0 {
		fps = clip.FPS
	}
	clip.Width, clip.Height, clip.FPS = width, height, fps
	if !clip.ValidMedia() {
		return canvas{}, domain.ErrMedia
	}
	inset := 0
	if clip.Style.Backdrop != domain.Original {
		inset = 2 * int(math.Round(float64(min(width, height)*clip.Style.Padding)/200))
	}
	return canvas{width: width, height: height, inset: inset, fps: fps}, nil
}

func background(style string) (string, string, error) {
	switch style {
	case domain.Dusk:
		return "6658D4", "F3A17A", nil
	case domain.Lagoon:
		return "137E88", "A1E9DD", nil
	case domain.Graphite:
		return "202838", "56647F", nil
	default:
		return "", "", errors.New("unknown backdrop")
	}
}

func (c canvas) compose(style string) (string, error) {
	first, last, err := background(style)
	if err != nil {
		return "", err
	}
	gradient := fmt.Sprintf("gradients=s=%dx%d:r=%.8f:c0=0x%s:c1=0x%s", c.width, c.height, c.fps, first, last)
	axis := fmt.Sprintf(":x0=0:y0=0:x1=%d:y1=%d", c.width, c.height)
	overlay := fmt.Sprintf("[bg][fg]overlay=%d:%d:shortest=1:format=rgb", c.inset, c.inset)
	return "[fg];" + gradient + axis + ",trim=end_frame=1,loop=loop=-1:size=1[bg];" + overlay, nil
}

func (c canvas) filter(clip domain.Clip, format string) (string, error) {
	frameRate := "[0:V:0]" + rangeFilter(clip.In, clip.Out)
	frameRate += fmt.Sprintf("fps=%.8f:start_time=0:eof_action=pass", c.fps)
	width, height := c.width-2*c.inset, c.height-2*c.inset
	size := fmt.Sprintf("%dx%d", width, height)
	graph := frameRate + ",scale=" + size + ":flags=lanczos,setsar=1"
	if clip.Style.Zoom {
		zoom, err := camera(clip, c.fps, size)
		if err != nil {
			return "", err
		}
		graph += zoom
	}
	if c.inset > 0 {
		overlay, err := c.compose(clip.Style.Backdrop)
		if err != nil {
			return "", err
		}
		graph += overlay
	}
	if format == "gif" {
		graph += ",split[p][v];[p]palettegen=stats_mode=single:reserve_transparent=0[palette];" +
			"[v][palette]paletteuse=new=1:dither=sierra2_4a"
	}
	return graph + "[video]", nil
}

func camera(clip domain.Clip, fps float64, size string) (string, error) {
	var weights, horizontal, vertical []string
	for _, mark := range clip.Marks {
		if mark.Kind != domain.Focus && mark.Kind != domain.Click || mark.At < clip.In || mark.At > clip.Out {
			continue
		}
		offset := (mark.At - clip.In).Seconds()
		pulse := fmt.Sprintf("(st(3,clip((on/%.8f-%.6f+0.35)/0.35,0,1));", fps, offset) +
			fmt.Sprintf("st(4,clip((%.6f+1.25-on/%.8f)/0.45,0,1));", offset, fps) +
			"st(5,ld(3)*ld(3)*(3-2*ld(3))*ld(4)*ld(4)*(3-2*ld(4)));st(0,ld(0)+ld(5)));"
		weights = append(weights, pulse)
		horizontal = append(horizontal, "("+pulse+fmt.Sprintf("st(1,ld(1)+%.8f*ld(5)));", mark.X))
		vertical = append(vertical, "("+pulse+fmt.Sprintf("st(1,ld(1)+%.8f*ld(5)));", mark.Y))
	}
	if len(weights) > domain.MaxFocus {
		return "", domain.ErrFocus
	}
	if len(weights) == 0 {
		return "", nil
	}
	zoom := "st(0,0);" + strings.Join(weights, "") + "1+0.65*min(1,ld(0))"
	position := "*clip(ld(1)/max(0.00000001,ld(0))-0.5/zoom,0,1-1/zoom)"
	x := "st(0,0);st(1,0);" + strings.Join(horizontal, "") + "iw" + position
	y := "st(0,0);st(1,0);" + strings.Join(vertical, "") + "ih" + position
	return fmt.Sprintf(",format=yuv444p,zoompan=z='%s':x='%s':y='%s':d=1:s=%s:fps=%.8f", zoom, x, y, size, fps), nil
}
