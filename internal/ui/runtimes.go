package ui

import (
	"fmt"
	"strings"

	"envidev/internal/runtimes"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

// RuntimesView shows detected toolchains.
func RuntimesView(ctx *Context) fyne.CanvasObject {
	title := widget.NewLabelWithStyle("Runtimes", fyne.TextAlignLeading, fyne.TextStyle{Bold: true})

	box := container.NewVBox()

	refresh := func() {
		box.Objects = nil
		// Node
		nodeHeader := widget.NewLabelWithStyle("Node.js", fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
		box.Add(nodeHeader)
		for _, r := range runtimes.DetectNode([]string{ctx.Paths.Bin}) {
			box.Add(widget.NewLabel(fmt.Sprintf("  %s (%s)", r.Path, r.Version)))
		}
		if m := runtimes.NewNode(""); true {
			if v, err := m.Version(); err == nil {
				box.Add(widget.NewLabel("  default: " + v))
			}
		}
		// PHP
		phpHeader := widget.NewLabelWithStyle("PHP", fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
		box.Add(phpHeader)
		for _, r := range runtimes.DetectPHP([]string{ctx.Paths.Bin, "D:/xampp/php"}) {
			box.Add(widget.NewLabel(fmt.Sprintf("  %s (%s)", r.Path, strings.TrimSpace(r.Version))))
		}
		// Go
		goHeader := widget.NewLabelWithStyle("Go", fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
		box.Add(goHeader)
		for _, r := range runtimes.DetectGo([]string{ctx.Paths.Bin}) {
			box.Add(widget.NewLabel(fmt.Sprintf("  %s (%s)", r.Path, r.Version)))
		}
		if m := runtimes.NewGo(""); true {
			if v, err := m.Version(); err == nil {
				box.Add(widget.NewLabel("  default: " + v))
			}
		}
		box.Refresh()
	}
	refresh()

	return container.NewVBox(title, widget.NewButton("Refresh", refresh), container.NewScroll(box))
}
