package main

import (
	"fmt"
	"slices"
)

type metric struct {
	Name  string  `json:"name"`
	Unit  string  `json:"unit"`
	Value float64 `json:"value"`
}

type summary struct {
	Name    string   `json:"scenario"`
	Metrics []metric `json:"metrics"`
}

func distribution(name, unit string, values []float64) []metric {
	slices.Sort(values)
	n := len(values)
	return []metric{
		{name + " P50", unit, values[(n-1)/2]},
		{name + " P95", unit, values[(n*95-1)/100]},
		{name + " 最大", unit, values[n-1]},
	}
}

const mib = 1024 * 1024

func summarize(group scenario) summary {
	var elapsed, first, gaps []float64
	var total, units, allocated, allocations, cycles, pauses, outputs, peak, rise float64
	for _, s := range group.Samples {
		total += float64(s.ElapsedNS)
		units += float64(s.Units)
		allocated += float64(s.AllocBytes)
		allocations += float64(s.Allocations)
		cycles += float64(s.GC)
		pauses += float64(s.PauseNS)
		outputs += float64(s.OutputBytes)
		peak = max(peak, float64(s.PeakHeap))
		rise = max(rise, float64(s.PeakHeap-s.StartHeap))
		if group.Name == camera {
			elapsed = append(elapsed, float64(s.ElapsedNS)/batchSize)
		} else {
			elapsed = append(elapsed, float64(s.ElapsedNS)/1e6)
		}
		if len(s.ArrivalNS) > 0 {
			first = append(first, float64(s.ArrivalNS[0])/1e6)
		}
		for i := 1; i < len(s.ArrivalNS); i++ {
			gaps = append(gaps, float64(s.ArrivalNS[i]-s.ArrivalNS[i-1])/1e6)
		}
	}
	n := float64(len(group.Samples))
	result := summary{Name: group.Name}
	if group.Name == camera {
		result.Metrics = distribution("批均耗时", "ns/次", elapsed)
	} else {
		result.Metrics = distribution("调用耗时", "ms", elapsed)
	}
	result.Metrics = append(result.Metrics, metric{"吞吐量", rateUnit(group.Name), units * 1e9 / total})
	if len(first) > 0 {
		result.Metrics = append(result.Metrics, distribution("首帧", "ms", first)...)
		result.Metrics = append(result.Metrics, metric{"交付帧数", "帧", units}, metric{"缺帧", "帧", n*frameCount - units})
		if len(gaps) > 0 {
			result.Metrics = append(result.Metrics, distribution("回调间隔", "ms", gaps)...)
		}
	}
	if group.Name == export {
		result.Metrics = append(result.Metrics, metric{"平均文件大小", "MiB", outputs / n / mib})
	}
	result.Metrics = append(result.Metrics,
		metric{"平均分配", "B/次", allocated / n}, metric{"分配次数", "次/调用", allocations / n},
		metric{"堆峰值", "MiB", peak / mib}, metric{"堆峰值增量", "MiB", rise / mib},
		metric{"GC 周期", "次", cycles}, metric{"GC 总暂停", "ms", pauses / 1e6})
	return result
}

func rateUnit(name string) string {
	switch name {
	case raw, reuse:
		return "帧/s"
	case export:
		return "视频秒/s"
	default:
		return "次/s"
	}
}

func change(base, value float64) string {
	if base == value {
		return "—"
	}
	if base == 0 {
		return "基线为零"
	}
	return fmt.Sprintf("%+.2f%%", 100*(value-base)/base)
}

type cell struct {
	Value float64 `json:"value"`
	Delta string  `json:"delta,omitempty"`
}

type row struct {
	Name  string `json:"name"`
	Unit  string `json:"unit"`
	Cells []cell `json:"values"`
}

type section struct {
	Name string `json:"scenario"`
	Rows []row  `json:"metrics"`
}

func table(groups []summary) section {
	result := section{Name: groups[0].Name}
	for i, base := range groups[0].Metrics {
		line := row{Name: base.Name, Unit: base.Unit, Cells: []cell{{Value: base.Value}}}
		for _, other := range groups[1:] {
			value := other.Metrics[i].Value
			line.Cells = append(line.Cells, cell{value, change(base.Value, value)})
		}
		result.Rows = append(result.Rows, line)
	}
	return result
}

type view struct {
	Schema   string    `json:"schema"`
	Reports  []report  `json:"reports"`
	Sections []section `json:"sections"`
}

func buildView(reports []report) view {
	result := view{Schema: "luming-replay.comparison.v1", Reports: reports}
	for i := range reports[0].Results {
		var groups []summary
		for _, r := range reports {
			groups = append(groups, summarize(r.Results[i]))
		}
		result.Sections = append(result.Sections, table(groups))
	}
	return result
}
