package dependencies

import (
	"archive/tar"
	"archive/zip"
	"compress/gzip"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	goruntime "runtime"
	"strings"
	"time"

	rt "github.com/EwenLoy/saturn-builder-go/runtime"
)

// Версии инструментов для автоматической установки. Список повторяет
// Python-версию: Node.js 20 LTS, Temurin JDK 17, Build-Tools/Platform 36,
// Gradle 8.
const (
	installNodeVersion   = "20.18.0"
	installJDKVersion    = "17.0.13%2B11"
	installJDKFileStem   = "17.0.13_11"
	installSDKToolsBuild = "9477386"
	// Версия должна совпадать с GRADLE_VERSION в cordova-android: иначе
	// `gradle wrapper` и `gradlew` поднимают два разных daemon.
	installGradleVersion = "8.14.2"
)

// installPlan возвращает ссылки на архивы для текущей системы.
func installPlan() (nodeURL, jdkURL, sdkURL, gradleURL string) {
	if goruntime.GOARCH != "amd64" {
		return "", "", "", ""
	}
	switch goruntime.GOOS {
	case "windows":
		nodeURL = fmt.Sprintf("https://nodejs.org/dist/v%s/node-v%s-win-x64.zip", installNodeVersion, installNodeVersion)
		jdkURL = fmt.Sprintf("https://github.com/adoptium/temurin17-binaries/releases/download/jdk-%s/OpenJDK17U-jdk_x64_windows_hotspot_%s.zip",
			installJDKVersion, installJDKFileStem)
		sdkURL = fmt.Sprintf("https://dl.google.com/android/repository/commandlinetools-win-%s_latest.zip", installSDKToolsBuild)
	case "linux":
		nodeURL = fmt.Sprintf("https://nodejs.org/dist/v%s/node-v%s-linux-x64.tar.gz", installNodeVersion, installNodeVersion)
		jdkURL = fmt.Sprintf("https://github.com/adoptium/temurin17-binaries/releases/download/jdk-%s/OpenJDK17U-jdk_x64_linux_hotspot_%s.tar.gz",
			installJDKVersion, installJDKFileStem)
		sdkURL = fmt.Sprintf("https://dl.google.com/android/repository/commandlinetools-linux-%s_latest.zip", installSDKToolsBuild)
	default:
		return "", "", "", ""
	}
	gradleURL = fmt.Sprintf("https://services.gradle.org/distributions/gradle-%s-bin.zip", installGradleVersion)
	return nodeURL, jdkURL, sdkURL, gradleURL
}

// depInstaller скачивает и раскладывает инструменты в каталог зависимостей.
type Installer struct {
	root   string
	log    func(string)
	status func(percent float64, text string)
	client *http.Client
}

func NewInstaller(root string, log func(string), status func(float64, string)) *Installer {
	return &Installer{
		root:   root,
		log:    log,
		status: status,
		client: &http.Client{},
	}
}

// run выполняет шаги по порядку. Уже установленные инструменты пропускаются.
func (in *Installer) Run(ctx context.Context) error {
	nodeURL, jdkURL, sdkURL, gradleURL := installPlan()
	if nodeURL == "" {
		return errors.New(tf("автоматическая установка не поддерживается для %s/%s", goruntime.GOOS, goruntime.GOARCH))
	}
	steps := []struct {
		name   string
		weight float64
		run    func(context.Context, float64, float64) error
	}{
		{"Node.js", 18, func(ctx context.Context, start, span float64) error {
			return in.installNode(ctx, nodeURL, start, span)
		}},
		{"JDK 17", 28, func(ctx context.Context, start, span float64) error {
			return in.installJDK(ctx, jdkURL, start, span)
		}},
		{"Android SDK", 32, func(ctx context.Context, start, span float64) error {
			return in.installSDK(ctx, sdkURL, start, span)
		}},
		{"Gradle", 10, func(ctx context.Context, start, span float64) error {
			return in.installGradle(ctx, gradleURL, start, span)
		}},
		{"Cordova CLI", 12, func(ctx context.Context, start, span float64) error {
			return in.installCordova(ctx, start, span)
		}},
	}

	position := 0.0
	for _, step := range steps {
		if err := ctx.Err(); err != nil {
			return err
		}
		in.logf("=== %s ===", step.name)
		if err := step.run(ctx, position, step.weight); err != nil {
			return fmt.Errorf("%s: %w", step.name, err)
		}
		position += step.weight
	}
	in.progress(100, t("Все зависимости готовы"))
	return nil
}

func (in *Installer) installNode(ctx context.Context, url string, start, span float64) error {
	if tc := Detect(); tc.NodeExe != "" {
		in.logLocalized("Node.js уже установлен: %s", tc.NodeExe)
		in.progress(start+span*0.5, t("Node.js уже установлен"))
		return nil
	}
	target := filepath.Join(in.root, "toolchains", "node")
	if err := os.MkdirAll(target, 0o755); err != nil {
		return err
	}
	archive, err := in.download(ctx, url, "Node.js", start, span*0.8)
	if err != nil {
		return err
	}
	in.progress(start+span*0.82, t("Распаковка Node.js…"))
	in.logLocalized("Распаковка Node.js в %s", target)
	if err := extractArchive(archive, target, ""); err != nil {
		return err
	}
	_ = os.Remove(archive)
	if node := rt.FirstExisting(
		rt.FirstFile(filepath.Join(target, "*", "node.exe")),
		rt.FirstFile(filepath.Join(target, "*", "bin", "node")),
	); node == "" {
		return errors.New(t("Node.js распакован, но исполняемый файл не найден"))
	}
	in.progress(start+span, t("Node.js установлен"))
	in.logLocalized("Node.js установлен")
	return nil
}

func (in *Installer) installJDK(ctx context.Context, url string, start, span float64) error {
	if tc := Detect(); tc.JavaHome != "" {
		in.logLocalized("JDK уже установлен: %s", tc.JavaHome)
		in.progress(start+span*0.5, t("JDK уже установлен"))
		return nil
	}
	target := filepath.Join(in.root, "toolchains", "jdk")
	if err := os.MkdirAll(target, 0o755); err != nil {
		return err
	}
	archive, err := in.download(ctx, url, "JDK 17", start, span*0.8)
	if err != nil {
		return err
	}
	in.progress(start+span*0.82, t("Распаковка JDK…"))
	in.logLocalized("Распаковка JDK в %s", target)
	if err := extractArchive(archive, target, ""); err != nil {
		return err
	}
	_ = os.Remove(archive)
	if java := rt.FirstExisting(
		rt.FirstFile(filepath.Join(target, "*", "bin", "java.exe")),
		rt.FirstFile(filepath.Join(target, "*", "bin", "java")),
	); java == "" {
		return errors.New(t("JDK распакован, но java не найден"))
	}
	in.progress(start+span, t("JDK установлен"))
	in.logLocalized("JDK установлен")
	return nil
}

func (in *Installer) installSDK(ctx context.Context, url string, start, span float64) error {
	if tc := Detect(); tc.SDKHome != "" &&
		ContainsVersion(AndroidPlatforms(tc.SDKHome), rt.GooglePlayAPI) &&
		len(AndroidBuildTools(tc.SDKHome)) > 0 &&
		rt.DirExists(filepath.Join(tc.SDKHome, "platform-tools")) {
		in.logLocalized("Android SDK уже готов: %s", tc.SDKHome)
		in.progress(start+span*0.5, t("Android SDK уже установлен"))
		return nil
	}

	sdk := filepath.Join(in.root, "android-sdk")
	manager := sdkManagerPath(sdk)
	if !rt.FileExists(manager) {
		target := filepath.Join(sdk, "cmdline-tools", "latest")
		if err := os.MkdirAll(target, 0o755); err != nil {
			return err
		}
		archive, err := in.download(ctx, url, "Android SDK cmdline-tools", start, span*0.4)
		if err != nil {
			return err
		}
		in.progress(start+span*0.42, t("Распаковка cmdline-tools…"))
		in.logLocalized("Распаковка cmdline-tools в %s", target)
		if err := extractArchive(archive, target, "cmdline-tools/"); err != nil {
			return err
		}
		_ = os.Remove(archive)
	}

	in.logLocalized("Запись лицензий Android SDK")
	if err := writeSDKLicenses(sdk); err != nil {
		return err
	}

	if platforms := AndroidPlatforms(sdk); ContainsVersion(platforms, rt.GooglePlayAPI) &&
		len(AndroidBuildTools(sdk)) > 0 &&
		rt.DirExists(filepath.Join(sdk, "platform-tools")) {
		in.logLocalized("Компоненты Android SDK уже установлены")
		in.progress(start+span, t("Android SDK готов"))
		return nil
	}

	in.progress(start+span*0.5, t("Установка компонентов Android SDK…"))
	if err := in.installSDKComponents(ctx, sdk, start+span*0.5, span*0.5); err != nil {
		return err
	}
	in.progress(start+span, t("Android SDK установлен"))
	in.logLocalized("Android SDK установлен в %s", sdk)
	return nil
}

func (in *Installer) installSDKComponents(ctx context.Context, sdk string, start, span float64) error {
	tc := Detect()
	tc.SDKHome = sdk
	if tc.JavaHome == "" {
		return errors.New(t("для sdkmanager нужен JDK"))
	}
	env := tc.Env()

	in.progress(start, t("Принятие лицензий Android SDK…"))
	exe, argv := sdkManagerCommand(sdk, tc.JavaHome, []string{"--sdk_root=" + sdk, "--licenses"})
	if !rt.FileExists(exe) {
		return errors.New(t("sdkmanager не найден после распаковки"))
	}
	if err := rt.RunCommandInput(ctx, sdk, env, exe, argv, strings.Repeat("y\n", 200), in.log); err != nil {
		in.logLocalized("Предупреждение: sdkmanager --licenses: %v", err)
	}

	components := []string{
		"platform-tools",
		fmt.Sprintf("platforms;android-%d", rt.GooglePlayAPI),
		fmt.Sprintf("build-tools;%d.0.0", rt.GooglePlayAPI),
	}
	for index, component := range components {
		if err := ctx.Err(); err != nil {
			return err
		}
		in.progress(start+span*float64(index)/float64(len(components)), tf("Установка %s…", component))
		in.logLocalized("Установка компонента Android SDK: %s", component)
		exe, args := sdkManagerCommand(sdk, tc.JavaHome, []string{"--sdk_root=" + sdk, "--verbose", component})
		if err := rt.RunCommandInput(ctx, sdk, env, exe, args, strings.Repeat("y\n", 200), in.log); err != nil {
			return fmt.Errorf("sdkmanager %s: %w", component, err)
		}
	}
	return nil
}

func (in *Installer) installGradle(ctx context.Context, url string, start, span float64) error {
	if home := gradleHome(); home != "" {
		in.logLocalized("Gradle уже установлен: %s", home)
		in.progress(start+span*0.5, t("Gradle уже установлен"))
		return nil
	}
	target := filepath.Join(in.root, "toolchains", "gradle")
	if err := os.MkdirAll(target, 0o755); err != nil {
		return err
	}
	archive, err := in.download(ctx, url, "Gradle", start, span*0.8)
	if err != nil {
		return err
	}
	in.progress(start+span*0.82, t("Распаковка Gradle…"))
	in.logLocalized("Распаковка Gradle в %s", target)
	if err := extractArchive(archive, target, ""); err != nil {
		return err
	}
	// Архив оставляем: Cordova передаёт его wrapper как локальный дистрибутив,
	// чтобы не скачивать ту же версию Gradle второй раз.
	in.progress(start+span, t("Gradle установлен"))
	in.logLocalized("Gradle установлен")
	return nil
}

func (in *Installer) installCordova(ctx context.Context, start, span float64) error {
	tc := Detect()
	if tc.CordovaJS != "" {
		in.logLocalized("Cordova CLI уже установлен: %s", tc.CordovaJS)
		in.progress(start+span*0.5, t("Cordova CLI уже установлен"))
		return nil
	}
	if tc.NodeExe == "" {
		return errors.New(t("Node.js не найден: без него нельзя поставить Cordova CLI"))
	}
	in.progress(start, t("Установка Cordova CLI…"))
	if err := tc.InstallCordova(ctx, func(format string, args ...any) {
		in.logf(format, args...)
	}); err != nil {
		return err
	}
	in.progress(start+span, t("Cordova CLI установлен"))
	in.logLocalized("Cordova CLI установлен")
	return nil
}

// download скачивает файл во временный каталог зависимостей с повторами.
func (in *Installer) download(ctx context.Context, url, label string, start, span float64) (string, error) {
	dir := filepath.Join(in.root, "downloads")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	name := filepath.Base(strings.SplitN(url, "?", 2)[0])
	target := filepath.Join(dir, name)

	var lastErr error
	for attempt := 1; attempt <= 5; attempt++ {
		if attempt > 1 {
			in.logLocalized("Повтор загрузки %s (%d/5)…", label, attempt)
			if err := sleepContext(ctx, time.Duration(attempt*2)*time.Second); err != nil {
				return "", err
			}
		}
		if err := in.downloadOnce(ctx, url, target, label, start, span); err == nil {
			in.logLocalized("Скачано: %s", target)
			return target, nil
		} else {
			lastErr = err
			in.logLocalized("Ошибка загрузки %s: %v", label, err)
		}
	}
	return "", fmt.Errorf("%s: %w", tf("не удалось скачать %s", label), lastErr)
}

func (in *Installer) downloadOnce(ctx context.Context, url, target, label string, start, span float64) error {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	request.Header.Set("User-Agent", "Saturn-Builder")
	response, err := in.client.Do(request)
	if err != nil {
		return err
	}
	defer response.Body.Close()
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return errors.New(tf("сервер ответил %s", response.Status))
	}

	part := target + ".part"
	file, err := os.Create(part)
	if err != nil {
		return err
	}
	ok := false
	defer func() {
		file.Close()
		if !ok {
			_ = os.Remove(part)
		}
	}()

	total := response.ContentLength
	var downloaded int64
	buffer := make([]byte, 64*1024)
	lastUpdate := time.Now()
	in.progress(start, tf("Скачивание %s…", label))
	for {
		count, readErr := response.Body.Read(buffer)
		if count > 0 {
			if _, writeErr := file.Write(buffer[:count]); writeErr != nil {
				return writeErr
			}
			downloaded += int64(count)
			if time.Since(lastUpdate) > 250*time.Millisecond {
				lastUpdate = time.Now()
				if total > 0 {
					ratio := float64(downloaded) / float64(total)
					in.progress(start+span*ratio, tf("Скачивание %s… %d%%", label, int(ratio*100)))
				} else {
					in.progress(start, tf("Скачивание %s… %d МБ", label, downloaded/(1024*1024)))
				}
			}
		}
		if readErr == io.EOF {
			break
		}
		if readErr != nil {
			return readErr
		}
	}
	if err := file.Sync(); err != nil {
		return err
	}
	if err := file.Close(); err != nil {
		return err
	}
	ok = true
	_ = os.Remove(target)
	return os.Rename(part, target)
}

func (in *Installer) logf(format string, args ...any) {
	if in.log != nil {
		in.log(fmt.Sprintf(format, args...))
	}
}

// logLocalized пишет в журнал установки строку на текущем языке интерфейса.
func (in *Installer) logLocalized(template string, args ...any) {
	in.logf("%s", tf(template, args...))
}

func (in *Installer) progress(percent float64, text string) {
	if percent < 0 {
		percent = 0
	}
	if percent > 100 {
		percent = 100
	}
	if in.status != nil {
		in.status(percent, text)
	}
}

// ---------------------------------------------------------------- распаковка

// extractArchive распаковывает .zip или .tar.gz, срезая необязательный
// префикс каталога внутри архива.
func extractArchive(archive, dst, stripPrefix string) error {
	lower := strings.ToLower(archive)
	switch {
	case strings.HasSuffix(lower, ".zip"):
		return extractZipArchive(archive, dst, stripPrefix)
	case strings.HasSuffix(lower, ".tar.gz"), strings.HasSuffix(lower, ".tgz"):
		return extractTarArchive(archive, dst, stripPrefix)
	default:
		return errors.New(tf("неизвестный формат архива: %s", filepath.Base(archive)))
	}
}

func extractZipArchive(archive, dst, stripPrefix string) error {
	reader, err := zip.OpenReader(archive)
	if err != nil {
		return err
	}
	defer reader.Close()
	for _, entry := range reader.File {
		name := stripArchivePrefix(entry.Name, stripPrefix)
		if name == "" {
			continue
		}
		target, ok := safeArchivePath(dst, name)
		if !ok {
			return errors.New(tf("недопустимый путь в архиве: %s", entry.Name))
		}
		if entry.FileInfo().IsDir() {
			if err := os.MkdirAll(target, 0o755); err != nil {
				return err
			}
			continue
		}
		if entry.Mode()&os.ModeSymlink != 0 {
			continue
		}
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		if err := extractZipEntry(entry, target, name); err != nil {
			return err
		}
	}
	return nil
}

func extractZipEntry(entry *zip.File, target, name string) error {
	source, err := entry.Open()
	if err != nil {
		return err
	}
	defer source.Close()
	mode := os.FileMode(0o644)
	if entry.Mode()&0o111 != 0 || strings.HasPrefix(name, "bin/") {
		mode = 0o755
	}
	out, err := os.OpenFile(target, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, mode)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, source); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}

func extractTarArchive(archive, dst, stripPrefix string) error {
	file, err := os.Open(archive)
	if err != nil {
		return err
	}
	defer file.Close()
	unzipped, err := gzip.NewReader(file)
	if err != nil {
		return err
	}
	defer unzipped.Close()

	reader := tar.NewReader(unzipped)
	for {
		header, err := reader.Next()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		name := stripArchivePrefix(header.Name, stripPrefix)
		if name == "" {
			continue
		}
		target, ok := safeArchivePath(dst, name)
		if !ok {
			return errors.New(tf("недопустимый путь в архиве: %s", header.Name))
		}
		switch header.Typeflag {
		case tar.TypeDir:
			if err := os.MkdirAll(target, 0o755); err != nil {
				return err
			}
		case tar.TypeReg:
			if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
				return err
			}
			if err := extractTarFile(reader, target, os.FileMode(header.Mode)); err != nil {
				return err
			}
		case tar.TypeSymlink:
			createArchiveSymlink(dst, target, header.Linkname)
		}
	}
}

func extractTarFile(reader io.Reader, target string, mode os.FileMode) error {
	mode &= 0o777
	if mode == 0 {
		mode = 0o644
	}
	out, err := os.OpenFile(target, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, mode)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, reader); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}

func stripArchivePrefix(name, prefix string) string {
	name = strings.TrimPrefix(strings.ReplaceAll(name, "\\", "/"), prefix)
	name = strings.Trim(name, "/")
	if name == "" || strings.HasPrefix(name, "__MACOSX") {
		return ""
	}
	return name
}

func safeArchivePath(dst, name string) (string, bool) {
	if strings.Contains(name, ":") {
		return "", false
	}
	for _, part := range strings.Split(name, "/") {
		if part == ".." {
			return "", false
		}
	}
	root := filepath.Clean(dst) + string(os.PathSeparator)
	target := filepath.Join(dst, filepath.FromSlash(name))
	if !strings.HasPrefix(target, root) {
		return "", false
	}
	return target, true
}

// createArchiveSymlink переносит символические ссылки из tar, не выпуская их
// за пределы каталога установки.
func createArchiveSymlink(root, target, link string) {
	if goruntime.GOOS == "windows" || filepath.IsAbs(link) {
		return
	}
	resolved := filepath.Clean(filepath.Join(filepath.Dir(target), link))
	if !strings.HasPrefix(resolved, filepath.Clean(root)+string(os.PathSeparator)) {
		return
	}
	_ = os.MkdirAll(filepath.Dir(target), 0o755)
	_ = os.Symlink(link, target)
}

// writeSDKLicenses создаёт файлы лицензий, чтобы sdkmanager работал без
// ручного подтверждения.
func writeSDKLicenses(sdk string) error {
	dir := filepath.Join(sdk, "licenses")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	licenses := map[string]string{
		"android-sdk-license":         "24333f8a63b6825ea9c5514f83c2829b004d1fee",
		"android-sdk-preview-license": "84831b9409646a918e30573b5c9c3cb0",
		"android-googletv-license":    "601085b94cd77f0b54ff86406957099ebe79c4d6",
		"uiautomator-license":         "8933bad161af4178b1185b1a37fbf41ea5269c11",
	}
	for name, content := range licenses {
		path := filepath.Join(dir, name)
		if rt.FileExists(path) {
			continue
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			return err
		}
	}
	return nil
}

func sdkManagerPath(sdk string) string {
	name := "sdkmanager"
	if goruntime.GOOS == "windows" {
		name = "sdkmanager.bat"
	}
	return filepath.Join(sdk, "cmdline-tools", "latest", "bin", name)
}

// sdkManagerToolDir — каталог распакованных cmdline-tools.
func sdkManagerToolDir(sdk string) string {
	return filepath.Join(sdk, "cmdline-tools", "latest")
}

// sdkManagerMainClass — точка входа CLI из lib/sdkmanager-classpath.jar.
const sdkManagerMainClass = "com.android.sdklib.tool.sdkmanager.SdkManagerCli"

// sdkManagerClassEntry — путь класса внутри jar-файла cmdline-tools.
const sdkManagerClassEntry = "com/android/sdklib/tool/sdkmanager/SdkManagerCli.class"

// sdkManagerCommand возвращает команду запуска sdkmanager. На Linux и macOS
// sdkmanager — bash-обёртка, которая собирает опции в одну строку и подставляет
// -Dcom.android.sdklib.toolsdir=<путь> без кавычек. Если в пути есть пробел
// (например ~/.cache/Saturn Builder), java получает обрезанный путь, а хвост
// пути — как имя главного класса: «Could not find or load main class
// Builder.dependencies.android-sdk.cmdline-tools.latest». Поэтому java
// запускается напрямую, а аргументы передаются массивом, без оболочки.
// В новых cmdline-tools (23.0) sdkmanager — обёртка над бинарником android,
// java-классов нет, и там запускается скрипт: он экранирует пути сам.
func sdkManagerCommand(sdk, javaHome string, args []string) (string, []string) {
	if goruntime.GOOS != "windows" {
		if java, classpath := sdkManagerJava(sdk, javaHome); java != "" {
			command := []string{
				"-Dcom.android.sdklib.toolsdir=" + sdkManagerToolDir(sdk),
				"-classpath", classpath,
				sdkManagerMainClass,
			}
			return java, append(command, args...)
		}
	}
	return sdkManagerPath(sdk), args
}

// sdkManagerJava ищет java в JDK и jar с классами sdkmanager.
func sdkManagerJava(sdk, javaHome string) (java, classpath string) {
	if javaHome == "" {
		return "", ""
	}
	java = filepath.Join(javaHome, "bin", "java")
	if !rt.FileExists(java) {
		return "", ""
	}
	classpath = sdkManagerClasspath(sdk)
	if classpath == "" {
		return "", ""
	}
	return java, classpath
}

// sdkManagerClasspath возвращает classpath для прямого запуска CLI. В
// cmdline-tools 9.x это lib/sdkmanager-classpath.jar; если имя другое, ищем
// класс в любом jar из lib и отдаём весь каталог — java сама разворачивает
// шаблон «lib/*».
func sdkManagerClasspath(sdk string) string {
	lib := filepath.Join(sdkManagerToolDir(sdk), "lib")
	if jar := filepath.Join(lib, "sdkmanager-classpath.jar"); rt.FileExists(jar) {
		return jar
	}
	for _, jar := range rt.Glob(filepath.Join(lib, "*.jar")) {
		if archiveHasEntry(jar, sdkManagerClassEntry) {
			return filepath.Join(lib, "*")
		}
	}
	return ""
}

// archiveHasEntry сообщает, есть ли файл с таким путём внутри zip-архива.
func archiveHasEntry(archive, entry string) bool {
	reader, err := zip.OpenReader(archive)
	if err != nil {
		return false
	}
	defer reader.Close()
	for _, file := range reader.File {
		if file.Name == entry {
			return true
		}
	}
	return false
}

func gradleHome() string {
	deps := DepsRoot()
	versions := rt.Glob(filepath.Join(deps, "toolchains", "gradle", "*"))
	// Берём самую свежую установленную версию, а не первую по алфавиту.
	for index := len(versions) - 1; index >= 0; index-- {
		if rt.DirExists(versions[index]) {
			return versions[index]
		}
	}
	if rt.DirExists(filepath.Join(deps, "gradle")) {
		return filepath.Join(deps, "gradle")
	}
	return ""
}

func sleepContext(ctx context.Context, duration time.Duration) error {
	timer := time.NewTimer(duration)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}
