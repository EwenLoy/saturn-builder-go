package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	goruntime "runtime"
	"strings"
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

// Актуальные требования Google Play для новых приложений и обновлений.
// С 31 августа 2026 года нужен targetSdk 36 (Android 16).
const (
	googlePlayAPIName  = "Android 16"
	googlePlayAPISince = "31 августа 2026"
	googlePlayDocsURL  = "https://developer.android.com/google/play/requirements/target-sdk"
	buildToolsDocsURL  = "https://developer.android.com/tools/releases/build-tools"
)

// showSettings открывает окно настроек: требования Google Play, найденные
// инструменты и параметры Android SDK.
func (m *mainUI) showSettings() {
	body := container.NewVBox()

	rebuild := func() {
		m.tc = deps.Detect()
		m.updateToolchainLabel()
		body.Objects = m.settingsSections()
		body.Refresh()
	}
	rebuild()

	refresh := widget.NewButtonWithIcon(t("Проверить снова"), theme.ViewRefreshIcon(), rebuild)
	refresh.Importance = widget.HighImportance
	openSDK := widget.NewButtonWithIcon(t("Папка SDK"), theme.FolderIcon(), func() {
		if !rt.DirExists(m.tc.SDKHome) {
			m.showError(errors.New(t("Android SDK не найден. Установите его или задайте ANDROID_HOME.")))
			return
		}
		_ = rt.OpenPath(m.tc.SDKHome)
	})
	openSDK.Importance = widget.LowImportance
	chooseDeps := widget.NewButtonWithIcon(t("Папка зависимостей"), theme.FolderIcon(), func() {
		m.chooseDepsFolder(func(ok bool) {
			if ok {
				rebuild()
			}
		})
	})
	chooseDeps.Importance = widget.LowImportance

	var d *dialog.CustomDialog
	closeButton := widget.NewButton(t("Закрыть"), func() { d.Hide() })
	closeButton.Importance = widget.LowImportance
	footer := container.NewHBox(openSDK, chooseDeps, refresh, layout.NewSpacer(), closeButton)

	content := container.NewBorder(
		nil,
		container.NewVBox(widget.NewSeparator(), footer),
		nil, nil,
		container.NewVScroll(body),
	)
	d = dialog.NewCustomWithoutButtons(t("Настройки и требования Google Play"), content, m.win)
	d.Resize(fyne.NewSize(880, 680))
	m.settingsDialog = d
	d.Show()
}

// settingsSections собирает содержимое окна настроек.
func (m *mainUI) settingsSections() []fyne.CanvasObject {
	tc := m.tc
	platforms := deps.AndroidPlatforms(tc.SDKHome)
	buildTools := deps.AndroidBuildTools(tc.SDKHome)

	sections := []fyne.CanvasObject{
		sectionTitle(t("Интерфейс")),
		field(t("Язык интерфейса"), container.NewGridWrap(fyne.NewSize(220, 40), m.languageSelect())),
		widget.NewSeparator(),
		sectionTitle(t("Требования Google Play")),
		paragraph(tf("targetSdk не ниже %d (%s) — для новых приложений и обновлений с %s.", rt.GooglePlayAPI, googlePlayAPIName, t(googlePlayAPISince))),
		paragraph(t("Публикуются только Android App Bundle (.aab); библиотеки должны поддерживать 64 бита (arm64-v8a).")),
	}

	if deps.ContainsVersion(platforms, rt.GooglePlayAPI) {
		sections = append(sections, statusRow(true, tf("Платформа android-%d установлена.", rt.GooglePlayAPI)))
	} else {
		sections = append(sections, statusRow(false, tf("Платформа android-%d не установлена — собрать приложение под %s не получится.", rt.GooglePlayAPI, googlePlayAPIName)))
		sections = append(sections, paragraph(t("Установка через sdkmanager:")), m.commandRow(sdkInstallCommand(tc), t("Копировать")))
	}

	sections = append(sections,
		paragraph(tf("Чтобы сборка целилась в API %d, добавьте в config.xml:", rt.GooglePlayAPI)),
		m.commandRow(fmt.Sprintf(`<preference name="android-targetSdkVersion" value="%d" />`, rt.GooglePlayAPI), t("Копировать")),
		widget.NewHyperlink(t("Требования Google Play к targetSdk"), parseURL(googlePlayDocsURL)),
		widget.NewSeparator(),
		sectionTitle(t("Инструменты")),
		infoRow("Node.js", toolchainValue(commandVersion(tc.NodeExe, "--version"), tc.NodeExe, t("не найден — нужен Node.js 20+"))),
		infoRow("npm", toolchainValue(readPackageVersion(npmPackageJSON(tc.NpmJS)), tc.NpmJS, t("не найден рядом с Node.js"))),
		infoRow("Cordova CLI", toolchainValue(readPackageVersion(cordovaPackageJSON(tc.CordovaJS)), tc.CordovaJS, t("не установлен — поставится при первой сборке"))),
		infoRow("JDK", toolchainValue(javaReleaseVersion(tc.JavaHome), tc.JavaHome, t("не найден — нужен JDK 17+"))),
		infoRow("Gradle", toolchainValue("", tc.GradleUserHome, t("по умолчанию, %USERPROFILE%\\.gradle"))),
		infoRow(t("Папка готовых APK"), rt.OutputDir()),
		widget.NewSeparator(),
		sectionTitle("Android SDK"),
		infoRow("SDK", pathOr(tc.SDKHome, t("не найден — задайте ANDROID_HOME"))),
		infoRow(t("Платформы"), joinOr(platforms, t("не найдены"))),
		infoRow("Build-Tools", joinOr(buildTools, t("не найдены"))),
		widget.NewHyperlink(t("Версии Build-Tools"), parseURL(buildToolsDocsURL)),
	)

	if missing := tc.MissingItems(); len(missing) > 0 {
		sections = append(sections,
			widget.NewSeparator(),
			statusRow(false, t("Не хватает: ")+strings.Join(missing, ", ")),
		)
	}
	return sections
}

// languageSelect — переключатель языка интерфейса для окна настроек.
func (m *mainUI) languageSelect() *widget.Select {
	sel := widget.NewSelect(languageTitles(), nil)
	sel.SetSelected(languageTitle(currentLanguage()))
	sel.OnChanged = func(title string) {
		code := languageFromTitle(title)
		if code == currentLanguage() {
			return
		}
		fyne.Do(func() { m.switchLanguage(code) })
	}
	return sel
}

// ---------------------------------------------------------------- помощники окна

func sectionTitle(text string) fyne.CanvasObject {
	return widget.NewLabelWithStyle(text, fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
}

func paragraph(text string) *widget.Label {
	label := widget.NewLabel(text)
	label.Wrapping = fyne.TextWrapWord
	return label
}

// statusRow рисует цветной кружок и текст рядом с ним.
func statusRow(ok bool, text string) fyne.CanvasObject {
	fill := toolchainMissingColor
	if ok {
		fill = toolchainReadyColor
	}
	dot := canvas.NewCircle(fill)
	dotBox := container.NewGridWrap(fyne.NewSize(9, 9), dot)
	label := widget.NewLabel(text)
	label.Wrapping = fyne.TextWrapWord
	return container.NewBorder(nil, nil, container.NewCenter(dotBox), nil, label)
}

// infoRow — строка «параметр — значение».
func infoRow(name, value string) fyne.CanvasObject {
	caption := widget.NewLabel(name)
	caption.Importance = widget.LowImportance
	text := widget.NewLabel(value)
	text.Wrapping = fyne.TextWrapWord
	return container.New(layout.NewGridLayoutWithColumns(2), caption, text)
}

// commandRow — моноширинная строка с кнопкой копирования.
func (m *mainUI) commandRow(text, buttonLabel string) fyne.CanvasObject {
	value := widget.NewLabel(text)
	value.TextStyle = fyne.TextStyle{Monospace: true}
	value.Wrapping = fyne.TextWrapWord
	value.Importance = widget.LowImportance
	copyButton := widget.NewButtonWithIcon(buttonLabel, theme.ContentCopyIcon(), func() {
		m.win.Clipboard().SetContent(text)
	})
	copyButton.Importance = widget.LowImportance
	return container.NewBorder(nil, nil, nil, copyButton, value)
}

func parseURL(raw string) *url.URL {
	parsed, err := url.Parse(raw)
	if err != nil {
		return nil
	}
	return parsed
}

// commandVersion запускает программу и возвращает первую строку вывода.
func commandVersion(exe string, args ...string) string {
	if exe == "" {
		return ""
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, exe, args...)
	cmd.SysProcAttr = rt.HiddenWindow()
	out, err := cmd.Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(strings.SplitN(string(out), "\n", 2)[0])
}

func readPackageVersion(path string) string {
	if path == "" {
		return ""
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	var pkg struct {
		Version string `json:"version"`
	}
	if err := json.Unmarshal(data, &pkg); err != nil {
		return ""
	}
	return strings.TrimSpace(pkg.Version)
}

func javaReleaseVersion(home string) string {
	if home == "" {
		return ""
	}
	data, err := os.ReadFile(filepath.Join(home, "release"))
	if err != nil {
		return ""
	}
	const prefix = "JAVA_VERSION="
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if !strings.HasPrefix(line, prefix) {
			continue
		}
		return strings.Trim(strings.TrimSpace(strings.TrimPrefix(line, prefix)), `"`)
	}
	return ""
}

// npmPackageJSON возвращает package.json установленного npm.
func npmPackageJSON(cli string) string {
	if cli == "" {
		return ""
	}
	return filepath.Join(filepath.Dir(cli), "..", "package.json")
}

// cordovaPackageJSON возвращает package.json установленного Cordova CLI.
func cordovaPackageJSON(cli string) string {
	if cli == "" {
		return ""
	}
	return filepath.Join(filepath.Dir(cli), "..", "package.json")
}

func toolchainValue(version, path, missing string) string {
	if path == "" {
		return missing
	}
	if version == "" {
		return path
	}
	return version + " · " + path
}

func pathOr(value, fallback string) string {
	if strings.TrimSpace(value) == "" {
		return fallback
	}
	return value
}

func joinOr(values []string, empty string) string {
	if len(values) == 0 {
		return empty
	}
	return strings.Join(values, ", ")
}

// ---------------------------------------------------------------- Android SDK

// sdkInstallCommand — готовая команда установки платформы и Build-Tools.
func sdkInstallCommand(tc *deps.Toolchain) string {
	exe := "sdkmanager"
	if tc != nil && tc.SDKHome != "" {
		exe = filepath.Join(tc.SDKHome, "cmdline-tools", "latest", "bin", "sdkmanager")
		if goruntime.GOOS == "windows" {
			exe += ".bat"
		}
	}
	quote := func(value string) string { return `"` + value + `"` }
	return quote(exe) + " " +
		quote(fmt.Sprintf("platforms;android-%d", rt.GooglePlayAPI)) + " " +
		quote(fmt.Sprintf("build-tools;%d.0.0", rt.GooglePlayAPI))
}
