//go:build !windows

package runtime

import (
	"os"
	"syscall"
)

// HiddenWindow на Unix не требуется.
func HiddenWindow() *syscall.SysProcAttr { return nil }

// killTree завершает процесс; дочерние процессы наследуют сигнал завершения.
func killTree(process *os.Process) {
	if process == nil {
		return
	}
	_ = process.Kill()
}
