package ui

import (
	"image/color"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"envidev/internal/process"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// LocalIP returns the first non-loopback IPv4 address, for the title/status
// bar (Laragon shows the LAN IP in its title).
func LocalIP() string {
	addrs, err := net.InterfaceAddrs()
	if err == nil {
		for _, a := range addrs {
			ipnet, ok := a.(*net.IPNet)
			if !ok || ipnet.IP.IsLoopback() {
				continue
			}
			if ip4 := ipnet.IP.To4(); ip4 != nil {
				return ip4.String()
			}
		}
	}
	return "127.0.0.1"
}

// statusText converts a service status into a Laragon-ish label.
func statusText(s string) string {
	switch s {
	case "running":
		return "Running"
	case "error":
		return "Error"
	default:
		return "Stopped"
	}
}

// openTerminal starts an interactive shell in dir in a new console window.
func openTerminal(dir string) error {
	if dir == "" {
		dir = "."
	}
	shell := "sh"
	if runtime.GOOS == "windows" {
		shell = "cmd.exe"
	}
	return process.OpenConsole(shell, nil, dir)
}

// relToRoot stores path relative to root when possible (portable folders can
// be moved to another PC); falls back to the absolute path.
func relToRoot(root, path string) string {
	if root == "" || path == "" {
		return path
	}
	rel, err := filepath.Rel(root, path)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return path
	}
	return rel
}

// statusColor maps a status string to a dot color.
func statusColor(s string) color.Color {
	switch s {
	case "running":
		return color.RGBA{0, 170, 60, 255}
	case "error":
		return color.RGBA{210, 40, 40, 255}
	default:
		return color.RGBA{140, 140, 140, 255}
	}
}

// statusBadge returns a small colored dot + status text.
// Must be called on the Fyne main thread (use uiDo from goroutines).
func statusBadge(status string) fyne.CanvasObject {
	dot := statusDot(status)
	lbl := widget.NewLabel(status)
	return container.NewHBox(dot, lbl)
}

// statusDot returns just the colored service-state dot.
func statusDot(status string) fyne.CanvasObject {
	dot := canvas.NewText("●", statusColor(status))
	dot.TextSize = 16
	return dot
}

// sectionTitle returns a bold page title with a bottom separator.
func sectionTitle(text string) fyne.CanvasObject {
	title := canvas.NewText(text, theme.Color(theme.ColorNameForeground))
	title.TextSize = 20
	title.TextStyle = fyne.TextStyle{Bold: true}
	return container.NewVBox(title, widget.NewSeparator())
}

// uiDo schedules fn on the Fyne main thread. All widget SetText/Refresh/
// dialog calls from background goroutines must go through this.
func uiDo(fn func()) {
	fyne.Do(fn)
}

// setLabel safely sets a label's text from any goroutine.
func setLabel(l *widget.Label, text string) {
	if l == nil {
		return
	}
	fyne.Do(func() {
		l.SetText(text)
	})
}

// showErr safely shows an error dialog from any goroutine.
func showErr(err error, win fyne.Window) {
	if err == nil || win == nil {
		return
	}
	fyne.Do(func() {
		dialog.ShowError(err, win)
	})
}

// runAsync runs fn in background and refreshes status label on completion.
// onDone runs on the Fyne main thread (may be nil). Errors are shown via
// dialog when win != nil. All UI updates are routed through fyne.Do.
func runAsync(status *widget.Label, win fyne.Window, msg string, fn func() error, onDone func()) {
	if status != nil {
		s := status
		m := msg
		fyne.Do(func() { s.SetText(m + "…") })
	}
	go func() {
		err := fn()
		if status == nil && onDone == nil {
			return
		}
		fyne.Do(func() {
			if err != nil {
				if status != nil {
					status.SetText("Error: " + err.Error())
				}
				if win != nil {
					dialog.ShowError(err, win)
				}
			} else if status != nil {
				status.SetText(msg + " done.")
			}
			if onDone != nil {
				onDone()
			}
		})
	}()
}

// openFolder opens path in the OS file manager (best-effort).
func openFolder(path string) error {
	if _, err := os.Stat(path); err != nil {
		return err
	}
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("explorer", path)
	case "darwin":
		cmd = exec.Command("open", path)
	default:
		cmd = exec.Command("xdg-open", path)
	}
	return cmd.Start()
}

// readOnlyLog creates a disabled multi-line entry for log display.
func readOnlyLog(text string) *widget.Entry {
	e := widget.NewMultiLineEntry()
	e.SetText(text)
	e.Disable()
	e.Wrapping = fyne.TextWrapOff
	return e
}
