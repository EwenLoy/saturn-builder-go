package runtime

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
)

// androidGradleConfig — часть cdv-gradle-config.json, определяющая, какие
// платформа и Build-Tools нужны конкретному Cordova-проекту.
type androidGradleConfig struct {
	SDKVersion           int    `json:"SDK_VERSION"`
	CompileSDKVersion    *int   `json:"COMPILE_SDK_VERSION"`
	MinBuildToolsVersion string `json:"MIN_BUILD_TOOLS_VERSION"`
}

// MissingAndroidComponentsError возвращает интерфейсу данные для диалога:
// чего не хватает и что за версия Cordova требует эти компоненты.
type MissingAndroidComponentsError struct {
	Platform       int
	BuildTools     string
	Components     []string
	CordovaVersion string
}

func (e *MissingAndroidComponentsError) Error() string {
	return "Android SDK components missing: " + strings.Join(e.Components, ", ")
}

// checkAndroidSDK проверяет требования проекта, но ничего не устанавливает:
// решение об установке принимает пользователь.
func checkAndroidSDK(projectRoot string, tc Toolchain) error {
	configPath := filepath.Join(projectRoot, "platforms", "android", "cdv-gradle-config.json")
	data, err := os.ReadFile(configPath)
	if err != nil {
		return nil
	}
	var config androidGradleConfig
	if err := json.Unmarshal(data, &config); err != nil {
		return nil
	}
	platform := config.SDKVersion
	if config.CompileSDKVersion != nil && *config.CompileSDKVersion > 0 {
		platform = *config.CompileSDKVersion
	}
	if platform <= 0 && config.MinBuildToolsVersion == "" {
		return nil
	}
	missing := tc.MissingAndroidComponents(platform, config.MinBuildToolsVersion)
	if len(missing) == 0 {
		return nil
	}
	return &MissingAndroidComponentsError{
		Platform:       platform,
		BuildTools:     config.MinBuildToolsVersion,
		Components:     missing,
		CordovaVersion: cordovaAndroidVersion(projectRoot),
	}
}

func cordovaAndroidVersion(projectRoot string) string {
	// cordova/version — это node-скрипт с лицензией, а не файл с номером.
	data, err := os.ReadFile(filepath.Join(projectRoot, "node_modules", "cordova-android", "package.json"))
	if err != nil {
		return ""
	}
	var pkg struct {
		Version string `json:"version"`
	}
	if err := json.Unmarshal(data, &pkg); err != nil {
		return ""
	}
	return strings.TrimSpace(pkg.Version)
}
