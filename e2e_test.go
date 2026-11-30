package main

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// TestBuildSampleZip — полная проверка конвейера на bin/sample-html5.zip.
// Запускается вручную: SATURN_E2E=1 go test -run TestBuildSampleZip -v
func TestBuildSampleZip(t *testing.T) {
	if os.Getenv("SATURN_E2E") == "" {
		t.Skip("установите SATURN_E2E=1, чтобы собрать настоящий APK")
	}
	archive, err := filepath.Abs(filepath.Join("bin", "sample-html5.zip"))
	if err != nil {
		t.Fatal(err)
	}
	if !fileExists(archive) {
		t.Fatalf("нет тестового архива %s", archive)
	}

	output := t.TempDir()
	t.Setenv("SATURN_OUTPUT", output)

	root, meta, err := prepareProject(context.Background(), archive)
	if err != nil {
		t.Fatal(err)
	}
	meta.Name = "Saturn Test"
	meta.ID = "com.saturn.test"
	meta.Version = "1.0.0"
	meta.Code = 1

	ctx, cancel := context.WithTimeout(context.Background(), 40*time.Minute)
	defer cancel()

	started := time.Now()
	path, err := buildAPK(ctx, buildRequest{
		bt:          buildTypes[0],
		projectRoot: root,
		meta:        meta,
	}, detectToolchain(), func(line string) { t.Log(line) }, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !fileExists(path) {
		t.Fatalf("APK не создан: %s", path)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Size() < 100*1024 {
		t.Fatalf("подозрительно маленький APK: %d байт", info.Size())
	}
	t.Logf("APK: %s (%d байт) за %s", path, info.Size(), time.Since(started).Round(time.Second))
}
