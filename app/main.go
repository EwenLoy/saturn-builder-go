// Saturn Builder — сборка APK из ZIP-архива HTML5 или Cordova проекта.
//
// При запуске программа ничего не скачивает сама: если инструментов не
// хватает, она предлагает скачать их (Node.js, JDK, Android SDK, Gradle,
// Cordova CLI) или указать папку с уже готовыми.
package main

import (
	"context"
	"errors"
	"image/color"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"fyne.io/fyne/v2"
	fyneapp "fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	deps "github.com/EwenLoy/saturn-builder-go/dependencies"
	"github.com/EwenLoy/saturn-builder-go/gui"
	rt "github.com/EwenLoy/saturn-builder-go/runtime"
)

const (
	appTitle         = "Saturn Builder"
	logLimit         = 4000
	donateQRSize     = float32(180)
	headerIconSize   = float32(64)
	headerIconRadius = 56 // радиус в пикселях исходного логотипа 256×256
	depsPrefKey      = "dependenciesDir"
	installTimeout   = 2 * time.Hour
)

// Цвета индикатора состояния инструментов.
var (
	toolchainReadyColor   = color.NRGBA{R: 0x2E, G: 0xCC, B: 0x71, A: 0xFF}
	toolchainMissingColor = color.NRGBA{R: 0xE5, G: 0x48, B: 0x4D, A: 0xFF}
)

func main() {
	a := fyneapp.New()
	a.Settings().SetTheme(theme.DarkTheme())
	loadDepsPreference(a)

	loadLanguagePreference(a)

	m := &mainUI{app: a, tc: deps.Detect()}
	m.win = a.NewWindow(appTitle)
	m.win.SetIcon(appIcon)
	m.win.Resize(fyne.NewSize(1280, 800))
	m.win.SetContent(m.buildUI())
	m.win.SetCloseIntercept(m.onClose)
	m.win.SetOnDropped(m.handleDrop)
	enableNativeDrop(m)
	go m.flushLoop()
	archive := archiveArgument()
	if archive != "" {
		go func() {
			time.Sleep(300 * time.Millisecond)
			fyne.Do(func() { m.loadArchive(archive) })
		}()
	}
	if archive == "" && len(m.tc.MissingItems()) > 0 {
		go func() {
			time.Sleep(600 * time.Millisecond)
			fyne.Do(m.showWelcomeOnce)
		}()
	}

	m.win.ShowAndRun()
}

// loadDepsPreference возвращает каталог зависимостей, выбранный пользователем
// в прошлый раз. Несуществующий каталог сбрасывается.
func loadDepsPreference(a fyne.App) {
	dir := strings.TrimSpace(a.Preferences().String(depsPrefKey))
	if dir == "" {
		return
	}
	if !rt.DirExists(dir) {
		a.Preferences().SetString(depsPrefKey, "")
		return
	}
	deps.SetDepsRoot(dir)
}

// ---------------------------------------------------------------- интерфейс

type mainUI struct {
	app fyne.App
	win fyne.Window
	tc  *deps.Toolchain

	zipPath string
	meta    rt.Meta

	archiveZone       *gui.DropZone
	detectLabel       *widget.Label
	summary           *widget.Label
	settingsAppButton *widget.Button
	buildTypeSelect   *widget.Select
	ksEntry           *widget.Entry
	aliasEntry        *widget.Entry
	storePass         *widget.Entry
	keyPass           *widget.Entry
	signing           *fyne.Container
	tcLabel           *widget.Label
	tcDot             *canvas.Circle
	buildButton       *widget.Button
	cancelButton      *widget.Button
	progress          *widget.ProgressBarInfinite
	progressBox       *fyne.Container
	logEntry          *widget.Entry
	appBox            *fyne.Container
	settingsButton    *widget.Button
	setupButton       *widget.Button
	settingsScroll    *container.Scroll

	welcomeDialog *dialog.CustomDialog
	welcomeShown  bool
	installing    bool

	settingsDialog *dialog.CustomDialog

	mu       sync.Mutex
	logLines []string
	dirty    bool
	busy     bool
	cancel   context.CancelFunc
	closed   bool
}

func (m *mainUI) buildUI() fyne.CanvasObject {
	// Верхняя строка.
	mark := canvas.NewImageFromResource(appIconRounded)
	mark.FillMode = canvas.ImageFillContain
	mark.ScaleMode = canvas.ImageScaleSmooth
	title := canvas.NewText("Saturn Builder", theme.Color(theme.ColorNameForeground))
	title.TextStyle = fyne.TextStyle{Bold: true}
	title.TextSize = 18
	subtitle := canvas.NewText(t("APK из ZIP-архива HTML5 / Cordova"), theme.Color(theme.ColorNameDisabled))
	subtitle.TextSize = 13
	textBlock := container.New(gui.TightVBox{Gap: 1}, title, subtitle)
	brand := container.New(gui.CenteredRow{Gap: 12},
		container.NewGridWrap(fyne.NewSize(headerIconSize, headerIconSize), mark),
		textBlock,
	)

	m.tcLabel = widget.NewLabel("")
	m.tcLabel.Importance = widget.LowImportance
	m.tcDot = canvas.NewCircle(toolchainMissingColor)
	m.setupButton = widget.NewButtonWithIcon(t("Настроить"), theme.DownloadIcon(), m.showWelcome)
	m.setupButton.Importance = widget.LowImportance
	refreshButton := widget.NewButtonWithIcon(t("Проверить"), theme.ViewRefreshIcon(), m.refreshToolchain)
	refreshButton.Importance = widget.LowImportance
	openOut := widget.NewButtonWithIcon(t("Папка APK"), theme.FolderIcon(), func() { _ = rt.OpenPath(rt.OutputDir()) })
	openOut.Importance = widget.LowImportance
	settingsButton := widget.NewButtonWithIcon("", theme.SettingsIcon(), m.showSettings)
	settingsButton.Importance = widget.LowImportance
	m.settingsButton = settingsButton
	// dot и label — отдельные объекты в одном centeredRow с кнопками,
	// чтобы всё выравнивалось по общей высоте строки.
	headerActions := container.New(gui.CenteredRow{Gap: theme.Padding()},
		container.NewGridWrap(fyne.NewSize(9, 9), m.tcDot),
		m.tcLabel,
		m.setupButton, refreshButton, openOut, settingsButton)
	header := container.NewBorder(nil, nil, brand, headerActions)
	m.updateToolchainLabel()

	// Выбор архива — область перетаскивания с пунктирной рамкой.
	m.archiveZone = gui.NewDropZone(m.chooseZIP)
	m.detectLabel = widget.NewLabel("")
	m.detectLabel.Importance = widget.LowImportance
	m.detectLabel.Wrapping = fyne.TextWrapWord

	// Данные приложения: краткая сводка и кнопка настроек.
	m.summary = widget.NewLabel("")
	m.summary.Wrapping = fyne.TextWrapWord
	m.settingsAppButton = widget.NewButtonWithIcon(t("Настройки приложения"), theme.DocumentCreateIcon(), m.showAppSettings)
	m.settingsAppButton.Importance = widget.LowImportance
	summaryBlock := container.NewBorder(nil, nil, nil, m.settingsAppButton, m.summary)

	// Подпись сборки.
	m.ksEntry = widget.NewEntry()
	m.ksEntry.SetPlaceHolder("release.keystore")
	m.aliasEntry = widget.NewEntry()
	m.aliasEntry.SetPlaceHolder("release")
	m.storePass = widget.NewPasswordEntry()
	m.keyPass = widget.NewPasswordEntry()
	chooseKS := widget.NewButton(t("Файл…"), m.chooseKeystore)
	chooseKS.Importance = widget.LowImportance
	ksRow := container.NewBorder(nil, nil, nil, chooseKS, m.ksEntry)
	signingForm := container.New(layout.NewGridLayoutWithColumns(2),
		field("Keystore", ksRow),
		field("Alias", m.aliasEntry),
		field(t("Пароль хранилища"), m.storePass),
		field(t("Пароль ключа"), m.keyPass),
	)
	m.signing = container.NewVBox(
		widget.NewSeparator(),
		widget.NewLabelWithStyle(t("Подпись сборки"), fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		signingForm,
	)
	m.signing.Hide()

	// Тип сборки — список, как в Python-версии.
	m.buildTypeSelect = widget.NewSelect(buildTypeTitles(), func(string) { m.updateBuildType() })
	m.buildTypeSelect.SetSelected(t(rt.BuildTypes[0].Title))
	m.cancelButton = widget.NewButtonWithIcon(t("Отмена"), theme.MediaStopIcon(), m.cancelOperation)
	m.cancelButton.Importance = widget.LowImportance
	m.cancelButton.Disable()
	m.buildButton = widget.NewButtonWithIcon(t("Собрать"), theme.MediaPlayIcon(), m.startBuild)
	m.buildButton.Importance = widget.HighImportance
	m.buildButton.Disable()
	buildPicker := container.NewGridWrap(fyne.NewSize(320, 40), m.buildTypeSelect)
	// «Собрать» и «Отмена» — один компактный блок кнопок справа от списка.
	buttonSize := fyne.NewSize(124, 40)
	buttonRow := container.NewHBox(
		buildPicker,
		gui.HSpace(12),
		container.NewGridWrap(buttonSize, m.cancelButton),
		container.NewGridWrap(buttonSize, m.buildButton),
		layout.NewSpacer(),
	)
	actions := container.NewVBox(
		field(t("Тип сборки"), buttonRow),
	)

	m.progress = widget.NewProgressBarInfinite()
	m.progressBox = container.New(gui.FixedBand{Height: 6}, m.progress)
	m.progressBox.Hide()

	// Данные приложения появляются только после загрузки архива.
	m.appBox = container.NewVBox(
		widget.NewSeparator(),
		widget.NewLabelWithStyle(t("Приложение"), fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		summaryBlock,
		m.signing,
		widget.NewSeparator(),
		actions,
		m.progressBox,
	)
	m.appBox.Hide()

	settings := container.NewPadded(container.NewVBox(
		m.archiveZone,
		m.detectLabel,
		m.appBox,
	))

	// Журнал.
	m.logEntry = widget.NewMultiLineEntry()
	m.logEntry.TextStyle = fyne.TextStyle{Monospace: true}
	m.logEntry.Wrapping = fyne.TextWrapOff
	m.logEntry.SetMinRowsVisible(12)
	copyLog := widget.NewButtonWithIcon(t("Копировать"), theme.ContentCopyIcon(), func() {
		m.win.Clipboard().SetContent(m.logText())
	})
	copyLog.Importance = widget.LowImportance
	saveLog := widget.NewButtonWithIcon(t("Сохранить"), theme.DownloadIcon(), m.saveLog)
	saveLog.Importance = widget.LowImportance
	clearLog := widget.NewButtonWithIcon(t("Очистить"), theme.ContentClearIcon(), m.clearLog)
	clearLog.Importance = widget.LowImportance
	logTitle := widget.NewLabelWithStyle(t("Журнал"), fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	logHead := container.NewBorder(nil, nil, logTitle, container.NewHBox(copyLog, saveLog, clearLog))
	logPane := container.NewPadded(container.NewBorder(container.NewVBox(logHead, widget.NewSeparator()), nil, nil, nil, m.logEntry))

	m.settingsScroll = container.NewVScroll(settings)
	split := container.NewHSplit(m.settingsScroll, logPane)
	split.SetOffset(0.5)
	bottomGap := container.NewGridWrap(fyne.NewSize(1, 12), canvas.NewRectangle(theme.Color(theme.ColorNameBackground)))
	return container.NewBorder(container.NewVBox(container.NewPadded(header), widget.NewSeparator()), bottomGap, nil, nil, split)
}

func field(label string, obj fyne.CanvasObject) fyne.CanvasObject {
	caption := widget.NewLabel(label)
	return container.NewVBox(caption, obj)
}

// applyLanguage сохраняет выбранный язык и перерисовывает окно на нём.
func (m *mainUI) applyLanguage(lang string) {
	if lang == currentLanguage() {
		return
	}
	setCurrentLanguage(lang)
	if m.app != nil {
		saveLanguagePreference(m.app, lang)
	}
	m.rebuildUI()
}

// switchLanguage переключает язык из окна настроек: пересобирает главное окно
// и заново открывает настройки, чтобы их текст тоже обновился.
func (m *mainUI) switchLanguage(lang string) {
	m.applyLanguage(lang)
	if m.settingsDialog != nil {
		m.settingsDialog.Hide()
		m.settingsDialog = nil
	}
	if !m.isBusy() {
		m.showSettings()
	}
}

// rebuildUI пересобирает окно под текущий язык, сохраняя загруженный архив,
// журнал, выбранный тип сборки и поля подписи.
func (m *mainUI) rebuildUI() {
	if m.win == nil {
		return
	}
	m.mu.Lock()
	zipPath := m.zipPath
	meta := m.meta
	busy := m.busy
	m.mu.Unlock()

	var ks, alias, storePass, keyPass string
	if m.ksEntry != nil {
		ks = m.ksEntry.Text
	}
	if m.aliasEntry != nil {
		alias = m.aliasEntry.Text
	}
	if m.storePass != nil {
		storePass = m.storePass.Text
	}
	if m.keyPass != nil {
		keyPass = m.keyPass.Text
	}
	selected := m.selectedBuildType()
	logText := m.logText()

	m.win.SetContent(m.buildUI())

	if ks != "" {
		m.ksEntry.SetText(ks)
	}
	if alias != "" {
		m.aliasEntry.SetText(alias)
	}
	if storePass != "" {
		m.storePass.SetText(storePass)
	}
	if keyPass != "" {
		m.keyPass.SetText(keyPass)
	}
	m.buildTypeSelect.SetSelected(t(selected.Title))
	m.updateBuildType()

	if zipPath != "" {
		m.archiveZone.SetArchive(filepath.Base(zipPath), zipPath)
		m.fillMeta(meta)
		m.appBox.Show()
	}
	if logText != "" {
		m.logEntry.SetText(logText)
	}
	if busy {
		m.setBusy(true)
	} else if zipPath != "" {
		m.buildButton.Enable()
	}
	if m.tc != nil {
		m.updateToolchainLabel()
	}
	m.settingsScroll.Refresh()
}

func (m *mainUI) updateToolchainLabel() {
	if m.tc == nil {
		return
	}
	missing := m.tc.MissingItems()
	if m.tcLabel != nil {
		if len(missing) == 0 {
			m.tcLabel.SetText(t("Инструменты готовы"))
		} else {
			m.tcLabel.SetText(tf("Не хватает: %s", strings.Join(missing, ", ")))
		}
	}
	if m.tcDot != nil {
		if len(missing) == 0 {
			m.tcDot.FillColor = toolchainReadyColor
		} else {
			m.tcDot.FillColor = toolchainMissingColor
		}
		m.tcDot.Refresh()
	}
	if m.setupButton != nil {
		if len(missing) > 0 {
			m.setupButton.Show()
		} else {
			m.setupButton.Hide()
		}
	}
}

// refreshToolchain заново ищет инструменты и обновляет индикатор в шапке.
func (m *mainUI) refreshToolchain() {
	m.tc = deps.Detect()
	m.updateToolchainLabel()
}

func (m *mainUI) updateBuildType() {
	if m.buildTypeSelect == nil || m.signing == nil {
		return
	}
	if m.selectedBuildType().Signed {
		m.signing.Show()
	} else {
		m.signing.Hide()
	}
}

func (m *mainUI) selectedBuildType() rt.BuildType {
	if m.buildTypeSelect != nil {
		for _, bt := range rt.BuildTypes {
			if t(bt.Title) == m.buildTypeSelect.Selected {
				return bt
			}
		}
	}
	return rt.BuildTypes[0]
}

// buildTypeTitles — пункты списка типов сборки на текущем языке.
func buildTypeTitles() []string {
	titles := make([]string, len(rt.BuildTypes))
	for i, bt := range rt.BuildTypes {
		titles[i] = t(bt.Title)
	}
	return titles
}

// ---------------------------------------------------------------- операции

func (m *mainUI) isBusy() bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.busy
}

func (m *mainUI) begin() (context.Context, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.busy || m.closed {
		return nil, false
	}
	ctx, cancel := context.WithCancel(context.Background())
	m.busy = true
	m.cancel = cancel
	return ctx, true
}

func (m *mainUI) end() {
	m.mu.Lock()
	m.busy = false
	m.cancel = nil
	m.mu.Unlock()
}

func (m *mainUI) setBusy(busy bool) {
	if busy {
		m.progress.Start()
		m.progressBox.Show()
		m.appBox.Refresh()
		m.buildButton.Disable()
		m.cancelButton.Enable()
		m.buildTypeSelect.Disable()
	} else {
		m.progress.Stop()
		m.progressBox.Hide()
		m.appBox.Refresh()
		m.cancelButton.Disable()
		m.buildTypeSelect.Enable()
		m.mu.Lock()
		ready := m.zipPath != ""
		m.mu.Unlock()
		if ready {
			m.buildButton.Enable()
		} else {
			m.buildButton.Disable()
		}
	}
}

// ---------------------------------------------------------------- выбор архива

func (m *mainUI) request() (rt.BuildRequest, error) {
	m.mu.Lock()
	zipPath, meta := m.zipPath, m.meta
	m.mu.Unlock()
	if zipPath == "" || meta.Root == "" {
		return rt.BuildRequest{}, errors.New(t("сначала выберите ZIP-архив"))
	}
	bt := m.selectedBuildType()
	req := rt.BuildRequest{Type: bt, ProjectRoot: meta.Root, Meta: meta}
	if !meta.Cordova {
		if req.Meta.Name == "" {
			return req, errors.New(t("укажите название приложения"))
		}
		if !rt.IDPattern.MatchString(req.Meta.ID) {
			return req, errors.New(t("ID приложения должен выглядеть как com.example.app"))
		}
		if !rt.VersionPattern.MatchString(req.Meta.Version) {
			return req, errors.New(t("версия должна выглядеть как 1.0.0"))
		}
		if req.Meta.Code <= 0 {
			return req, errors.New(t("код версии должен быть положительным числом"))
		}
	}
	if bt.Signed {
		req.KeystorePath = strings.TrimSpace(m.ksEntry.Text)
		req.Alias = strings.TrimSpace(m.aliasEntry.Text)
		req.StorePass = m.storePass.Text
		req.KeyPass = m.keyPass.Text
		if !rt.FileExists(req.KeystorePath) {
			return req, errors.New(t("выберите существующий файл .keystore или .jks для подписи"))
		}
		if req.Alias == "" || req.StorePass == "" {
			return req, errors.New(t("заполните alias и пароль хранилища"))
		}
		if req.KeyPass == "" {
			req.KeyPass = req.StorePass
		}
	}
	return req, nil
}

func (m *mainUI) startBuild() {
	req, err := m.request()
	if err != nil {
		m.showError(err)
		return
	}
	ctx, ok := m.begin()
	if !ok {
		return
	}
	m.setBusy(true)
	m.logLocalized("--- сборка: %s", t(req.Type.Title))

	go func() {
		path, buildErr := m.runBuild(ctx, req)
		fyne.Do(func() {
			m.end()
			m.setBusy(false)
			if buildErr != nil {
				if errors.Is(buildErr, context.Canceled) {
					m.logLocalized("Сборка отменена пользователем")
					return
				}
				var missing *rt.MissingAndroidComponentsError
				if errors.As(buildErr, &missing) {
					m.promptAndroidComponents(missing)
					return
				}
				m.logLocalized("ОШИБКА: %s", buildErr)
				m.showError(buildErr)
				return
			}
			m.logLocalized("Готово: %s", path)
			m.showResult(path)
		})
	}()
}

func (m *mainUI) runBuild(ctx context.Context, req rt.BuildRequest) (string, error) {
	stage := func(text string) { m.logf("%s", text) }
	return rt.Build(ctx, req, deps.Detect(), m.logLine, stage)
}

func (m *mainUI) cancelOperation() {
	m.mu.Lock()
	cancel := m.cancel
	m.mu.Unlock()
	if cancel != nil {
		cancel()
	}
}

func (m *mainUI) onClose() {
	m.mu.Lock()
	busy := m.busy
	cancel := m.cancel
	m.mu.Unlock()
	if !busy {
		m.shutdown()
		return
	}
	dialog.ShowConfirm(t("Идёт работа"), t("Сборка или распаковка ещё выполняется. Прервать и закрыть программу?"),
		func(ok bool) {
			if !ok {
				return
			}
			if cancel != nil {
				cancel()
			}
			m.shutdown()
		}, m.win)
}

func (m *mainUI) shutdown() {
	m.mu.Lock()
	if !m.closed {
		m.closed = true
		if m.cancel != nil {
			m.cancel()
		}
	}
	m.mu.Unlock()
	m.win.Close()
}

func (m *mainUI) showError(err error) {
	if err == nil {
		return
	}
	label := widget.NewLabel(err.Error())
	label.Wrapping = fyne.TextWrapWord
	d := dialog.NewCustom(t("Ошибка"), t("Понятно"), container.NewVScroll(label), m.win)
	d.Resize(fyne.NewSize(620, 240))
	d.Show()
}

func (m *mainUI) showResult(path string) {
	label := widget.NewLabel(path)
	label.TextStyle = fyne.TextStyle{Monospace: true}
	label.Wrapping = fyne.TextWrapWord
	open := widget.NewButtonWithIcon(t("Открыть папку"), theme.FolderIcon(), func() { _ = rt.RevealFile(path) })
	open.Importance = widget.HighImportance
	copyPath := widget.NewButtonWithIcon(t("Копировать путь"), theme.ContentCopyIcon(), func() {
		m.win.Clipboard().SetContent(path)
	})
	copyPath.Importance = widget.LowImportance

	successTitle := widget.NewLabelWithStyle(t("Сборка успешна"), fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	successIcon := widget.NewIcon(theme.NewSuccessThemedResource(theme.ConfirmIcon()))
	successHeader := container.NewHBox(successIcon, successTitle)

	content := container.NewVBox(
		m.donateBlock(),
		widget.NewSeparator(),
		successHeader,
		widget.NewLabel(t("Файл собран:")),
		label,
		container.NewHBox(copyPath, layout.NewSpacer(), open),
	)
	d := dialog.NewCustom(t("Сборка завершена"), t("Закрыть"), content, m.win)
	d.Resize(fyne.NewSize(700, 540))
	d.Show()
}

// donateBlock — поддержка проекта: крупный QR-код по центру и подпись под ним.
func (m *mainUI) donateBlock() fyne.CanvasObject {
	qr := canvas.NewImageFromResource(fyne.NewStaticResource("donate.png", donatePNG))
	qr.FillMode = canvas.ImageFillContain
	qr.ScaleMode = canvas.ImageScaleSmooth
	qrBox := container.NewGridWrap(fyne.NewSize(donateQRSize, donateQRSize), qr)

	text := widget.NewLabel(t("Если есть желание — поддержите проект.\nНаведите камеру на QR-код и скажите спасибо."))
	text.Alignment = fyne.TextAlignCenter
	text.Wrapping = fyne.TextWrapWord
	return container.NewVBox(container.NewCenter(qrBox), text)
}

// ---------------------------------------------------------------- журнал

// roundedIconResource возвращает копию картинки со скруглёнными углами.
