package e2e

import (
	"os"
	"syscall"
)

func requestClose(process *os.Process) error {
	return process.Signal(syscall.SIGTERM)
}
