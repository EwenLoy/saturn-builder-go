package main

import (
	"fmt"
	"strings"
	"sync/atomic"

	"fyne.io/fyne/v2"
)

// Локализация интерфейса: русский — исходный язык, английский подставляется
// из словаря enDict. Ключи словаря — ровно те русские строки, что стоят в
// коде, поэтому перевод можно дописывать постепенно, без правки логики.
const (
	languagePrefKey = "language"
	languageRU      = "ru"
	languageEN      = "en"
)

// uiLanguage хранит текущий язык; читается из фоновых горутин сборки.
var uiLanguage atomic.Value

// enDict заполняется через addEN из i18n_*.go в init().
var enDict = map[string]string{}

func init() {
	uiLanguage.Store(languageRU)
}

// addEN добавляет переводы; вызывается из init() файлов i18n_*.go.
func addEN(dict map[string]string) {
	for ru, en := range dict {
		enDict[ru] = en
	}
}

// currentLanguage возвращает код текущего языка интерфейса.
func currentLanguage() string {
	lang, _ := uiLanguage.Load().(string)
	if lang == "" {
		return languageRU
	}
	return lang
}

// setCurrentLanguage переключает язык интерфейса.
func setCurrentLanguage(lang string) {
	if lang != languageEN {
		lang = languageRU
	}
	uiLanguage.Store(lang)
}

// t переводит готовую строку.
func t(text string) string {
	if currentLanguage() != languageEN {
		return text
	}
	if translated, ok := enDict[text]; ok && translated != "" {
		return translated
	}
	return text
}

// tf переводит строку-шаблон и подставляет аргументы.
func tf(format string, args ...any) string {
	return fmt.Sprintf(t(format), args...)
}

// languageTitles — пункты переключателя языка.
func languageTitles() []string {
	return []string{"Русский", "English"}
}

// languageFromTitle переводит пункт переключателя в код языка.
func languageFromTitle(title string) string {
	if strings.EqualFold(strings.TrimSpace(title), "English") {
		return languageEN
	}
	return languageRU
}

// languageTitle возвращает пункт переключателя для кода языка.
func languageTitle(lang string) string {
	if lang == languageEN {
		return "English"
	}
	return "Русский"
}

// loadLanguagePreference читает сохранённый язык интерфейса.
func loadLanguagePreference(a fyne.App) {
	lang := strings.TrimSpace(a.Preferences().String(languagePrefKey))
	if lang == "" {
		return
	}
	setCurrentLanguage(lang)
}

// saveLanguagePreference запоминает выбранный язык интерфейса.
func saveLanguagePreference(a fyne.App, lang string) {
	a.Preferences().SetString(languagePrefKey, lang)
}
