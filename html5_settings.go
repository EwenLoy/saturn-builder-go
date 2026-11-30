package main

import (
	"errors"
	"fmt"
	"path/filepath"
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
	defaultMinSDK    = 24
	defaultWhitelist = "http://*/* https://*/*"
	iconPreviewSize  = 96
)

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
	minSDK, targetSDK                    *widget.Select
}

// showAppSettings открывает настройки приложения для HTML5-проекта.
func (m *mainUI) showAppSettings() {
	m.mu.Lock()
	meta := m.meta
	m.mu.Unlock()
	if meta.Cordova {
		m.showError(errors.New("у Cordova-проекта данные берутся из config.xml в архиве"))
		return
	}
	if meta.root == "" {
		m.showError(errors.New("сначала выберите ZIP-архив"))
		return
	}

	state := &appSettingsDialog{ui: m, meta: meta}
	state.build()

	content := container.NewBorder(nil, state.footer(), nil, nil, state.body())
	d := dialog.NewCustomWithoutButtons("Настройки приложения", content, m.win)
	state.confirm = d
	d.Resize(fyne.NewSize(880, 640))
	d.Show()
}

// ---------------------------------------------------------------- содержимое

func (s *appSettingsDialog) build() {
	s.iconPreview = newPreview()
	s.splashPreview = newPreview()
	s.iconHint = hint("")
	s.splashHint = hint("")

	s.id = entryWith(metaOr(s.meta.ID, "com.example.app"))
	s.name = entryWith(metaOr(s.meta.Name, "Моё приложение"))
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

// body — картинки сверху, поля ниже в прокрутке.
func (s *appSettingsDialog) body() fyne.CanvasObject {
	icons := container.NewHBox(
		container.NewVBox(
			sectionTitle("Иконка приложения"),
			container.NewGridWrap(fyne.NewSize(iconPreviewSize, iconPreviewSize), s.iconPreview),
			s.iconHint,
			container.NewHBox(
				widget.NewButtonWithIcon("Загрузить", theme.UploadIcon(), s.pickIcon),
				widget.NewButton("Сбросить", s.clearIcon),
			),
		),
		container.NewVBox(
			sectionTitle("Splash-экран"),
			container.NewGridWrap(fyne.NewSize(iconPreviewSize, iconPreviewSize), s.splashPreview),
			s.splashHint,
			container.NewHBox(
				widget.NewButtonWithIcon("Загрузить", theme.UploadIcon(), s.pickSplash),
				widget.NewButton("Сбросить", s.clearSplash),
			),
		),
		layout.NewSpacer(),
	)

	general := container.New(layout.NewGridLayoutWithColumns(2),
		field("ID приложения", s.id),
		field("Название", s.name),
		field("Версия", s.version),
		field("Код версии", s.code),
		field("Описание", s.description),
		field("Автор", s.author),
		field("Email", s.email),
		field("Сайт", s.website),
	)

	android := container.New(layout.NewGridLayoutWithColumns(2),
		field("Минимальная версия", s.minSDK),
		field("Целевая версия", s.targetSDK),
	)

	properties := container.NewVBox(
		field("Разрешённые адреса (URL whitelist)", s.whitelist),
		hint("Через пробел или запятую: http://*/* https://*/*"),
	)

	fields := container.NewVBox(
		sectionTitle("Общее"),
		general,
		widget.NewSeparator(),
		sectionTitle("Версии Android"),
		android,
		hint(fmt.Sprintf("Для публикации в Google Play целевая версия — %d или выше (сейчас %d).",
			googlePlayAPI, googlePlayAPI)),
		widget.NewSeparator(),
		sectionTitle("Свойства"),
		properties,
	)

	return container.NewBorder(
		container.NewVBox(icons, widget.NewSeparator()),
		nil, nil, nil,
		container.NewVScroll(fields),
	)
}

func hint(text string) *widget.Label {
	label := widget.NewLabel(text)
	label.Wrapping = fyne.TextWrapWord
	label.Importance = widget.LowImportance
	return label
}

func (s *appSettingsDialog) footer() fyne.CanvasObject {
	save := widget.NewButtonWithIcon("Сохранить", theme.ConfirmIcon(), s.save)
	save.Importance = widget.HighImportance
	cancel := widget.NewButtonWithIcon("Отмена", theme.CancelIcon(), func() {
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
		Title:   "Иконка приложения",
		Filters: []fileFilter{{Label: "Картинки", Patterns: []string{"*.png", "*.jpg", "*.jpeg"}}},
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
		Title:   "Splash-экран",
		Filters: []fileFilter{{Label: "Картинки", Patterns: []string{"*.png", "*.jpg", "*.jpeg"}}},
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
		s.iconHint.SetText(fmt.Sprintf("%d × %d, можно не задавать", iconPreviewSize, iconPreviewSize))
		return
	}
	s.iconHint.SetText("Выбрано: " + filepath.Base(path))
}

func (s *appSettingsDialog) showSplash(path string) {
	setPreview(s.splashPreview, path)
	if path == "" {
		s.splashHint.SetText("не задан")
		return
	}
	s.splashHint.SetText("Выбрано: " + filepath.Base(path))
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
	s.ui.logf("Настройки приложения: %s %s (%d)", meta.Name, meta.Version, meta.Code)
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
		return meta, errors.New("код версии должен быть положительным числом")
	}
	meta.Code = code

	if meta.Name == "" {
		return meta, errors.New("укажите название приложения")
	}
	if !idPattern.MatchString(meta.ID) {
		return meta, errors.New("ID приложения должен выглядеть как com.example.app")
	}
	if !verPattern.MatchString(meta.Version) {
		return meta, errors.New("версия должна выглядеть как 1.0.0")
	}

	meta.MinSDK, _ = strconv.Atoi(s.minSDK.Selected)
	meta.TargetSDK, _ = strconv.Atoi(s.targetSDK.Selected)
	meta.MinSDK = metaMinSDK(meta.MinSDK)
	meta.TargetSDK = metaTargetSDK(meta.TargetSDK)
	if meta.MinSDK > meta.TargetSDK {
		return meta, errors.New("минимальная версия Android не может быть выше целевой")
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
