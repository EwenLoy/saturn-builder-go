package main

// Английские строки главного окна: ключ — ровно та русская строка, что стоит
// в main.go, с теми же «…», регистром, пробелами и %-глаголами.
func init() {
	addEN(map[string]string{
		// Типы сборки (обёрнуты в местах использования: t(bt.title)).
		"Отладочный APK":             "Debug APK",
		"Неподписанный релиз APK":    "Unsigned release APK",
		"Неподписанный AAB":          "Unsigned AAB",
		"Подписанный отладочный APK": "Signed debug APK",
		"Подписанный релиз APK":      "Signed release APK",
		"Подписанный AAB":            "Signed AAB",

		// Шапка и панель выбора архива.
		"APK из ZIP-архива HTML5 / Cordova": "APK from an HTML5 / Cordova ZIP",
		"Настроить":                         "Set up",
		"Проверить":                         "Check",
		"Папка APK":                         "APK folder",
		"Настройки приложения":              "App settings",
		"Файл…":                             "File…",
		"Пароль хранилища":                  "Keystore password",
		"Пароль ключа":                      "Key password",
		"Подпись сборки":                    "Build signing",
		"Отмена":                            "Cancel",
		"Собрать":                           "Build",
		"Тип сборки":                        "Build type",
		"Приложение":                        "App",
		"Копировать":                        "Copy",
		"Сохранить":                         "Save",
		"Очистить":                          "Clear",
		"Журнал":                            "Log",
		"Инструменты готовы":                "Tools ready",
		"Не хватает: %s":                    "Missing: %s",

		// Файловые диалоги.
		"Выберите ZIP-архив проекта": "Select a project ZIP archive",
		"ZIP-архивы":            "ZIP archives",
		"Выберите файл подписи": "Select a signing file",
		"Сохранить журнал":      "Save log",
		"Журнал сборки":         "Build log",

		// Сообщения журнала.
		"перетащите ZIP-архив проекта: нужен файл с расширением .zip": "drop a project ZIP archive: a file with the .zip extension is required",
		"Архив: %s":                                    "Archive: %s",
		"ОШИБКА: %s":                                   "ERROR: %s",
		"Файл загружен: %s":                            "File loaded: %s",
		"Проект: Cordova · config.xml":                 "Project: Cordova · config.xml",
		"Проект: HTML5 · index.html":                   "Project: HTML5 · index.html",
		"Приложение: %s · %s · версия %s (%d)":         "App: %s · %s · version %s (%d)",
		"--- сборка: %s":                               "--- build: %s",
		"Сборка отменена пользователем":                "Build cancelled by user",
		"Готово: %s":                                   "Done: %s",
		"Установка Cordova CLI…":                       "Installing Cordova CLI…",
		"Подготовка config.xml…":                       "Preparing config.xml…",
		"Подготовка Android-платформы…":                "Preparing the Android platform…",
		"Сборка (%s)…":                                 "Building (%s)…",
		"Установка Cordova CLI в %s (нужен интернет)…": "Installing Cordova CLI into %s (internet connection required)…",

		// Подписи и сводка по проекту.
		"Cordova-проект: config.xml из архива. Данные берутся из него.": "Cordova project: config.xml from the archive. App data is taken from it.",
		"HTML5-проект: index.html в корне архива.":                      "HTML5 project: index.html in the archive root.",
		"%s\n%s · версия %s (%d)":                                       "%s\n%s · version %s (%d)",
		"%s\n%s · %s (%d)\nAndroid %d…%d":                               "%s\n%s · %s (%d)\nAndroid %d…%d",

		// Диалоги.
		"Идёт работа": "Work in progress",
		"Сборка или распаковка ещё выполняется. Прервать и закрыть программу?": "A build or extraction is still running. Interrupt it and close the program?",
		"Ошибка":           "Error",
		"Понятно":          "OK",
		"Открыть папку":    "Open folder",
		"Копировать путь":  "Copy path",
		"Сборка успешна":   "Build succeeded",
		"Файл собран:":     "File built:",
		"Сборка завершена": "Build complete",
		"Закрыть":          "Close",
		"Если есть желание — поддержите проект.\nНаведите камеру на QR-код и скажите спасибо.": "If you like, please support the project.\nPoint your camera at the QR code and say thanks.",

		// Проверки перед сборкой.
		"сначала выберите ZIP-архив":                                "select a ZIP archive first",
		"укажите название приложения":                               "enter the app name",
		"ID приложения должен выглядеть как com.example.app":        "the app ID should look like com.example.app",
		"версия должна выглядеть как 1.0.0":                         "the version should look like 1.0.0",
		"код версии должен быть положительным числом":               "the version code must be a positive number",
		"выберите существующий файл .keystore или .jks для подписи": "select an existing .keystore or .jks file for signing",
		"заполните alias и пароль хранилища":                        "fill in the alias and the keystore password",

		// Инструменты.
		"Node.js не найден. Установите Node.js 20+ или верните каталог зависимостей.": "Node.js not found. Install Node.js 20+ or restore the dependencies folder.",
		"JDK не найден. Установите JDK 17+ или задайте JAVA_HOME.":                    "JDK not found. Install JDK 17+ or set JAVA_HOME.",
		"Android SDK не найден. Задайте ANDROID_HOME с platforms и build-tools.":      "Android SDK not found. Set ANDROID_HOME with platforms and build-tools.",
		"Node.js не найден: без него нельзя установить Cordova CLI":                   "Node.js not found: Cordova CLI cannot be installed without it",
		"npm не найден рядом с Node.js":                                               "npm not found next to Node.js",
		"не удалось установить Cordova CLI: %w":                                       "failed to install Cordova CLI: %w",
		"Cordova CLI установлен, но файл запуска не найден":                           "Cordova CLI was installed, but its launcher file was not found",

		// Архивы и готовый файл.
		"в архиве нет index.html или config.xml — это не HTML5/Cordova проект": "the archive has no index.html or config.xml — this is not an HTML5/Cordova project",
		"не удалось открыть ZIP: %w":                                           "failed to open the ZIP: %w",
		"архив пуст": "the archive is empty",
		"недопустимый путь в архиве: %s":                 "invalid path in the archive: %s",
		"config.xml не читается: %w":                     "config.xml cannot be read: %w",
		"в config.xml нет id приложения":                 "config.xml has no app id",
		"готовый файл не найден: смотрите журнал сборки": "built file not found: see the build log",
	})
}
