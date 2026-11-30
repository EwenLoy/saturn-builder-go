package main

import (
	"archive/tar"
	"compress/gzip"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestInstallPlanCoversSupportedSystems(t *testing.T) {
	node, jdk, sdk, gradle := installPlan()
	if runtime.GOOS != "windows" && runtime.GOOS != "linux" {
		return
	}
	if runtime.GOARCH != "amd64" {
		if node != "" {
			t.Fatal("для не-amd64 плана быть не должно")
		}
		return
	}
	for name, value := range map[string]string{"node": node, "jdk": jdk, "sdk": sdk, "gradle": gradle} {
		if value == "" {
			t.Fatalf("пустая ссылка для %s", name)
		}
	}
	if !strings.Contains(node, installNodeVersion) {
		t.Errorf("в ссылке Node нет версии: %s", node)
	}
	if !strings.Contains(jdk, installJDKFileStem) {
		t.Errorf("в ссылке JDK нет версии: %s", jdk)
	}
	if !strings.HasSuffix(gradle, ".zip") {
		t.Errorf("Gradle должен быть zip: %s", gradle)
	}
}

func TestSafeArchivePath(t *testing.T) {
	root := t.TempDir()
	if _, ok := safeArchivePath(root, "../evil.txt"); ok {
		t.Fatal("путь с .. принят")
	}
	if _, ok := safeArchivePath(root, "C:/evil.txt"); ok {
		t.Fatal("путь с двоеточием принят")
	}
	target, ok := safeArchivePath(root, "toolchains/node/node.exe")
	if !ok || !strings.HasPrefix(target, filepath.Clean(root)) {
		t.Fatalf("обычный путь отклонён: %s, %v", target, ok)
	}
}

func TestExtractZipArchiveStripsPrefix(t *testing.T) {
	dir := t.TempDir()
	archive := filepath.Join(dir, "tools.zip")
	makeZip(t, archive, map[string]string{
		"cmdline-tools/bin/sdkmanager": "bin",
		"cmdline-tools/lib/extra.jar":  "jar",
	})
	target := filepath.Join(dir, "latest")
	if err := extractZipArchive(archive, target, "cmdline-tools/"); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"bin/sdkmanager", "lib/extra.jar"} {
		if !fileExists(filepath.Join(target, filepath.FromSlash(name))) {
			t.Errorf("%s не распакован", name)
		}
	}
}

func TestExtractZipArchiveRejectsTraversal(t *testing.T) {
	dir := t.TempDir()
	archive := filepath.Join(dir, "evil.zip")
	makeZip(t, archive, map[string]string{"../evil.txt": "x"})
	if err := extractZipArchive(archive, filepath.Join(dir, "out"), ""); err == nil {
		t.Fatal("ожидалась ошибка для пути с ..")
	}
}

func TestExtractTarArchive(t *testing.T) {
	dir := t.TempDir()
	archive := filepath.Join(dir, "node.tar.gz")
	file, err := os.Create(archive)
	if err != nil {
		t.Fatal(err)
	}
	gzipWriter := gzip.NewWriter(file)
	tarWriter := tar.NewWriter(gzipWriter)
	entries := []struct {
		name string
		body string
		mode int64
	}{
		{"node-v20/bin/node", "binary", 0o755},
		{"node-v20/README.md", "readme", 0o644},
	}
	for _, entry := range entries {
		header := &tar.Header{Name: entry.name, Mode: entry.mode, Size: int64(len(entry.body)), Typeflag: tar.TypeReg}
		if err := tarWriter.WriteHeader(header); err != nil {
			t.Fatal(err)
		}
		if _, err := tarWriter.Write([]byte(entry.body)); err != nil {
			t.Fatal(err)
		}
	}
	if err := tarWriter.Close(); err != nil {
		t.Fatal(err)
	}
	if err := gzipWriter.Close(); err != nil {
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}

	target := filepath.Join(dir, "out")
	if err := extractTarArchive(archive, target, ""); err != nil {
		t.Fatal(err)
	}
	if !fileExists(filepath.Join(target, "node-v20", "bin", "node")) {
		t.Fatal("бинарник Node не распакован")
	}
}

func TestWriteSDKLicenses(t *testing.T) {
	sdk := t.TempDir()
	if err := writeSDKLicenses(sdk); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(sdk, "licenses", "android-sdk-license"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "24333f8a") {
		t.Fatalf("лицензия записана неверно: %q", data)
	}
}

func TestDownloadWritesFile(t *testing.T) {
	payload := strings.Repeat("saturn-", 4096)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Length", strconv.Itoa(len(payload)))
		_, _ = io.WriteString(w, payload)
	}))
	defer server.Close()

	root := t.TempDir()
	installer := newDepInstaller(root, nil, nil)
	path, err := installer.download(context.Background(), server.URL+"/node.zip", "Node.js", 0, 10)
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != payload {
		t.Fatalf("файл скачан неверно: %d байт", len(data))
	}
	if entries, err := os.ReadDir(filepath.Join(root, "downloads")); err != nil || len(entries) != 1 {
		t.Fatalf("во временном каталоге лишние файлы: %v, %v", entries, err)
	}
}

func TestRunCommandInputRunsBatchFile(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("cmd.exe нужен только на Windows")
	}
	dir := filepath.Join(t.TempDir(), "space dir")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	batch := filepath.Join(dir, "hello.cmd")
	if err := os.WriteFile(batch, []byte("@echo off\r\necho hello-from-batch\r\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	var lines []string
	err := runCommandInput(context.Background(), dir, os.Environ(), batch, nil, "", func(line string) {
		lines = append(lines, line)
	})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(strings.Join(lines, "\n"), "hello-from-batch") {
		t.Fatalf("вывод .cmd не получен: %v", lines)
	}
}

func TestDepInstallerStopsOnCancel(t *testing.T) {
	root := t.TempDir()
	t.Setenv("SATURN_DEPS", root)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	done := make(chan error, 1)
	go func() {
		done <- newDepInstaller(root, nil, nil).run(ctx)
	}()
	select {
	case err := <-done:
		if err == nil {
			t.Fatal("отменённая установка завершилась без ошибки")
		}
	case <-time.After(10 * time.Second):
		t.Fatal("установка не остановилась по отмене")
	}
}

func TestDetectToolchainSupportsLegacyLayout(t *testing.T) {
	deps := t.TempDir()
	t.Setenv("SATURN_DEPS", deps)
	t.Setenv("JAVA_HOME", "")

	touchFile(t, filepath.Join(deps, "node", "bin", "node"))
	touchFile(t, filepath.Join(deps, "node", "lib", "node_modules", "npm", "bin", "npm-cli.js"))
	touchFile(t, filepath.Join(deps, "jdk", "bin", "java.exe"))
	touchFile(t, filepath.Join(deps, "android-sdk", "platforms", "android-36", "android.jar"))
	touchFile(t, filepath.Join(deps, "android-sdk", "build-tools", "36.0.0", "aapt2.exe"))
	touchFile(t, filepath.Join(deps, "android-sdk", "platform-tools", "adb.exe"))
	touchFile(t, filepath.Join(deps, "cordova-cli", "node_modules", "cordova", "bin", "cordova"))
	touchFile(t, filepath.Join(deps, "gradle", "bin", "gradle"))

	tc := detectToolchain()
	if tc.NodeExe == "" {
		t.Error("Node.js из старой раскладки не найден")
	}
	if tc.NpmJS == "" {
		t.Error("npm из старой раскладки не найден")
	}
	if tc.JavaHome == "" {
		t.Error("JDK из старой раскладки не найден")
	}
	if tc.SDKHome == "" {
		t.Error("Android SDK не найден")
	}
	if tc.CordovaJS == "" {
		t.Error("Cordova CLI не найден")
	}
	if tc.GradleHome == "" {
		t.Error("Gradle не найден")
	}
	if missing := tc.missingItems(); len(missing) > 0 {
		t.Fatalf("не хватает инструментов: %v", missing)
	}
}

func touchFile(t *testing.T, path string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
}
