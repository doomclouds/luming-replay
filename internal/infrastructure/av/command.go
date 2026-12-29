package av

import (
	"context"
	"os/exec"
	"time"
)

func FFmpeg(ctx context.Context, args ...string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, "ffmpeg", "-hide_banner")
	cmd.Args = append(cmd.Args, args...)
	cmd.WaitDelay = 3 * time.Second
	configure(cmd)
	return cmd
}

func FFprobe(ctx context.Context, args ...string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, "ffprobe", "-hide_banner")
	cmd.Args = append(cmd.Args, args...)
	cmd.WaitDelay = 3 * time.Second
	configure(cmd)
	return cmd
}
