package main

import (
	"archive/zip"
	"bytes"
	"context"
	"image"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func makeZip(t *testing.T, path string, entries map[string]string) {
	t.Helper()
	file, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	writer := zip.NewWriter(file)
	names := make([]string, 0, len(entries))
	for name := range entries {
		names = append(names, name)
	}
	for _, name := range names {
		entry, err := writer.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := entry.Write([]byte(entries[name])); err != nil {
			t.Fatal(err)
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestExtractZipStripsSingleRoot(t *testing.T) {
	dir := t.TempDir()
	archive := filepath.Join(dir, "app.zip")
	makeZip(t, archive, map[string]string{
		"project/index.html":   "<html></html>",
		"project/js/app.js":    "console.log(1)",
		"project/css/main.css": "body{}",
	})
	target := filepath.Join(dir, "out")
	if err := extractZip(context.Background(), archive, target); err != nil {
		t.Fatal(err)
	}
	if !fileExists(filepath.Join(target, "index.html")) {
		t.Fatal("index.html не распакован на верхний уровень")
	}
	if !fileExists(filepath.Join(target, "js", "app.js")) {
		t.Fatal("js/app.js потерян")
	}
}

func TestExtractZipRejectsTraversal(t *testing.T) {
	dir := t.TempDir()
	archive := filepath.Join(dir, "evil.zip")
	makeZip(t, archive, map[string]string{
		"../evil.txt": "x",
	})
	err := extractZip(context.Background(), archive, filepath.Join(dir, "out"))
	if err == nil {
		t.Fatal("ожидалась ошибка для пути с ..")
	}
	if _, statErr := os.Stat(filepath.Join(dir, "evil.txt")); statErr == nil {
		t.Fatal("файл записан за пределы каталога")
	}
}

func TestCommonPrefix(t *testing.T) {
	cases := map[string]string{
		"root/index.html,root/js/app.js": "root/",
		"index.html,js/app.js":           "",
		"a/x.js,b/y.js":                  "",
	}
	for input, want := range cases {
		var files []*zip.File
		for _, name := range strings.Split(input, ",") {
			files = append(files, &zip.File{FileHeader: zip.FileHeader{Name: name}})
		}
		if got := commonPrefix(files); got != want {
			t.Errorf("commonPrefix(%q) = %q, want %q", input, got, want)
		}
	}
}

func TestReadCordovaMeta(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.xml")
	body := `<?xml version="1.0"?>
<widget id="com.example.demo" version="2.3.4" android-versionCode="23">
  <name>Demo App</name>
</widget>`
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	meta, err := readCordovaMeta(path)
	if err != nil {
		t.Fatal(err)
	}
	if meta.ID != "com.example.demo" || meta.Name != "Demo App" || meta.Version != "2.3.4" || meta.Code != 23 {
		t.Fatalf("неверные данные: %+v", meta)
	}
}

func TestWriteHTML5Project(t *testing.T) {
	root := t.TempDir()
	meta := appMeta{ID: "com.example.app", Name: "Моё приложение", Version: "1.1.0", Code: 7}
	if err := writeHTML5Project(root, meta); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(root, "config.xml"))
	if err != nil {
		t.Fatal(err)
	}
	config := string(data)
	for _, want := range []string{`id="com.example.app"`, `version="1.1.0"`, `android-versionCode="7"`, "Моё приложение", `src="index.html"`} {
		if !strings.Contains(config, want) {
			t.Errorf("config.xml не содержит %q", want)
		}
	}
	if !fileExists(filepath.Join(root, "package.json")) {
		t.Error("package.json не создан")
	}
}

func TestWriteHTML5ProjectAppliesSplashAndOrientation(t *testing.T) {
	root := t.TempDir()
	splash := filepath.Join(t.TempDir(), "my splash.png")
	if err := os.WriteFile(splash, []byte("png"), 0o644); err != nil {
		t.Fatal(err)
	}
	meta := appMeta{
		ID:          "com.example.app",
		Name:        "Splash App",
		Version:     "1.0.0",
		Code:        1,
		Orientation: "portrait",
		SplashPath:  splash,
	}
	if err := writeHTML5Project(root, meta); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(root, "config.xml"))
	if err != nil {
		t.Fatal(err)
	}
	config := string(data)
	for _, want := range []string{
		`<preference name="Orientation" value="portrait" />`,
		`<preference name="AndroidWindowSplashScreenAnimatedIcon" value="splash.png" />`,
	} {
		if !strings.Contains(config, want) {
			t.Errorf("config.xml не содержит %q", want)
		}
	}
	if strings.Contains(config, "<splash ") {
		t.Error("устаревший тег <splash> не должен попадать в config.xml")
	}
	if !fileExists(filepath.Join(root, "splash.png")) {
		t.Error("картинка splash не скопирована в проект")
	}
}

func TestFindArtifactPrefersModeAndNewest(t *testing.T) {
	root := t.TempDir()
	debugDir := filepath.Join(root, "platforms", "android", "app", "build", "outputs", "apk", "debug")
	releaseDir := filepath.Join(root, "platforms", "android", "app", "build", "outputs", "apk", "release")
	for _, dir := range []string{debugDir, releaseDir} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(debugDir, "app-debug.apk"), []byte("debug"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(releaseDir, "app-release-unsigned.apk"), []byte("release"), 0o644); err != nil {
		t.Fatal(err)
	}
	unsigned := buildTypes[1] // Неподписанный релиз APK
	path, err := findArtifact(root, unsigned)
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Base(path) != "app-release-unsigned.apk" {
		t.Fatalf("выбран не тот файл: %s", path)
	}
	if _, err := findArtifact(root, buildTypes[0]); err != nil {
		t.Fatal(err)
	}
	if _, err := findArtifact(t.TempDir(), buildTypes[0]); err == nil {
		t.Fatal("ожидалась ошибка при отсутствии файла")
	}
}

func TestBuildTypesCoverPythonList(t *testing.T) {
	want := []string{
		"Отладочный APK",
		"Неподписанный релиз APK",
		"Неподписанный AAB",
		"Подписанный отладочный APK",
		"Подписанный релиз APK",
		"Подписанный AAB",
	}
	if len(buildTypes) != len(want) {
		t.Fatalf("ожидалось %d типов, получено %d", len(want), len(buildTypes))
	}
	for i, title := range want {
		if buildTypes[i].title != title {
			t.Errorf("тип %d: %q, ожидалось %q", i, buildTypes[i].title, title)
		}
	}
	if buildTypes[0].packageType() != "apk" || buildTypes[2].packageType() != "bundle" {
		t.Error("неверный packageType")
	}
	if buildTypes[3].extension() != ".apk" || buildTypes[5].extension() != ".aab" {
		t.Error("неверное расширение")
	}
}

func TestRedactHidesPasswords(t *testing.T) {
	args := []string{"--keystore=a.keystore", "--storePassword=secret", "--alias=release", "--password=secret2"}
	clean := strings.Join(redact(args), " ")
	if strings.Contains(clean, "secret") {
		t.Fatalf("пароль не скрыт: %s", clean)
	}
	if !strings.Contains(clean, "--keystore=a.keystore") {
		t.Fatalf("путь потерян: %s", clean)
	}
}

func TestSanitize(t *testing.T) {
	cases := map[string]string{
		"My App 2":  "my-app-2",
		"__proto__": "proto",
		"Проект":    "",
		"a.b_c-d":   "a-b-c-d",
		"---":       "",
	}
	for input, want := range cases {
		if got := sanitize(input); got != want {
			t.Errorf("sanitize(%q) = %q, want %q", input, got, want)
		}
	}
}

func TestRoundedIconHasTransparentCorners(t *testing.T) {
	resource := roundedIconResource("logo-test.png", logoPNG, headerIconRadius)
	decoded, _, err := image.Decode(bytes.NewReader(resource.Content()))
	if err != nil {
		t.Fatal(err)
	}
	bounds := decoded.Bounds()
	if _, _, _, alpha := decoded.At(bounds.Min.X, bounds.Min.Y).RGBA(); alpha != 0 {
		t.Fatalf("угол не прозрачный: %d", alpha)
	}
	centerX, centerY := bounds.Dx()/2, bounds.Dy()/2
	if _, _, _, alpha := decoded.At(centerX, centerY).RGBA(); alpha != 0xFFFF {
		t.Fatalf("центр иконки испорчен: %d", alpha)
	}
}

func TestClearLogDropsPreviousArchive(t *testing.T) {
	m := &mainUI{}
	m.logf("старый архив")
	m.clearLog()
	if got := m.logText(); got != "" {
		t.Fatalf("журнал не очищен: %q", got)
	}
}

func TestLogLoadedArchiveWritesResult(t *testing.T) {
	m := &mainUI{}
	archive := filepath.Join("apps", "demo.zip")
	m.logLoadedArchive(archive, appMeta{
		ID:      "com.example.demo",
		Name:    "Demo",
		Version: "1.2.0",
		Code:    7,
	})
	text := m.logText()
	for _, want := range []string{
		"Файл загружен: " + filepath.Base(archive),
		"HTML5",
		"Demo · com.example.demo · версия 1.2.0 (7)",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("в журнале нет %q:\n%s", want, text)
		}
	}
}
