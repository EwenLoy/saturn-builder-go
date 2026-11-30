//go:build windows

package main

import (
	"os"
	"os/exec"
	"strconv"
	"syscall"
)

// hiddenWindow скрывает консольные окна дочерних процессов.
func hiddenWindow() *syscall.SysProcAttr {
	return &syscall.SysProcAttr{HideWindow: true}
}

// killTree завершает процесс вместе с дочерними (node → npm → gradle).
func killTree(process *os.Process) {
	if process == nil {
		return
	}
	cmd := exec.Command("taskkill", "/PID", strconv.Itoa(process.Pid), "/T", "/F")
	cmd.SysProcAttr = hiddenWindow()
	_ = cmd.Run()
	_ = process.Kill()
}
