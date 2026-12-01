package main

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	deps "github.com/EwenLoy/saturn-builder-go/dependencies"
	rt "github.com/EwenLoy/saturn-builder-go/runtime"
)

// showWelcomeOnce показывает окно настройки только один раз за запуск.
func (m *mainUI) showWelcomeOnce() {
	if m.welcomeShown {
		return
	}
	m.welcomeShown = true
	m.showWelcome()
}

// showWelcome — окно первого запуска: поставить зависимости или указать
// готовую папку.
func (m *mainUI) showWelcome() {
	m.mu.Lock()
	closed := m.closed
	m.mu.Unlock()
	if closed || m.win == nil || m.installing || m.welcomeDialog != nil {
		return
	}
	missing := m.tc.MissingItems()
	if len(missing) == 0 {
		m.updateToolchainLabel()
		return
	}

	m.logf("%s", tf("Не хватает инструментов: %s", strings.Join(missing, ", ")))

	logo := canvas.NewImageFromResource(appIcon)
	logo.FillMode = canvas.ImageFillContain
	logoBox := container.NewGridWrap(fyne.NewSize(56, 56), logo)
	header := container.NewHBox(logoBox,
		widget.NewLabelWithStyle(t("Подготовка к сборке"), fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
	)

	intro := paragraph(t("Для сборки APK нужны Node.js 20+, JDK 17+ и Android SDK с Build-Tools. Cordova CLI программа поставит сама при первой сборке."))
	hintText := paragraph(t("«Установить автоматически» скачает недостающее (нужен интернет, около 600 МБ). Если всё уже скачано — выберите папку с зависимостями."))

	list := container.NewVBox(widget.NewLabelWithStyle(t("Не найдено:"), fyne.TextAlignLeading, fyne.TextStyle{Bold: true}))
	for _, item := range missing {
		list.Add(statusRow(false, item))
	}

	body := container.NewVScroll(container.NewVBox(
		header,
		widget.NewSeparator(),
		intro,
		list,
		hintText,
	))
	body.SetMinSize(fyne.NewSize(620, 360))

	var d *dialog.CustomDialog
	closeWelcome := func() {
		if d != nil {
			d.Hide()
		}
		if m.welcomeDialog == d {
			m.welcomeDialog = nil
		}
	}

	install := widget.NewButtonWithIcon(t("Установить автоматически"), theme.DownloadIcon(), func() {
		closeWelcome()
		m.startInstall()
	})
	install.Importance = widget.HighImportance
	choose := widget.NewButtonWithIcon(t("Выбрать папку…"), theme.FolderIcon(), func() {
		m.chooseDepsFolder(func(ok bool) {
			if ok {
				closeWelcome()
			}
		})
	})
	choose.Importance = widget.LowImportance
	later := widget.NewButton(t("Позже"), closeWelcome)
	later.Importance = widget.LowImportance

	footer := container.NewVBox(widget.NewSeparator(),
		container.NewHBox(later, layout.NewSpacer(), choose, install))
	content := container.NewBorder(nil, footer, nil, nil, body)

	d = dialog.NewCustomWithoutButtons(t("Первая настройка"), content, m.win)
	m.welcomeDialog = d
	d.Resize(fyne.NewSize(700, 520))
	d.Show()
}

// chooseDepsFolder открывает выбор каталога с уже скачанными инструментами.
func (m *mainUI) chooseDepsFolder(onDone func(bool)) {
	m.browseDirectory(t("Выберите папку с зависимостями"), func(dir string) {
		ok := m.applyDepsFolder(dir)
		if onDone != nil {
			onDone(ok)
		}
	})
}

// applyDepsFolder проверяет каталог и запоминает его, если инструменты нашлись.
func (m *mainUI) applyDepsFolder(dir string) bool {
	dir = strings.TrimSpace(dir)
	if !rt.DirExists(dir) {
		m.showError(fmt.Errorf("%s", tf("папка не найдена: %s", dir)))
		return false
	}
	previous := deps.CurrentDepsOverride()
	deps.SetDepsRoot(dir)
	tc := deps.Detect()
	missing := tc.MissingItems()
	if len(missing) > 0 {
		deps.SetDepsRoot(previous)
		m.tc = deps.Detect()
		m.updateToolchainLabel()
		m.showError(fmt.Errorf("%s", tf("в папке %s не найдены: %s\n\nПодойдёт папка с каталогами toolchains/node, toolchains/jdk, toolchains/gradle и android-sdk — или node, jdk, gradle в стиле прежней версии.", dir, strings.Join(missing, ", "))))
		return false
	}
	m.tc = tc
	if m.app != nil {
		m.app.Preferences().SetString(depsPrefKey, dir)
	}
	m.updateToolchainLabel()
	m.logf("%s", tf("Папка зависимостей: %s", dir))
	m.logf("%s", t("Инструменты найдены: Node.js, JDK, Android SDK"))
	return true
}

// ---------------------------------------------------------------- установка

func (m *mainUI) startInstall() {
	if m.installing || m.win == nil {
		return
	}
	m.installing = true
	ctx, cancel := context.WithTimeout(context.Background(), installTimeout)
	d := newInstallDialog(m, cancel)
	d.show()
	installer := deps.NewInstaller(deps.DepsRoot(), d.appendLog, d.setProgress)
	go func() {
		err := installer.Run(ctx)
		fyne.Do(func() { d.finish(err) })
	}()
}

type installDialog struct {
	ui  *mainUI
	dlg *dialog.CustomDialog

	status  *widget.Label
	bar     *widget.ProgressBar
	logView *widget.Entry
	close   *widget.Button

	cancelFn context.CancelFunc

	mu       sync.Mutex
	lines    []string
	dirty    bool
	closed   bool
	finished bool
}

func newInstallDialog(ui *mainUI, cancel context.CancelFunc) *installDialog {
	return &installDialog{ui: ui, cancelFn: cancel}
}

func (d *installDialog) show() {
	d.status = widget.NewLabel(t("Подготовка…"))
	d.status.Wrapping = fyne.TextWrapWord
	d.bar = widget.NewProgressBar()
	d.logView = widget.NewMultiLineEntry()
	d.logView.TextStyle = fyne.TextStyle{Monospace: true}
	d.logView.Wrapping = fyne.TextWrapOff
	d.logView.SetMinRowsVisible(12)

	d.close = widget.NewButton(t("Отмена"), d.closeTapped)
	d.close.Importance = widget.LowImportance

	top := container.NewVBox(
		container.NewPadded(d.status),
		container.NewPadded(d.bar),
		widget.NewSeparator(),
	)
	bottom := container.NewVBox(
		widget.NewSeparator(),
		container.NewHBox(layout.NewSpacer(), d.close),
	)
	content := container.NewBorder(top, bottom, nil, nil, container.NewPadded(d.logView))

	d.dlg = dialog.NewCustomWithoutButtons(t("Установка зависимостей"), content, d.ui.win)
	d.dlg.Resize(fyne.NewSize(760, 560))
	d.dlg.Show()
	go d.flushLoop()
}

func (d *installDialog) closeTapped() {
	d.mu.Lock()
	finished := d.finished
	if !finished {
		d.close.Disable()
	}
	d.mu.Unlock()
	if finished {
		d.mu.Lock()
		d.closed = true
		d.mu.Unlock()
		d.dlg.Hide()
		d.ui.installing = false
		return
	}
	if d.cancelFn != nil {
		d.cancelFn()
	}
	d.status.SetText(t("Остановка установки…"))
}

func (d *installDialog) appendLog(line string) {
	line = strings.TrimRight(line, "\r")
	if strings.TrimSpace(line) == "" {
		return
	}
	d.mu.Lock()
	if d.closed {
		d.mu.Unlock()
		return
	}
	d.lines = append(d.lines, line)
	if len(d.lines) > 600 {
		d.lines = append(d.lines[:0], d.lines[len(d.lines)-600:]...)
	}
	d.dirty = true
	d.mu.Unlock()
}

func (d *installDialog) setProgress(percent float64, text string) {
	fyne.Do(func() {
		d.mu.Lock()
		closed := d.closed
		d.mu.Unlock()
		if closed {
			return
		}
		d.bar.SetValue(percent / 100)
		d.status.SetText(text)
	})
}

func (d *installDialog) flushLoop() {
	ticker := time.NewTicker(150 * time.Millisecond)
	defer ticker.Stop()
	for range ticker.C {
		d.mu.Lock()
		if d.closed {
			d.mu.Unlock()
			return
		}
		dirty := d.dirty
		d.dirty = false
		text := strings.Join(d.lines, "\n")
		d.mu.Unlock()
		if !dirty {
			continue
		}
		fyne.Do(func() {
			d.mu.Lock()
			closed := d.closed
			d.mu.Unlock()
			if !closed {
				d.logView.SetText(text)
			}
		})
	}
}

func (d *installDialog) finish(err error) {
	d.mu.Lock()
	if d.closed {
		d.mu.Unlock()
		return
	}
	d.finished = true
	d.mu.Unlock()
	if d.cancelFn != nil {
		d.cancelFn()
	}

	ui := d.ui
	ui.tc = deps.Detect()
	ui.updateToolchainLabel()

	switch {
	case err == nil:
		missing := ui.tc.MissingItems()
		if len(missing) == 0 {
			d.bar.SetValue(1)
			d.status.SetText(t("Готово: все инструменты на месте"))
			ui.logf("%s", tf("Зависимости установлены: %s", deps.DepsRoot()))
		} else {
			d.status.SetText(tf("Установка завершена, но не хватает: %s", strings.Join(missing, ", ")))
			ui.logf("%s", tf("После установки не хватает: %s", strings.Join(missing, ", ")))
		}
	case errors.Is(err, context.Canceled), errors.Is(err, context.DeadlineExceeded):
		d.status.SetText(t("Установка прервана"))
		ui.logf("%s", t("Установка зависимостей прервана"))
	default:
		d.status.SetText(tf("Ошибка: %s", err.Error()))
		ui.logf("%s", tf("ОШИБКА установки зависимостей: %s", err))
	}

	d.close.SetText(t("Закрыть"))
	d.close.Importance = widget.HighImportance
	d.close.Enable()
}
