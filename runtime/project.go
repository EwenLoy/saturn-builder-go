package runtime

import (
	"archive/zip"
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// ---------------------------------------------------------------- архивы

// removeProjectTree удаляет старый каталог проекта. Сначала обычное удаление;
// если файлы помечены «только чтение» (частое наследие Windows-сборки),
// снимаем атрибуты и пробуем ещё раз.
func removeProjectTree(root string) error {
	if !DirExists(root) {
		return nil
	}
	if err := os.RemoveAll(root); err == nil {
		return nil
	}
	_ = filepath.WalkDir(root, func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if entry.IsDir() {
			_ = os.Chmod(path, 0o777)
		} else {
			_ = os.Chmod(path, 0o666)
		}
		return nil
	})
	return os.RemoveAll(root)
}

// nextProjectRoot ищет соседний каталог, который ещё не занят.
func nextProjectRoot(base string) string {
	for attempt := 1; attempt <= 100; attempt++ {
		candidate := base + "-" + strconv.Itoa(attempt+1)
		if err := removeProjectTree(candidate); err == nil {
			return candidate
		}
	}
	return base + "-" + strconv.FormatInt(time.Now().UnixNano(), 10)
}

func PrepareProject(ctx context.Context, zipPath string) (string, Meta, error) {
	var meta Meta
	stem := strings.TrimSuffix(filepath.Base(zipPath), filepath.Ext(zipPath))
	root := filepath.Join(WorkDir(), Sanitize(stem)+"-"+ShortHash(zipPath))
	if err := removeProjectTree(root); err != nil {
		// На Windows старый каталог может держать Gradle/antivirus: не валим
		// загрузку архива, а берём соседний свободный каталог.
		root = nextProjectRoot(root)
	}
	if err := os.MkdirAll(root, 0o755); err != nil {
		return "", meta, err
	}
	raw := filepath.Join(root, "raw")
	if err := extractZip(ctx, zipPath, raw); err != nil {
		return "", meta, err
	}

	switch {
	case FileExists(filepath.Join(raw, "config.xml")):
		if err := moveContents(raw, root); err != nil {
			return "", meta, err
		}
		_ = os.RemoveAll(raw)
		meta, err := readCordovaMeta(filepath.Join(root, "config.xml"))
		if err != nil {
			return "", meta, err
		}
		meta.Cordova = true
		meta.Root = root
		return root, meta, nil
	case FileExists(filepath.Join(raw, "index.html")):
		if err := os.Rename(raw, filepath.Join(root, "www")); err != nil {
			return "", meta, err
		}
		meta = html5Meta(stem)
		meta.Root = root
		return root, meta, nil
	}
	return "", meta, errors.New(t("в архиве нет index.html или config.xml — это не HTML5/Cordova проект"))
}

func extractZip(ctx context.Context, zipPath, dst string) error {
	reader, err := zip.OpenReader(zipPath)
	if err != nil {
		return fmt.Errorf(t("не удалось открыть ZIP: %w"), err)
	}
	defer reader.Close()
	if len(reader.File) == 0 {
		return errors.New(t("архив пуст"))
	}
	prefix := commonPrefix(reader.File)

	if err := os.MkdirAll(dst, 0o755); err != nil {
		return err
	}
	cleanDst := filepath.Clean(dst) + string(os.PathSeparator)
	for _, file := range reader.File {
		if err := ctx.Err(); err != nil {
			return err
		}
		full, ok := zipEntryName(file)
		if !ok {
			return fmt.Errorf(t("недопустимый путь в архиве: %s"), file.Name)
		}
		if file.FileInfo().IsDir() || file.Mode()&os.ModeSymlink != 0 {
			continue
		}
		name := strings.Trim(strings.TrimPrefix(full, prefix), "/")
		if name == "" || strings.HasPrefix(name, "__MACOSX") {
			continue
		}
		target := filepath.Join(dst, filepath.FromSlash(name))
		if !strings.HasPrefix(target, cleanDst) {
			return fmt.Errorf(t("недопустимый путь в архиве: %s"), file.Name)
		}
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		if err := extractFile(file, target); err != nil {
			return err
		}
	}
	return nil
}

func extractFile(file *zip.File, target string) error {
	source, err := file.Open()
	if err != nil {
		return err
	}
	defer source.Close()
	out, err := os.Create(target)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, source); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}

// zipEntryName проверяет запись архива и возвращает её путь без ведущих слэшей.
func zipEntryName(file *zip.File) (string, bool) {
	name := strings.Trim(strings.ReplaceAll(file.Name, "\\", "/"), "/")
	if name == "" || strings.Contains(name, ":") {
		return "", false
	}
	for _, part := range strings.Split(name, "/") {
		if part == ".." {
			return "", false
		}
	}
	return name, true
}

// commonPrefix возвращает общий верхний каталог архива, если он есть.
func commonPrefix(files []*zip.File) string {
	prefix := ""
	for _, file := range files {
		if file.FileInfo().IsDir() {
			continue
		}
		name, ok := zipEntryName(file)
		if !ok || strings.HasPrefix(name, "__MACOSX") {
			continue
		}
		index := strings.Index(name, "/")
		if index < 0 {
			return ""
		}
		head := name[:index]
		if prefix == "" {
			prefix = head
		} else if prefix != head {
			return ""
		}
	}
	if prefix == "" {
		return ""
	}
	return prefix + "/"
}

func moveContents(src, dst string) error {
	entries, err := os.ReadDir(src)
	if err != nil {
		return err
	}
	for _, entry := range entries {
		if err := os.Rename(filepath.Join(src, entry.Name()), filepath.Join(dst, entry.Name())); err != nil {
			return err
		}
	}
	return nil
}

type xmlPreference struct {
	Name  string `xml:"name,attr"`
	Value string `xml:"value,attr"`
}

type xmlPlatform struct {
	Name        string          `xml:"name,attr"`
	Preferences []xmlPreference `xml:"preference"`
}

type widgetXML struct {
	ID          string          `xml:"id,attr"`
	Version     string          `xml:"version,attr"`
	Code        string          `xml:"android-versionCode,attr"`
	Name        string          `xml:"name"`
	Preferences []xmlPreference `xml:"preference"`
	Platforms   []xmlPlatform   `xml:"platform"`
}

func readCordovaMeta(path string) (Meta, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Meta{}, err
	}
	var widget widgetXML
	if err := xml.Unmarshal(data, &widget); err != nil {
		return Meta{}, fmt.Errorf(t("config.xml не читается: %w"), err)
	}
	if strings.TrimSpace(widget.ID) == "" {
		return Meta{}, errors.New(t("в config.xml нет id приложения"))
	}
	meta := Meta{
		ID:      strings.TrimSpace(widget.ID),
		Name:    strings.TrimSpace(widget.Name),
		Version: strings.TrimSpace(widget.Version),
	}
	if meta.Name == "" {
		meta.Name = meta.ID
	}
	if meta.Version == "" {
		meta.Version = "1.0.0"
	}
	preferences := append([]xmlPreference(nil), widget.Preferences...)
	for _, platform := range widget.Platforms {
		if platform.Name == "android" {
			preferences = append(preferences, platform.Preferences...)
		}
	}
	for _, preference := range preferences {
		value := strings.TrimSpace(preference.Value)
		switch preference.Name {
		case "android-targetSdkVersion":
			if number, err := strconv.Atoi(value); err == nil {
				meta.TargetSDK = number
			}
		case "android-minSdkVersion":
			if number, err := strconv.Atoi(value); err == nil {
				meta.MinSDK = number
			}
		}
	}
	meta.Code, _ = strconv.Atoi(strings.TrimSpace(widget.Code))
	if meta.Code <= 0 {
		meta.Code = 1
	}
	return meta, nil
}

func html5Meta(stem string) Meta {
	name := strings.TrimSpace(stem)
	if name == "" {
		name = "App"
	}
	slug := Sanitize(name)
	if slug == "" {
		slug = "app"
	}
	id := "com.example." + strings.ReplaceAll(slug, "-", "")
	if !IDPattern.MatchString(id) {
		id = "com.example.myapp"
	}
	return Meta{
		Name:        name,
		ID:          id,
		Version:     "1.0.0",
		Code:        1,
		MinSDK:      DefaultMinSDK,
		TargetSDK:   GooglePlayAPI,
		Orientation: DefaultOrientation,
		Whitelist:   DefaultWhitelist,
	}
}

// whitelistHosts разбирает список разрешённых адресов по пробелам и запятым.
func whitelistHosts(value string) []string {
	fields := strings.FieldsFunc(value, func(r rune) bool {
		return r == ' ' || r == ',' || r == ';' || r == '\n' || r == '\t'
	})
	hosts := make([]string, 0, len(fields))
	for _, field := range fields {
		if trimmed := strings.TrimSpace(field); trimmed != "" {
			hosts = append(hosts, trimmed)
		}
	}
	if len(hosts) == 0 {
		hosts = append(hosts, "http://*/*", "https://*/*")
	}
	return hosts
}

// writeHTML5Project собирает config.xml и переносит иконку со splash-экраном.
func writeHTML5Project(root string, meta Meta) error {
	if err := os.MkdirAll(filepath.Join(root, "www"), 0o755); err != nil {
		return err
	}

	var builder strings.Builder
	builder.WriteString("<?xml version='1.0' encoding='utf-8'?>\n")
	builder.WriteString(fmt.Sprintf(
		"<widget id=\"%s\" version=\"%s\" android-versionCode=\"%d\" xmlns=\"http://www.w3.org/ns/widgets\" xmlns:cdv=\"http://cordova.apache.org/ns/1.0\">\n",
		Escape(meta.ID), Escape(meta.Version), MetaCode(meta.Code)))
	builder.WriteString("  <name>" + Escape(meta.Name) + "</name>\n")
	if meta.Description != "" {
		builder.WriteString("  <description>" + Escape(meta.Description) + "</description>\n")
	}
	if meta.Author != "" || meta.Email != "" || meta.Website != "" {
		builder.WriteString(fmt.Sprintf("  <author email=\"%s\" href=\"%s\">%s</author>\n",
			Escape(meta.Email), Escape(meta.Website), Escape(meta.Author)))
	}
	builder.WriteString("  <content src=\"index.html\" />\n")
	for _, host := range whitelistHosts(meta.Whitelist) {
		builder.WriteString(fmt.Sprintf("  <access origin=\"%s\" />\n", Escape(host)))
		builder.WriteString(fmt.Sprintf("  <allow-navigation href=\"%s\" />\n", Escape(host)))
		builder.WriteString(fmt.Sprintf("  <allow-intent href=\"%s\" />\n", Escape(host)))
	}
	builder.WriteString(fmt.Sprintf("  <preference name=\"android-minSdkVersion\" value=\"%d\" />\n", MetaMinSDK(meta.MinSDK)))
	builder.WriteString(fmt.Sprintf("  <preference name=\"android-targetSdkVersion\" value=\"%d\" />\n", MetaTargetSDK(meta.TargetSDK)))
	builder.WriteString(fmt.Sprintf("  <preference name=\"Orientation\" value=\"%s\" />\n", Escape(OrientationValue(meta.Orientation))))
	builder.WriteString("  <preference name=\"Fullscreen\" value=\"false\" />\n")

	if icon := copyImage(meta.IconPath, filepath.Join(root, "icon.png")); icon != "" {
		builder.WriteString("  <icon src=\"icon.png\" />\n")
	}
	if splash := copyImage(meta.SplashPath, filepath.Join(root, "splash.png")); splash != "" {
		// Cordova Android 12+ рисует заставку через Android 12 SplashScreen API.
		builder.WriteString(fmt.Sprintf("  <preference name=\"AndroidWindowSplashScreenAnimatedIcon\" value=\"%s\" />\n", Escape(splash)))
	}
	builder.WriteString("</widget>\n")

	if err := os.WriteFile(filepath.Join(root, "config.xml"), []byte(builder.String()), 0o644); err != nil {
		return err
	}
	return ensurePackageJSON(root)
}
