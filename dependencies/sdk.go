package dependencies

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	rt "github.com/EwenLoy/saturn-builder-go/runtime"
)

// androidComponentInstalled проверяет, что компонент sdkmanager реально лежит
// в SDK. Нужен, потому что sdkmanager умеет печатать "Package ... not found"
// и при этом завершаться с кодом 0.
func androidComponentInstalled(sdk, component string) bool {
	kind, value, ok := strings.Cut(component, ";")
	if !ok {
		return true
	}
	switch kind {
	case "platforms":
		return len(rt.Glob(filepath.Join(sdk, "platforms", value, "android.jar"))) > 0
	case "build-tools":
		return len(rt.Glob(filepath.Join(sdk, "build-tools", value, "aapt2*"))) > 0
	case "platform-tools":
		return len(rt.Glob(filepath.Join(sdk, "platform-tools", "adb*"))) > 0
	}
	return true
}

// MissingAndroidComponents возвращает компоненты sdkmanager, которых не
// хватает проекту. Пустой список — всё на месте.
func (tc *Toolchain) MissingAndroidComponents(platform int, buildTools string) []string {
	sdk := tc.SDKHome
	if sdk == "" {
		return nil
	}
	var missing []string
	if platform > 0 {
		component := fmt.Sprintf("platforms;android-%d", platform)
		if !androidComponentInstalled(sdk, component) {
			missing = append(missing, component)
		}
	}
	if buildTools != "" {
		component := "build-tools;" + buildTools
		if !androidComponentInstalled(sdk, component) {
			missing = append(missing, component)
		}
	}
	return missing
}

// InstallAndroidComponents ставит недостающие компоненты через sdkmanager.
// Компоненты передаются через --package_file: иначе Windows-оболочка режет
// "platforms;android-35" по точке с запятой на два аргумента.
func (tc *Toolchain) InstallAndroidComponents(ctx context.Context, components []string, log func(string)) error {
	if len(components) == 0 {
		return nil
	}
	sdk := tc.SDKHome
	if sdk == "" {
		return errors.New(t("Android SDK не найден. Задайте ANDROID_HOME с platforms и build-tools."))
	}
	if tc.JavaHome == "" {
		return errors.New(t("для sdkmanager нужен JDK"))
	}
	exe, _ := sdkManagerCommand(sdk, tc.JavaHome, nil)
	if !rt.FileExists(exe) {
		return errors.New(t("sdkmanager не найден после распаковки"))
	}
	if err := writeSDKLicenses(sdk); err != nil {
		return err
	}

	packageFile, err := os.CreateTemp("", "saturn-sdk-components-*.txt")
	if err != nil {
		return err
	}
	path := packageFile.Name()
	defer os.Remove(path)
	for _, component := range components {
		if _, err := fmt.Fprintln(packageFile, component); err != nil {
			packageFile.Close()
			return err
		}
	}
	if err := packageFile.Close(); err != nil {
		return err
	}

	env := tc.Env()
	if log != nil {
		log(tf("Установка компонентов Android SDK: %s", strings.Join(components, ", ")))
	}
	commandExe, args := sdkManagerCommand(sdk, tc.JavaHome, []string{"--sdk_root=" + sdk, "--package_file=" + path})
	if err := rt.RunCommandInput(ctx, sdk, env, commandExe, args, strings.Repeat("y\n", 200), log); err != nil {
		return fmt.Errorf("sdkmanager: %w", err)
	}

	var missing []string
	for _, component := range components {
		if !androidComponentInstalled(sdk, component) {
			missing = append(missing, component)
		}
	}
	if len(missing) > 0 {
		return errors.New(tf("sdkmanager не установил: %s", strings.Join(missing, ", ")))
	}
	return nil
}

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
