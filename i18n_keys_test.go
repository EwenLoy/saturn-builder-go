package main

import (
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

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
