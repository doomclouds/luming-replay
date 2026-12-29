package desktop

type studioLabels struct {
	play, pause, back, next, time, start, end, mark, focus string
	previousMark, nextMark, setStart, setEnd, waiting      string
	original, edited                                       string
	zoomIn, zoomOut, reset, span                           string
}

func studioWords(english bool) studioLabels {
	if english {
		return studioLabels{
			play: "Play", pause: "Pause", back: "Previous frame", next: "Next frame",
			time: "Playhead", start: "In point", end: "Out point", mark: "Add marker", focus: "Add focus",
			previousMark: "Previous marker", nextMark: "Next marker", setStart: "Set in point",
			setEnd: "Set out point", waiting: "Loading preview", original: "B · Original", edited: "A · Edited",
			zoomIn: "Zoom in timeline", zoomOut: "Zoom out timeline", reset: "Show entire timeline",
			span: "Visible duration",
		}
	}
	return studioLabels{
		play: "播放", pause: "暂停", back: "上一帧", next: "下一帧",
		time: "播放位置", start: "入点", end: "出点", mark: "添加标记", focus: "添加焦点",
		previousMark: "上一个标记", nextMark: "下一个标记", setStart: "设为入点",
		setEnd: "设为出点", waiting: "正在加载预览", original: "B · 原片", edited: "A · 编辑",
		zoomIn: "放大时间轴", zoomOut: "缩小时间轴", reset: "显示完整时间轴", span: "可见时长",
	}
}
