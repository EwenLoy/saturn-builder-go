package runtime

import (
	"bytes"
	"context"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"

	goruntime "runtime"
)

const (
	maxLineBuffer    = 256 * 1024
	progressInterval = 500 * time.Millisecond
)

type lineSink struct {
	mu   sync.Mutex
	buf  []byte
	emit func(string)

	lastProgress time.Time
	progress     string
}

func (s *lineSink) Write(data []byte) (int, error) {
	s.mu.Lock()
	s.buf = append(s.buf, data...)
	var lines []string
	for {
		index := bytes.IndexAny(s.buf, "\r\n")
		if index < 0 {
			break
		}
		line := strings.TrimRight(string(s.buf[:index]), "\r")
		delimiter := s.buf[index]
		s.buf = s.buf[index+1:]
		crlf := delimiter == '\r' && len(s.buf) > 0 && s.buf[0] == '\n'
		if crlf {
			s.buf = s.buf[1:]
		}
		if strings.TrimSpace(line) == "" {
			continue
		}
		if delimiter == '\r' && !crlf {
			// Прогресс скачивания: sdkmanager шлёт его через \r десятки раз
			// в секунду. В журнал отдаём не чаще двух раз в секунду.
			s.progress = line
			if time.Since(s.lastProgress) >= progressInterval {
				lines = append(lines, line)
				s.lastProgress = time.Now()
				s.progress = ""
			}
			continue
		}
		s.progress = ""
		lines = append(lines, line)
	}
	if len(s.buf) > maxLineBuffer {
		// Строка без переводов вообще: не копим её в памяти.
		s.progress = strings.TrimSpace(string(s.buf[len(s.buf)-maxLineBuffer:]))
		s.buf = nil
	}
	s.mu.Unlock()

	if s.emit != nil {
		for _, line := range lines {
			s.emit(line)
		}
	}
	return len(data), nil
}

func (s *lineSink) flush() {
	s.mu.Lock()
	line := strings.TrimSpace(string(s.buf))
	s.buf = nil
	if line == "" {
		line = s.progress
	}
	s.progress = ""
	s.mu.Unlock()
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
