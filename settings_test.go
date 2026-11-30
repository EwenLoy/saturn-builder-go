package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAndroidPlatformsAndBuildTools(t *testing.T) {
	sdk := t.TempDir()
	for _, version := range []string{"33", "36", "35"} {
		dir := filepath.Join(sdk, "platforms", "android-"+version)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "android.jar"), []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for _, version := range []string{"34.0.0", "36.0.0", "35.0.1"} {
		dir := filepath.Join(sdk, "build-tools", version)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "aapt2.exe"), []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	platforms := androidPlatforms(sdk)
	if want := []string{"36", "35", "33"}; !equalStrings(platforms, want) {
		t.Errorf("платформы = %v, ожидалось %v", platforms, want)
	}
	tools := androidBuildTools(sdk)
	if want := []string{"36.0.0", "35.0.1", "34.0.0"}; !equalStrings(tools, want) {
		t.Errorf("build-tools = %v, ожидалось %v", tools, want)
	}
	if !containsVersion(platforms, googlePlayAPI) {
		t.Error("платформа android-36 должна считаться установленной")
	}
	if containsVersion(platforms, 34) {
		t.Error("android-34 не установлена")
	}
	if androidPlatforms("") != nil || androidBuildTools(t.TempDir()) != nil {
		t.Error("пустой SDK должен давать пустой список")
	}
}

func TestVersionNumberOrder(t *testing.T) {
	cases := map[string]int{
		"36":     36,
		"36.0.0": 360000,
		"9.0.1":  90001,
	}
	for input, want := range cases {
		if got := versionNumber(input); got != want {
			t.Errorf("versionNumber(%q) = %d, ожидалось %d", input, got, want)
		}
	}
	if versionNumber("36.0.0") <= versionNumber("35.9.9") {
		t.Error("36.0.0 должна быть новее 35.9.9")
	}
}

func TestFilterExtensions(t *testing.T) {
	filters := []fileFilter{
		{Label: "Keystore", Patterns: []string{"*.keystore", "*.jks"}},
		{Label: "Всё", Patterns: []string{"*"}},
	}
	got := filterExtensions(filters)
	if want := []string{".keystore", ".jks"}; !equalStrings(got, want) {
		t.Fatalf("расширения = %v, ожидалось %v", got, want)
	}
	if filterExtensions(nil) != nil {
		t.Error("без фильтров список должен быть пустым")
	}
}

func TestZenityFiltersKeepPatterns(t *testing.T) {
	filters := zenityFilters([]fileFilter{
		{Label: "ZIP-архивы", Patterns: []string{"*.zip"}},
		{Label: "", Patterns: nil},
	})
	if len(filters) != 1 {
		t.Fatalf("ожидался один фильтр, получено %d", len(filters))
	}
	if filters[0].Name != "ZIP-архивы" || len(filters[0].Patterns) != 1 || !filters[0].CaseFold {
		t.Fatalf("фильтр испорчен: %+v", filters[0])
	}
}

func TestSDKInstallCommandMentionsTarget(t *testing.T) {
	tc := &toolchain{SDKHome: filepath.Join("C:", "Android", "Sdk")}
	command := sdkInstallCommand(tc)
	for _, want := range []string{"sdkmanager", "platforms;android-36", "build-tools;36.0.0"} {
		if !strings.Contains(command, want) {
			t.Errorf("команда не содержит %q: %s", want, command)
		}
	}
}

func TestToolchainValueFallbacks(t *testing.T) {
	if got := toolchainValue("", "", "нет"); got != "нет" {
		t.Errorf("toolchainValue без пути = %q", got)
	}
	if got := toolchainValue("", "/opt/node", "нет"); got != "/opt/node" {
		t.Errorf("toolchainValue без версии = %q", got)
	}
	if got := toolchainValue("v20", "/opt/node", "нет"); got != "v20 · /opt/node" {
		t.Errorf("toolchainValue = %q", got)
	}
	if got := pathOr("", "не найден"); got != "не найден" {
		t.Errorf("pathOr = %q", got)
	}
	if got := joinOr(nil, "не найдены"); got != "не найдены" {
		t.Errorf("joinOr = %q", got)
	}
}

func TestGooglePlayTargetIsAndroid16(t *testing.T) {
	if googlePlayAPI != 36 || googlePlayAPIName != "Android 16" {
		t.Fatalf("требование Google Play устарело: API %d, %s", googlePlayAPI, googlePlayAPIName)
	}
}

func TestOrientationOptions(t *testing.T) {
	for _, value := range []string{"default", "portrait", "landscape"} {
		if got := orientationFromTitle(orientationTitle(value)); got != value {
			t.Errorf("ориентация %q потерялась: %q", value, got)
		}
	}
	if got := orientationValue("unknown"); got != defaultOrientation {
		t.Errorf("неизвестная ориентация = %q", got)
	}
	if got := orientationFromTitle("Портрет"); got != "portrait" {
		t.Errorf("Портрет = %q", got)
	}
	if got := orientationFromTitle("unknown"); got != defaultOrientation {
		t.Errorf("неизвестный пункт = %q", got)
	}
}

func TestWhitelistHosts(t *testing.T) {
	got := whitelistHosts("http://*/*, https://example.com; https://cdn.example.com")
	want := []string{"http://*/*", "https://example.com", "https://cdn.example.com"}
	if !equalStrings(got, want) {
		t.Fatalf("адреса = %v, ожидалось %v", got, want)
	}
	if def := whitelistHosts("   "); !equalStrings(def, []string{"http://*/*", "https://*/*"}) {
		t.Fatalf("по умолчанию = %v", def)
	}
}

func equalStrings(got, want []string) bool {
	if len(got) != len(want) {
		return false
	}
	for i := range got {
		if got[i] != want[i] {
			return false
		}
	}
	return true
}
