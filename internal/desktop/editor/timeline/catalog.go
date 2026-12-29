package timeline

import "github.com/doomclouds/luming-replay/internal/locales"

type labels struct {
	pin                                                    string
	play, pause, back, next, time, start, end, mark, focus string
	previousMark, nextMark, setStart, setEnd, waiting      string
	original, edited                                       string
	zoomIn, zoomOut, reset, span                           string
}

func words(tag string) labels {
	m := locales.In(tag)
	return labels{
		pin:          m.Text(locales.StudioPin),
		play:         m.Text(locales.StudioPlay),
		pause:        m.Text(locales.StudioPause),
		back:         m.Text(locales.StudioBack),
		next:         m.Text(locales.StudioNext),
		time:         m.Text(locales.StudioTime),
		start:        m.Text(locales.StudioStart),
		end:          m.Text(locales.StudioEnd),
		mark:         m.Text(locales.StudioMark),
		focus:        m.Text(locales.StudioFocus),
		previousMark: m.Text(locales.StudioPreviousMark),
		nextMark:     m.Text(locales.StudioNextMark),
		setStart:     m.Text(locales.StudioSetStart),
		setEnd:       m.Text(locales.StudioSetEnd),
		waiting:      m.Text(locales.StudioWaiting),
		original:     m.Text(locales.StudioOriginal),
		edited:       m.Text(locales.StudioEdited),
		zoomIn:       m.Text(locales.StudioZoomIn),
		zoomOut:      m.Text(locales.StudioZoomOut),
		reset:        m.Text(locales.StudioReset),
		span:         m.Text(locales.StudioSpan),
	}
}
