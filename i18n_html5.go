package main

// Переводы диалога «Настройки приложения» (html5_settings.go).
// Ключи — ровно исходные русские строки из кода.
func init() {
	addEN(map[string]string{
		// Заголовки и общие пункты.
		"Настройки приложения":             "Application settings",
		"Настройки приложения: %s %s (%d)": "Application settings: %s %s (%d)",
		"Общее":          "General",
		"Моё приложение": "My app",

		// Подписи полей.
		"ID приложения":      "Application ID",
		"Название":           "Name",
		"Версия":             "Version",
		"Код версии":         "Version code",
		"Автор":              "Author",
		"Сайт":               "Website",
		"Описание":           "Description",
		"Минимальная версия": "Minimum version",
		"Целевая версия":     "Target version",
		"Ориентация":         "Orientation",
		"Разрешённые адреса (URL whitelist)": "Allowed addresses (URL whitelist)",

		// Подсказки.
		"Для публикации в Google Play нужна целевая версия %d или выше.": "Publishing to Google Play requires target version %d or higher.",
		"Через пробел или запятую: http://*/* https://*/*":               "Separate with spaces or commas: http://*/* https://*/*",

		// Иконка и splash.
		"Иконка приложения": "Application icon",
		"Splash-экран":      "Splash screen",
		"Картинки":          "Images",
		"Загрузить":         "Upload",
		"Сбросить":          "Reset",
		"не задана":         "not set",
		"не задан":          "not set",
		"Файл выбран":       "File selected",

		// Кнопки диалога.
		"Сохранить": "Save",
		"Отмена":    "Cancel",

		// Ориентация: значения остаются "default"/"portrait"/"landscape".
		"Как в системе": "System default",
		"Портрет":       "Portrait",
		"Ландшафт":      "Landscape",

		// Ошибки.
		"у Cordova-проекта данные берутся из config.xml в архиве": "Cordova projects take their data from config.xml inside the archive",
		"сначала выберите ZIP-архив":                              "choose a ZIP archive first",
		"код версии должен быть положительным числом":             "version code must be a positive number",
		"укажите название приложения":                             "enter the application name",
		"ID приложения должен выглядеть как com.example.app":      "application ID must look like com.example.app",
		"версия должна выглядеть как 1.0.0":                       "version must look like 1.0.0",
		"минимальная версия Android не может быть выше целевой":   "minimum Android version cannot be higher than the target version",
	})
}
