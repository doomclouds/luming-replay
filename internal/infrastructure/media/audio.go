package media

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"sync"
	"time"

	"github.com/doomclouds/luming-replay/internal/domain"
	"github.com/doomclouds/luming-replay/internal/infrastructure/av"
)

const playbackRate = 48000

func (e *Engine) Sound(ctx context.Context, clip domain.Clip, from time.Duration, emit func([]float32) error) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if !clip.Audio || clip.Style.Muted {
		return nil
	}
	if !clip.ValidMedia() || emit == nil {
		return errors.New("invalid audio playback range or callback")
	}
	if err := checkPlaybackRange(clip, from); err != nil {
		return err
	}
	source, err := input(clip)
	if err != nil {
		return err
	}
	if samplePosition(clip.Out) == samplePosition(from) {
		return nil
	}
	args := []string{"-v", "error", "-nostdin"}
	args = append(args, rangeInput(source, from, clip.Out)...)
	filter := audioFilter(from, clip.Out)
	args = append(args, "-map", "0:a:0", "-vn", "-sn", "-dn", "-af", filter,
		"-ac", "2", "-c:a", "pcm_f32le", "-f", "f32le", "pipe:1")
	return verify(clip, streamAudio(ctx, clip, args, emit))
}

func samplePosition(at time.Duration) int64 {
	return int64((at*playbackRate + time.Second - 1) / time.Second)
}

func audioFilter(from, end time.Duration) string {
	origin := max(0, from-time.Second).Truncate(time.Second)
	first, last := samplePosition(from)-samplePosition(origin), samplePosition(end)-samplePosition(origin)
	rebase := fmt.Sprintf("asetpts=PTS-%.9f/TB,aresample=48000:async=1:first_pts=0,", origin.Seconds())
	trim := fmt.Sprintf("atrim=start_sample=%d:end_sample=%d,asetpts=PTS-STARTPTS", first, last)
	return rebase + trim
}

func streamAudio(ctx context.Context, clip domain.Clip, args []string, emit func([]float32) error) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	command := av.FFmpeg(ctx, args...)
	pipe, err := command.StdoutPipe()
	if err != nil {
		return err
	}
	if err = command.Start(); err != nil {
		return fmt.Errorf("start audio decoder: %w", err)
	}
	check := sync.OnceValue(func() error { return verify(clip, nil) })
	err = readAudio(ctx, pipe, func(samples []float32) error {
		if checkErr := check(); checkErr != nil {
			return checkErr
		}
		return emit(samples)
	})
	if err != nil {
		cancel()
	}
	if waitErr := command.Wait(); waitErr != nil {
		return fmt.Errorf("decode audio: %w", errors.Join(err, waitErr))
	}
	return err
}

func readAudio(ctx context.Context, pipe io.Reader, emit func([]float32) error) error {
	const frameBytes = 2 * 4
	data := make([]byte, 2048*frameBytes)
	for {
		n, err := io.ReadFull(pipe, data)
		if canceled := ctx.Err(); canceled != nil {
			return canceled
		}
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil && !errors.Is(err, io.ErrUnexpectedEOF) {
			return err
		}
		if n%frameBytes != 0 {
			return errors.New("incomplete stereo audio frame")
		}
		samples := make([]float32, n/4)
		if _, err = binary.Decode(data[:n], binary.LittleEndian, samples); err != nil {
			return err
		}
		if err = emit(samples); err != nil {
			return err
		}
	}
}
