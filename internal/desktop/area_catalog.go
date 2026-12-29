package desktop

type areaLabels struct {
	drag, full, ratio string
	fields            [4]string
	hints             [4]string
	invalid           string
}

func areaWords(english bool) areaLabels {
	if english {
		return areaLabels{
			drag: "Drag to select area", full: "Full", ratio: "Center 16:9",
			fields:  [4]string{"X", "Y", "Width", "Height"},
			hints:   [4]string{"Left offset (px)", "Top offset (px)", "Width (px)", "Height (px)"},
			invalid: "Enter a whole number within the display",
		}
	}
	return areaLabels{
		drag: "拖动框选录制区域", full: "全屏", ratio: "居中 16:9",
		fields:  [4]string{"X", "Y", "宽度", "高度"},
		hints:   [4]string{"左侧偏移（像素）", "顶部偏移（像素）", "宽度（像素）", "高度（像素）"},
		invalid: "请输入屏幕范围内的整数",
	}
}
