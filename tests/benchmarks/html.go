package main

import (
	"bytes"
	"html/template"
)

type playbackStats struct {
	Frames          int
	Allocated, Peak float64
	Cycles          uint64
}

func playback(group scenario) playbackStats {
	var result playbackStats
	for _, s := range group.Samples {
		result.Frames += s.Units
		result.Allocated += float64(s.AllocBytes) / mib
		result.Peak = max(result.Peak, float64(s.PeakHeap)/mib)
		result.Cycles += uint64(s.GC)
	}
	result.Allocated /= float64(len(group.Samples))
	return result
}

func render(view view) ([]byte, error) {
	page, err := template.New("report").Funcs(template.FuncMap{"playback": playback}).Parse(layout)
	if err != nil {
		return nil, err
	}
	var buffer bytes.Buffer
	err = page.Execute(&buffer, view)
	return buffer.Bytes(), err
}

const layout = `<!doctype html>
<html lang="zh-CN">
<head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1">
<title>Luming Replay · 性能基准</title>
<style>
:root{color-scheme:light;--ink:#152942;--muted:#516576;--green:#087664;--line:#d6e1e5}
*{box-sizing:border-box}
body{margin:0;background:#f4f7f9;color:var(--ink);font:15px/1.65 system-ui,sans-serif}
header{background:#102439;color:#fff;padding:36px 0}
main,header div{width:min(1120px,92%);margin:auto}
h1{font-size:clamp(27px,4vw,42px);margin:4px 0;letter-spacing:-.03em}
h2{font-size:20px;margin:0 0 14px}
h3{margin:0;font-size:17px;overflow-wrap:anywhere}
header p{color:#b8d1da;margin:6px 0}
strong{color:#78e5c8}
section{padding:24px;background:white;border:1px solid var(--line);border-radius:14px;margin:20px 0}
.grid{display:grid;grid-template-columns:repeat(auto-fit,minmax(min(300px,100%),1fr));gap:18px}
.card{border-left:3px solid #29ad92;padding:0 16px}
small,code{font-size:13px;color:var(--muted);overflow-wrap:anywhere}
code{display:block}
.scroll{overflow:auto}
table{width:100%;text-align:right;border-collapse:collapse;font-variant-numeric:tabular-nums}
th,td{padding:9px 14px;border-bottom:1px solid var(--line);min-width:134px}
th:first-child{text-align:left;min-width:170px}
thead th{background:#edf6f4;color:#13574f;overflow-wrap:anywhere;max-width:240px}
td small{display:block;color:var(--green)}
p{margin:8px 0}
nav{display:flex;flex-wrap:wrap;gap:18px;margin:22px 0}
a{color:var(--green);text-decoration:none;font-weight:600}
a:hover{text-decoration:underline}
@media print{body{font-size:11px}section{break-inside:avoid}header{color:var(--ink);background:white}}
</style></head>
<body>
{{$first:=index .Reports 0}}
<header><div><strong>LUMING REPLAY</strong>
<h1>{{if gt (len .Reports) 1}}性能对照{{else}}性能基准{{end}}</h1>
<p>{{$first.Machine.CPU}} · {{$first.Machine.OS}} / {{$first.Machine.Arch}} ·
{{$first.Machine.Logical}} 逻辑核心 · 每场景 {{$first.Count}} 个样本</p></div></header>
<main>
<nav>{{range .Sections}}<a href="#{{.Name}}">{{.Name}}</a>{{end}}<a href="#method">测量口径</a></nav>
<section class="grid">{{range $i,$r:=.Reports}}
<div class="card"><h3>{{if and (eq $i 0) (gt (len $.Reports) 1)}}基线 · {{end}}{{$r.Label}}</h3>
<small>{{$r.Taken.Format "2006-01-02 15:04:05 UTC"}}</small>
<p>Git {{$r.Revision.State}} · {{if eq $r.Revision.Commit "unborn"}}尚无提交
{{else if eq $r.Revision.Commit "unknown"}}不可用{{else}}{{$r.Revision.Commit}}{{end}}</p>
<code>源码 SHA-256 {{$r.Revision.SourceHash}}</code></div>{{end}}</section>
<section><h2>播放缓冲区对照</h2>
<p>raw 每帧返回 nil，reuse 保留当前帧并交还上一帧。每次播放计划 30 帧，缺帧会影响内存对照。</p>
<div class="scroll"><table>
<thead><tr><th>运行</th><th>策略</th><th>交付帧数</th><th>平均分配 MiB</th><th>堆峰值 MiB</th>
<th>GC 周期</th></tr></thead><tbody>
{{range $i,$r:=.Reports}}{{range $group:=$r.Results}}{{if or (eq .Name "play.raw") (eq .Name "play.reuse")}}
<tr><th>{{$r.Label}}</th><td>{{.Name}}</td>{{with playback .}}
<td>{{.Frames}}</td><td>{{printf "%.2f" .Allocated}}</td><td>{{printf "%.2f" .Peak}}</td><td>{{.Cycles}}</td>
{{end}}</tr>{{end}}{{end}}{{end}}</tbody></table></div></section>
{{range .Sections}}<section id="{{.Name}}"><h2>{{.Name}}</h2>
<div class="scroll"><table><thead><tr><th>指标</th>{{range $.Reports}}<th>{{.Label}}</th>{{end}}</tr></thead>
<tbody>{{range .Rows}}<tr><th>{{.Name}} <small>{{.Unit}}</small></th>
{{range .Cells}}<td>{{printf "%.3f" .Value}}{{if .Delta}}<small>{{.Delta}}</small>{{end}}</td>{{end}}
</tr>{{end}}</tbody></table></div></section>{{end}}
<section id="method"><h2>测量口径</h2>
{{with $first.Protocol}}
<p>{{.Source}}</p><p>{{.Playback}}</p><p>{{.Frame}}</p><p>{{.Export}}</p><p>{{.Camera}}</p>
<p>{{.Timing}}</p><p>{{.Memory}}</p>{{end}}
<p>首帧从 Play 开始到首次回调，间隔按同次播放相邻回调计算。吞吐量为交付工作量除以总墙钟时间，
播放含实时等待，导出按视频秒计算。Camera 每批耗时除以 4096，分配按整批统计。</p>
<p>P50 和 P95 使用最近秩法。样本较少时 P95 可能等于最大值。变化率相对首列，零基线无法计算百分比。
堆峰值增量取各次峰值减起始堆的最大差值。Go 指标包含采样器开销，排除 FFmpeg 子进程内存。</p>
{{with $first.Machine}}
<p>{{.Go}} · GOMAXPROCS {{.Procs}} · GOGC {{if .GC}}{{.GC}}{{else}}默认{{end}} ·
GOMEMLIMIT {{if .MemoryLimit}}{{.MemoryLimit}}{{else}}默认{{end}}</p>
<p>FFmpeg {{.FFmpeg}} · FFprobe {{.FFprobe}}</p><code>素材 SHA-256 {{.SourceHash}}</code>
{{end}}</section></main></body></html>`
