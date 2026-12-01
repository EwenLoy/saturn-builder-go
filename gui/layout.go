// Package gui содержит переиспользуемые виджеты и раскладки Fyne.
package gui

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
)

// HSpace — прозрачная распорка заданной ширины внутри HBox.
func HSpace(width float32) fyne.CanvasObject {
	return container.NewGridWrap(fyne.NewSize(width, 1), canvas.NewRectangle(color.Transparent))
}

// FixedBand рисует единственный элемент узкой полосой заданной высоты.
type FixedBand struct {
	Height float32
}

// MinSize возвращает минимальный размер полосы.
func (f FixedBand) MinSize(objects []fyne.CanvasObject) fyne.Size {
	var width float32
	for _, obj := range objects {
		if obj.Visible() {
			width = fyne.Max(width, obj.MinSize().Width)
		}
	}
	return fyne.NewSize(width, f.Height)
}

// Layout укладывает элементы полосой заданной высоты.
func (f FixedBand) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	height := fyne.Min(f.Height, size.Height)
	for _, obj := range objects {
		if !obj.Visible() {
			continue
		}
		obj.Resize(fyne.NewSize(size.Width, height))
		obj.Move(fyne.NewPos(0, (size.Height-height)/2))
	}
}

// TightVBox укладывает элементы друг под другом с маленьким зазором —
// название и подпись в шапке должны стоять ближе обычного VBox.
type TightVBox struct {
	Gap float32
}

// MinSize возвращает минимальный размер колонки.
func (v TightVBox) MinSize(objects []fyne.CanvasObject) fyne.Size {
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
		height += v.Gap * float32(visible-1)
	}
	return fyne.NewSize(width, height)
}

// Layout укладывает элементы колонкой.
func (v TightVBox) Layout(objects []fyne.CanvasObject, size fyne.Size) {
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
		y += height + v.Gap
	}
}

// CenteredRow — обычный HBox прижимает подпись к верху, из-за чего текст
// «Инструменты готовы» оказывается выше кнопок; этот слой выравнивает всё
// по центру.
type CenteredRow struct {
	Gap float32
}

// MinSize возвращает минимальный размер ряда.
func (c CenteredRow) MinSize(objects []fyne.CanvasObject) fyne.Size {
	var width, height float32
	first := true
	for _, obj := range objects {
		if !obj.Visible() {
			continue
		}
		min := obj.MinSize()
		if !first {
			width += c.Gap
		}
		first = false
		width += min.Width
		if min.Height > height {
			height = min.Height
		}
	}
	return fyne.NewSize(width, height)
}

// Layout укладывает элементы рядом, выравнивая по центру по высоте.
func (c CenteredRow) Layout(objects []fyne.CanvasObject, size fyne.Size) {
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
			x += c.Gap
		}
		first = false
		obj.Resize(min)
		obj.Move(fyne.NewPos(x, (size.Height-min.Height)/2))
		x += min.Width
	}
}
