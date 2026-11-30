package main

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/theme"
)

func TestDropZonePromptAndArchive(t *testing.T) {
	a := test.NewApp()
	defer a.Quit()

	zone := newDropZone(nil)
	w := test.NewWindow(zone)
	defer w.Close()
	w.Resize(fyne.NewSize(600, 200))

	if got := zone.MinSize().Height; got != dropZoneMinHeight {
		t.Fatalf("высота области %v, ожидалось %v", got, dropZoneMinHeight)
	}
	if zone.title.Text != "Перетащите ZIP сюда или нажмите, чтобы выбрать" {
		t.Fatalf("неверное приглашение: %q", zone.title.Text)
	}

	zone.SetArchive("my-app.zip", `C:\projects\my-app.zip`)
	if zone.title.Text != "my-app.zip" || zone.subtitle.Text != `C:\projects\my-app.zip` {
		t.Fatalf("архив не показан: %q / %q", zone.title.Text, zone.subtitle.Text)
	}
	if zone.icon.Resource == nil || zone.icon.Resource.Name() == theme.UploadIcon().Name() {
		t.Fatal("у загруженного архива должна быть зелёная галочка")
	}
	loadedName := zone.icon.Resource.Name()

	zone.SetDragging(true)
	if zone.icon.Resource.Name() != theme.UploadIcon().Name() {
		t.Fatal("во время перетаскивания показывается стрелка загрузки")
	}
	zone.SetDragging(false)
	if zone.icon.Resource.Name() != loadedName {
		t.Fatal("после перетаскивания галочка потерялась")
	}

	zone.ClearArchive()
	if zone.title.Text == "my-app.zip" {
		t.Fatal("приглашение не вернулось")
	}
	if zone.icon.Resource.Name() != theme.UploadIcon().Name() {
		t.Fatal("после сброса архива вернулась не стрелка загрузки")
	}
}

func TestDropZoneDashesAroundPerimeter(t *testing.T) {
	a := test.NewApp()
	defer a.Quit()

	zone := newDropZone(nil)
	w := test.NewWindow(zone)
	defer w.Close()
	w.Resize(fyne.NewSize(600, 200))
	zone.Resize(fyne.NewSize(600, 200))
	zone.Refresh()

	visible := 0
	for _, dash := range zone.dashes {
		if !dash.Visible() {
			continue
		}
		visible++
		pos := dash.Position()
		size := dash.Size()
		if pos.X < 0 || pos.Y < 0 {
			t.Fatalf("пунктир за пределами области: %v", pos)
		}
		if pos.X+size.Width > 600.5 || pos.Y+size.Height > 200.5 {
			t.Fatalf("пунктир выходит за край: %v + %v", pos, size)
		}
	}
	if visible < 40 {
		t.Fatalf("пунктира слишком мало: %d", visible)
	}
}
