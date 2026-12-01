package main

import (
	"fmt"
	"os"
	"strings"
	"time"

	"fyne.io/fyne/v2"
)

func (m *mainUI) logf(format string, args ...any) {
	line := strings.TrimRight(fmt.Sprintf(format, args...), "\r")
	if strings.TrimSpace(line) == "" {
		return
	}
	if len(line) > 8192 {
		line = line[:8192] + "…"
	}
	m.mu.Lock()
	if len(m.logLines) > 0 && m.logLines[len(m.logLines)-1] == line {
		m.mu.Unlock()
		return
	}
	if len(m.logLines) >= logLimit {
		m.logLines = append(m.logLines[:0], m.logLines[len(m.logLines)-logLimit+1:]...)
	}
	m.logLines = append(m.logLines, line)
	m.dirty = true
	m.mu.Unlock()
}

// logLocalized пишет в журнал строку на текущем языке интерфейса.
func (m *mainUI) logLocalized(template string, args ...any) {
	m.logf("%s", tf(template, args...))
}

// logLine принимает готовую строку вывода дочернего процесса.
func (m *mainUI) logLine(line string) { m.logf("%s", line) }

func (m *mainUI) logText() string {
	m.mu.Lock()
	defer m.mu.Unlock()
	return strings.Join(m.logLines, "\n")
}

// clearLog опустошает журнал: и буфер, и поле на экране.
func (m *mainUI) clearLog() {
	m.mu.Lock()
	m.logLines = nil
	m.dirty = true
	m.mu.Unlock()
	if m.logEntry != nil {
		m.logEntry.SetText("")
	}
}

func (m *mainUI) flushLoop() {
	ticker := time.NewTicker(200 * time.Millisecond)
	defer ticker.Stop()
	for range ticker.C {
		m.mu.Lock()
		if m.closed {
			m.mu.Unlock()
			return
		}
		dirty := m.dirty
		m.dirty = false
		text := strings.Join(m.logLines, "\n")
		m.mu.Unlock()
		if !dirty || m.logEntry == nil {
			continue
		}
		fyne.Do(func() {
			if m.logEntry != nil {
				m.logEntry.SetText(text)
			}
		})
	}
}

func (m *mainUI) saveLog() {
	m.browseFile(fileDialogOptions{
		Title:    t("Сохранить журнал"),
		Save:     true,
		FileName: "saturn-build.log",
		Filters:  []fileFilter{{Label: t("Журнал сборки"), Patterns: []string{"*.log", "*.txt"}}},
	}, func(path string) {
		if err := os.WriteFile(path, []byte(m.logText()), 0o644); err != nil {
			m.showError(err)
		}
	})
}
