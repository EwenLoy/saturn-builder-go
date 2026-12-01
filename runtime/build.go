package runtime

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
)

// Toolchain — то, что сборке нужно знать о найденных инструментах. Реализуется
// пакетом dependencies; runtime не зависит от него напрямую.
type Toolchain interface {
	Require() error
	NodePath() string
	CordovaPath() string
	GradlePath() string
	GradleDistributionURL() string
	MissingAndroidComponents(platform int, buildTools string) []string
	Env() []string
	InstallCordova(ctx context.Context, log func(string, ...any)) error
}

// Build — вся сборка без привязки к интерфейсу: инструменты, конфигурация,
// платформа Android, запуск Cordova и копирование готового APK.
func Build(ctx context.Context, req BuildRequest, tc Toolchain, log func(string), status func(string)) (string, error) {
	if err := tc.Require(); err != nil {
		return "", err
	}
	if tc.CordovaPath() == "" || !FileExists(tc.CordovaPath()) {
		if status != nil {
			status(t("Установка Cordova CLI…"))
		}
		if err := tc.InstallCordova(ctx, func(format string, args ...any) { log(fmt.Sprintf(format, args...)) }); err != nil {
			return "", err
		}
	}

	if req.Meta.Cordova {
		if err := ensurePackageJSON(req.ProjectRoot); err != nil {
			return "", err
		}
	} else {
		if status != nil {
			status(t("Подготовка config.xml…"))
		}
		if err := writeHTML5Project(req.ProjectRoot, req.Meta); err != nil {
			return "", err
		}
	}

	env := tc.Env()
	// Если установленный Gradle сохранён архивом, заставляем Cordova взять
	// именно его: wrapper не будет качать другую версию и падать на обрыве сети.
	if distribution := tc.GradleDistributionURL(); distribution != "" {
		env = SetEnv(env, "CORDOVA_ANDROID_GRADLE_DISTRIBUTION_URL", distribution)
	}
	platformDir := filepath.Join(req.ProjectRoot, "platforms", "android")
	if _, err := os.Stat(filepath.Join(platformDir, "cordova", "Api.js")); err != nil {
		if status != nil {
			status(t("Подготовка Android-платформы…"))
		}
		if _, statErr := os.Stat(platformDir); statErr == nil {
			_ = os.RemoveAll(platformDir)
		}
		if err := RunCommand(ctx, req.ProjectRoot, env, tc.NodePath(),
			[]string{tc.CordovaPath(), "platform", "add", "android", "--no-telemetry"}, log); err != nil {
			return "", fmt.Errorf("cordova platform add: %w", err)
		}
	}

	if status != nil {
		status(t("Проверка Android SDK…"))
	}
	if err := checkAndroidSDK(req.ProjectRoot, tc); err != nil {
		return "", err
	}

	if status != nil {
		status(tf("Сборка (%s)…", t(req.Type.Title)))
	}
	// Первый вызов Gradle (wrapper) идёт из tools/ без своего gradle.properties,
	// поэтому копируем туда свойства daemon: иначе Cordova поднимает два daemon.
	if err := syncGradleJVMArgs(req.ProjectRoot); err != nil && log != nil {
		log(tf("Не удалось выровнять параметры Gradle daemon: %v", err))
	}
	// После сборки фоновая JVM не нужна: приложение должно завершаться чисто.
	defer stopGradleDaemons(req.ProjectRoot, tc.GradlePath(), env, log)

	args := []string{tc.CordovaPath(), "build", "android", "--no-telemetry"}
	if req.Type.Release {
		args = append(args, "--release")
	} else {
		args = append(args, "--debug")
	}
	extra := []string{"--packageType=" + req.Type.PackageType()}
	if req.Type.Signed {
		extra = append(extra,
			"--keystore="+req.KeystorePath,
			"--storePassword="+req.StorePass,
			"--alias="+req.Alias,
			"--password="+req.KeyPass,
		)
	}
	args = append(args, "--")
	args = append(args, extra...)
	if err := RunCommand(ctx, req.ProjectRoot, env, tc.NodePath(), args, log); err != nil {
		return "", fmt.Errorf("cordova build: %w", err)
	}

	artifact, err := findArtifact(req.ProjectRoot, req.Type)
	if err != nil {
		return "", err
	}
	return copyArtifact(artifact, req.Meta, req.Type)
}
