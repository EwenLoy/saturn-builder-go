package dependencies

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	rt "github.com/EwenLoy/saturn-builder-go/runtime"
)

// MissingAndroidComponents возвращает компоненты sdkmanager, которых не
// хватает проекту. Пустой список — всё на месте.
func (tc *Toolchain) MissingAndroidComponents(platform int, buildTools string) []string {
	sdk := tc.SDKHome
	if sdk == "" {
		return nil
	}
	var missing []string
	if platform > 0 {
		jar := filepath.Join(sdk, "platforms", fmt.Sprintf("android-%d", platform), "android.jar")
		if len(rt.Glob(jar)) == 0 {
			missing = append(missing, fmt.Sprintf("platforms;android-%d", platform))
		}
	}
	if buildTools != "" {
		binary := filepath.Join(sdk, "build-tools", buildTools, "aapt2*")
		if len(rt.Glob(binary)) == 0 {
			missing = append(missing, "build-tools;"+buildTools)
		}
	}
	return missing
}

// InstallAndroidComponents ставит недостающие компоненты через sdkmanager.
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

	env := tc.Env()
	licenseExe, licenseArgs := sdkManagerCommand(sdk, tc.JavaHome, []string{"--sdk_root=" + sdk, "--licenses"})
	if err := rt.RunCommandInput(ctx, sdk, env, licenseExe, licenseArgs, strings.Repeat("y\n", 200), log); err != nil && log != nil {
		log(tf("Предупреждение: sdkmanager --licenses: %v", err))
	}
	for _, component := range components {
		if err := ctx.Err(); err != nil {
			return err
		}
		if log != nil {
			log(tf("Установка компонента Android SDK: %s", component))
		}
		commandExe, args := sdkManagerCommand(sdk, tc.JavaHome, []string{"--sdk_root=" + sdk, "--verbose", component})
		if err := rt.RunCommandInput(ctx, sdk, env, commandExe, args, strings.Repeat("y\n", 200), log); err != nil {
			return fmt.Errorf("sdkmanager %s: %w", component, err)
		}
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
