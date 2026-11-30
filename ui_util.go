package main

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
)

// Цвета индикатора состояния инструментов.
var (
	toolchainReadyColor   = color.NRGBA{R: 0x2E, G: 0xCC, B: 0x71, A: 0xFF}
	toolchainMissingColor = color.NRGBA{R: 0xE5, G: 0x48, B: 0x4D, A: 0xFF}
)

// hSpacer — прозрачная распорка заданной ширины внутри HBox.
func hSpacer(width float32) fyne.CanvasObject {
	return container.NewGridWrap(fyne.NewSize(width, 1), canvas.NewRectangle(color.Transparent))
}

// fixedBand рисует единственный элемент узкой полосой заданной высоты.
type fixedBand struct {
	height float32
}

func (f fixedBand) MinSize(objects []fyne.CanvasObject) fyne.Size {
	var width float32
	for _, obj := range objects {
		if obj.Visible() {
			width = fyne.Max(width, obj.MinSize().Width)
		}
	}
	return fyne.NewSize(width, f.height)
}

func (f fixedBand) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	height := fyne.Min(f.height, size.Height)
	for _, obj := range objects {
		if !obj.Visible() {
			continue
		}
		obj.Resize(fyne.NewSize(size.Width, height))
		obj.Move(fyne.NewPos(0, (size.Height-height)/2))
	}
}

// tightVBox укладывает элементы друг под другом с маленьким зазором —
// название и подпись в шапке должны стоять ближе обычного VBox.
type tightVBox struct {
	gap float32
}

func (t tightVBox) MinSize(objects []fyne.CanvasObject) fyne.Size {
	var width, height float32
	visible := 0
	for _, obj := range objects {
		if !obj.Visible() {
			continue
		}
		size := obj.MinSize()
		width = fyne.Max(width, size.Width)
		height += size.Height
		visible++
	}
	if visible > 1 {
		height += t.gap * float32(visible-1)
	}
	return fyne.NewSize(width, height)
}

func (t tightVBox) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	var y float32
	for _, obj := range objects {
		if !obj.Visible() {
			obj.Move(fyne.NewPos(0, y))
			obj.Resize(fyne.NewSize(0, 0))
			continue
		}
		height := obj.MinSize().Height
		obj.Resize(fyne.NewSize(size.Width, height))
		obj.Move(fyne.NewPos(0, y))
		y += height + t.gap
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
