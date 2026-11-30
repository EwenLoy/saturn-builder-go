package main

import (
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

func TestTranslationRussianIsIdentity(tt *testing.T) {
	setCurrentLanguage(languageRU)
	defer setCurrentLanguage(languageRU)

	text := dropPromptTitle
	if got := t(text); got != text {
		tt.Fatalf("в русском режиме строка изменилась: %q", got)
	}
	if got := t("строка, которой нет в словаре"); got != "строка, которой нет в словаре" {
		tt.Fatalf("незнакомую строку нельзя менять: %q", got)
	}
	if got := tf("Скачано: %s", "node.zip"); got != "Скачано: node.zip" {
		tt.Fatalf("подстановка в русском режиме: %q", got)
	}
}

func TestTranslationEnglish(tt *testing.T) {
	setCurrentLanguage(languageEN)
	defer setCurrentLanguage(languageRU)

	got := t(dropPromptTitle)
	if got == dropPromptTitle {
		tt.Fatalf("нет английского перевода для %q", dropPromptTitle)
	}
	if strings.Contains(got, "Перетащите") {
		tt.Fatalf("перевод остался русским: %q", got)
	}

	formatted := tf("Скачано: %s", "node.zip")
	if !strings.Contains(formatted, "node.zip") || strings.Contains(formatted, "%s") {
		tt.Fatalf("шаблон переведён неверно: %q", formatted)
	}
	if formatted == "Скачано: node.zip" {
		tt.Fatalf("шаблон не переведён: %q", formatted)
	}
}

func TestEnglishDictionaryValues(tt *testing.T) {
	if len(enDict) < 100 {
		tt.Fatalf("словарь подозрительно мал: %d строк", len(enDict))
	}
	for ru, en := range enDict {
		if strings.TrimSpace(ru) == "" {
			tt.Error("пустой ключ в словаре")
		}
		if strings.TrimSpace(en) == "" {
			tt.Errorf("пустой перевод для %q", ru)
		}
		if strings.Count(ru, "%") != strings.Count(en, "%") {
			tt.Errorf("число %%-глаголов не совпадает: %q → %q", ru, en)
		}
	}
}

func TestLanguageSwitch(tt *testing.T) {
	defer setCurrentLanguage(languageRU)
	for _, title := range languageTitles() {
		code := languageFromTitle(title)
		if got := languageFromTitle(languageTitle(code)); got != code {
			tt.Fatalf("%q → %q → %q", title, code, got)
		}
		setCurrentLanguage(code)
		if currentLanguage() != code {
			tt.Fatalf("язык не переключился на %q, получили %q", code, currentLanguage())
		}
	}
	setCurrentLanguage("xx")
	if currentLanguage() != languageRU {
		tt.Fatalf("неизвестный язык должен сбрасываться в русский: %q", currentLanguage())
	}
}

// translationCall находит вызовы t("…"), tf("…"), logLocalized("…").
var translationCall = regexp.MustCompile(`(?:^|[^\w.])(?:t|tf|logLocalized)\(\s*("(?:[^"\\]|\\.)*")`)

// TestEveryTranslationHasEntry проверяет, что каждая строка, обёрнутая в t/tf,
// есть в английском словаре: иначе интерфейс на английском останется русским.
func TestEveryTranslationHasEntry(tt *testing.T) {
	files, err := filepath.Glob("*.go")
	if err != nil {
		tt.Fatal(err)
	}
	missing := 0
	for _, file := range files {
		name := filepath.Base(file)
		if strings.HasSuffix(name, "_test.go") {
			continue
		}
		data, readErr := os.ReadFile(file)
		if readErr != nil {
			tt.Fatalf("не читается %s: %v", name, readErr)
		}
		for _, match := range translationCall.FindAllStringSubmatch(string(data), -1) {
			key, unquoteErr := strconv.Unquote(match[1])
			if unquoteErr != nil {
				continue
			}
			if _, ok := enDict[key]; !ok {
				missing++
				tt.Errorf("%s: нет перевода для %q", name, key)
			}
		}
	}
	if missing > 0 {
		tt.Fatalf("без перевода осталось строк: %d", missing)
	}
}

// TestDynamicTranslationKeys — строки, которые подставляются в t() через
// переменные, тоже должны быть переведены.
func TestDynamicTranslationKeys(tt *testing.T) {
	setCurrentLanguage(languageEN)
	defer setCurrentLanguage(languageRU)

	keys := []string{
		dropPromptTitle, dropPromptSubtitle, dropActiveTitle, dropActiveSubtitle,
		googlePlayAPISince,
	}
	for _, bt := range buildTypes {
		keys = append(keys, bt.title)
	}
	for _, option := range orientationOptions {
		keys = append(keys, option.Title)
	}
	for _, key := range keys {
		if t(key) == key {
			tt.Errorf("нет перевода для %q", key)
		}
	}
}
