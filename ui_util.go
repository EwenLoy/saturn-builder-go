package main

import (
	"image/color"

	"fyne.io/fyne/v2"
)

// Цвета индикатора состояния инструментов.
var (
	toolchainReadyColor   = color.NRGBA{R: 0x2E, G: 0xCC, B: 0x71, A: 0xFF}
	toolchainMissingColor = color.NRGBA{R: 0xE5, G: 0x48, B: 0x4D, A: 0xFF}
)

// fixedHeight растягивает единственный элемент на всю ширину и задаёт ему
// минимальную высоту — так поля выбора выглядят крупнее стандартных.
type fixedHeight struct {
	height float32
}

func (f fixedHeight) MinSize(objects []fyne.CanvasObject) fyne.Size {
	var width, min float32
	for _, obj := range objects {
		if !obj.Visible() {
			continue
		}
		size := obj.MinSize()
		width = fyne.Max(width, size.Width)
		min = fyne.Max(min, size.Height)
	}
	return fyne.NewSize(width, fyne.Max(min, f.height))
}

func (f fixedHeight) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	for _, obj := range objects {
		if !obj.Visible() {
			continue
		}
		obj.Resize(fyne.NewSize(size.Width, fyne.Max(size.Height, f.height)))
		obj.Move(fyne.NewPos(0, 0))
	}
}

// Обычный HBox прижимает подпись к верху, из-за чего текст «Инструменты
// готовы» оказывается выше кнопок; этот слой выравнивает всё по центру.
type centeredRow struct {
	gap float32
}

func (c centeredRow) MinSize(objects []fyne.CanvasObject) fyne.Size {
	var width, height float32
	first := true
	for _, obj := range objects {
		if !obj.Visible() {
			continue
		}
		min := obj.MinSize()
		if !first {
			width += c.gap
		}
		first = false
		width += min.Width
		if min.Height > height {
			height = min.Height
		}
	}
	return fyne.NewSize(width, height)
}

func (c centeredRow) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	var x float32
	first := true
	for _, obj := range objects {
		if !obj.Visible() {
			obj.Move(fyne.NewPos(0, 0))
			obj.Resize(fyne.NewSize(0, 0))
			continue
		}
		min := obj.MinSize()
		if !first {
			x += c.gap
		}
		first = false
		obj.Resize(min)
		obj.Move(fyne.NewPos(x, (size.Height-min.Height)/2))
		x += min.Width
	}
}
