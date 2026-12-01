package dependencies

import (
	"os"
	"path/filepath"
	"strings"
	"sync"

	goruntime "runtime"

	rt "github.com/EwenLoy/saturn-builder-go/runtime"
)

var (
	depsMu       sync.RWMutex
	depsOverride string
)

// DepsRoot — каталог, куда складываются скачанные инструменты.
func DepsRoot() string {
	if custom := strings.TrimSpace(os.Getenv("SATURN_DEPS")); custom != "" {
		return custom
	}
	depsMu.RLock()
	override := depsOverride
	depsMu.RUnlock()
	if override != "" {
		return override
	}
	root := filepath.Join(rt.CacheDir(), rt.AppDirName(), "dependencies")
	// Каталог прежних версий с пробелом в имени переносим, чтобы не качать
	// заново: пробел до сих пор ломает java-обёртки сторонних инструментов.
	// Перенос — переименование в пределах одного диска, файлы не копируются.
	legacy := filepath.Join(rt.CacheDir(), "Saturn Builder", "dependencies")
	if goruntime.GOOS != "windows" && !rt.DirExists(root) && rt.DirExists(legacy) {
		if err := os.MkdirAll(filepath.Dir(root), 0o755); err == nil {
			if err := os.Rename(legacy, root); err == nil {
				return root
			}
		}
		return legacy
	}
	return root
}

// SetDepsRoot задаёт каталог зависимостей, выбранный пользователем.
func SetDepsRoot(dir string) {
	depsMu.Lock()
	depsOverride = strings.TrimSpace(dir)
	depsMu.Unlock()
}

// CurrentDepsOverride возвращает выбранный пользователем каталог или пусто.
func CurrentDepsOverride() string {
	depsMu.RLock()
	defer depsMu.RUnlock()
	return depsOverride
}
