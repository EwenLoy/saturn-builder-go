package dependencies

import (
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	rt "github.com/EwenLoy/saturn-builder-go/runtime"
)

// AndroidPlatforms перечисляет установленные платформы (35, 36, …) по убыванию.
func AndroidPlatforms(sdk string) []string {
	if sdk == "" {
		return nil
	}
	var versions []string
	for _, jar := range rt.Glob(filepath.Join(sdk, "platforms", "*", "android.jar")) {
		name := strings.TrimPrefix(filepath.Base(filepath.Dir(jar)), "android-")
		if _, err := strconv.Atoi(name); err == nil {
			versions = append(versions, name)
		}
	}
	sortVersionsDesc(versions)
	return versions
}

// AndroidBuildTools перечисляет установленные Build-Tools по убыванию.
func AndroidBuildTools(sdk string) []string {
	if sdk == "" {
		return nil
	}
	var versions []string
	for _, binary := range rt.Glob(filepath.Join(sdk, "build-tools", "*", "aapt2*")) {
		versions = append(versions, filepath.Base(filepath.Dir(binary)))
	}
	sortVersionsDesc(versions)
	return versions
}

func sortVersionsDesc(versions []string) {
	sort.Slice(versions, func(i, j int) bool {
		return versionNumber(versions[i]) > versionNumber(versions[j])
	})
}

// versionNumber превращает «36.0.0» в число, пригодное для сравнения.
func versionNumber(value string) int {
	total := 0
	for _, part := range strings.Split(value, ".") {
		number, err := strconv.Atoi(part)
		if err != nil {
			break
		}
		total = total*100 + number
	}
	return total
}

// ContainsVersion сообщает, есть ли указанная версия в списке.
func ContainsVersion(versions []string, want int) bool {
	for _, value := range versions {
		if number, err := strconv.Atoi(value); err == nil && number == want {
			return true
		}
	}
	return false
}
