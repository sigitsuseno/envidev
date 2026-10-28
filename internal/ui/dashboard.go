package ui

import (
	"fmt"
	"sort"
	"time"

	"envidev/internal/services"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

type serviceRow struct {
	name      string
	svc       services.Service
	badgeBox  *fyne.Container
	statusLbl *widget.Label
	logView   *widget.Entry
}

func newServiceRow(name string, svc services.Service, withLogs bool) *serviceRow {
	r := &serviceRow{name: name, svc: svc}
	// Construction happens on the main thread: direct widget calls are fine.
	r.statusLbl = widget.NewLabel(name + ": " + string(svc.Status()))
	r.badgeBox = container.NewHBox(statusBadge(string(svc.Status())))
	if withLogs {
		r.logView = readOnlyLog(svc.Logs())
	}
	return r
}

// pollStatus queries service state. Background-safe (no UI calls).
func (r *serviceRow) pollStatus() string {
	return string(r.svc.Status())
}

// applyBadge updates widgets. Main-thread only — call via fyne.Do.
func (r *serviceRow) applyBadge(status string) {
	r.statusLbl.SetText(r.name + ": " + status)
	r.badgeBox.Objects = []fyne.CanvasObject{statusBadge(status)}
	r.badgeBox.Refresh()
}

// refreshBadgeAsync polls in background, then updates UI on main thread.
func (r *serviceRow) refreshBadgeAsync() {
	go func() {
		status := r.pollStatus()
		fyne.Do(func() { r.applyBadge(status) })
	}()
}

func (r *serviceRow) applyLogs(text string) {
	if r.logView != nil {
		r.logView.SetText(text)
		r.logView.Refresh()
	}
}

// refreshLogsAsync reads logs in background, then updates UI.
func (r *serviceRow) refreshLogsAsync() {
	if r.logView == nil {
		return
	}
	go func() {
		text := r.svc.Logs()
		fyne.Do(func() { r.applyLogs(text) })
	}()
}

// Dashboard renders service status and controls with live refresh.
func Dashboard(ctx *Context) fyne.CanvasObject {
	header := sectionTitle("Dashboard — Services")
	globalStatus := widget.NewLabel("Ready.")
	globalStatus.Wrapping = fyne.TextWrapWord

	names := ctx.Services.Names()
	sort.Strings(names)

	rows := make([]*serviceRow, 0, len(names))
	list := container.NewVBox()
	for _, name := range names {
		svc, ok := ctx.Services.Get(name)
		if !ok {
			continue
		}
		row := newServiceRow(name, svc, false)
		rows = append(rows, row)

		// Capture for closures.
		rr := row
		startBtn := widget.NewButton("Start", func() {
			s := rr.svc
			runAsync(globalStatus, ctx.Window, "Starting "+rr.name, s.Start, func() {
				// onDone already runs on main thread (via runAsync).
				rr.refreshBadgeAsync()
			})
		})
		stopBtn := widget.NewButton("Stop", func() {
			s := rr.svc
			runAsync(globalStatus, ctx.Window, "Stopping "+rr.name, s.Stop, func() {
				rr.refreshBadgeAsync()
			})
		})
		restartBtn := widget.NewButton("Restart", func() {
			s := rr.svc
			runAsync(globalStatus, ctx.Window, "Restarting "+rr.name, s.Restart, func() {
				rr.refreshBadgeAsync()
			})
		})
		card := container.NewVBox(
			container.NewHBox(rr.statusLbl, rr.badgeBox),
			container.NewHBox(startBtn, stopBtn, restartBtn),
			widget.NewSeparator(),
		)
		list.Add(card)
	}

	refreshAll := func() {
		for _, r := range rows {
			r.refreshBadgeAsync()
		}
	}
	// Live refresh every 5s: poll in background, batch UI update on main thread.
	go func() {
		t := time.NewTicker(5 * time.Second)
		defer t.Stop()
		for range t.C {
			type upd struct {
				row    *serviceRow
				status string
			}
			var updates []upd
			for _, r := range rows {
				updates = append(updates, upd{r, r.pollStatus()})
			}
			fyne.Do(func() {
				for _, u := range updates {
					u.row.applyBadge(u.status)
				}
			})
		}
	}()

	refreshBtn := widget.NewButton("Refresh status", func() { refreshAll() })
	startAll := widget.NewButton("Start All", func() {
		runAsync(globalStatus, ctx.Window, "Starting all", ctx.Services.StartAll, func() { refreshAll() })
	})
	stopAll := widget.NewButton("Stop All", func() {
		runAsync(globalStatus, ctx.Window, "Stopping all", ctx.Services.StopAll, func() { refreshAll() })
	})

	controls := container.NewHBox(refreshBtn, startAll, stopAll)
	bottom := container.NewVBox(controls, globalStatus)
	return container.NewBorder(header, bottom, nil, nil, container.NewScroll(list))
}

// ServicesView renders a services tab with logs.
func ServicesView(ctx *Context) fyne.CanvasObject {
	header := sectionTitle("Services — Logs")
	globalStatus := widget.NewLabel("")

	names := ctx.Services.Names()
	sort.Strings(names)

	list := container.NewVBox()
	var rows []*serviceRow
	for _, name := range names {
		svc, ok := ctx.Services.Get(name)
		if !ok {
			continue
		}
		row := newServiceRow(name, svc, true)
		rows = append(rows, row)
		rr := row

		startBtn := widget.NewButton("Start", func() {
			s := rr.svc
			runAsync(globalStatus, ctx.Window, "Starting "+rr.name, s.Start, func() {
				rr.refreshBadgeAsync()
				rr.refreshLogsAsync()
			})
		})
		stopBtn := widget.NewButton("Stop", func() {
			s := rr.svc
			runAsync(globalStatus, ctx.Window, "Stopping "+rr.name, s.Stop, func() {
				rr.refreshBadgeAsync()
				rr.refreshLogsAsync()
			})
		})
		restartBtn := widget.NewButton("Restart", func() {
			s := rr.svc
			runAsync(globalStatus, ctx.Window, "Restarting "+rr.name, s.Restart, func() {
				rr.refreshBadgeAsync()
				rr.refreshLogsAsync()
			})
		})
		healthBtn := widget.NewButton("Health", func() {
			svcName := rr.name
			svc := rr.svc
			setLabel(globalStatus, "Checking "+svcName+"…")
			go func() {
				if err := svc.Health(); err != nil {
					setLabel(globalStatus, fmt.Sprintf("%s health: ERROR %v", svcName, err))
				} else {
					setLabel(globalStatus, fmt.Sprintf("%s health: OK", svcName))
				}
			}()
		})
		list.Add(container.NewVBox(
			container.NewHBox(rr.statusLbl, rr.badgeBox),
			container.NewHBox(startBtn, stopBtn, restartBtn, healthBtn),
			rr.logView,
			widget.NewSeparator(),
		))
	}

	refreshBtn := widget.NewButton("Refresh", func() {
		for _, r := range rows {
			r.refreshBadgeAsync()
			r.refreshLogsAsync()
		}
		setLabel(globalStatus, "Refreshing…")
	})

	bottom := container.NewVBox(container.NewHBox(refreshBtn), globalStatus)
	return container.NewBorder(header, bottom, nil, nil, container.NewScroll(list))
}
