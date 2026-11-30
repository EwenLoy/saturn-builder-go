package main

// Переводы пользовательских строк окна первой настройки (bootstrap.go).
// Ключи — ровно те русские строки, что стоят в bootstrap.go.
func init() {
	addEN(map[string]string{
		"Не хватает инструментов: %s": "Missing tools: %s",
		"Подготовка к сборке":         "Preparing the build",
		"Для сборки APK нужны Node.js 20+, JDK 17+ и Android SDK с Build-Tools. Cordova CLI программа поставит сама при первой сборке.":         "Building an APK requires Node.js 20+, JDK 17+ and an Android SDK with Build-Tools. The app installs Cordova CLI itself on the first build.",
		"«Установить автоматически» скачает недостающее (нужен интернет, около 600 МБ). Если всё уже скачано — выберите папку с зависимостями.": "\"Install automatically\" downloads what is missing (an internet connection is required, about 600 MB). If everything is already downloaded, choose the folder with the dependencies.",
		"Не найдено:":                    "Not found:",
		"Установить автоматически":       "Install automatically",
		"Выбрать папку…":                 "Choose folder…",
		"Позже":                          "Later",
		"Первая настройка":               "Initial setup",
		"Выберите папку с зависимостями": "Choose the dependencies folder",
		"папка не найдена: %s":           "folder not found: %s",
		"в папке %s не найдены: %s\n\nПодойдёт папка с каталогами toolchains/node, toolchains/jdk, toolchains/gradle и android-sdk — или node, jdk, gradle в стиле прежней версии.": "not found in %s: %s\n\nPoint to a folder containing toolchains/node, toolchains/jdk, toolchains/gradle and android-sdk — or legacy-style node, jdk, gradle.",
		"Папка зависимостей: %s":                         "Dependencies folder: %s",
		"Инструменты найдены: Node.js, JDK, Android SDK": "Tools found: Node.js, JDK, Android SDK",
		"Подготовка…":                                    "Preparing…",
		"Отмена":                                         "Cancel",
		"Установка зависимостей":                         "Installing dependencies",
		"Остановка установки…":                           "Stopping the installation…",
		"Готово: все инструменты на месте":               "Done: all tools are in place",
		"Зависимости установлены: %s":                    "Dependencies installed: %s",
		"Установка завершена, но не хватает: %s":         "Installation finished, but still missing: %s",
		"После установки не хватает: %s":                 "Still missing after installation: %s",
		"Установка прервана":                             "Installation interrupted",
		"Установка зависимостей прервана":                "Dependency installation interrupted",
		"Ошибка: %s":                                     "Error: %s",
		"ОШИБКА установки зависимостей: %s":              "DEPENDENCY INSTALLATION ERROR: %s",
		"Закрыть": "Close",
	})
}
