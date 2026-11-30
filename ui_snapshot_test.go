package main

import (
	"image"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/theme"
)

// Временный снимок интерфейса через программный рендер (без окна на экране).
func TestSnapshotUI(t *testing.T) {
	if os.Getenv("SATURN_SNAPSHOT") == "" {
		t.Skip("SATURN_SNAPSHOT=1 для снимка интерфейса")
	}
	a := test.NewApp()
	defer a.Quit()
	a.Settings().SetTheme(theme.DarkTheme())

	m := &mainUI{tc: detectToolchain()}
	content := m.buildUI()
	w := test.NewWindow(content)
	defer w.Close()
	m.win = w
	w.Resize(fyne.NewSize(1280, 860))

	// Пустое состояние: настроек приложения ещё нет.
	img := w.Canvas().Capture()
	writePNG(t, filepath.Join(".tmp", "ui_test.png"), img)

	// Состояние после загрузки архива.
	m.archiveZone.SetArchive("my-app.zip", `C:\projects\my-app.zip`)
	m.zipPath = `C:\projects\my-app.zip`
	m.detectLabel.SetText("HTML5-проект: index.html в корне архива.")
	m.meta = html5Meta("my-app")
	m.meta.root = `C:\projects\my-app`
	m.fillMeta(m.meta)
	m.appBox.Show()
	m.settingsScroll.Refresh()
	m.buildButton.Enable()
	m.cancelButton.Enable()
	m.progressBox.Show()
	m.progress.Start()
	m.appBox.Refresh()
	time.Sleep(300 * time.Millisecond)
	img = w.Canvas().Capture()
	writePNG(t, filepath.Join(".tmp", "ui_loaded.png"), img)
	m.progress.Stop()
	m.progressBox.Hide()

	// Окно настроек: переключатель языка и пересборка окна на английском.
	m.applyLanguage(languageEN)
	time.Sleep(150 * time.Millisecond)
	img = w.Canvas().Capture()
	writePNG(t, filepath.Join(".tmp", "ui_loaded_en.png"), img)
	test.Tap(m.settingsButton)
	img = w.Canvas().Capture()
	writePNG(t, filepath.Join(".tmp", "ui_settings_en.png"), img)
	if m.settingsDialog != nil {
		m.settingsDialog.Hide()
		m.settingsDialog = nil
	}
	m.applyLanguage(languageRU)

	// Окно «Настройки приложения».
	m.showAppSettings()
	img = w.Canvas().Capture()
	writePNG(t, filepath.Join(".tmp", "ui_app_settings.png"), img)

	// Окно настроек с требованиями Google Play и данными SDK.
	test.Tap(m.settingsButton)
	img = w.Canvas().Capture()
	writePNG(t, filepath.Join(".tmp", "ui_settings.png"), img)

	// Широкое окно «Сборка завершена» в отдельном окне, чтобы диалоги не
	// перекрывали друг друга.
	m2 := &mainUI{tc: detectToolchain()}
	w2 := test.NewWindow(m2.buildUI())
	defer w2.Close()
	m2.win = w2
	w2.Resize(fyne.NewSize(1280, 860))
	m2.showResult(`C:\Users\loban\Downloads\Saturn Builder\com-company-name-1.0.0-1000000-debug.apk`)
	img = w2.Canvas().Capture()
	writePNG(t, filepath.Join(".tmp", "ui_result.png"), img)

	// Окно первого запуска без зависимостей.
	m3 := &mainUI{tc: &toolchain{}}
	w3 := test.NewWindow(m3.buildUI())
	defer w3.Close()
	m3.win = w3
	w3.Resize(fyne.NewSize(1280, 860))
	m3.showWelcome()
	img = w3.Canvas().Capture()
	writePNG(t, filepath.Join(".tmp", "ui_welcome.png"), img)

	// Окно установки зависимостей: прогресс и журнал.
	if m3.welcomeDialog != nil {
		m3.welcomeDialog.Hide()
		m3.welcomeDialog = nil
	}
	install := newInstallDialog(m3, func() {})
	install.show()
	install.status.SetText("Скачивание Node.js… 42%")
	install.bar.SetValue(0.42)
	install.logView.SetText("=== Node.js ===\nСкачивание Node.js… 42%\nhttps://nodejs.org/dist/v20.18.0/node-v20.18.0-win-x64.zip")
	img = w3.Canvas().Capture()
	writePNG(t, filepath.Join(".tmp", "ui_install.png"), img)
	install.closed = true
	install.dlg.Hide()

	t.Logf("снимки в .tmp")
}

func writePNG(t *testing.T, path string, img image.Image) {
	t.Helper()
	file, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	if err := png.Encode(file, img); err != nil {
		t.Fatal(err)
	}
}
