// Saturn Builder — сборка APK из ZIP-архива HTML5 или Cordova проекта.
//
// При запуске программа ничего не скачивает сама: если инструментов не
// хватает, она предлагает скачать их (Node.js, JDK, Android SDK, Gradle,
// Cordova CLI) или указать папку с уже готовыми.
package main

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"hash/fnv"
	"image"
	"image/draw"
	_ "image/jpeg"
	"image/png"
	"io"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strconv"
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

var (
	idPattern  = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_]*(\.[A-Za-z][A-Za-z0-9_]*)+$`)
	verPattern = regexp.MustCompile(`^[0-9]+(\.[0-9]+){0,3}$`)

	depsMu       sync.RWMutex
	depsOverride string
)

// appIcon — логотип приложения для окна, appIconRounded — тот же логотип
// со скруглёнными углами для шапки.
var (
	appIcon        = fyne.NewStaticResource("logo.png", logoPNG)
	appIconRounded = roundedIconResource("logo-rounded.png", logoPNG, headerIconRadius)
)

func main() {
	a := fyneapp.New()
	a.Settings().SetTheme(theme.DarkTheme())
	loadDepsPreference(a)

	loadLanguagePreference(a)

	m := &mainUI{app: a, tc: detectToolchain()}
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
	if archive == "" && len(m.tc.missingItems()) > 0 {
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
	if !dirExists(dir) {
		a.Preferences().SetString(depsPrefKey, "")
		return
	}
	setDepsRoot(dir)
}

// archiveArgument позволяет открыть ZIP сразу: "Saturn Builder.exe" C:\app.zip
func archiveArgument() string {
	if len(os.Args) < 2 {
		return ""
	}
	path := strings.Trim(os.Args[1], `"`)
	if !strings.EqualFold(filepath.Ext(path), ".zip") || !fileExists(path) {
		return ""
	}
	return path
}

// ---------------------------------------------------------------- интерфейс

type appMeta struct {
	ID          string
	Name        string
	Version     string
	Code        int
	Description string
	Author      string
	Email       string
	Website     string
	MinSDK      int
	TargetSDK   int
	Orientation string
	Whitelist   string
	IconPath    string
	SplashPath  string
	Cordova     bool
	root        string
}

// buildType — один пункт списка типов сборки.
type buildType struct {
	key     string // суффикс имени файла
	title   string // пункт списка
	release bool
	bundle  bool
	signed  bool
}

// buildTypes повторяет список Python-версии.
var buildTypes = []buildType{
	{key: "debug", title: "Отладочный APK", release: false, bundle: false, signed: false},
	{key: "release-unsigned", title: "Неподписанный релиз APK", release: true, bundle: false, signed: false},
	{key: "aab-unsigned", title: "Неподписанный AAB", release: true, bundle: true, signed: false},
	{key: "debug-signed", title: "Подписанный отладочный APK", release: false, bundle: false, signed: true},
	{key: "release-signed", title: "Подписанный релиз APK", release: true, bundle: false, signed: true},
	{key: "aab-signed", title: "Подписанный AAB", release: true, bundle: true, signed: true},
}

func (bt buildType) packageType() string {
	if bt.bundle {
		return "bundle"
	}
	return "apk"
}

func (bt buildType) extension() string {
	if bt.bundle {
		return ".aab"
	}
	return ".apk"
}

type buildRequest struct {
	bt           buildType
	projectRoot  string
	zipPath      string
	meta         appMeta
	keystorePath string
	alias        string
	storePass    string
	keyPass      string
}

type mainUI struct {
	app fyne.App
	win fyne.Window
	tc  *toolchain

	zipPath string
	meta    appMeta

	archiveZone       *dropZone
	detectLabel       *widget.Label
	summary           *widget.Label
	settingsAppButton *widget.Button
	buildType         *widget.Select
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
	textBlock := container.New(tightVBox{gap: 1}, title, subtitle)
	brand := container.New(centeredRow{gap: 12},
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
	openOut := widget.NewButtonWithIcon(t("Папка APK"), theme.FolderIcon(), func() { _ = openPath(outputDir()) })
	openOut.Importance = widget.LowImportance
	settingsButton := widget.NewButtonWithIcon("", theme.SettingsIcon(), m.showSettings)
	settingsButton.Importance = widget.LowImportance
	m.settingsButton = settingsButton
	// dot и label — отдельные объекты в одном centeredRow с кнопками,
	// чтобы всё выравнивалось по общей высоте строки.
	headerActions := container.New(centeredRow{gap: theme.Padding()},
		container.NewGridWrap(fyne.NewSize(9, 9), m.tcDot),
		m.tcLabel,
		m.setupButton, refreshButton, openOut, settingsButton)
	header := container.NewBorder(nil, nil, brand, headerActions)
	m.updateToolchainLabel()

	// Выбор архива — область перетаскивания с пунктирной рамкой.
	m.archiveZone = newDropZone(m.chooseZIP)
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
	m.buildType = widget.NewSelect(buildTypeTitles(), func(string) { m.updateBuildType() })
	m.buildType.SetSelected(t(buildTypes[0].title))
	m.cancelButton = widget.NewButtonWithIcon(t("Отмена"), theme.MediaStopIcon(), m.cancelOperation)
	m.cancelButton.Importance = widget.LowImportance
	m.cancelButton.Disable()
	m.buildButton = widget.NewButtonWithIcon(t("Собрать"), theme.MediaPlayIcon(), m.startBuild)
	m.buildButton.Importance = widget.HighImportance
	m.buildButton.Disable()
	buildPicker := container.NewGridWrap(fyne.NewSize(320, 40), m.buildType)
	// «Собрать» и «Отмена» — один компактный блок кнопок справа от списка.
	buttonSize := fyne.NewSize(124, 40)
	buttonRow := container.NewHBox(
		buildPicker,
		hSpacer(12),
		container.NewGridWrap(buttonSize, m.cancelButton),
		container.NewGridWrap(buttonSize, m.buildButton),
		layout.NewSpacer(),
	)
	actions := container.NewVBox(
		field(t("Тип сборки"), buttonRow),
	)

	m.progress = widget.NewProgressBarInfinite()
	m.progressBox = container.New(fixedBand{height: 6}, m.progress)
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
	m.buildType.SetSelected(t(selected.title))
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
	missing := m.tc.missingItems()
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
	m.tc = detectToolchain()
	m.updateToolchainLabel()
}

func (m *mainUI) updateBuildType() {
	if m.buildType == nil || m.signing == nil {
		return
	}
	if m.selectedBuildType().signed {
		m.signing.Show()
	} else {
		m.signing.Hide()
	}
}

func (m *mainUI) selectedBuildType() buildType {
	if m.buildType != nil {
		for _, bt := range buildTypes {
			if t(bt.title) == m.buildType.Selected {
				return bt
			}
		}
	}
	return buildTypes[0]
}

// buildTypeTitles — пункты списка типов сборки на текущем языке.
func buildTypeTitles() []string {
	titles := make([]string, len(buildTypes))
	for i, bt := range buildTypes {
		titles[i] = t(bt.title)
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
		m.buildType.Disable()
	} else {
		m.progress.Stop()
		m.progressBox.Hide()
		m.appBox.Refresh()
		m.cancelButton.Disable()
		m.buildType.Enable()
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
		if !strings.EqualFold(filepath.Ext(path), ".zip") || !fileExists(path) {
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
		_, meta, err := prepareProject(ctx, path)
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
		})
	}()
}

// logLoadedArchive пишет в журнал итог загрузки архива и данные приложения.
func (m *mainUI) logLoadedArchive(path string, meta appMeta) {
	m.logLocalized("Файл загружен: %s", filepath.Base(path))
	if meta.Cordova {
		m.logLocalized("Проект: Cordova · config.xml")
	} else {
		m.logLocalized("Проект: HTML5 · index.html")
	}
	m.logLocalized("Приложение: %s · %s · версия %s (%d)", meta.Name, meta.ID, meta.Version, meta.Code)
	if !meta.Cordova {
		m.logf("Android: min %d, target %d", metaMinSDK(meta.MinSDK), metaTargetSDK(meta.TargetSDK))
	}
}

func (m *mainUI) fillMeta(meta appMeta) {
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
func (m *mainUI) updateSummary(meta appMeta) {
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
		metaMinSDK(meta.MinSDK), metaTargetSDK(meta.TargetSDK)))
}

func (m *mainUI) chooseKeystore() {
	m.browseFile(fileDialogOptions{
		Title:   t("Выберите файл подписи"),
		Filters: []fileFilter{{Label: "Keystore", Patterns: []string{"*.keystore", "*.jks"}}},
	}, func(path string) {
		m.ksEntry.SetText(path)
	})
}

func (m *mainUI) request() (buildRequest, error) {
	m.mu.Lock()
	zipPath, meta := m.zipPath, m.meta
	m.mu.Unlock()
	if zipPath == "" || meta.root == "" {
		return buildRequest{}, errors.New(t("сначала выберите ZIP-архив"))
	}
	bt := m.selectedBuildType()
	req := buildRequest{bt: bt, projectRoot: meta.root, zipPath: zipPath, meta: meta}
	if !meta.Cordova {
		if req.meta.Name == "" {
			return req, errors.New(t("укажите название приложения"))
		}
		if !idPattern.MatchString(req.meta.ID) {
			return req, errors.New(t("ID приложения должен выглядеть как com.example.app"))
		}
		if !verPattern.MatchString(req.meta.Version) {
			return req, errors.New(t("версия должна выглядеть как 1.0.0"))
		}
		if req.meta.Code <= 0 {
			return req, errors.New(t("код версии должен быть положительным числом"))
		}
	}
	if bt.signed {
		req.keystorePath = strings.TrimSpace(m.ksEntry.Text)
		req.alias = strings.TrimSpace(m.aliasEntry.Text)
		req.storePass = m.storePass.Text
		req.keyPass = m.keyPass.Text
		if !fileExists(req.keystorePath) {
			return req, errors.New(t("выберите существующий файл .keystore или .jks для подписи"))
		}
		if req.alias == "" || req.storePass == "" {
			return req, errors.New(t("заполните alias и пароль хранилища"))
		}
		if req.keyPass == "" {
			req.keyPass = req.storePass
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
	m.logLocalized("--- сборка: %s", t(req.bt.title))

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
				m.logLocalized("ОШИБКА: %s", buildErr)
				m.showError(buildErr)
				return
			}
			m.logLocalized("Готово: %s", path)
			m.showResult(path)
		})
	}()
}

func (m *mainUI) runBuild(ctx context.Context, req buildRequest) (string, error) {
	stage := func(text string) { m.logf("%s", text) }
	return buildAPK(ctx, req, detectToolchain(), m.logLine, stage)
}

// buildAPK — вся сборка без привязки к интерфейсу: инструменты, конфигурация,
// платформа Android, запуск Cordova и копирование готового APK.
func buildAPK(ctx context.Context, req buildRequest, tc *toolchain, log func(string), status func(string)) (string, error) {
	if err := tc.require(); err != nil {
		return "", err
	}
	if tc.CordovaJS == "" || !fileExists(tc.CordovaJS) {
		if status != nil {
			status(t("Установка Cordova CLI…"))
		}
		if err := tc.installCordova(ctx, func(format string, args ...any) { log(fmt.Sprintf(format, args...)) }); err != nil {
			return "", err
		}
	}

	if req.meta.Cordova {
		if err := ensurePackageJSON(req.projectRoot); err != nil {
			return "", err
		}
	} else {
		if status != nil {
			status(t("Подготовка config.xml…"))
		}
		if err := writeHTML5Project(req.projectRoot, req.meta); err != nil {
			return "", err
		}
	}

	env := tc.env()
	platformDir := filepath.Join(req.projectRoot, "platforms", "android")
	if _, err := os.Stat(filepath.Join(platformDir, "cordova", "Api.js")); err != nil {
		if status != nil {
			status(t("Подготовка Android-платформы…"))
		}
		if _, statErr := os.Stat(platformDir); statErr == nil {
			_ = os.RemoveAll(platformDir)
		}
		if err := runCommand(ctx, req.projectRoot, env, tc.NodeExe,
			[]string{tc.CordovaJS, "platform", "add", "android", "--no-telemetry"}, log); err != nil {
			return "", fmt.Errorf("cordova platform add: %w", err)
		}
	}

	if status != nil {
		status(tf("Сборка (%s)…", t(req.bt.title)))
	}
	args := []string{tc.CordovaJS, "build", "android", "--no-telemetry"}
	if req.bt.release {
		args = append(args, "--release")
	} else {
		args = append(args, "--debug")
	}
	extra := []string{"--packageType=" + req.bt.packageType()}
	if req.bt.signed {
		extra = append(extra,
			"--keystore="+req.keystorePath,
			"--storePassword="+req.storePass,
			"--alias="+req.alias,
			"--password="+req.keyPass,
		)
	}
	args = append(args, "--")
	args = append(args, extra...)
	if err := runCommand(ctx, req.projectRoot, env, tc.NodeExe, args, log); err != nil {
		return "", fmt.Errorf("cordova build: %w", err)
	}

	artifact, err := findArtifact(req.projectRoot, req.bt)
	if err != nil {
		return "", err
	}
	return copyArtifact(artifact, req.meta, req.bt)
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
	open := widget.NewButtonWithIcon(t("Открыть папку"), theme.FolderIcon(), func() { _ = revealFile(path) })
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

func (m *mainUI) logf(format string, args ...any) {
	line := strings.TrimRight(fmt.Sprintf(format, args...), "\r")
	if strings.TrimSpace(line) == "" {
		return
	}
	m.mu.Lock()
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
	ticker := time.NewTicker(150 * time.Millisecond)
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

// ---------------------------------------------------------------- инструменты

type toolchain struct {
	NodeExe        string
	NodeDir        string
	NpmJS          string
	CordovaJS      string
	JavaHome       string
	SDKHome        string
	GradleHome     string
	GradleUserHome string
}

func detectToolchain() *toolchain {
	deps := depsRoot()
	tc := &toolchain{}

	tc.NodeExe = firstExisting(
		firstFile(filepath.Join(deps, "toolchains", "node", "*", "node.exe")),
		firstFile(filepath.Join(deps, "toolchains", "node", "*", "bin", "node")),
		firstFile(filepath.Join(deps, "toolchains", "node", "*", "node")),
		filepath.Join(deps, "node", "node.exe"),
		filepath.Join(deps, "node", "bin", "node"),
	)
	if tc.NodeExe == "" {
		if node, err := exec.LookPath("node"); err == nil {
			tc.NodeExe = node
		}
	}
	if tc.NodeExe != "" {
		tc.NodeDir = filepath.Dir(tc.NodeExe)
		for _, candidate := range []string{
			filepath.Join(tc.NodeDir, "node_modules", "npm", "bin", "npm-cli.js"),
			filepath.Join(tc.NodeDir, "lib", "node_modules", "npm", "bin", "npm-cli.js"),
			filepath.Join(filepath.Dir(tc.NodeDir), "lib", "node_modules", "npm", "bin", "npm-cli.js"),
		} {
			if fileExists(candidate) {
				tc.NpmJS = candidate
				break
			}
		}
	}
	tc.CordovaJS = firstExisting(
		firstFile(filepath.Join(deps, "toolchains", "cordova", "*", "node_modules", "cordova", "bin", "cordova")),
		firstFile(filepath.Join(deps, "cordova-cli", "node_modules", "cordova", "bin", "cordova")),
		firstFile(filepath.Join(deps, "node", "node_modules", "cordova", "bin", "cordova")),
		firstFile(filepath.Join(deps, "node", "lib", "node_modules", "cordova", "bin", "cordova")),
	)

	tc.JavaHome = javaHomeFromEnv()
	if tc.JavaHome == "" {
		if java := firstExisting(
			firstFile(filepath.Join(deps, "toolchains", "jdk", "*", "bin", "java.exe")),
			firstFile(filepath.Join(deps, "toolchains", "jdk", "*", "bin", "java")),
		); java != "" {
			tc.JavaHome = filepath.Dir(filepath.Dir(java))
		}
	}
	if tc.JavaHome == "" {
		for _, candidate := range []string{filepath.Join(deps, "jdk", "bin", "java.exe"), filepath.Join(deps, "jdk", "bin", "java")} {
			if fileExists(candidate) {
				tc.JavaHome = filepath.Dir(filepath.Dir(candidate))
				break
			}
		}
	}
	if tc.JavaHome == "" {
		if java, err := exec.LookPath("java"); err == nil {
			tc.JavaHome = filepath.Dir(filepath.Dir(java))
		}
	}

	var sdkCandidates []string
	for _, candidate := range []string{
		os.Getenv("ANDROID_HOME"),
		os.Getenv("ANDROID_SDK_ROOT"),
		filepath.Join(deps, "android-sdk"),
		filepath.Join(localAppData(), "Android", "Sdk"),
	} {
		if candidate != "" {
			sdkCandidates = append(sdkCandidates, candidate)
		}
	}
	var sdkFallback string
	for _, candidate := range sdkCandidates {
		if len(glob(filepath.Join(candidate, "platforms", "*"))) == 0 {
			continue
		}
		if sdkFallback == "" {
			sdkFallback = candidate
		}
		if len(glob(filepath.Join(candidate, "build-tools", "*", "aapt2*"))) > 0 {
			tc.SDKHome = candidate
			break
		}
	}
	if tc.SDKHome == "" {
		tc.SDKHome = sdkFallback
	}

	tc.GradleHome = gradleHome()
	if gradleUserHome := filepath.Join(deps, "gradle-user-home"); dirExists(gradleUserHome) {
		tc.GradleUserHome = gradleUserHome
	}
	return tc
}

// firstExisting возвращает первый существующий файл из списка.
func firstExisting(candidates ...string) string {
	for _, candidate := range candidates {
		if candidate != "" && fileExists(candidate) {
			return candidate
		}
	}
	return ""
}

func (tc *toolchain) missingItems() []string {
	var missing []string
	if tc.NodeExe == "" {
		missing = append(missing, "Node.js")
	}
	if tc.JavaHome == "" {
		missing = append(missing, "JDK 17+")
	}
	if tc.SDKHome == "" {
		missing = append(missing, "Android SDK")
	} else {
		if len(glob(filepath.Join(tc.SDKHome, "platforms", "*", "android.jar"))) == 0 {
			missing = append(missing, "Android platform")
		}
		if len(glob(filepath.Join(tc.SDKHome, "build-tools", "*", "aapt2*"))) == 0 {
			missing = append(missing, "Build-Tools")
		}
	}
	if tc.CordovaJS == "" && tc.NpmJS == "" {
		missing = append(missing, "Cordova CLI")
	}
	return missing
}

func (tc *toolchain) require() error {
	var problems []string
	if tc.NodeExe == "" {
		problems = append(problems, t("Node.js не найден. Установите Node.js 20+ или верните каталог зависимостей."))
	}
	if tc.JavaHome == "" {
		problems = append(problems, t("JDK не найден. Установите JDK 17+ или задайте JAVA_HOME."))
	}
	if tc.SDKHome == "" {
		problems = append(problems, t("Android SDK не найден. Задайте ANDROID_HOME с platforms и build-tools."))
	}
	if len(problems) > 0 {
		return errors.New(strings.Join(problems, "\n"))
	}
	return nil
}

func (tc *toolchain) installCordova(ctx context.Context, log func(string, ...any)) error {
	if tc.NodeExe == "" {
		return errors.New(t("Node.js не найден: без него нельзя установить Cordova CLI"))
	}
	if tc.NpmJS == "" {
		return errors.New(t("npm не найден рядом с Node.js"))
	}
	dir := filepath.Join(depsRoot(), "cordova-cli")
	log(t("Установка Cordova CLI в %s (нужен интернет)…"), dir)
	args := []string{tc.NpmJS, "install", "--prefix", dir, "cordova@13", "--no-audit", "--no-fund"}
	if err := runCommand(ctx, depsRoot(), tc.env(), tc.NodeExe, args, func(line string) { log("%s", line) }); err != nil {
		return fmt.Errorf(t("не удалось установить Cordova CLI: %w"), err)
	}
	tc.CordovaJS = filepath.Join(dir, "node_modules", "cordova", "bin", "cordova")
	if !fileExists(tc.CordovaJS) {
		return errors.New(t("Cordova CLI установлен, но файл запуска не найден"))
	}
	return nil
}

func (tc *toolchain) env() []string {
	env := os.Environ()
	set := func(key, value string) {
		if value != "" {
			env = setEnv(env, key, value)
		}
	}
	set("JAVA_HOME", tc.JavaHome)
	set("ANDROID_HOME", tc.SDKHome)
	set("ANDROID_SDK_ROOT", tc.SDKHome)
	set("GRADLE_USER_HOME", tc.GradleUserHome)
	set("GRADLE_HOME", tc.GradleHome)
	set("CI", "1")
	if current := os.Getenv("JAVA_TOOL_OPTIONS"); !strings.Contains(current, "-Dfile.encoding=UTF-8") {
		set("JAVA_TOOL_OPTIONS", strings.TrimSpace(current+" -Dfile.encoding=UTF-8"))
	}

	var paths []string
	if tc.NodeDir != "" {
		paths = append(paths, tc.NodeDir)
	}
	if tc.JavaHome != "" {
		paths = append(paths, filepath.Join(tc.JavaHome, "bin"))
	}
	if tc.SDKHome != "" {
		paths = append(paths, filepath.Join(tc.SDKHome, "platform-tools"), filepath.Join(tc.SDKHome, "cmdline-tools", "latest", "bin"))
	}
	if tc.GradleHome != "" {
		paths = append(paths, filepath.Join(tc.GradleHome, "bin"))
	}
	paths = append(paths, glob(filepath.Join(depsRoot(), "toolchains", "gradle", "*", "bin"))...)
	if existing := os.Getenv("PATH"); existing != "" {
		paths = append(paths, existing)
	}
	env = setEnv(env, "PATH", strings.Join(uniq(paths), string(os.PathListSeparator)))
	return env
}

func setEnv(env []string, key, value string) []string {
	for i, entry := range env {
		if index := strings.Index(entry, "="); index > 0 && strings.EqualFold(entry[:index], key) {
			env[i] = key + "=" + value
			return env
		}
	}
	return append(env, key+"="+value)
}

func javaHomeFromEnv() string {
	home := strings.TrimSpace(os.Getenv("JAVA_HOME"))
	if home != "" && dirExists(home) {
		return home
	}
	return ""
}

// ---------------------------------------------------------------- архивы

func prepareProject(ctx context.Context, zipPath string) (string, appMeta, error) {
	var meta appMeta
	stem := strings.TrimSuffix(filepath.Base(zipPath), filepath.Ext(zipPath))
	root := filepath.Join(workDir(), sanitize(stem)+"-"+shortHash(zipPath))
	if err := os.RemoveAll(root); err != nil {
		return "", meta, err
	}
	if err := os.MkdirAll(root, 0o755); err != nil {
		return "", meta, err
	}
	raw := filepath.Join(root, "raw")
	if err := extractZip(ctx, zipPath, raw); err != nil {
		return "", meta, err
	}

	switch {
	case fileExists(filepath.Join(raw, "config.xml")):
		if err := moveContents(raw, root); err != nil {
			return "", meta, err
		}
		_ = os.RemoveAll(raw)
		meta, err := readCordovaMeta(filepath.Join(root, "config.xml"))
		if err != nil {
			return "", meta, err
		}
		meta.Cordova = true
		meta.root = root
		return root, meta, nil
	case fileExists(filepath.Join(raw, "index.html")):
		if err := os.Rename(raw, filepath.Join(root, "www")); err != nil {
			return "", meta, err
		}
		meta = html5Meta(stem)
		meta.root = root
		return root, meta, nil
	}
	return "", meta, errors.New(t("в архиве нет index.html или config.xml — это не HTML5/Cordova проект"))
}

func extractZip(ctx context.Context, zipPath, dst string) error {
	reader, err := zip.OpenReader(zipPath)
	if err != nil {
		return fmt.Errorf(t("не удалось открыть ZIP: %w"), err)
	}
	defer reader.Close()
	if len(reader.File) == 0 {
		return errors.New(t("архив пуст"))
	}
	prefix := commonPrefix(reader.File)

	if err := os.MkdirAll(dst, 0o755); err != nil {
		return err
	}
	cleanDst := filepath.Clean(dst) + string(os.PathSeparator)
	for _, file := range reader.File {
		if err := ctx.Err(); err != nil {
			return err
		}
		full, ok := zipEntryName(file)
		if !ok {
			return fmt.Errorf(t("недопустимый путь в архиве: %s"), file.Name)
		}
		if file.FileInfo().IsDir() || file.Mode()&os.ModeSymlink != 0 {
			continue
		}
		name := strings.Trim(strings.TrimPrefix(full, prefix), "/")
		if name == "" || strings.HasPrefix(name, "__MACOSX") {
			continue
		}
		target := filepath.Join(dst, filepath.FromSlash(name))
		if !strings.HasPrefix(target, cleanDst) {
			return fmt.Errorf(t("недопустимый путь в архиве: %s"), file.Name)
		}
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		if err := extractFile(file, target); err != nil {
			return err
		}
	}
	return nil
}

func extractFile(file *zip.File, target string) error {
	source, err := file.Open()
	if err != nil {
		return err
	}
	defer source.Close()
	out, err := os.Create(target)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, source); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}

// zipEntryName проверяет запись архива и возвращает её путь без ведущих слэшей.
func zipEntryName(file *zip.File) (string, bool) {
	name := strings.Trim(strings.ReplaceAll(file.Name, "\\", "/"), "/")
	if name == "" || strings.Contains(name, ":") {
		return "", false
	}
	for _, part := range strings.Split(name, "/") {
		if part == ".." {
			return "", false
		}
	}
	return name, true
}

// commonPrefix возвращает общий верхний каталог архива, если он есть.
func commonPrefix(files []*zip.File) string {
	prefix := ""
	for _, file := range files {
		if file.FileInfo().IsDir() {
			continue
		}
		name, ok := zipEntryName(file)
		if !ok || strings.HasPrefix(name, "__MACOSX") {
			continue
		}
		index := strings.Index(name, "/")
		if index < 0 {
			return ""
		}
		head := name[:index]
		if prefix == "" {
			prefix = head
		} else if prefix != head {
			return ""
		}
	}
	if prefix == "" {
		return ""
	}
	return prefix + "/"
}

func moveContents(src, dst string) error {
	entries, err := os.ReadDir(src)
	if err != nil {
		return err
	}
	for _, entry := range entries {
		if err := os.Rename(filepath.Join(src, entry.Name()), filepath.Join(dst, entry.Name())); err != nil {
			return err
		}
	}
	return nil
}

type widgetXML struct {
	ID      string `xml:"id,attr"`
	Version string `xml:"version,attr"`
	Code    string `xml:"android-versionCode,attr"`
	Name    string `xml:"name"`
}

func readCordovaMeta(path string) (appMeta, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return appMeta{}, err
	}
	var widget widgetXML
	if err := xml.Unmarshal(data, &widget); err != nil {
		return appMeta{}, fmt.Errorf(t("config.xml не читается: %w"), err)
	}
	if strings.TrimSpace(widget.ID) == "" {
		return appMeta{}, errors.New(t("в config.xml нет id приложения"))
	}
	meta := appMeta{
		ID:      strings.TrimSpace(widget.ID),
		Name:    strings.TrimSpace(widget.Name),
		Version: strings.TrimSpace(widget.Version),
	}
	if meta.Name == "" {
		meta.Name = meta.ID
	}
	if meta.Version == "" {
		meta.Version = "1.0.0"
	}
	meta.Code, _ = strconv.Atoi(strings.TrimSpace(widget.Code))
	if meta.Code <= 0 {
		meta.Code = 1
	}
	return meta, nil
}

func html5Meta(stem string) appMeta {
	name := strings.TrimSpace(stem)
	if name == "" {
		name = "App"
	}
	slug := sanitize(name)
	if slug == "" {
		slug = "app"
	}
	id := "com.example." + strings.ReplaceAll(slug, "-", "")
	if !idPattern.MatchString(id) {
		id = "com.example.myapp"
	}
	return appMeta{
		Name:        name,
		ID:          id,
		Version:     "1.0.0",
		Code:        1,
		MinSDK:      defaultMinSDK,
		TargetSDK:   googlePlayAPI,
		Orientation: defaultOrientation,
		Whitelist:   defaultWhitelist,
	}
}

// whitelistHosts разбирает список разрешённых адресов по пробелам и запятым.
func whitelistHosts(value string) []string {
	fields := strings.FieldsFunc(value, func(r rune) bool {
		return r == ' ' || r == ',' || r == ';' || r == '\n' || r == '\t'
	})
	hosts := make([]string, 0, len(fields))
	for _, field := range fields {
		if trimmed := strings.TrimSpace(field); trimmed != "" {
			hosts = append(hosts, trimmed)
		}
	}
	if len(hosts) == 0 {
		hosts = append(hosts, "http://*/*", "https://*/*")
	}
	return hosts
}

// writeHTML5Project собирает config.xml и переносит иконку со splash-экраном.
func writeHTML5Project(root string, meta appMeta) error {
	if err := os.MkdirAll(filepath.Join(root, "www"), 0o755); err != nil {
		return err
	}

	var builder strings.Builder
	builder.WriteString("<?xml version='1.0' encoding='utf-8'?>\n")
	builder.WriteString(fmt.Sprintf(
		"<widget id=\"%s\" version=\"%s\" android-versionCode=\"%d\" xmlns=\"http://www.w3.org/ns/widgets\" xmlns:cdv=\"http://cordova.apache.org/ns/1.0\">\n",
		escape(meta.ID), escape(meta.Version), metaCode(meta.Code)))
	builder.WriteString("  <name>" + escape(meta.Name) + "</name>\n")
	if meta.Description != "" {
		builder.WriteString("  <description>" + escape(meta.Description) + "</description>\n")
	}
	if meta.Author != "" || meta.Email != "" || meta.Website != "" {
		builder.WriteString(fmt.Sprintf("  <author email=\"%s\" href=\"%s\">%s</author>\n",
			escape(meta.Email), escape(meta.Website), escape(meta.Author)))
	}
	builder.WriteString("  <content src=\"index.html\" />\n")
	for _, host := range whitelistHosts(meta.Whitelist) {
		builder.WriteString(fmt.Sprintf("  <access origin=\"%s\" />\n", escape(host)))
		builder.WriteString(fmt.Sprintf("  <allow-navigation href=\"%s\" />\n", escape(host)))
		builder.WriteString(fmt.Sprintf("  <allow-intent href=\"%s\" />\n", escape(host)))
	}
	builder.WriteString(fmt.Sprintf("  <preference name=\"android-minSdkVersion\" value=\"%d\" />\n", metaMinSDK(meta.MinSDK)))
	builder.WriteString(fmt.Sprintf("  <preference name=\"android-targetSdkVersion\" value=\"%d\" />\n", metaTargetSDK(meta.TargetSDK)))
	builder.WriteString(fmt.Sprintf("  <preference name=\"Orientation\" value=\"%s\" />\n", escape(orientationValue(meta.Orientation))))
	builder.WriteString("  <preference name=\"Fullscreen\" value=\"false\" />\n")

	if icon := copyImage(meta.IconPath, filepath.Join(root, "icon.png")); icon != "" {
		builder.WriteString("  <icon src=\"icon.png\" />\n")
	}
	if splash := copyImage(meta.SplashPath, filepath.Join(root, "splash.png")); splash != "" {
		// Cordova Android 12+ рисует заставку через Android 12 SplashScreen API.
		builder.WriteString(fmt.Sprintf("  <preference name=\"AndroidWindowSplashScreenAnimatedIcon\" value=\"%s\" />\n", escape(splash)))
	}
	builder.WriteString("</widget>\n")

	if err := os.WriteFile(filepath.Join(root, "config.xml"), []byte(builder.String()), 0o644); err != nil {
		return err
	}
	return ensurePackageJSON(root)
}

// roundedIconResource возвращает копию картинки со скруглёнными углами.
func roundedIconResource(name string, data []byte, radius float64) fyne.Resource {
	decoded, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return fyne.NewStaticResource(name, data)
	}
	bounds := decoded.Bounds()
	width, height := bounds.Dx(), bounds.Dy()
	source := image.NewRGBA(image.Rect(0, 0, width, height))
	draw.Draw(source, source.Bounds(), decoded, bounds.Min, draw.Src)

	rounded := image.NewRGBA(source.Bounds())
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			pixel := source.RGBAAt(x, y)
			coverage := roundedRectCoverage(float64(x)+0.5, float64(y)+0.5, float64(width), float64(height), radius)
			pixel.A = uint8(math.Round(float64(pixel.A) * coverage))
			rounded.SetRGBA(x, y, pixel)
		}
	}

	var buffer bytes.Buffer
	if err := png.Encode(&buffer, rounded); err != nil {
		return fyne.NewStaticResource(name, data)
	}
	return fyne.NewStaticResource(name, buffer.Bytes())
}

// roundedRectCoverage — доля пикселя внутри прямоугольника со скруглением r.
func roundedRectCoverage(px, py, width, height, radius float64) float64 {
	halfWidth, halfHeight := width/2, height/2
	qx := math.Abs(px-halfWidth) - (halfWidth - radius)
	qy := math.Abs(py-halfHeight) - (halfHeight - radius)
	outside := math.Hypot(math.Max(qx, 0), math.Max(qy, 0))
	inside := math.Min(math.Max(qx, qy), 0)
	distance := outside + inside - radius
	return math.Max(0, math.Min(1, 0.5-distance))
}

// copyImage копирует картинку в проект, по возможности перекодируя её в PNG,
// и возвращает её имя внутри проекта.
func copyImage(source, target string) string {
	if source == "" || !fileExists(source) {
		return ""
	}
	if err := writePNGImage(source, target); err != nil {
		if err := copyFile(source, target); err != nil {
			return ""
		}
	}
	return filepath.Base(target)
}

// writePNGImage перекодирует PNG/JPEG в PNG: Cordova надёжно принимает
// иконку и splash только в этом формате.
func writePNGImage(source, target string) error {
	in, err := os.Open(source)
	if err != nil {
		return err
	}
	defer in.Close()
	decoded, _, err := image.Decode(in)
	if err != nil {
		return err
	}
	out, err := os.Create(target)
	if err != nil {
		return err
	}
	if err := png.Encode(out, decoded); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}

func ensurePackageJSON(root string) error {
	path := filepath.Join(root, "package.json")
	if fileExists(path) {
		return nil
	}
	slug := sanitize(filepath.Base(root))
	if slug == "" {
		slug = "saturn-app"
	}
	body := fmt.Sprintf("{\n  \"name\": \"%s\",\n  \"version\": \"1.0.0\",\n  \"private\": true,\n  \"dependencies\": {}\n}\n", slug)
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		return err
	}
	return nil
}

// ---------------------------------------------------------------- сборка

// findArtifact ищет свежий APK/AAB нужного типа сборки.
func findArtifact(root string, bt buildType) (string, error) {
	kind := "apk"
	if bt.bundle {
		kind = "bundle"
	}
	base := filepath.Join(root, "platforms", "android", "app", "build", "outputs", kind)
	buildWord := "debug"
	if bt.release {
		buildWord = "release"
	}
	var best string
	bestScore, bestTime := -1, time.Time{}
	err := filepath.WalkDir(base, func(path string, entry os.DirEntry, err error) error {
		if err != nil || entry.IsDir() || !strings.EqualFold(filepath.Ext(path), bt.extension()) {
			return nil
		}
		info, statErr := entry.Info()
		if statErr != nil {
			return nil
		}
		lower := strings.ToLower(path)
		score := 0
		if strings.Contains(lower, buildWord) {
			score += 2
		}
		if bt.signed && !strings.Contains(lower, "unsigned") {
			score += 2
		}
		if !bt.signed && strings.Contains(lower, "unsigned") {
			score++
		}
		if score > bestScore || (score == bestScore && info.ModTime().After(bestTime)) {
			best, bestScore, bestTime = path, score, info.ModTime()
		}
		return nil
	})
	if err != nil || best == "" {
		return "", errors.New(t("готовый файл не найден: смотрите журнал сборки"))
	}
	return best, nil
}

func copyArtifact(artifact string, meta appMeta, bt buildType) (string, error) {
	dir := outputDir()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	id := meta.ID
	if id == "" {
		id = meta.Name
	}
	name := strings.NewReplacer(".", "-", "_", "-", " ", "-").Replace(strings.ToLower(id))
	name = strings.Trim(sanitize(name), "-")
	if name == "" {
		name = "app"
	}
	version := meta.Version
	if version == "" {
		version = "1.0.0"
	}
	target := filepath.Join(dir, fmt.Sprintf("%s-%s-%d-%s%s", name, version, meta.Code, bt.key, bt.extension()))
	if err := copyFile(artifact, target); err != nil {
		return "", err
	}
	return target, nil
}

func copyFile(source, target string) error {
	in, err := os.Open(source)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.Create(target)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}

// ---------------------------------------------------------------- процессы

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

func runCommand(ctx context.Context, dir string, env []string, exe string, args []string, emit func(string)) error {
	return runCommandInput(ctx, dir, env, exe, args, "", emit)
}

// runCommandInput как runCommand, но умеет передать программе стандартный ввод
// (нужно sdkmanager для подтверждения лицензий).
func runCommandInput(ctx context.Context, dir string, env []string, exe string, args []string, input string, emit func(string)) error {
	if emit != nil {
		emit("> " + strings.Join(append([]string{filepath.Base(exe)}, redact(args)...), " "))
	}
	commandExe, commandArgs := exe, args
	if runtime.GOOS == "windows" && isBatchFile(exe) {
		commandExe = "cmd.exe"
		commandArgs = append([]string{"/c", "call", exe}, args...)
	}
	cmd := exec.Command(commandExe, commandArgs...)
	cmd.Dir = dir
	cmd.Env = env
	cmd.SysProcAttr = hiddenWindow()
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

// ---------------------------------------------------------------- пути

func depsRoot() string {
	if custom := strings.TrimSpace(os.Getenv("SATURN_DEPS")); custom != "" {
		return custom
	}
	depsMu.RLock()
	override := depsOverride
	depsMu.RUnlock()
	if override != "" {
		return override
	}
	root := filepath.Join(cacheDir(), appDirName(), "dependencies")
	// Каталог прежних версий с пробелом в имени переносим, чтобы не качать
	// заново: пробел до сих пор ломает java-обёртки сторонних инструментов.
	// Перенос — переименование в пределах одного диска, файлы не копируются.
	legacy := filepath.Join(cacheDir(), "Saturn Builder", "dependencies")
	if runtime.GOOS != "windows" && !dirExists(root) && dirExists(legacy) {
		if err := os.MkdirAll(filepath.Dir(root), 0o755); err == nil {
			if err := os.Rename(legacy, root); err == nil {
				return root
			}
		}
		return legacy
	}
	return root
}

// appDirName — имя каталога приложения в системных путях. На Linux и macOS
// пробел в пути ломает java-скрипты (sdkmanager, gradle), поэтому там дефис.
func appDirName() string {
	if runtime.GOOS == "windows" {
		return "Saturn Builder"
	}
	return "saturn-builder"
}

// setDepsRoot задаёт каталог зависимостей, выбранный пользователем.
func setDepsRoot(dir string) {
	depsMu.Lock()
	depsOverride = strings.TrimSpace(dir)
	depsMu.Unlock()
}

func currentDepsOverride() string {
	depsMu.RLock()
	defer depsMu.RUnlock()
	return depsOverride
}

func cacheDir() string {
	if dir, err := os.UserCacheDir(); err == nil {
		return dir
	}
	return os.TempDir()
}

func localAppData() string {
	if dir := os.Getenv("LOCALAPPDATA"); dir != "" {
		return dir
	}
	return cacheDir()
}

func dataDir() string {
	if dir, err := os.UserConfigDir(); err == nil {
		return filepath.Join(dir, appDirName())
	}
	return filepath.Join(os.TempDir(), appDirName())
}

func workDir() string {
	return filepath.Join(dataDir(), "work")
}

func outputDir() string {
	if custom := strings.TrimSpace(os.Getenv("SATURN_OUTPUT")); custom != "" {
		return custom
	}
	if home, err := os.UserHomeDir(); err == nil {
		downloads := filepath.Join(home, "Downloads")
		if dirExists(downloads) {
			return filepath.Join(downloads, "Saturn Builder")
		}
	}
	return filepath.Join(dataDir(), "output")
}

func openPath(path string) error {
	switch runtime.GOOS {
	case "windows":
		return exec.Command("explorer", path).Start()
	case "darwin":
		return exec.Command("open", path).Start()
	default:
		return exec.Command("xdg-open", path).Start()
	}
}

func revealFile(path string) error {
	switch runtime.GOOS {
	case "windows":
		return exec.Command("explorer", "/select,", path).Start()
	case "darwin":
		return exec.Command("open", "-R", path).Start()
	default:
		return openPath(filepath.Dir(path))
	}
}

// ---------------------------------------------------------------- помощники

func glob(pattern string) []string {
	matches, err := filepath.Glob(filepath.FromSlash(pattern))
	if err != nil {
		return nil
	}
	sort.Strings(matches)
	return matches
}

func firstFile(pattern string) string {
	matches := glob(pattern)
	for i := len(matches) - 1; i >= 0; i-- {
		info, err := os.Stat(matches[i])
		if err == nil && !info.IsDir() {
			return matches[i]
		}
	}
	return ""
}

func uniq(values []string) []string {
	seen := map[string]bool{}
	result := make([]string, 0, len(values))
	for _, value := range values {
		if value == "" || seen[value] {
			continue
		}
		seen[value] = true
		result = append(result, value)
	}
	return result
}

func fileExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}

func dirExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

func sanitize(value string) string {
	value = strings.ToLower(strings.TrimSpace(value))
	var builder strings.Builder
	for _, r := range value {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			builder.WriteRune(r)
		case r == ' ', r == '-', r == '_', r == '.':
			builder.WriteRune('-')
		}
	}
	return strings.Trim(builder.String(), "-")
}

func shortHash(value string) string {
	hash := fnv.New32a()
	_, _ = hash.Write([]byte(value))
	return fmt.Sprintf("%08x", hash.Sum32())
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

func escape(value string) string {
	return strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;", "'", "&apos;").Replace(value)
}
