package main

import (
	"errors"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/storage"
	"github.com/ncruces/zenity"
)

// fileFilter — один фильтр системного диалога выбора файла.
type fileFilter struct {
	Label    string
	Patterns []string // например «*.zip» или «*.keystore», «*.jks»
}

// fileDialogOptions — параметры выбора или сохранения файла.
type fileDialogOptions struct {
	Title     string
	Filters   []fileFilter
	FileName  string // предлагаемое имя, важно для сохранения
	Save      bool
	Directory bool // выбрать каталог, а не файл
}

// browseFile показывает системный диалог выбора файла. Диалог открывается в
// отдельной горутине, а результат возвращается в поток Fyne. Если нативный
// диалог недоступен (например, в Linux нет zenity), используется диалог Fyne.
func (m *mainUI) browseFile(opts fileDialogOptions, onPick func(string)) {
	go func() {
		path, handled := nativeFileDialog(opts)
		if !handled {
			fyne.Do(func() { m.showFyneFileDialog(opts, onPick) })
			return
		}
		if path == "" {
			return
		}
		fyne.Do(func() { onPick(path) })
	}()
}

// browseDirectory открывает выбор каталога.
func (m *mainUI) browseDirectory(title string, onPick func(string)) {
	m.browseFile(fileDialogOptions{Title: title, Directory: true}, onPick)
}

// nativeFileDialog открывает диалог операционной системы. handled = false
// означает, что нативного диалога нет и нужен запасной вариант.
func nativeFileDialog(opts fileDialogOptions) (string, bool) {
	options := make([]zenity.Option, 0, 4)
	if opts.Title != "" {
		options = append(options, zenity.Title(opts.Title))
	}
	if opts.FileName != "" {
		options = append(options, zenity.Filename(opts.FileName))
	}
	if filters := zenityFilters(opts.Filters); len(filters) > 0 {
		options = append(options, zenity.FileFilters(filters))
	}
	if opts.Directory {
		options = append(options, zenity.Directory())
	}

	var (
		path string
		err  error
	)
	switch {
	case opts.Directory:
		path, err = zenity.SelectFile(options...)
	case opts.Save:
		path, err = zenity.SelectFileSave(append(options, zenity.ConfirmOverwrite())...)
	default:
		path, err = zenity.SelectFile(options...)
	}
	switch {
	case errors.Is(err, zenity.ErrCanceled):
		return "", true
	case err != nil:
		// Нативный бэкенд недоступен: покажем диалог Fyne.
		return "", false
	}
	return strings.TrimSpace(path), true
}

// zenityFilters переводит фильтры программы в фильтры zenity.
func zenityFilters(filters []fileFilter) zenity.FileFilters {
	result := make(zenity.FileFilters, 0, len(filters))
	for _, filter := range filters {
		if len(filter.Patterns) == 0 {
			continue
		}
		result = append(result, zenity.FileFilter{
			Name:     filter.Label,
			Patterns: filter.Patterns,
			CaseFold: true,
		})
	}
	return result
}

// showFyneFileDialog — запасной диалог на случай, когда системный недоступен.
func (m *mainUI) showFyneFileDialog(opts fileDialogOptions, onPick func(string)) {
	if opts.Directory {
		d := dialog.NewFolderOpen(func(uri fyne.ListableURI, err error) {
			if err != nil {
				m.showError(err)
				return
			}
			if uri == nil {
				return
			}
			if path := toPath(uri); path != "" {
				onPick(path)
			}
		}, m.win)
		d.Resize(fyne.NewSize(920, 620))
		d.Show()
		return
	}
	if opts.Save {
		d := dialog.NewFileSave(func(wc fyne.URIWriteCloser, err error) {
			if err != nil {
				m.showError(err)
				return
			}
			if wc == nil {
				return
			}
			uri := wc.URI()
			_ = wc.Close()
			if path := toPath(uri); path != "" {
				onPick(path)
			}
		}, m.win)
		d.SetFileName(opts.FileName)
		d.Show()
		return
	}

	d := dialog.NewFileOpen(func(rc fyne.URIReadCloser, err error) {
		if err != nil {
			m.showError(err)
			return
		}
		if rc == nil {
			return
		}
		uri := rc.URI()
		_ = rc.Close()
		if path := toPath(uri); path != "" {
			onPick(path)
		}
	}, m.win)
	if exts := filterExtensions(opts.Filters); len(exts) > 0 {
		d.SetFilter(storage.NewExtensionFileFilter(exts))
	}
	d.Resize(fyne.NewSize(920, 620))
	d.Show()
}

// filterExtensions возвращает расширения для фильтра Fyne.
func filterExtensions(filters []fileFilter) []string {
	var exts []string
	for _, filter := range filters {
		for _, pattern := range filter.Patterns {
			for _, part := range strings.Split(pattern, ";") {
				part = strings.TrimSpace(part)
				if strings.HasPrefix(part, "*.") {
					exts = append(exts, part[1:])
				}
			}
		}
	}
	return exts
}
