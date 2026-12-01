// Package lang хранит переводы интерфейса и переключает язык.
//
// Английские переводы лежат в en.json и вшиваются в исполняемый файл.
package lang

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"strings"
	"sync/atomic"
)

const (
	// PrefKey — ключ настройки Fyne, где хранится выбранный язык.
	PrefKey = "language"
	// RU и EN — коды поддерживаемых языков.
	RU = "ru"
	EN = "en"

	langConfig = "en.json"
)

// langJSON — содержимое конфигурации переводов, вшитое в исполняемый файл.
//
//go:embed en.json
var langJSON []byte

// uiLanguage хранит текущий язык; читается из фоновых горутин сборки.
var uiLanguage atomic.Value

// enDict — разобранная конфигурация переводов.
var enDict = map[string]string{}

func init() {
	uiLanguage.Store(RU)
	dict, err := parseTranslations(langJSON)
	if err != nil {
		panic("переводы: " + err.Error())
	}
	enDict = dict
}

// parseTranslations разбирает JSON-конфигурацию переводов.
func parseTranslations(data []byte) (map[string]string, error) {
	var dict map[string]string
	if err := json.Unmarshal(data, &dict); err != nil {
		return nil, fmt.Errorf("%s: %w", langConfig, err)
	}
	return dict, nil
}

// Current возвращает код текущего языка интерфейса.
func Current() string {
	code, _ := uiLanguage.Load().(string)
	if code == "" {
		return RU
	}
	return code
}

// Set переключает язык интерфейса.
func Set(code string) {
	if code != EN {
		code = RU
	}
	uiLanguage.Store(code)
}

// T переводит готовую строку.
func T(text string) string {
	if Current() != EN {
		return text
	}
	if translated, ok := enDict[text]; ok && translated != "" {
		return translated
	}
	return text
}

// TF переводит строку-шаблон и подставляет аргументы.
func TF(format string, args ...any) string {
	return fmt.Sprintf(T(format), args...)
}

// Titles возвращает пункты переключателя языка.
func Titles() []string {
	return []string{"Русский", "English"}
}

// FromTitle переводит пункт переключателя в код языка.
func FromTitle(title string) string {
	if strings.EqualFold(strings.TrimSpace(title), "English") {
		return EN
	}
	return RU
}

// Title возвращает пункт переключателя для кода языка.
func Title(code string) string {
	if code == EN {
		return "English"
	}
	return "Русский"
}
