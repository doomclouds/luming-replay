package desktop

type studioLabels struct {
	play, pause, back, next, time, start, end, mark, focus string
	previousMark, nextMark, setStart, setEnd, waiting      string
	original, edited                                       string
}

func studioWords(english bool) studioLabels {
	if english {
		return studioLabels{
			play: "Play", pause: "Pause", back: "Previous frame", next: "Next frame",
			time: "Playhead", start: "In point", end: "Out point", mark: "Add marker", focus: "Add focus",
			previousMark: "Previous marker", nextMark: "Next marker", setStart: "Set in point",
			setEnd: "Set out point", waiting: "Loading preview", original: "B · Original", edited: "A · Edited",
		}
	}
	return studioLabels{
		play: "播放", pause: "暂停", back: "上一帧", next: "下一帧",
		time: "播放位置", start: "入点", end: "出点", mark: "添加标记", focus: "添加焦点",
		previousMark: "上一个标记", nextMark: "下一个标记", setStart: "设为入点",
		setEnd: "设为出点", waiting: "正在加载预览", original: "B · 原片", edited: "A · 编辑",
	}
}
