package dependencies

import (
	"archive/zip"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// gradleArchiveUsable проверяет, что в архиве есть корневой каталог gradle-<версия>:
// без него Gradle wrapper падает на первых файлах при распаковке.
func gradleArchiveUsable(archive, version string) bool {
	reader, err := zip.OpenReader(archive)
	if err != nil {
		return false
	}
	defer reader.Close()
	root := "gradle-" + version + "/"
	for _, entry := range reader.File {
		if entry.Name == root || strings.HasPrefix(entry.Name, root) {
			return true
		}
	}
	return false
}

// ensureGradleArchive пакует уже распакованный Gradle в zip, если установщик
// его не сохранил. Cordova передаёт этот архив wrapper'у как локальный
// дистрибутив: так сборка не зависит от повторной загрузки с services.gradle.org.
func ensureGradleArchive(home, archive, version string) error {
	if gradleArchiveUsable(archive, version) {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(archive), 0o755); err != nil {
		return err
	}

	part := archive + ".part"
	file, err := os.Create(part)
	if err != nil {
		return err
	}
	writer := zip.NewWriter(file)
	root := "gradle-" + version
	walkErr := filepath.WalkDir(home, func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(home, path)
		if err != nil {
			return err
		}
		if rel == "." {
			// Корневой каталог обязателен: wrapper создаёт его при распаковке,
			// иначе первые файлы в корне падают с FileNotFoundException.
			_, err := writer.Create(root + "/")
			return err
		}
		name := filepath.ToSlash(filepath.Join(root, rel))
		if entry.IsDir() {
			_, err := writer.Create(name + "/")
			return err
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		header, err := zip.FileInfoHeader(info)
		if err != nil {
			return err
		}
		header.Name = name
		header.Method = zip.Deflate
		target, err := writer.CreateHeader(header)
		if err != nil {
			return err
		}
		source, err := os.Open(path)
		if err != nil {
			return err
		}
		_, copyErr := io.Copy(target, source)
		closeErr := source.Close()
		if copyErr != nil {
			return copyErr
		}
		return closeErr
	})
	if walkErr != nil {
		_ = writer.Close()
		_ = file.Close()
		_ = os.Remove(part)
		return walkErr
	}
	if err := writer.Close(); err != nil {
		_ = file.Close()
		_ = os.Remove(part)
		return err
	}
	if err := file.Close(); err != nil {
		_ = os.Remove(part)
		return err
	}
	if err := os.Rename(part, archive); err != nil {
		_ = os.Remove(part)
		return err
	}
	return nil
}
