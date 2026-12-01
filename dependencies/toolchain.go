package dependencies

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	goruntime "runtime"
	"strings"

	rt "github.com/EwenLoy/saturn-builder-go/runtime"
)

// ---------------------------------------------------------------- инструменты

type Toolchain struct {
	NodeExe        string
	NodeDir        string
	NpmJS          string
	CordovaJS      string
	JavaHome       string
	SDKHome        string
	GradleHome     string
	GradleUserHome string
}

func Detect() *Toolchain {
	deps := DepsRoot()
	tc := &Toolchain{}

	tc.NodeExe = rt.FirstExisting(
		rt.FirstFile(filepath.Join(deps, "toolchains", "node", "*", "node.exe")),
		rt.FirstFile(filepath.Join(deps, "toolchains", "node", "*", "bin", "node")),
		rt.FirstFile(filepath.Join(deps, "toolchains", "node", "*", "node")),
		filepath.Join(deps, "node", "node.exe"),
		filepath.Join(deps, "node", "bin", "node"),
	)
	if tc.NodeExe == "" {
		if node, err := exec.LookPath("node"); err == nil {
			tc.NodeExe = node
		}
	}
	if tc.NodeExe != "" {
		tc.NodeDir = filepath.Dir(tc.NodeExe)
		for _, candidate := range []string{
			filepath.Join(tc.NodeDir, "node_modules", "npm", "bin", "npm-cli.js"),
			filepath.Join(tc.NodeDir, "lib", "node_modules", "npm", "bin", "npm-cli.js"),
			filepath.Join(filepath.Dir(tc.NodeDir), "lib", "node_modules", "npm", "bin", "npm-cli.js"),
		} {
			if rt.FileExists(candidate) {
				tc.NpmJS = candidate
				break
			}
		}
	}
	tc.CordovaJS = rt.FirstExisting(
		rt.FirstFile(filepath.Join(deps, "toolchains", "cordova", "*", "node_modules", "cordova", "bin", "cordova")),
		rt.FirstFile(filepath.Join(deps, "cordova-cli", "node_modules", "cordova", "bin", "cordova")),
		rt.FirstFile(filepath.Join(deps, "node", "node_modules", "cordova", "bin", "cordova")),
		rt.FirstFile(filepath.Join(deps, "node", "lib", "node_modules", "cordova", "bin", "cordova")),
	)

	tc.JavaHome = javaHomeFromEnv()
	if tc.JavaHome == "" {
		if java := rt.FirstExisting(
			rt.FirstFile(filepath.Join(deps, "toolchains", "jdk", "*", "bin", "java.exe")),
			rt.FirstFile(filepath.Join(deps, "toolchains", "jdk", "*", "bin", "java")),
		); java != "" {
			tc.JavaHome = filepath.Dir(filepath.Dir(java))
		}
	}
	if tc.JavaHome == "" {
		for _, candidate := range []string{filepath.Join(deps, "jdk", "bin", "java.exe"), filepath.Join(deps, "jdk", "bin", "java")} {
			if rt.FileExists(candidate) {
				tc.JavaHome = filepath.Dir(filepath.Dir(candidate))
				break
			}
		}
	}
	if tc.JavaHome == "" {
		if java, err := exec.LookPath("java"); err == nil {
			tc.JavaHome = filepath.Dir(filepath.Dir(java))
		}
	}

	var sdkCandidates []string
	for _, candidate := range []string{
		os.Getenv("ANDROID_HOME"),
		os.Getenv("ANDROID_SDK_ROOT"),
		filepath.Join(deps, "android-sdk"),
		filepath.Join(rt.LocalAppData(), "Android", "Sdk"),
	} {
		if candidate != "" {
			sdkCandidates = append(sdkCandidates, candidate)
		}
	}
	var sdkFallback string
	for _, candidate := range sdkCandidates {
		if len(rt.Glob(filepath.Join(candidate, "platforms", "*"))) == 0 {
			continue
		}
		if sdkFallback == "" {
			sdkFallback = candidate
		}
		if len(rt.Glob(filepath.Join(candidate, "build-tools", "*", "aapt2*"))) > 0 {
			tc.SDKHome = candidate
			break
		}
	}
	if tc.SDKHome == "" {
		tc.SDKHome = sdkFallback
	}

	tc.GradleHome = gradleHome()
	if gradleUserHome := filepath.Join(deps, "gradle-user-home"); rt.DirExists(gradleUserHome) {
		tc.GradleUserHome = gradleUserHome
	}
	return tc
}

func (tc *Toolchain) MissingItems() []string {
	var missing []string
	if tc.NodeExe == "" {
		missing = append(missing, "Node.js")
	}
	if tc.JavaHome == "" {
		missing = append(missing, "JDK 17+")
	}
	if tc.SDKHome == "" {
		missing = append(missing, "Android SDK")
	} else {
		if len(rt.Glob(filepath.Join(tc.SDKHome, "platforms", "*", "android.jar"))) == 0 {
			missing = append(missing, "Android platform")
		}
		if len(rt.Glob(filepath.Join(tc.SDKHome, "build-tools", "*", "aapt2*"))) == 0 {
			missing = append(missing, "Build-Tools")
		}
	}
	if tc.CordovaJS == "" && tc.NpmJS == "" {
		missing = append(missing, "Cordova CLI")
	}
	return missing
}

func (tc *Toolchain) Require() error {
	var problems []string
	if tc.NodeExe == "" {
		problems = append(problems, t("Node.js не найден. Установите Node.js 20+ или верните каталог зависимостей."))
	}
	if tc.JavaHome == "" {
		problems = append(problems, t("JDK не найден. Установите JDK 17+ или задайте JAVA_HOME."))
	}
	if tc.SDKHome == "" {
		problems = append(problems, t("Android SDK не найден. Задайте ANDROID_HOME с platforms и build-tools."))
	}
	if len(problems) > 0 {
		return errors.New(strings.Join(problems, "\n"))
	}
	return nil
}

func (tc *Toolchain) InstallCordova(ctx context.Context, log func(string, ...any)) error {
	if tc.NodeExe == "" {
		return errors.New(t("Node.js не найден: без него нельзя установить Cordova CLI"))
	}
	if tc.NpmJS == "" {
		return errors.New(t("npm не найден рядом с Node.js"))
	}
	dir := filepath.Join(DepsRoot(), "cordova-cli")
	log(t("Установка Cordova CLI в %s (нужен интернет)…"), dir)
	args := []string{tc.NpmJS, "install", "--prefix", dir, "cordova@13", "--no-audit", "--no-fund"}
	if err := rt.RunCommand(ctx, DepsRoot(), tc.Env(), tc.NodeExe, args, func(line string) { log("%s", line) }); err != nil {
		return fmt.Errorf(t("не удалось установить Cordova CLI: %w"), err)
	}
	tc.CordovaJS = filepath.Join(dir, "node_modules", "cordova", "bin", "cordova")
	if !rt.FileExists(tc.CordovaJS) {
		return errors.New(t("Cordova CLI установлен, но файл запуска не найден"))
	}
	return nil
}

func (tc *Toolchain) Env() []string {
	env := os.Environ()
	set := func(key, value string) {
		if value != "" {
			env = rt.SetEnv(env, key, value)
		}
	}
	set("JAVA_HOME", tc.JavaHome)
	set("ANDROID_HOME", tc.SDKHome)
	set("ANDROID_SDK_ROOT", tc.SDKHome)
	set("GRADLE_USER_HOME", tc.GradleUserHome)
	set("GRADLE_HOME", tc.GradleHome)
	set("CI", "1")
	if current := os.Getenv("JAVA_TOOL_OPTIONS"); !strings.Contains(current, "-Dfile.encoding=UTF-8") {
		set("JAVA_TOOL_OPTIONS", strings.TrimSpace(current+" -Dfile.encoding=UTF-8"))
	}

	var paths []string
	if tc.NodeDir != "" {
		paths = append(paths, tc.NodeDir)
	}
	if tc.JavaHome != "" {
		paths = append(paths, filepath.Join(tc.JavaHome, "bin"))
	}
	if tc.SDKHome != "" {
		paths = append(paths, filepath.Join(tc.SDKHome, "platform-tools"), filepath.Join(tc.SDKHome, "cmdline-tools", "latest", "bin"))
	}
	if tc.GradleHome != "" {
		paths = append(paths, filepath.Join(tc.GradleHome, "bin"))
	}
	paths = append(paths, rt.Glob(filepath.Join(DepsRoot(), "toolchains", "gradle", "*", "bin"))...)
	if existing := os.Getenv("PATH"); existing != "" {
		paths = append(paths, existing)
	}
	env = rt.SetEnv(env, "PATH", strings.Join(rt.Uniq(paths), string(os.PathListSeparator)))
	return env
}

// NodePath — путь к node для runtime.Build.
func (tc *Toolchain) NodePath() string { return tc.NodeExe }

// CordovaPath — путь к cordova для runtime.Build.
func (tc *Toolchain) CordovaPath() string { return tc.CordovaJS }

// GradlePath — путь к gradle для остановки daemon после сборки.
func (tc *Toolchain) GradlePath() string {
	if tc.GradleHome != "" {
		exe := filepath.Join(tc.GradleHome, "bin", "gradle")
		if goruntime.GOOS == "windows" {
			exe += ".bat"
		}
		if rt.FileExists(exe) {
			return exe
		}
	}
	if path, err := exec.LookPath("gradle"); err == nil {
		return path
	}
	return ""
}

// GradleDistributionURL возвращает file://-ссылку на архив установленного
// Gradle, если он сохранился. Cordova использует её для wrapper вместо
// скачивания дистрибутива из сети.
func (tc *Toolchain) GradleDistributionURL() string {
	version := gradleVersion(tc.GradleHome)
	if version == "" {
		return ""
	}
	archive := filepath.Join(DepsRoot(), "downloads", "gradle-"+version+"-bin.zip")
	if !rt.FileExists(archive) {
		if err := ensureGradleArchive(tc.GradleHome, archive, version); err != nil {
			return ""
		}
	}
	return fileURL(archive)
}

func gradleVersion(home string) string {
	if home == "" {
		return ""
	}
	version := filepath.Base(home)
	// Установщик мог распаковать дистрибутив как есть, с каталогом
	// gradle-8.14.2. Для wrapper имя архива всегда gradle-<версия>-bin.zip.
	version = strings.TrimPrefix(version, "gradle-")
	if version == "gradle" || version == "" {
		return ""
	}
	return version
}

func fileURL(path string) string {
	path = filepath.ToSlash(path)
	u := url.URL{Scheme: "file", Path: path}
	if goruntime.GOOS == "windows" {
		u.Path = "/" + path
	}
	return u.String()
}

func javaHomeFromEnv() string {
	home := strings.TrimSpace(os.Getenv("JAVA_HOME"))
	if home != "" && rt.DirExists(home) {
		return home
	}
	return ""
}
