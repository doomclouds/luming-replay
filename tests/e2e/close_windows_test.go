package e2e

import (
	"fmt"
	"os"
	"syscall"
)

var (
	user32            = syscall.NewLazyDLL("user32.dll")
	kernel32          = syscall.NewLazyDLL("kernel32.dll")
	enumWindows       = user32.NewProc("EnumWindows")
	isWindowVisible   = user32.NewProc("IsWindowVisible")
	windowThread      = user32.NewProc("GetWindowThreadProcessId")
	postMessage       = user32.NewProc("PostMessageW")
	openThread        = kernel32.NewProc("OpenThread")
	processIDOfThread = kernel32.NewProc("GetProcessIdOfThread")
)

func winValue(proc *syscall.LazyProc, args ...uintptr) (uintptr, error) {
	value, _, err := proc.Call(args...)
	if value == 0 {
		return 0, err
	}
	return value, nil
}

func visibleWindow(process *os.Process) (uintptr, error) {
	var target uintptr
	visit := syscall.NewCallback(func(window, pid uintptr) uintptr {
		if target == 0 && belongsTo(window, pid) {
			target = window
		}
		return 1
	})
	if _, err := winValue(enumWindows, visit, uintptr(process.Pid)); err != nil {
		return 0, err
	}
	return target, nil
}

func requestClose(process *os.Process) error {
	const wmClose = 0x0010
	target, err := visibleWindow(process)
	if err != nil {
		return err
	}
	if target == 0 {
		return fmt.Errorf("no visible window for application pid %d", process.Pid)
	}
	_, err = winValue(postMessage, target, wmClose, 0, 0)
	return err
}

func belongsTo(window, pid uintptr) bool {
	const threadQueryLimitedInformation = 0x0800
	if _, err := winValue(isWindowVisible, window); err != nil {
		return false
	}
	tid, err := winValue(windowThread, window, 0)
	if err != nil {
		return false
	}
	thread, err := winValue(openThread, threadQueryLimitedInformation, 0, tid)
	if err != nil {
		return false
	}
	owner, err := winValue(processIDOfThread, thread)
	closeErr := syscall.CloseHandle(syscall.Handle(thread))
	return err == nil && closeErr == nil && owner == pid
}
