package main

// Английские строки окна настроек: ключ — ровно та русская строка,
// что стоит в settings.go, с теми же «…», регистром и %-глаголами.
func init() {
	addEN(map[string]string{
		"Проверить снова":    "Check again",
		"Папка SDK":          "SDK folder",
		"Папка зависимостей": "Dependencies folder",
		"Закрыть":            "Close",

		"Android SDK не найден. Установите его или задайте ANDROID_HOME.": "Android SDK not found. Install it or set ANDROID_HOME.",
		"Настройки и требования Google Play":                              "Settings and Google Play requirements",

		"Интерфейс":       "Interface",
		"Язык интерфейса": "Interface language",

		"Требования Google Play": "Google Play requirements",
		"targetSdk не ниже %d (%s) — для новых приложений и обновлений с %s.":                               "targetSdk must be at least %d (%s) for new apps and updates from %s.",
		"Публикуются только Android App Bundle (.aab); библиотеки должны поддерживать 64 бита (arm64-v8a).": "Only Android App Bundle (.aab) is published; libraries must support 64-bit (arm64-v8a).",
		"31 августа 2026": "August 31, 2026",

		"Платформа android-%d установлена.":                                             "Platform android-%d is installed.",
		"Платформа android-%d не установлена — собрать приложение под %s не получится.": "Platform android-%d is not installed — the app cannot be built for %s.",
		"Установка через sdkmanager:":                                                   "Install with sdkmanager:",
		"Копировать": "Copy",
		"Чтобы сборка целилась в API %d, добавьте в config.xml:": "To build against API %d, add this to config.xml:",
		"Требования Google Play к targetSdk":                     "Google Play targetSdk requirements",

		"Инструменты":                                  "Tools",
		"не найден — нужен Node.js 20+":                "not found — Node.js 20+ required",
		"не найден рядом с Node.js":                    "not found next to Node.js",
		"не установлен — поставится при первой сборке": "not installed — will be installed on the first build",
		"не найден — нужен JDK 17+":                    "not found — JDK 17+ required",
		"по умолчанию, %USERPROFILE%\\.gradle":         "default, %USERPROFILE%\\.gradle",
		"Папка готовых APK":                            "Finished APK folder",

		"не найден — задайте ANDROID_HOME": "not found — set ANDROID_HOME",
		"Платформы":          "Platforms",
		"не найдены":         "none found",
		"Версии Build-Tools": "Build-Tools versions",

		"Не хватает: ": "Missing: ",
	})
}
