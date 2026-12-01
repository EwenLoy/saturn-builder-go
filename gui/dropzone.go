package gui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/EwenLoy/saturn-builder-go/lang"
)

const (
	dropZoneMinHeight = 172
	dropZoneRadius    = 12
	dropIconSize      = 52
	dropDashLength    = 9
	dropDashGap       = 6
	dropDashThickness = 1.5
	dropDashPool      = 480

	dropPromptTitle    = "Перетащите ZIP сюда или нажмите, чтобы выбрать"
	dropPromptSubtitle = "Архив HTML5 (index.html) или Cordova (config.xml)"
	dropActiveTitle    = "Отпустите файл, чтобы загрузить архив"
	dropActiveSubtitle = "Нужен файл с расширением .zip"
)

// dropLoadedIcon — зелёная галочка в области, когда архив уже выбран.
var dropLoadedIcon = theme.NewSuccessThemedResource(theme.ConfirmIcon())

// dropZone — большая область с пунктирной рамкой: сюда перетаскивают ZIP,
// а щелчок открывает системный диалог выбора файла.
type DropZone struct {
	widget.BaseWidget

	icon     *widget.Icon
	title    *widget.Label
	subtitle *widget.Label

	background *canvas.Rectangle
	dashes     []*canvas.Rectangle

	onTapped func()
	hovered  bool
	dragging bool
	loaded   bool
	archName string
	archPath string
}

func NewDropZone(onTapped func()) *DropZone {
	zone := &DropZone{onTapped: onTapped}
	zone.icon = widget.NewIcon(theme.UploadIcon())
	zone.title = widget.NewLabelWithStyle(lang.T(dropPromptTitle),
		fyne.TextAlignCenter, fyne.TextStyle{Bold: true})
	zone.title.Wrapping = fyne.TextWrapWord
	zone.subtitle = widget.NewLabel(lang.T(dropPromptSubtitle))
	zone.subtitle.Alignment = fyne.TextAlignCenter
	zone.subtitle.Importance = widget.LowImportance
	zone.subtitle.Wrapping = fyne.TextWrapWord
	zone.ExtendBaseWidget(zone)
	return zone
}

// SetPrompt возвращает надписи приглашения.
func (d *DropZone) SetPrompt(title, subtitle string) {
	d.title.SetText(title)
	d.subtitle.SetText(subtitle)
	d.Refresh()
}

// SetArchive показывает выбранный архив вместо приглашения.
func (d *DropZone) SetArchive(name, path string) {
	d.loaded = true
	d.archName, d.archPath = name, path
	if !d.dragging {
		d.SetPrompt(name, path)
	}
	d.syncIcon()
}

// ClearArchive возвращает приглашение после ошибки.
func (d *DropZone) ClearArchive() {
	d.loaded = false
	d.archName, d.archPath = "", ""
	d.restorePrompt()
	d.syncIcon()
}

// SetDragging переключает вид на время перетаскивания файла над окном.
func (d *DropZone) SetDragging(active bool) {
	if d.dragging == active {
		return
	}
	d.dragging = active
	d.hovered = active
	if active {
		d.SetPrompt(lang.T(dropActiveTitle), lang.T(dropActiveSubtitle))
	} else {
		d.restorePrompt()
	}
	d.syncIcon()
	d.Refresh()
}

// syncIcon показывает галочку у загруженного архива и стрелку загрузки в
// остальных состояниях.
func (d *DropZone) syncIcon() {
	if d.icon == nil {
		return
	}
	if d.loaded && !d.dragging {
		d.icon.SetResource(dropLoadedIcon)
		return
	}
	d.icon.SetResource(theme.UploadIcon())
}

func (d *DropZone) restorePrompt() {
	if d.loaded {
		d.SetPrompt(d.archName, d.archPath)
		return
	}
	d.SetPrompt(lang.T(dropPromptTitle), lang.T(dropPromptSubtitle))
}

func (d *DropZone) Tapped(*fyne.PointEvent) {
	if d.onTapped != nil {
		d.onTapped()
	}
}

// Cursor показывает «руку», чтобы область читалась как кнопка.
func (d *DropZone) Cursor() desktop.Cursor { return desktop.PointerCursor }

func (d *DropZone) MouseIn(*desktop.MouseEvent) {
	d.hovered = true
	d.Refresh()
}

func (d *DropZone) MouseMoved(*desktop.MouseEvent) {}

func (d *DropZone) MouseOut() {
	d.hovered = false
	d.Refresh()
}

func (d *DropZone) CreateRenderer() fyne.WidgetRenderer {
	d.background = canvas.NewRectangle(theme.Color(theme.ColorNameInputBackground))
	d.background.CornerRadius = dropZoneRadius

	dashes := make([]fyne.CanvasObject, 0, dropDashPool)
	d.dashes = d.dashes[:0]
	for i := 0; i < dropDashPool; i++ {
		dash := canvas.NewRectangle(theme.Color(theme.ColorNameDisabled))
		dash.Hide()
		d.dashes = append(d.dashes, dash)
		dashes = append(dashes, dash)
	}

	objects := make([]fyne.CanvasObject, 0, len(dashes)+4)
	objects = append(objects, d.background)
	objects = append(objects, dashes...)
	objects = append(objects, d.icon, d.title, d.subtitle)
	return &dropZoneRenderer{zone: d, objects: objects}
}

type dropZoneRenderer struct {
	zone    *DropZone
	objects []fyne.CanvasObject
}

func (r *dropZoneRenderer) Objects() []fyne.CanvasObject { return r.objects }

func (r *dropZoneRenderer) Destroy() {}

func (r *dropZoneRenderer) MinSize() fyne.Size {
	zone := r.zone
	pad := theme.Padding() * 3
	width := fyne.Max(zone.title.MinSize().Width, zone.subtitle.MinSize().Width) + pad
	return fyne.NewSize(width, dropZoneMinHeight)
}

func (r *dropZoneRenderer) Layout(size fyne.Size) {
	zone := r.zone
	zone.background.Move(fyne.NewPos(0, 0))
	zone.background.Resize(size)

	r.layoutDashes(size)

	pad := theme.Padding() * 2
	contentWidth := fyne.Max(size.Width-pad*2, 1)

	// Сначала задаём ширину, чтобы подписи перенеслись по словам, и только
	// потом измеряем высоту — иначе текст выезжает вверх.
	zone.title.Resize(fyne.NewSize(contentWidth, zone.title.MinSize().Height))
	zone.subtitle.Resize(fyne.NewSize(contentWidth, zone.subtitle.MinSize().Height))
	titleSize := zone.title.MinSize()
	subtitleSize := zone.subtitle.MinSize()

	iconSize := fyne.NewSize(dropIconSize, dropIconSize)
	gap := theme.Padding()
	total := iconSize.Height + gap + titleSize.Height + gap/2 + subtitleSize.Height
	y := (size.Height - total) / 2
	if y < theme.Padding() {
		y = theme.Padding()
	}

	zone.icon.Resize(iconSize)
	zone.icon.Move(fyne.NewPos((size.Width-iconSize.Width)/2, y))
	y += iconSize.Height + gap

	zone.title.Resize(fyne.NewSize(contentWidth, titleSize.Height))
	zone.title.Move(fyne.NewPos(pad, y))
	y += titleSize.Height + gap/2

	zone.subtitle.Resize(fyne.NewSize(contentWidth, subtitleSize.Height))
	zone.subtitle.Move(fyne.NewPos(pad, y))
}

// layoutDashes раскладывает пунктир по периметру области.
func (r *dropZoneRenderer) layoutDashes(size fyne.Size) {
	zone := r.zone
	thick := float32(dropDashThickness)
	inset := thick / 2
	step := float32(dropDashLength) + dropDashGap

	index := 0
	place := func(x, y, width, height float32) bool {
		if index >= len(zone.dashes) || width <= 0 || height <= 0 {
			return false
		}
		dash := zone.dashes[index]
		index++
		dash.Move(fyne.NewPos(x, y))
		dash.Resize(fyne.NewSize(width, height))
		dash.Show()
		return true
	}

	innerRight := size.Width - inset
	innerBottom := size.Height - inset - thick

	// Верх и низ, слева направо.
	for x := inset; x < innerRight; x += step {
		width := fyne.Min(float32(dropDashLength), innerRight-x)
		if !place(x, inset, width, thick) {
			break
		}
	}
	for x := inset; x < innerRight; x += step {
		width := fyne.Min(float32(dropDashLength), innerRight-x)
		if !place(x, innerBottom, width, thick) {
			break
		}
	}

	// Боковины, сверху вниз, без углов (их уже закрыли ряды).
	left := inset
	right := size.Width - inset - thick
	for y := inset + step; y < innerBottom; y += step {
		height := fyne.Min(float32(dropDashLength), innerBottom-y)
		if !place(left, y, thick, height) {
			break
		}
	}
	for y := inset + step; y < innerBottom; y += step {
		height := fyne.Min(float32(dropDashLength), innerBottom-y)
		if !place(right, y, thick, height) {
			break
		}
	}

	for i := index; i < len(zone.dashes); i++ {
		zone.dashes[i].Hide()
	}
}

func (r *dropZoneRenderer) Refresh() {
	zone := r.zone
	border := theme.Color(theme.ColorNameDisabled)
	if zone.hovered {
		border = theme.Color(theme.ColorNamePrimary)
	}
	for _, dash := range zone.dashes {
		dash.FillColor = border
	}
	zone.background.FillColor = theme.Color(theme.ColorNameInputBackground)
	zone.background.Refresh()
	for _, dash := range zone.dashes {
		dash.Refresh()
	}
	zone.icon.Refresh()
	zone.title.Refresh()
	zone.subtitle.Refresh()
	r.Layout(zone.Size())
}
