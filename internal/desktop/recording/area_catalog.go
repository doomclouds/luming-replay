package recording

import "github.com/doomclouds/luming-replay/internal/locales"

type areaLabels struct {
	drag, full, ratio string
	fields            [4]string
	hints             [4]string
	invalid           string
}

func areaWords(tag string) areaLabels {
	t := locales.In(tag).Text
	return areaLabels{
		drag: t(locales.AreaDrag), full: t(locales.AreaFull), ratio: t(locales.AreaRatio),
		fields: [4]string{t(locales.AreaX), t(locales.AreaY), t(locales.AreaWidth), t(locales.AreaHeight)},
		hints: [4]string{t(locales.AreaHintX), t(locales.AreaHintY),
			t(locales.AreaHintWidth), t(locales.AreaHintHeight)},
		invalid: t(locales.AreaInvalid),
	}
}
