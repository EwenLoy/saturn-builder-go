package runtime

import (
	"bytes"
	"context"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"

	goruntime "runtime"
)

type lineSink struct {
	mu   sync.Mutex
	buf  []byte
	emit func(string)
}

func (s *lineSink) Write(data []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.buf = append(s.buf, data...)
	for {
		index := bytes.IndexByte(s.buf, '\n')
		if index < 0 {
			break
		}
		line := strings.TrimRight(string(s.buf[:index]), "\r")
		s.buf = s.buf[index+1:]
		if s.emit != nil && strings.TrimSpace(line) != "" {
			s.emit(line)
		}
	}
	return len(data), nil
}

func (s *lineSink) flush() {
	s.mu.Lock()
	defer s.mu.Unlock()
	line := strings.TrimSpace(string(s.buf))
	s.buf = nil
	if line != "" && s.emit != nil {
		s.emit(line)
	}
}

func RunCommand(ctx context.Context, dir string, env []string, exe string, args []string, emit func(string)) error {
	return RunCommandInput(ctx, dir, env, exe, args, "", emit)
}

// runCommandInput как runCommand, но умеет передать программе стандартный ввод
// (нужно sdkmanager для подтверждения лицензий).
func RunCommandInput(ctx context.Context, dir string, env []string, exe string, args []string, input string, emit func(string)) error {
	if emit != nil {
		emit("> " + strings.Join(append([]string{filepath.Base(exe)}, redact(args)...), " "))
	}
	commandExe, commandArgs := exe, args
	if goruntime.GOOS == "windows" && isBatchFile(exe) {
		commandExe = "cmd.exe"
		commandArgs = append([]string{"/c", "call", exe}, args...)
	}
	cmd := exec.Command(commandExe, commandArgs...)
	cmd.Dir = dir
	cmd.Env = env
	cmd.SysProcAttr = HiddenWindow()
	if input != "" {
		cmd.Stdin = strings.NewReader(input)
	}
	sink := &lineSink{emit: emit}
	cmd.Stdout = sink
	cmd.Stderr = sink
	if err := cmd.Start(); err != nil {
		return err
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	select {
	case err := <-done:
		sink.flush()
		return err
	case <-ctx.Done():
		killTree(cmd.Process)
		<-done
		sink.flush()
		return ctx.Err()
	}
}

func redact(args []string) []string {
	result := make([]string, len(args))
	for i, arg := range args {
		switch {
		case strings.HasPrefix(arg, "--storePassword="):
			result[i] = "--storePassword=***"
		case strings.HasPrefix(arg, "--password="):
			result[i] = "--password=***"
		default:
			result[i] = arg
		}
	}
	return result
}

// isBatchFile сообщает, нужен ли cmd.exe для запуска (sdkmanager.bat).
func isBatchFile(path string) bool {
	lower := strings.ToLower(path)
	return strings.HasSuffix(lower, ".bat") || strings.HasSuffix(lower, ".cmd")
}
