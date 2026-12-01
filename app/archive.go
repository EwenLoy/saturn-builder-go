package main

import (
	"errors"
	"os"
	"path/filepath"
	"strings"

	"fyne.io/fyne/v2"

	rt "github.com/EwenLoy/saturn-builder-go/runtime"
)

// archiveArgument позволяет открыть ZIP сразу: "Saturn Builder.exe" C:\app.zip
func archiveArgument() string {
	if len(os.Args) < 2 {
		return ""
	}
	path := strings.Trim(os.Args[1], `"`)
	if !strings.EqualFold(filepath.Ext(path), ".zip") || !rt.FileExists(path) {
		return ""
	}
	return path
}

func (m *mainUI) chooseZIP() {
	m.browseFile(fileDialogOptions{
		Title:   t("Выберите ZIP-архив проекта"),
		Filters: []fileFilter{{Label: t("ZIP-архивы"), Patterns: []string{"*.zip"}}},
	}, m.loadArchive)
}

// handleDrop принимает файлы, перетащенные в окно программы (резервный путь
// Fyne; на Windows работает системный приёмник из drop_windows.go).
func (m *mainUI) handleDrop(_ fyne.Position, uris []fyne.URI) {
	paths := make([]string, 0, len(uris))
	for _, uri := range uris {
		if path := toPath(uri); path != "" {
			paths = append(paths, path)
		}
	}
	m.acceptDroppedPaths(paths)
}

// acceptDroppedPaths загружает первый подходящий ZIP из перетащенных файлов.
func (m *mainUI) acceptDroppedPaths(paths []string) {
	for _, path := range paths {
		if !strings.EqualFold(filepath.Ext(path), ".zip") || !rt.FileExists(path) {
			continue
		}
		m.loadArchive(path)
		return
	}
	if len(paths) > 0 {
		m.showError(errors.New(t("перетащите ZIP-архив проекта: нужен файл с расширением .zip")))
	}
}

// setDropActive подсвечивает область перетаскивания, пока файл над окном.
func (m *mainUI) setDropActive(active bool) {
	if m.archiveZone == nil {
		return
	}
	m.archiveZone.SetDragging(active)
}

func (m *mainUI) loadArchive(path string) {
	ctx, ok := m.begin()
	if !ok {
		return
	}
	m.setBusy(true)
	m.clearLog()
	m.logLocalized("Архив: %s", path)

	go func() {
		_, meta, err := rt.PrepareProject(ctx, path)
		fyne.Do(func() {
			if err != nil {
				m.end()
				m.setBusy(false)
				m.logLocalized("ОШИБКА: %s", err)
				m.showError(err)
				m.mu.Lock()
				loaded := m.zipPath != ""
				m.mu.Unlock()
				if !loaded {
					m.archiveZone.ClearArchive()
				}
				return
			}
			m.mu.Lock()
			m.zipPath = path
			m.meta = meta
			m.mu.Unlock()
			m.archiveZone.SetArchive(filepath.Base(path), path)
			m.fillMeta(meta)
			m.logLoadedArchive(path, meta)
			m.appBox.Show()
			m.settingsScroll.Refresh()
			m.end()
			m.setBusy(false)
			m.updateToolchainLabel()
			m.warnAndroidTarget(meta)
		})
	}()
}

// logLoadedArchive пишет в журнал итог загрузки архива и данные приложения.
func (m *mainUI) logLoadedArchive(path string, meta rt.Meta) {
	m.logLocalized("Файл загружен: %s", filepath.Base(path))
	if meta.Cordova {
		m.logLocalized("Проект: Cordova · config.xml")
	} else {
		m.logLocalized("Проект: HTML5 · index.html")
	}
	m.logLocalized("Приложение: %s · %s · версия %s (%d)", meta.Name, meta.ID, meta.Version, meta.Code)
	if !meta.Cordova {
		m.logf("Android: min %d, target %d", rt.MetaMinSDK(meta.MinSDK), rt.MetaTargetSDK(meta.TargetSDK))
	}
}

func (m *mainUI) fillMeta(meta rt.Meta) {
	if meta.Cordova {
		m.detectLabel.SetText(t("Cordova-проект: config.xml из архива. Данные берутся из него."))
		m.settingsAppButton.Disable()
	} else {
		m.detectLabel.SetText(t("HTML5-проект: index.html в корне архива."))
		m.settingsAppButton.Enable()
	}
	m.updateSummary(meta)
}

// updateSummary показывает краткие данные приложения в левой панели.
func (m *mainUI) updateSummary(meta rt.Meta) {
	if m.summary == nil {
		return
	}
	if meta.Cordova {
		m.summary.SetText(tf("%s\n%s · версия %s (%d)",
			meta.Name, meta.ID, meta.Version, meta.Code))
		return
	}
	m.summary.SetText(tf("%s\n%s · %s (%d)\nAndroid %d…%d",
		meta.Name, meta.ID, meta.Version, meta.Code,
		rt.MetaMinSDK(meta.MinSDK), rt.MetaTargetSDK(meta.TargetSDK)))
}

func (m *mainUI) chooseKeystore() {
	m.browseFile(fileDialogOptions{
		Title:   t("Выберите файл подписи"),
		Filters: []fileFilter{{Label: "Keystore", Patterns: []string{"*.keystore", "*.jks"}}},
	}, func(path string) {
		m.ksEntry.SetText(path)
	})
}

func toPath(uri fyne.URI) string {
	if uri == nil || uri.Scheme() != "file" {
		return ""
	}
	path := uri.Path()
	if len(path) > 2 && path[0] == '/' && path[2] == ':' {
		path = path[1:]
	}
	return filepath.FromSlash(path)
}
