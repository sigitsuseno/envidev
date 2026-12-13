package ui

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"sync/atomic"

	"envidev/internal/config"
	"envidev/internal/dl"
	"envidev/internal/runtimes"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

// portsCard renders service port editors (Preferences → Services & Ports).
func portsCard(ctx *Context) fyne.CanvasObject {
	nginxPort := widget.NewEntry()
	nginxPort.SetText(fmt.Sprintf("%d", ctx.Config.Services["nginx"].Port))
	pgPort := widget.NewEntry()
	pgPort.SetText(fmt.Sprintf("%d", ctx.Config.Services["postgres"].Port))
	redisPort := widget.NewEntry()
	redisPort.SetText(fmt.Sprintf("%d", ctx.Config.Services["redis"].Port))

	status := widget.NewLabel("")
	status.Wrapping = fyne.TextWrapWord

	saveBtn := widget.NewButton("Save ports", func() {
		np, err := parsePort(nginxPort.Text)
		if err != nil {
			status.SetText("nginx: " + err.Error())
			return
		}
		pp, err := parsePort(pgPort.Text)
		if err != nil {
			status.SetText("postgres: " + err.Error())
			return
		}
		rp, err := parsePort(redisPort.Text)
		if err != nil {
			status.SetText("redis: " + err.Error())
			return
		}
		if ctx.Config.Services == nil {
			ctx.Config.Services = map[string]config.ServiceConfig{}
		}
		// Preserve Enabled flags when present.
		ng := ctx.Config.Services["nginx"]
		ng.Port = np
		ctx.Config.Services["nginx"] = ng
		pg := ctx.Config.Services["postgres"]
		pg.Port = pp
		ctx.Config.Services["postgres"] = pg
		rd := ctx.Config.Services["redis"]
		rd.Port = rp
		ctx.Config.Services["redis"] = rd
		if err := config.Save(ctx.Paths.ConfigFile, ctx.Config); err != nil {
			status.SetText("save error: " + err.Error())
			return
		}
		status.SetText("Saved. Restart services (or the app) to apply new ports.")
	})

	return widget.NewCard("Service ports", "Saved to config.yaml. Restart EnvDev (or the services) to apply.", container.NewVBox(
		container.NewGridWithColumns(2,
			widget.NewLabel("nginx port"), nginxPort,
			widget.NewLabel("postgres port"), pgPort,
			widget.NewLabel("redis port"), redisPort,
		),
		container.NewHBox(saveBtn),
		status,
	))
}

// pathsCard lists the resolved application directories.
func pathsCard(ctx *Context) fyne.CanvasObject {
	return widget.NewCard("Paths", "Resolved at startup ("+modeLabel(ctx)+")", container.NewVBox(
		pathRow("Root", ctx.Paths.Root),
		pathRow("Bin", ctx.Paths.Bin),
		pathRow("Data", ctx.Paths.Data),
		pathRow("Logs", ctx.Paths.Logs),
		pathRow("Projects", ctx.Paths.Projects),
		pathRow("Document root", ctx.DocumentRoot()),
		pathRow("Tunnels", ctx.Paths.Tunnels),
		pathRow("Config", ctx.Paths.ConfigFile),
	))
}

// binariesCard shows resolved binary paths with smart per-package downloads.
func binariesCard(ctx *Context) fyne.CanvasObject {
	binDir := ""
	if ctx.Paths != nil {
		binDir = ctx.Paths.Bin
	}
	type row struct {
		tool   dl.Tool
		status *widget.Label
		btn    *widget.Button
	}
	rowsBox := container.NewVBox()
	var rowList []*row

	dlStatus := widget.NewLabel("")
	dlStatus.Wrapping = fyne.TextWrapWord
	bar := widget.NewProgressBar()
	bar.Hide()

	var busy atomic.Bool
	showProgress := func(show bool) {
		if show {
			bar.Show()
		} else {
			bar.Hide()
		}
	}

	var refresh func()
	refresh = func() {
		for _, r := range rowList {
			found := config.ResolveBinary(binDir, r.tool.Exes...)
			if found != "" {
				r.status.SetText(r.tool.Label + ": OK — " + found)
				if !r.tool.Manual {
					r.btn.SetText("Re-download")
					r.btn.Enable()
				}
			} else {
				r.status.SetText(r.tool.Label + ": MISSING (" + r.tool.Exes[0] + " not found)")
				r.btn.Enable()
			}
		}
	}

	startInstall := func(id string) {
		if busy.Load() {
			setLabel(dlStatus, "A download is already running — please wait…")
			return
		}
		busy.Store(true)
		fyne.Do(func() {
			showProgress(true)
			bar.SetValue(0)
			dlStatus.SetText("Starting…")
		})
		go func() {
			_, err := dl.Install(context.Background(), binDir, id,
				func(s string) {
					fyne.Do(func() { dlStatus.SetText(s) })
				},
				func(done, total int64) {
					fyne.Do(func() {
						if total > 0 {
							bar.SetValue(float64(done) / float64(total))
							dlStatus.SetText(fmt.Sprintf("Downloading… %.1f / %.1f MB", float64(done)/1e6, float64(total)/1e6))
						} else {
							dlStatus.SetText(fmt.Sprintf("Working… %.1f MB", float64(done)/1e6))
						}
					})
				})
			fyne.Do(func() {
				busy.Store(false)
				showProgress(false)
				refresh()
				if err != nil {
					dlStatus.SetText("Failed: " + err.Error())
					showErr(err, ctx.Window)
					return
				}
				dlStatus.SetText("Installed " + id + " — restart the app so services pick it up.")
			})
		}()
	}

	missingIDs := func() []string {
		var out []string
		for _, t := range dl.SortedToolsForUI() {
			if t.Manual {
				continue
			}
			if config.ResolveBinary(binDir, t.Exes...) == "" {
				out = append(out, t.ID)
			}
		}
		return out
	}

	for _, t := range dl.SortedToolsForUI() {
		tt := t
		st := widget.NewLabel("")
		st.Wrapping = fyne.TextWrapWord
		var btn *widget.Button
		if tt.Manual {
			btn = widget.NewButton("Open download page", func() {
				if err := openURL(tt.Homepage); err != nil {
					setLabel(dlStatus, "Cannot open browser: "+err.Error())
				} else {
					setLabel(dlStatus, tt.Label+": opened download page. Extract the binaries into the Bin folder, then restart the app.")
				}
			})
		} else {
			btn = widget.NewButton("Download", func() { startInstall(tt.ID) })
		}
		rowList = append(rowList, &row{tool: tt, status: st, btn: btn})
		note := ""
		if tt.Manual {
			note = "Manual install — see note. "
		}
		src := widget.NewLabel("Source: " + note + tt.Homepage)
		src.Wrapping = fyne.TextWrapWord
		rowsBox.Add(container.NewVBox(st, container.NewHBox(btn), src, widget.NewSeparator()))
	}
	refresh()

	downloadAllBtn := widget.NewButton("Download all missing", func() {
		ids := missingIDs()
		if len(ids) == 0 {
			setLabel(dlStatus, "Nothing missing — all auto-installable binaries found.")
			return
		}
		if busy.Load() {
			setLabel(dlStatus, "A download is already running — please wait…")
			return
		}
		busy.Store(true)
		fyne.Do(func() {
			showProgress(true)
			bar.SetValue(0)
		})
		go func() {
			defer fyne.Do(func() {
				busy.Store(false)
				showProgress(false)
				refresh()
			})
			for i, id := range ids {
				idx, total := i, len(ids)
				fyne.Do(func() {
					dlStatus.SetText(fmt.Sprintf("Package %d/%d: %s…", idx+1, total, id))
				})
				_, err := dl.Install(context.Background(), binDir, id,
					func(s string) {
						fyne.Do(func() { dlStatus.SetText(fmt.Sprintf("[%d/%d] %s", idx+1, total, s)) })
					},
					func(done, tot int64) {
						fyne.Do(func() {
							if tot > 0 {
								bar.SetValue(float64(done) / float64(tot))
							}
						})
					})
				if err != nil {
					fyne.Do(func() { dlStatus.SetText("Failed on " + id + ": " + err.Error()) })
					showErr(fmt.Errorf("%s: %w", id, err), ctx.Window)
					return
				}
			}
			fyne.Do(func() {
				dlStatus.SetText("All missing packages installed — restart the app so services pick them up.")
			})
		}()
	})

	hint := widget.NewLabel("Smart download: versi terbaru diambil dari sumber resmi tiap paket (nginx.org, nodejs.org, go.dev, windows.php.net, GitHub releases). PostgreSQL harus manual (paket EDB ~200MB + butuh login). App me-resolve biner saat startup — restart setelah install.")
	hint.Wrapping = fyne.TextWrapWord
	openBtn := widget.NewButton("Open Bin folder", func() {
		_ = openFolder(binDir)
	})
	return widget.NewCard("Binaries", "Auto-detected at startup; subfolders + PATH are searched.", container.NewVBox(
		rowsBox, hint, container.NewHBox(openBtn, downloadAllBtn), bar, dlStatus,
	))
}

func pathRow(label, value string) fyne.CanvasObject {
	l := widget.NewLabel(label + ":")
	v := widget.NewLabel(value)
	v.Wrapping = fyne.TextWrapWord
	v.TextStyle = fyne.TextStyle{Monospace: true}
	return container.NewGridWithColumns(2, l, v)
}

func modeLabel(ctx *Context) string {
	if ctx.Paths.Portable {
		return "portable"
	}
	return "standard"
}

func parsePort(s string) (int, error) {
	s = strings.TrimSpace(s)
	n, err := strconv.Atoi(s)
	if err != nil {
		return 0, fmt.Errorf("port %q is not a number", s)
	}
	if err := config.ValidatePort(n); err != nil {
		return 0, err
	}
	return n, nil
}

func runtimeVersionsCard(ctx *Context) fyne.CanvasObject {
	binDir := ""
	if ctx.Paths != nil {
		binDir = ctx.Paths.Bin
	}
	nodeInfo := widget.NewLabel("detecting…")
	phpInfo := widget.NewLabel("detecting…")
	goInfo := widget.NewLabel("detecting…")
	for _, l := range []*widget.Label{nodeInfo, phpInfo, goInfo} {
		l.Wrapping = fyne.TextWrapWord
	}

	go func() {
		nodes := runtimes.DetectNode([]string{binDir})
		php := runtimes.DetectPHP([]string{binDir})
		gos := runtimes.DetectGo([]string{binDir})
		nTxt, pTxt, gTxt := formatDetected("node", nodesString(nodes)), formatDetected("php", phpString(php)), formatDetected("go", goString(gos))
		fyne.Do(func() {
			nodeInfo.SetText(nTxt)
			phpInfo.SetText(pTxt)
			goInfo.SetText(gTxt)
		})
	}()

	refreshBtn := widget.NewButton("Re-detect", func() {
		nodeInfo.SetText("detecting…")
		phpInfo.SetText("detecting…")
		goInfo.SetText("detecting…")
		go func() {
			nodes := runtimes.DetectNode([]string{binDir})
			php := runtimes.DetectPHP([]string{binDir})
			gos := runtimes.DetectGo([]string{binDir})
			nTxt, pTxt, gTxt := formatDetected("node", nodesString(nodes)), formatDetected("php", phpString(php)), formatDetected("go", goString(gos))
			fyne.Do(func() {
				nodeInfo.SetText(nTxt)
				phpInfo.SetText(pTxt)
				goInfo.SetText(gTxt)
			})
		}()
	})

	return widget.NewCard("Runtimes", "Detected on PATH + Bin dir.", container.NewVBox(
		nodeInfo, phpInfo, goInfo,
		container.NewHBox(refreshBtn),
	))
}

func formatDetected(name, detail string) string {
	if detail == "" {
		return name + ": not found"
	}
	return name + ": " + detail
}

func nodesString(n []runtimes.NodeRuntime) string {
	if len(n) == 0 {
		return ""
	}
	out := ""
	for i, r := range n {
		if i > 0 {
			out += " | "
		}
		out += r.Version + " (" + r.Path + ")"
		if i >= 2 {
			out += fmt.Sprintf(" (+%d more)", len(n)-3)
			break
		}
	}
	return out
}

func phpString(n []runtimes.PHPRuntime) string {
	if len(n) == 0 {
		return ""
	}
	out := ""
	for i, r := range n {
		if i > 0 {
			out += " | "
		}
		out += r.Version + " (" + r.Path + ")"
		if i >= 2 {
			out += fmt.Sprintf(" (+%d more)", len(n)-3)
			break
		}
	}
	return out
}

func goString(n []runtimes.GoRuntime) string {
	if len(n) == 0 {
		return ""
	}
	out := ""
	for i, r := range n {
		if i > 0 {
			out += " | "
		}
		out += r.Version + " (" + r.Path + ")"
		if i >= 2 {
			out += fmt.Sprintf(" (+%d more)", len(n)-3)
			break
		}
	}
	return out
}

func atoi(s string) (int, error) {
	return parsePort(s)
}
