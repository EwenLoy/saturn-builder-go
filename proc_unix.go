//go:build !windows

package main

import (
	"os"
	"syscall"
)

// hiddenWindow на Unix не требуется.
func hiddenWindow() *syscall.SysProcAttr { return nil }

// killTree завершает процесс; дочерние процессы наследуют сигнал завершения.
func killTree(process *os.Process) {
	if process == nil {
		return
	}
	_ = process.Kill()
}
