package runtime

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	goruntime "runtime"
)

// AppDirName — имя каталога приложения в системных путях. На Linux и macOS
// пробел в пути ломает java-скрипты (sdkmanager, gradle), поэтому там дефис.
func AppDirName() string {
	if goruntime.GOOS == "windows" {
		return "Saturn Builder"
	}
	return "saturn-builder"
}

// CacheDir возвращает системный кеш или временный каталог.
func CacheDir() string {
	if dir, err := os.UserCacheDir(); err == nil {
		return dir
	}
	return os.TempDir()
}

// LocalAppData возвращает LOCALAPPDATA или кеш.
func LocalAppData() string {
	if dir := os.Getenv("LOCALAPPDATA"); dir != "" {
		return dir
	}
	return CacheDir()
}

// DataDir — каталог настроек и промежуточных файлов приложения.
func DataDir() string {
	if dir, err := os.UserConfigDir(); err == nil {
		return filepath.Join(dir, AppDirName())
	}
	return filepath.Join(os.TempDir(), AppDirName())
}

// WorkDir — каталог распакованных проектов.
func WorkDir() string {
	return filepath.Join(DataDir(), "work")
}

// OutputDir — каталог готовых APK/AAB.
func OutputDir() string {
	if custom := strings.TrimSpace(os.Getenv("SATURN_OUTPUT")); custom != "" {
		return custom
	}
	if home, err := os.UserHomeDir(); err == nil {
		downloads := filepath.Join(home, "Downloads")
		if DirExists(downloads) {
			return filepath.Join(downloads, "Saturn Builder")
		}
	}
	return filepath.Join(DataDir(), "output")
}

// OpenPath открывает каталог в системном файловом менеджере.
func OpenPath(path string) error {
	switch goruntime.GOOS {
	case "windows":
		return exec.Command("explorer", path).Start()
	case "darwin":
		return exec.Command("open", path).Start()
	default:
		return exec.Command("xdg-open", path).Start()
	}
}

// RevealFile открывает каталог и выделяет файл.
func RevealFile(path string) error {
	switch goruntime.GOOS {
	case "windows":
		return exec.Command("explorer", "/select,", path).Start()
	case "darwin":
		return exec.Command("open", "-R", path).Start()
	default:
		return OpenPath(filepath.Dir(path))
	}
}
