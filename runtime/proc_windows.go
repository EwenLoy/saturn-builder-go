//go:build windows

package runtime

import (
	"os"
	"os/exec"
	"strconv"
	"syscall"
)

// HiddenWindow скрывает консольные окна дочерних процессов.
func HiddenWindow() *syscall.SysProcAttr {
	return &syscall.SysProcAttr{HideWindow: true}
}

// killTree завершает процесс вместе с дочерними (node → npm → gradle).
func killTree(process *os.Process) {
	if process == nil {
		return
	}
	cmd := exec.Command("taskkill", "/PID", strconv.Itoa(process.Pid), "/T", "/F")
	cmd.SysProcAttr = HiddenWindow()
	_ = cmd.Run()
	_ = process.Kill()
}
