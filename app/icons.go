package main

import (
	"bytes"
	"image"
	"image/draw"
	_ "image/jpeg"
	"image/png"
	"math"

	"fyne.io/fyne/v2"
)

// appIcon — логотип приложения для окна, appIconRounded — тот же логотип
// со скруглёнными углами для шапки.
var (
	appIcon        = fyne.NewStaticResource("logo.png", logoPNG)
	appIconRounded = roundedIconResource("logo-rounded.png", logoPNG, headerIconRadius)
)

func roundedIconResource(name string, data []byte, radius float64) fyne.Resource {
	decoded, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return fyne.NewStaticResource(name, data)
	}
	bounds := decoded.Bounds()
	width, height := bounds.Dx(), bounds.Dy()
	source := image.NewRGBA(image.Rect(0, 0, width, height))
	draw.Draw(source, source.Bounds(), decoded, bounds.Min, draw.Src)

	rounded := image.NewRGBA(source.Bounds())
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			pixel := source.RGBAAt(x, y)
			coverage := roundedRectCoverage(float64(x)+0.5, float64(y)+0.5, float64(width), float64(height), radius)
			pixel.A = uint8(math.Round(float64(pixel.A) * coverage))
			rounded.SetRGBA(x, y, pixel)
		}
	}

	var buffer bytes.Buffer
	if err := png.Encode(&buffer, rounded); err != nil {
		return fyne.NewStaticResource(name, data)
	}
	return fyne.NewStaticResource(name, buffer.Bytes())
}

// roundedRectCoverage — доля пикселя внутри прямоугольника со скруглением r.
func roundedRectCoverage(px, py, width, height, radius float64) float64 {
	halfWidth, halfHeight := width/2, height/2
	qx := math.Abs(px-halfWidth) - (halfWidth - radius)
	qy := math.Abs(py-halfHeight) - (halfHeight - radius)
	outside := math.Hypot(math.Max(qx, 0), math.Max(qy, 0))
	inside := math.Min(math.Max(qx, qy), 0)
	distance := outside + inside - radius
	return math.Max(0, math.Min(1, 0.5-distance))
}

// copyImage копирует картинку в проект, по возможности перекодируя её в PNG,
// и возвращает её имя внутри проекта.
