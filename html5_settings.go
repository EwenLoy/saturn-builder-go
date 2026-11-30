package main

import (
	"errors"
	"strconv"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

const (
	defaultMinSDK      = 24
	defaultOrientation = "default"
	defaultWhitelist   = "http://*/* https://*/*"
	iconPreviewSize    = float32(120)
)

// orientationOptions — значения preference Orientation в config.xml.
// Title хранится по-русски: это ключ словаря переводов, а в config.xml
// всегда попадает Value, поэтому смена языка не влияет на проекты.
var orientationOptions = []struct {
	Value string
	Title string
}{
	{"default", "Как в системе"},
	{"portrait", "Портрет"},
	{"landscape", "Ландшафт"},
}

func orientationValue(value string) string {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "portrait":
		return "portrait"
	case "landscape":
		return "landscape"
	default:
		return defaultOrientation
	}
}

// orientationTitle возвращает переведённое название пункта для значения.
func orientationTitle(value string) string {
	value = orientationValue(value)
	for _, option := range orientationOptions {
		if option.Value == value {
			return t(option.Title)
		}
	}
	return t(orientationOptions[0].Title)
}

func orientationTitles() []string {
	titles := make([]string, len(orientationOptions))
	for index, option := range orientationOptions {
		titles[index] = t(option.Title)
	}
	return titles
}

// orientationFromTitle принимает название пункта на текущем языке (а также
// исходное русское) и возвращает значение для config.xml.
func orientationFromTitle(title string) string {
	title = strings.TrimSpace(title)
	for _, option := range orientationOptions {
		if option.Title == title || t(option.Title) == title {
			return option.Value
		}
	}
	return defaultOrientation
}

// sdkChoices — варианты минимальной и целевой версии Android.
func sdkChoices() []string {
	choices := make([]string, 0, googlePlayAPI-20)
	for version := 21; version <= googlePlayAPI; version++ {
		choices = append(choices, strconv.Itoa(version))
	}
	return choices
}

// appSettingsDialog — окно «Настройки приложения» для HTML5-проекта.
type appSettingsDialog struct {
	ui      *mainUI
	meta    appMeta
	confirm *dialog.CustomDialog

	iconPreview   *canvas.Image
	splashPreview *canvas.Image
	iconHint      *widget.Label
	splashHint    *widget.Label

	id, name, description, version, code *widget.Entry
	author, email, website, whitelist    *widget.Entry
	minSDK, targetSDK, orientation       *widget.Select
}

// showAppSettings открывает настройки приложения для HTML5-проекта.
func (m *mainUI) showAppSettings() {
	m.mu.Lock()
	meta := m.meta
	m.mu.Unlock()
	if meta.Cordova {
		m.showError(errors.New(t("у Cordova-проекта данные берутся из config.xml в архиве")))
		return
	}
	if meta.root == "" {
		m.showError(errors.New(t("сначала выберите ZIP-архив")))
		return
	}

	state := &appSettingsDialog{ui: m, meta: meta}
	state.build()

	content := container.NewBorder(nil, state.footer(), nil, nil, state.body())
	d := dialog.NewCustomWithoutButtons(t("Настройки приложения"), content, m.win)
	state.confirm = d
	d.Resize(fyne.NewSize(820, 680))
	d.Show()
}

// ---------------------------------------------------------------- содержимое

func (s *appSettingsDialog) build() {
	s.iconPreview = newPreview()
	s.splashPreview = newPreview()
	s.iconHint = compactHint("")
	s.iconHint.Alignment = fyne.TextAlignCenter
	s.splashHint = compactHint("")
	s.splashHint.Alignment = fyne.TextAlignCenter

	s.id = entryWith(metaOr(s.meta.ID, "com.example.app"))
	s.name = entryWith(metaOr(s.meta.Name, t("Моё приложение")))
	s.description = entryWith(s.meta.Description)
	s.version = entryWith(metaOr(s.meta.Version, "1.0.0"))
	s.code = entryWith(strconv.Itoa(metaCode(s.meta.Code)))
	s.author = entryWith(s.meta.Author)
	s.email = entryWith(s.meta.Email)
	s.website = entryWith(s.meta.Website)
	s.whitelist = entryWith(metaOr(s.meta.Whitelist, defaultWhitelist))

	s.minSDK = widget.NewSelect(sdkChoices(), nil)
	s.minSDK.SetSelected(strconv.Itoa(metaMinSDK(s.meta.MinSDK)))
	s.targetSDK = widget.NewSelect(sdkChoices(), nil)
	s.targetSDK.SetSelected(strconv.Itoa(metaTargetSDK(s.meta.TargetSDK)))
	s.orientation = widget.NewSelect(orientationTitles(), nil)
	s.orientation.SetSelected(orientationTitle(s.meta.Orientation))

	s.showIcon(s.meta.IconPath)
	s.showSplash(s.meta.SplashPath)
}

func entryWith(text string) *widget.Entry {
	entry := widget.NewEntry()
	entry.SetText(text)
	return entry
}

func newPreview() *canvas.Image {
	image := canvas.NewImageFromResource(theme.BrokenImageIcon())
	image.FillMode = canvas.ImageFillContain
	image.ScaleMode = canvas.ImageScaleSmooth
	return image
}

// body — слева крупные иконка и splash, справа компактные поля настроек.
func (s *appSettingsDialog) body() fyne.CanvasObject {
	images := container.NewVBox(
		imageCard(t("Иконка приложения"), s.iconPreview, s.iconHint, s.pickIcon, s.clearIcon),
		imageCard(t("Splash-экран"), s.splashPreview, s.splashHint, s.pickSplash, s.clearSplash),
		layout.NewSpacer(),
	)

	general := container.New(layout.NewGridLayoutWithColumns(3),
		compactField(t("ID приложения"), s.id),
		compactField(t("Название"), s.name),
		compactField(t("Версия"), s.version),
		compactField(t("Код версии"), s.code),
		compactField(t("Автор"), s.author),
		compactField("Email", s.email),
		compactField(t("Сайт"), s.website),
		compactField(t("Описание"), s.description),
	)

	android := container.New(layout.NewGridLayoutWithColumns(3),
		compactField(t("Минимальная версия"), s.minSDK),
		compactField(t("Целевая версия"), s.targetSDK),
		compactField(t("Ориентация"), s.orientation),
	)

	fields := container.NewVBox(
		compactSectionTitle(t("Общее")),
		general,
		widget.NewSeparator(),
		compactSectionTitle("Android"),
		android,
		compactHint(tf("Для публикации в Google Play нужна целевая версия %d или выше.", googlePlayAPI)),
		compactField(t("Разрешённые адреса (URL whitelist)"), s.whitelist),
		compactHint(t("Через пробел или запятую: http://*/* https://*/*")),
	)

	return container.NewBorder(
		nil, nil,
		container.NewPadded(images),
		nil,
		container.NewPadded(container.NewVScroll(fields)),
	)
}

// imageCard — крупный предпросмотр картинки с подписью и двумя кнопками.
func imageCard(title string, preview *canvas.Image, status *widget.Label, pick, clear func()) fyne.CanvasObject {
	previewBox := container.NewGridWrap(fyne.NewSize(iconPreviewSize, iconPreviewSize), preview)
	content := container.NewVBox(
		compactSectionTitle(title),
		container.NewCenter(previewBox),
		status,
		container.NewHBox(
			widget.NewButtonWithIcon(t("Загрузить"), theme.UploadIcon(), pick),
			widget.NewButton(t("Сбросить"), clear),
		),
	)
	background := canvas.NewRectangle(theme.Color(theme.ColorNameInputBackground))
	background.CornerRadius = 12
	background.StrokeColor = theme.Color(theme.ColorNameDisabled)
	background.StrokeWidth = 1
	return container.NewStack(background, container.NewPadded(content))
}

func compactSectionTitle(text string) *widget.Label {
	return widget.NewLabelWithStyle(text, fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
}

func compactCaption(text string) *widget.Label {
	label := widget.NewLabel(text)
	return label
}

func compactField(label string, obj fyne.CanvasObject) fyne.CanvasObject {
	return container.NewVBox(compactCaption(label), obj)
}

func compactHint(text string) *widget.Label {
	label := widget.NewLabel(text)
	label.Importance = widget.LowImportance
	label.Wrapping = fyne.TextWrapWord
	return label
}

func (s *appSettingsDialog) footer() fyne.CanvasObject {
	save := widget.NewButtonWithIcon(t("Сохранить"), theme.ConfirmIcon(), s.save)
	save.Importance = widget.HighImportance
	cancel := widget.NewButtonWithIcon(t("Отмена"), theme.CancelIcon(), func() {
		if s.confirm != nil {
			s.confirm.Hide()
		}
	})
	cancel.Importance = widget.LowImportance
	return container.NewVBox(widget.NewSeparator(),
		container.NewHBox(layout.NewSpacer(), cancel, save))
}

// ---------------------------------------------------------------- картинки

func (s *appSettingsDialog) pickIcon() {
	s.ui.browseFile(fileDialogOptions{
		Title:   t("Иконка приложения"),
		Filters: []fileFilter{{Label: t("Картинки"), Patterns: []string{"*.png", "*.jpg", "*.jpeg"}}},
	}, func(path string) {
		s.meta.IconPath = path
		s.showIcon(path)
	})
}

func (s *appSettingsDialog) clearIcon() {
	s.meta.IconPath = ""
	s.showIcon("")
}

func (s *appSettingsDialog) pickSplash() {
	s.ui.browseFile(fileDialogOptions{
		Title:   t("Splash-экран"),
		Filters: []fileFilter{{Label: t("Картинки"), Patterns: []string{"*.png", "*.jpg", "*.jpeg"}}},
	}, func(path string) {
		s.meta.SplashPath = path
		s.showSplash(path)
	})
}

func (s *appSettingsDialog) clearSplash() {
	s.meta.SplashPath = ""
	s.showSplash("")
}

func (s *appSettingsDialog) showIcon(path string) {
	setPreview(s.iconPreview, path)
	if path == "" {
		s.iconHint.Importance = widget.MediumImportance
		s.iconHint.SetText(t("не задана"))
		return
	}
	s.iconHint.Importance = widget.SuccessImportance
	s.iconHint.SetText(t("Файл выбран"))
}

func (s *appSettingsDialog) showSplash(path string) {
	setPreview(s.splashPreview, path)
	if path == "" {
		s.splashHint.Importance = widget.MediumImportance
		s.splashHint.SetText(t("не задан"))
		return
	}
	s.splashHint.Importance = widget.SuccessImportance
	s.splashHint.SetText(t("Файл выбран"))
}

func setPreview(image *canvas.Image, path string) {
	if path == "" {
		image.File = ""
		image.Resource = theme.BrokenImageIcon()
		image.Refresh()
		return
	}
	image.Resource = nil
	image.File = path
	image.Refresh()
}

// ---------------------------------------------------------------- сохранение

func (s *appSettingsDialog) save() {
	meta, err := s.collect()
	if err != nil {
		s.ui.showError(err)
		return
	}
	s.ui.mu.Lock()
	s.ui.meta = meta
	s.ui.mu.Unlock()
	s.ui.updateSummary(meta)
	if s.confirm != nil {
		s.confirm.Hide()
	}
	s.ui.logLocalized("Настройки приложения: %s %s (%d)", meta.Name, meta.Version, meta.Code)
}

// collect проверяет поля и возвращает новые данные приложения.
func (s *appSettingsDialog) collect() (appMeta, error) {
	meta := s.meta
	meta.ID = strings.TrimSpace(s.id.Text)
	meta.Name = strings.TrimSpace(s.name.Text)
	meta.Description = strings.TrimSpace(s.description.Text)
	meta.Version = strings.TrimSpace(s.version.Text)
	meta.Author = strings.TrimSpace(s.author.Text)
	meta.Email = strings.TrimSpace(s.email.Text)
	meta.Website = strings.TrimSpace(s.website.Text)
	meta.Whitelist = strings.TrimSpace(s.whitelist.Text)

	code, err := strconv.Atoi(strings.TrimSpace(s.code.Text))
	if err != nil || code <= 0 {
		return meta, errors.New(t("код версии должен быть положительным числом"))
	}
	meta.Code = code

	if meta.Name == "" {
		return meta, errors.New(t("укажите название приложения"))
	}
	if !idPattern.MatchString(meta.ID) {
		return meta, errors.New(t("ID приложения должен выглядеть как com.example.app"))
	}
	if !verPattern.MatchString(meta.Version) {
		return meta, errors.New(t("версия должна выглядеть как 1.0.0"))
	}

	meta.MinSDK, _ = strconv.Atoi(s.minSDK.Selected)
	meta.TargetSDK, _ = strconv.Atoi(s.targetSDK.Selected)
	meta.MinSDK = metaMinSDK(meta.MinSDK)
	meta.TargetSDK = metaTargetSDK(meta.TargetSDK)
	meta.Orientation = orientationFromTitle(s.orientation.Selected)
	if meta.MinSDK > meta.TargetSDK {
		return meta, errors.New(t("минимальная версия Android не может быть выше целевой"))
	}
	if meta.Whitelist == "" {
		meta.Whitelist = defaultWhitelist
	}
	return meta, nil
}

func metaOr(value, fallback string) string {
	if strings.TrimSpace(value) == "" {
		return fallback
	}
	return value
}

func metaCode(code int) int {
	if code <= 0 {
		return 1
	}
	return code
}

func metaMinSDK(value int) int {
	if value <= 0 {
		return defaultMinSDK
	}
	return value
}

func metaTargetSDK(value int) int {
	if value <= 0 {
		return googlePlayAPI
	}
	return value
}
