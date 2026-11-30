package main

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

// TestBuildAllTypes — проверяет подписанные, неподписанные и AAB-типы.
// Запуск: SATURN_E2E_TYPES=1 go test -run TestBuildAllTypes -v .
func TestBuildAllTypes(t *testing.T) {
	if os.Getenv("SATURN_E2E_TYPES") == "" {
		t.Skip("установите SATURN_E2E_TYPES=1, чтобы собрать все типы")
	}
	archive, err := filepath.Abs(filepath.Join("bin", "sample-html5.zip"))
	if err != nil {
		t.Fatal(err)
	}
	root, meta, err := prepareProject(context.Background(), archive)
	if err != nil {
		t.Fatal(err)
	}
	meta.Name = "Saturn Types"
	meta.ID = "com.saturn.types"
	meta.Version = "1.0.0"
	meta.Code = 1

	tc := detectToolchain()
	if err := tc.require(); err != nil {
		t.Fatal(err)
	}
	keystore := newTestKeystore(t, tc)

	outputs := t.TempDir()
	t.Setenv("SATURN_OUTPUT", outputs)

	wanted := []buildType{
		buildTypes[1], // Неподписанный релиз APK
		buildTypes[4], // Подписанный релиз APK
		buildTypes[3], // Подписанный отладочный APK
		buildTypes[5], // Подписанный AAB
	}
	for _, bt := range wanted {
		bt := bt
		t.Run(bt.key, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Minute)
			defer cancel()
			req := buildRequest{bt: bt, projectRoot: root, meta: meta}
			if bt.signed {
				req.keystorePath = keystore
				req.alias = "test"
				req.storePass = "test123"
				req.keyPass = "test123"
			}
			path, buildErr := buildAPK(ctx, req, tc, func(line string) { t.Log(line) }, nil)
			if buildErr != nil {
				t.Fatal(buildErr)
			}
			if !fileExists(path) {
				t.Fatalf("файл не создан: %s", path)
			}
			if !strings.HasSuffix(path, bt.extension()) {
				t.Fatalf("неверное расширение: %s", path)
			}
			info, statErr := os.Stat(path)
			if statErr != nil {
				t.Fatal(statErr)
			}
			if info.Size() < 100*1024 {
				t.Fatalf("подозрительно маленький файл: %d байт", info.Size())
			}
			if bt.signed && !bt.bundle {
				verifySignature(t, tc, path)
			}
			t.Logf("%s: %s (%d байт)", bt.title, filepath.Base(path), info.Size())
		})
	}
}

// verifySignature проверяет, что APK подписан именно нашим сертификатом.
func verifySignature(t *testing.T, tc *toolchain, apk string) {
	t.Helper()
	name := "apksigner"
	if runtime.GOOS == "windows" {
		name = "apksigner.bat"
	}
	matches := glob(filepath.Join(tc.SDKHome, "build-tools", "*", name))
	if len(matches) == 0 {
		t.Skip("apksigner не найден")
	}
	cmd := exec.Command(matches[len(matches)-1], "verify", "--print-certs", apk)
	cmd.Env = tc.env()
	cmd.SysProcAttr = hiddenWindow()
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("apksigner verify: %v: %s", err, out)
	}
	if !strings.Contains(string(out), "Saturn Test") {
		t.Fatalf("APK подписан не нашим сертификатом: %s", out)
	}
}

// newTestKeystore создаёт временный keystore через keytool из найденного JDK.
func newTestKeystore(t *testing.T, tc *toolchain) string {
	t.Helper()
	keytool := filepath.Join(tc.JavaHome, "bin", "keytool.exe")
	if !fileExists(keytool) {
		t.Skipf("keytool не найден: %s", keytool)
	}
	path := filepath.Join(t.TempDir(), "test.keystore")
	cmd := exec.Command(keytool, "-genkeypair",
		"-keystore", path,
		"-alias", "test",
		"-storepass", "test123",
		"-keypass", "test123",
		"-keyalg", "RSA",
		"-keysize", "2048",
		"-validity", "10000",
		"-dname", "CN=Saturn Test, O=Test, C=US",
	)
	cmd.SysProcAttr = hiddenWindow()
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("keytool: %v: %s", err, out)
	}
	return path
}
