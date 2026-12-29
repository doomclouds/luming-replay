package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"
)

const schema = "luming-replay.performance.v1"

type protocol struct {
	Source   string `json:"source"`
	Playback string `json:"playback"`
	Frame    string `json:"frame"`
	Export   string `json:"export"`
	Camera   string `json:"camera"`
	Timing   string `json:"timing"`
	Memory   string `json:"memory"`
}

func method() protocol {
	return protocol{
		Source:   "testsrc2 1920x1080 30fps 1s H.264 veryfast CRF23 yuv420p 单线程 无音频",
		Playback: "Engine.Play 1280x720 RGBA 0–1s 30fps 实时节拍 raw 返回 nil / reuse 交还上一帧像素",
		Frame:    "Engine.Frame 500ms 1280x720 RGBA",
		Export:   "Engine.Export 0–1s MP4 H.264 fast CRF23 1280x720 30fps 无音频",
		Camera:   "domain.Camera 60s 60 次点击与 60 条备注 4096 个等距位置",
		Timing:   "预热各一次，轮换执行顺序。每次调用的墙钟时间含子进程启动和等待，不含素材生成与额外验证。",
		Memory:   "每样本先强制 GC。Go 进程堆每 2ms 采样并含首尾读数，峰值为观测下界。分配与 GC 为调用前后差值。",
	}
}

type report struct {
	Schema   string      `json:"schema"`
	Label    string      `json:"label"`
	Taken    time.Time   `json:"started_utc"`
	Count    int         `json:"samples_per_scenario"`
	Protocol protocol    `json:"protocol"`
	Machine  environment `json:"environment"`
	Revision revision    `json:"revision"`
	Results  []scenario  `json:"results"`
}

func validName(name string) bool {
	return name != "" && len(name) <= 128 && strings.TrimSpace(name) == name && !strings.ContainsAny(name, "\r\n\x00")
}

func validDigest(hash string) bool {
	_, err := hex.DecodeString(hash)
	return err == nil && len(hash) == 2*sha256.Size
}

func (m environment) valid() bool {
	return validName(m.CPU) && m.OS != "" && m.Arch != "" && m.Logical > 0 && m.Procs > 0 && m.Go != "" &&
		m.FFmpeg != "" && m.FFprobe != "" && validDigest(m.SourceHash)
}

func (s sample) valid(name string) bool {
	if s.ElapsedNS <= 0 || s.PauseNS > uint64(s.ElapsedNS) {
		return false
	}
	if s.PeakHeap < max(s.EndHeap, s.StartHeap) || s.StartHeap == 0 {
		return false
	}
	if name == raw || name == reuse {
		return s.playbackValid()
	}
	if len(s.ArrivalNS) > 0 {
		return false
	}
	return s.validOutput(name)
}

func (s sample) validOutput(name string) bool {
	if name == export {
		return s.OutputBytes > 0 && s.Units == 1
	}
	if name == camera {
		return s.OutputBytes == 0 && s.Units == batchSize
	}
	return s.OutputBytes == 0 && s.Units == 1
}

func (s sample) playbackValid() bool {
	if s.Units != len(s.ArrivalNS) || s.Units < 2 || s.Units > frameCount || s.OutputBytes != 0 {
		return false
	}
	var previous int64
	for _, at := range s.ArrivalNS {
		if at <= previous || at > s.ElapsedNS {
			return false
		}
		previous = at
	}
	return true
}

func (r revision) valid() bool {
	return validDigest(r.SourceHash) && r.Commit != "" && r.State != ""
}

func (r report) validate() error {
	if r.Schema != schema || r.Protocol != method() {
		return errors.New("unsupported schema or measurement protocol")
	}
	if !validName(r.Label) || r.Count < 1 || r.Count > maxSamples || r.Taken.IsZero() || !r.Machine.valid() ||
		!r.Revision.valid() {
		return errors.New("invalid report metadata")
	}
	return r.validateResults()
}

func (r report) validateResults() error {
	names := []string{raw, reuse, seek, export, camera}
	if len(r.Results) != len(names) {
		return errors.New("incomplete scenarios")
	}
	for i, group := range r.Results {
		if group.Name != names[i] || len(group.Samples) != r.Count {
			return fmt.Errorf("unexpected scenario %q", group.Name)
		}
		for _, s := range group.Samples {
			if !s.valid(group.Name) {
				return fmt.Errorf("invalid sample in %s", group.Name)
			}
		}
	}
	return nil
}

func load(path string) (report, error) {
	var r report
	file, err := openFile(path)
	if err != nil {
		return r, err
	}
	const limit = 2 << 20
	data, err := io.ReadAll(io.LimitReader(file, limit+1))
	if err = errors.Join(err, file.Close()); err != nil {
		return r, err
	}
	if len(data) > limit {
		return r, errors.New("oversized report")
	}
	reader := json.NewDecoder(bytes.NewReader(data))
	reader.DisallowUnknownFields()
	if err = reader.Decode(&r); err != nil {
		return r, err
	}
	if err = reader.Decode(new(any)); !errors.Is(err, io.EOF) {
		return r, errors.New("trailing JSON data")
	}
	return r, r.validate()
}

func compare(reports []report) error {
	if len(reports) < 2 {
		return errors.New("expected a baseline and at least one candidate")
	}
	labels := map[string]bool{}
	for _, r := range reports {
		if err := r.validate(); err != nil {
			return err
		}
		if labels[r.Label] {
			return fmt.Errorf("duplicate label %q", r.Label)
		}
		labels[r.Label] = true
		if r.Machine != reports[0].Machine || r.Count != reports[0].Count {
			return fmt.Errorf("%q has a different runtime, hardware, fixture or sample count", r.Label)
		}
	}
	return nil
}
