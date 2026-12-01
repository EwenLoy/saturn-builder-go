package main

import (
	"strings"

	"fyne.io/fyne/v2"

	"github.com/EwenLoy/saturn-builder-go/lang"
)

// t переводит готовую строку на текущий язык интерфейса.
func t(text string) string { return lang.T(text) }

// tf переводит строку-шаблон и подставляет аргументы.
func tf(format string, args ...any) string { return lang.TF(format, args...) }

// currentLanguage возвращает код текущего языка.
func currentLanguage() string { return lang.Current() }

// setCurrentLanguage переключает язык интерфейса.
func setCurrentLanguage(code string) { lang.Set(code) }

// languageTitles — пункты переключателя языка.
func languageTitles() []string { return lang.Titles() }

// languageFromTitle переводит пункт переключателя в код языка.
func languageFromTitle(title string) string { return lang.FromTitle(title) }

// languageTitle возвращает пункт переключателя для кода языка.
func languageTitle(code string) string { return lang.Title(code) }

// loadLanguagePreference читает сохранённый язык интерфейса.
func loadLanguagePreference(a fyne.App) {
	code := strings.TrimSpace(a.Preferences().String(lang.PrefKey))
	if code == "" {
		return
	}
	setCurrentLanguage(code)
}

// saveLanguagePreference запоминает выбранный язык интерфейса.
func saveLanguagePreference(a fyne.App, code string) {
	a.Preferences().SetString(lang.PrefKey, code)
}
