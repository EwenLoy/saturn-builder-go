package runtime

import (
	"regexp"
	"strings"
)

// Требования Google Play и значения по умолчанию для HTML5-проекта.
const (
	// GooglePlayAPI — минимальная целевая версия Android для новых приложений.
	GooglePlayAPI = 36
	// DefaultMinSDK — минимальная версия Android по умолчанию.
	DefaultMinSDK = 24
	// DefaultOrientation — ориентация экрана по умолчанию.
	DefaultOrientation = "default"
	// DefaultWhitelist — разрешённые адреса по умолчанию.
	DefaultWhitelist = "http://*/* https://*/*"
)

var (
	// IDPattern проверяет идентификатор приложения вида com.example.app.
	IDPattern = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_]*(\.[A-Za-z][A-Za-z0-9_]*)+$`)
	// VersionPattern проверяет версию вида 1.0.0.
	VersionPattern = regexp.MustCompile(`^[0-9]+(\.[0-9]+){0,3}$`)
)

// OrientationValue приводит значение preference Orientation к допустимому.
func OrientationValue(value string) string {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "portrait":
		return "portrait"
	case "landscape":
		return "landscape"
	default:
		return DefaultOrientation
	}
}

// MetaCode возвращает положительный код версии.
func MetaCode(code int) int {
	if code <= 0 {
		return 1
	}
	return code
}

// MetaMinSDK возвращает минимальную версию Android с учётом значения по умолчанию.
func MetaMinSDK(value int) int {
	if value <= 0 {
		return DefaultMinSDK
	}
	return value
}

// MetaTargetSDK возвращает целевую версию Android с учётом требований Google Play.
func MetaTargetSDK(value int) int {
	if value <= 0 {
		return GooglePlayAPI
	}
	return value
}
