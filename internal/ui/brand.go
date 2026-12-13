package ui

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// terminalIcon is a small ">_" glyph used by the footer Terminal button.
var terminalIcon = fyne.NewStaticResource("terminal.svg", []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24"><rect x="2" y="4" width="20" height="16" rx="2" fill="none" stroke="#333333" stroke-width="2"/><path d="M6 9l3 3-3 3" fill="none" stroke="#333333" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M12 15h6" fill="none" stroke="#333333" stroke-width="2" stroke-linecap="round"/></svg>`))

// brandLogo draws an original EnvDev mark: a green rounded square with a white
// "E". It deliberately does not copy Laragon's elephant artwork.
func brandLogo(size float32) fyne.CanvasObject {
	bg := canvas.NewRectangle(color.NRGBA{R: 0x2E, G: 0x7D, B: 0x32, A: 0xFF})
	bg.CornerRadius = size * 0.22

	letter := canvas.NewText("E", color.NRGBA{R: 0xFF, G: 0xFF, B: 0xFF, A: 0xFF})
	letter.TextStyle = fyne.TextStyle{Bold: true}
	letter.TextSize = size * 0.56
	letter.Alignment = fyne.TextAlignCenter

	inner := container.NewStack(bg, container.NewCenter(letter))
	return container.NewGridWrap(fyne.NewSize(size, size), inner)
}

// tappableText is a large flat menu label (e.g. Laragon's "Menu") that reacts
// to clicks without drawing a button chrome.
type tappableText struct {
	widget.BaseWidget
	Text     string
	TextSize float32
	OnTapped func()
}

func newTappableText(text string, size float32, onTapped func()) *tappableText {
	t := &tappableText{Text: text, TextSize: size, OnTapped: onTapped}
	t.ExtendBaseWidget(t)
	return t
}

func (t *tappableText) Tapped(*fyne.PointEvent) {
	if t.OnTapped != nil {
		t.OnTapped()
	}
}

func (t *tappableText) CreateRenderer() fyne.WidgetRenderer {
	txt := canvas.NewText(t.Text, theme.Color(theme.ColorNameForeground))
	txt.TextSize = t.TextSize
	txt.TextStyle = fyne.TextStyle{Bold: true}
	return &tappableTextRenderer{WidgetRenderer: widget.NewSimpleRenderer(txt), txt: txt}
}

type tappableTextRenderer struct {
	fyne.WidgetRenderer
	txt *canvas.Text
}

func (r *tappableTextRenderer) Layout(size fyne.Size) {
	r.txt.Move(fyne.NewPos(0, 0))
	r.txt.Resize(size)
}

func (r *tappableTextRenderer) MinSize() fyne.Size {
	m := r.txt.MinSize()
	return fyne.NewSize(m.Width+16, m.Height+8)
}

// helperIconButton builds a compact, flat header icon button.
func helperIconButton(icon fyne.Resource, tapped func()) *widget.Button {
	b := widget.NewButtonWithIcon("", icon, tapped)
	b.Importance = widget.LowImportance
	return b
}
