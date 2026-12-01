package runtime

import (
	"errors"
	"fmt"
	"image"
	_ "image/jpeg"
	"image/png"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
)

func copyImage(source, target string) string {
	if source == "" || !FileExists(source) {
		return ""
	}
	if err := writePNGImage(source, target); err != nil {
		if err := copyFile(source, target); err != nil {
			return ""
		}
	}
	return filepath.Base(target)
}

// writePNGImage перекодирует PNG/JPEG в PNG: Cordova надёжно принимает
// иконку и splash только в этом формате.
func writePNGImage(source, target string) error {
	in, err := os.Open(source)
	if err != nil {
		return err
	}
	defer in.Close()
	decoded, _, err := image.Decode(in)
	if err != nil {
		return err
	}
	out, err := os.Create(target)
	if err != nil {
		return err
	}
	if err := png.Encode(out, decoded); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}

func ensurePackageJSON(root string) error {
	path := filepath.Join(root, "package.json")
	if FileExists(path) {
		return nil
	}
	slug := Sanitize(filepath.Base(root))
	if slug == "" {
		slug = "saturn-app"
	}
	body := fmt.Sprintf("{\n  \"name\": \"%s\",\n  \"version\": \"1.0.0\",\n  \"private\": true,\n  \"dependencies\": {}\n}\n", slug)
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		return err
	}
	return nil
}

// ---------------------------------------------------------------- сборка

// findArtifact ищет свежий APK/AAB нужного типа сборки.
func findArtifact(root string, bt BuildType) (string, error) {
	kind := "apk"
	if bt.Bundle {
		kind = "bundle"
	}
	base := filepath.Join(root, "platforms", "android", "app", "build", "outputs", kind)
	buildWord := "debug"
	if bt.Release {
		buildWord = "release"
	}
	var best string
	bestScore, bestTime := -1, time.Time{}
	err := filepath.WalkDir(base, func(path string, entry os.DirEntry, err error) error {
		if err != nil || entry.IsDir() || !strings.EqualFold(filepath.Ext(path), bt.Extension()) {
			return nil
		}
		info, statErr := entry.Info()
		if statErr != nil {
			return nil
		}
		lower := strings.ToLower(path)
		score := 0
		if strings.Contains(lower, buildWord) {
			score += 2
		}
		if bt.Signed && !strings.Contains(lower, "unsigned") {
			score += 2
		}
		if !bt.Signed && strings.Contains(lower, "unsigned") {
			score++
		}
		if score > bestScore || (score == bestScore && info.ModTime().After(bestTime)) {
			best, bestScore, bestTime = path, score, info.ModTime()
		}
		return nil
	})
	if err != nil || best == "" {
		return "", errors.New(t("готовый файл не найден: смотрите журнал сборки"))
	}
	return best, nil
}

func copyArtifact(artifact string, meta Meta, bt BuildType) (string, error) {
	dir := OutputDir()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	id := meta.ID
	if id == "" {
		id = meta.Name
	}
	name := strings.NewReplacer(".", "-", "_", "-", " ", "-").Replace(strings.ToLower(id))
	name = strings.Trim(Sanitize(name), "-")
	if name == "" {
		name = "app"
	}
	version := meta.Version
	if version == "" {
		version = "1.0.0"
	}
	target := filepath.Join(dir, fmt.Sprintf("%s-%s-%d-%s%s", name, version, meta.Code, bt.Key, bt.Extension()))
	if err := copyFile(artifact, target); err != nil {
		return "", err
	}
	return target, nil
}

func copyFile(source, target string) error {
	in, err := os.Open(source)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.Create(target)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}

// ---------------------------------------------------------------- процессы
