package capture

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/doomclouds/luming-replay/internal/domain"
	"github.com/doomclouds/luming-replay/internal/infrastructure/av"
)

type process struct {
	cmd    *exec.Cmd
	input  io.WriteCloser
	status chan struct{}
	mu     sync.Mutex
	latest domain.Progress
	done   chan result
	log    bytes.Buffer
}

type result struct {
	progress domain.Progress
	err      error
}

func (s *session) start(ctx context.Context) (*process, error) {
	source, err := s.recorder.prepare(ctx, s.cfg)
	if err != nil {
		return nil, err
	}
	p := &process{cmd: av.FFmpeg(ctx, s.args(source)...),
		status: make(chan struct{}, 1), done: make(chan result, 1)}
	p.cmd.Dir = s.dir
	p.cmd.Stderr = &p.log
	out, err := p.cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	p.input, err = p.cmd.StdinPipe()
	if err != nil {
		return nil, errors.Join(err, out.Close())
	}
	if err = p.cmd.Start(); err != nil {
		return nil, err
	}
	go p.read(out)
	return p, nil
}

func (p *process) read(out io.Reader) {
	var progress sample
	var ended bool
	scanner := bufio.NewScanner(out)
	for scanner.Scan() {
		key, value, _ := strings.Cut(scanner.Text(), "=")
		if key == "progress" {
			ended = value == "end"
			current := domain.Progress(progress)
			current.Finishing = ended
			p.update(current)
			continue
		}
		progress.update(key, value)
	}
	err := errors.Join(scanner.Err(), p.cmd.Wait())
	if err == nil && !ended {
		err = errors.New("missing final FFmpeg progress")
	}
	if err != nil {
		err = fmt.Errorf("recording failed (%s): %w", failureStage(p.log.String()), err)
	}
	p.done <- result{domain.Progress(progress), err}
}

func (p *process) update(progress domain.Progress) {
	p.mu.Lock()
	p.latest = progress
	p.mu.Unlock()
	select {
	case p.status <- struct{}{}:
	default:
	}
}

func (p *process) snapshot() domain.Progress {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.latest
}

func failureStage(log string) string {
	switch {
	case strings.Contains(strings.ToLower(log), "avfoundation"):
		return "AVFoundation screen and audio permissions"
	case strings.Contains(log, "x11grab"):
		return "X11 screen capture"
	case strings.Contains(log, "gfxcapture"):
		return "screen capture"
	case strings.Contains(log, "dshow") || strings.Contains(log, "pulse"):
		return "audio input"
	case strings.Contains(log, "h264_qsv"):
		return "Intel encoder"
	case strings.Contains(log, "libx264"):
		return "software encoder"
	default:
		return "FFmpeg"
	}
}

type sample domain.Progress

func (s *sample) update(key, value string) {
	n, err := strconv.ParseInt(value, 10, 64)
	if err != nil || n < 0 {
		return
	}
	switch key {
	case "frame":
		s.Frames = n
		s.Ready = n > 0
	case "out_time_us":
		s.Elapsed = time.Duration(n) * time.Microsecond
	case "total_size":
		s.Bytes = n
	}
}

func (p *process) finish(command domain.Command) (result, bool) {
	pause := command == domain.Pause && !p.snapshot().Finishing
	_, err := io.WriteString(p.input, "q")
	timer := time.NewTimer(8 * time.Second)
	defer timer.Stop()
	select {
	case final := <-p.done:
		if final.err != nil {
			final.err = errors.Join(err, final.err)
		}
		return final, pause && err == nil
	case <-timer.C:
		return p.abort(errors.New("recording did not stop in time")), false
	}
}

func (p *process) abort(reason error) result {
	err := p.cmd.Process.Kill()
	final := <-p.done
	final.err = errors.Join(reason, err, final.err)
	return final
}
