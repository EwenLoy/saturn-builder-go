package main

import (
	"context"
	"errors"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"

	"github.com/EwenLoy/saturn-builder-go/dependencies"
	rt "github.com/EwenLoy/saturn-builder-go/runtime"
)

// promptAndroidComponents объясняет, чего не хватает проекту, и предлагает
// установить это через sdkmanager. Никаких правок конфига проекта.
func (m *mainUI) promptAndroidComponents(missing *rt.MissingAndroidComponentsError) {
	tc := dependencies.Detect()
	platforms := strings.Join(dependencies.AndroidPlatforms(tc.SDKHome), ", ")
	if platforms == "" {
		platforms = t("нет")
	}
	buildTools := strings.Join(dependencies.AndroidBuildTools(tc.SDKHome), ", ")
	if buildTools == "" {
		buildTools = t("нет")
	}

	content := container.NewVBox(
		paragraph(t("Проект требует дополнительные компоненты Android SDK.")),
		paragraph(tf("Нужно установить: %s", strings.Join(missing.Components, ", "))),
		paragraph(tf("Установлено сейчас: platforms %s; build-tools %s", platforms, buildTools)),
	)
	if missing.CordovaVersion != "" {
		content.Add(paragraph(tf("Проект создан с cordova-android %s; для него поддерживается Android %d.",
			missing.CordovaVersion, missing.Platform)))
	}
	content.Add(paragraph(t("Компоненты будут скачаны через sdkmanager. Нужен интернет.")))

	m.logLocalized("Не хватает компонентов Android SDK: %s", strings.Join(missing.Components, ", "))
	d := dialog.NewCustomConfirm(t("Не хватает компонентов Android SDK"), t("Установить"), t("Отмена"), content,
		func(install bool) {
			if !install {
				m.logLocalized("Сборка отменена: не хватает компонентов Android SDK")
				return
			}
			m.installAndroidComponents(missing)
		}, m.win)
	d.Resize(fyne.NewSize(680, 340))
	d.Show()
}

// installAndroidComponents ставит недостающие компоненты и повторяет сборку.
func (m *mainUI) installAndroidComponents(missing *rt.MissingAndroidComponentsError) {
	ctx, ok := m.begin()
	if !ok {
		return
	}
	m.setBusy(true)
	m.logLocalized("Установка компонентов Android SDK: %s", strings.Join(missing.Components, ", "))

	go func() {
		tc := dependencies.Detect()
		err := tc.InstallAndroidComponents(ctx, missing.Components, m.logLine)
		fyne.Do(func() {
			m.end()
			m.setBusy(false)
			if err != nil {
				if errors.Is(err, context.Canceled) {
					m.logLocalized("Установка компонентов отменена")
					return
				}
				m.logLocalized("ОШИБКА: %s", err)
				m.showError(err)
				return
			}
			m.logLocalized("Компоненты Android SDK установлены")
			m.startBuild()
		})
	}()
}
