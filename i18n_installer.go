package main

// Английские переводы строк автоматической установки зависимостей.
// Ключ — ровно исходная русская строка из installer.go.
func init() {
	addEN(map[string]string{
		// Общий прогресс и ошибка платформы.
		"автоматическая установка не поддерживается для %s/%s": "automatic installation is not supported for %s/%s",
		"Все зависимости готовы":                               "All dependencies are ready",

		// Node.js.
		"Node.js уже установлен: %s":                        "Node.js is already installed: %s",
		"Node.js уже установлен":                            "Node.js is already installed",
		"Распаковка Node.js…":                               "Extracting Node.js…",
		"Распаковка Node.js в %s":                           "Extracting Node.js to %s",
		"Node.js распакован, но исполняемый файл не найден": "Node.js was extracted, but the executable was not found",
		"Node.js установлен":                                "Node.js installed",

		// JDK.
		"JDK уже установлен: %s":            "JDK is already installed: %s",
		"JDK уже установлен":                "JDK is already installed",
		"Распаковка JDK…":                   "Extracting JDK…",
		"Распаковка JDK в %s":               "Extracting JDK to %s",
		"JDK распакован, но java не найден": "JDK was extracted, but java was not found",
		"JDK установлен":                    "JDK installed",

		// Android SDK.
		"Android SDK уже готов: %s":                 "Android SDK is already set up: %s",
		"Android SDK уже установлен":                "Android SDK is already installed",
		"Распаковка cmdline-tools…":                 "Extracting cmdline-tools…",
		"Распаковка cmdline-tools в %s":             "Extracting cmdline-tools to %s",
		"Запись лицензий Android SDK":               "Writing Android SDK licenses",
		"Компоненты Android SDK уже установлены":    "Android SDK components are already installed",
		"Android SDK готов":                         "Android SDK is ready",
		"Установка компонентов Android SDK…":        "Installing Android SDK components…",
		"Android SDK установлен":                    "Android SDK installed",
		"Android SDK установлен в %s":               "Android SDK installed to %s",
		"Принятие лицензий Android SDK…":            "Accepting Android SDK licenses…",
		"Предупреждение: sdkmanager --licenses: %v": "Warning: sdkmanager --licenses: %v",
		"Установка %s…":                             "Installing %s…",
		"Установка компонента Android SDK: %s":      "Installing Android SDK component: %s",
		"sdkmanager не найден после распаковки":     "sdkmanager was not found after extraction",
		"для sdkmanager нужен JDK":                  "sdkmanager requires a JDK",

		// Gradle.
		"Gradle уже установлен: %s": "Gradle is already installed: %s",
		"Gradle уже установлен":     "Gradle is already installed",
		"Распаковка Gradle…":        "Extracting Gradle…",
		"Распаковка Gradle в %s":    "Extracting Gradle to %s",
		"Gradle установлен":         "Gradle installed",

		// Cordova CLI.
		"Cordova CLI уже установлен: %s":                           "Cordova CLI is already installed: %s",
		"Cordova CLI уже установлен":                               "Cordova CLI is already installed",
		"Node.js не найден: без него нельзя поставить Cordova CLI": "Node.js was not found; Cordova CLI cannot be installed without it",
		"Установка Cordova CLI…":                                   "Installing Cordova CLI…",
		"Cordova CLI установлен":                                   "Cordova CLI installed",

		// Загрузка архивов.
		"Повтор загрузки %s (%d/5)…": "Retrying download of %s (%d/5)…",
		"Скачано: %s":                "Downloaded: %s",
		"Ошибка загрузки %s: %v":     "Download failed for %s: %v",
		"не удалось скачать %s":      "failed to download %s",
		"сервер ответил %s":          "server responded with %s",
		"Скачивание %s…":             "Downloading %s…",
		"Скачивание %s… %d%%":        "Downloading %s… %d%%",
		"Скачивание %s… %d МБ":       "Downloading %s… %d MB",

		// Работа с архивами.
		"неизвестный формат архива: %s":  "unknown archive format: %s",
		"недопустимый путь в архиве: %s": "invalid path in archive: %s",
	})
}
