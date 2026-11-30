package main

import (
	"image"
	"image/png"
	"os"
	"path/filepath"
	"testing"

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

	// Анимация загрузки поверх журнала.
	if m.spinner != nil && m.spinnerLayer != nil {
		m.spinnerLayer.Show()
		m.spinnerLayer.Refresh()
		img = w.Canvas().Capture()
		writePNG(t, filepath.Join(".tmp", "ui_spinner.png"), img)
		m.spinnerLayer.Hide()
	}

	// Состояние после загрузки архива.
	m.archiveZone.SetArchive("my-app.zip", `C:\projects\my-app.zip`)
	m.detectLabel.SetText("HTML5-проект: index.html в корне архива.")
	m.meta = html5Meta("my-app")
	m.meta.root = `C:\projects\my-app`
	m.fillMeta(m.meta)
	m.appBox.Show()
	m.settingsScroll.Refresh()
	m.buildButton.Enable()
	img = w.Canvas().Capture()
	writePNG(t, filepath.Join(".tmp", "ui_loaded.png"), img)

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
