package runtime

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const (
	gradleJVMArgsKey  = "org.gradle.jvmargs"
	gradleJavaHomeKey = "org.gradle.java.home"
)

// syncGradleJVMArgs выравнивает параметры JVM у двух вызовов Gradle, которые
// делает Cordova: `gradle -p tools wrapper` и `gradlew cdvBuildDebug`. Первый
// запускается в каталоге tools, где нет своего gradle.properties, поэтому
// получает параметры по умолчанию, а второй читает корневой gradle.properties.
// Из-за разных JVM-аргументов Gradle не может переиспользовать daemon. Копия
// нужных свойств в tools/gradle.properties позволяет обоим вызовам работать
// в одном daemon.
func syncGradleJVMArgs(projectRoot string) error {
	androidDir := filepath.Join(projectRoot, "platforms", "android")
	toolsDir := filepath.Join(androidDir, "tools")
	if !DirExists(toolsDir) {
		return nil
	}

	properties := readGradleDaemonProperties(filepath.Join(androidDir, "gradle.properties"))
	target := filepath.Join(toolsDir, "gradle.properties")
	if len(properties) == 0 {
		// Убираем файл, оставшийся от прошлой сборки: иначе он снова разведёт
		// параметры двух вызовов.
		if FileExists(target) {
			return os.Remove(target)
		}
		return nil
	}

	var builder strings.Builder
	for _, key := range []string{gradleJVMArgsKey, gradleJavaHomeKey} {
		if value, ok := properties[key]; ok {
			builder.WriteString(key)
			builder.WriteString("=")
			builder.WriteString(value)
			builder.WriteString("\n")
		}
	}
	return os.WriteFile(target, []byte(builder.String()), 0o644)
}

// readGradleDaemonProperties читает свойства, влияющие на выбор daemon.
func readGradleDaemonProperties(path string) map[string]string {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	properties := make(map[string]string)
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, "!") {
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		if key != gradleJVMArgsKey && key != gradleJavaHomeKey {
			continue
		}
		properties[key] = strings.TrimSpace(value)
	}
	return properties
}

// stopGradleDaemons завершает Gradle daemon после сборки: приложение не
// оставляет фоновых JVM. Останавливаем установленным gradle (та же версия и
// тот же GRADLE_USER_HOME, что у сборки), ошибки не влияют на её результат.
func stopGradleDaemons(projectRoot, gradleExe string, env []string, log func(string)) {
	if gradleExe == "" {
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	if err := RunCommand(ctx, projectRoot, env, gradleExe, []string{"--stop"}, nil); err != nil {
		if log != nil {
			log(tf("Не удалось остановить Gradle daemon: %v", err))
		}
		return
	}
	if log != nil {
		log(t("Gradle daemon остановлен"))
	}
}
