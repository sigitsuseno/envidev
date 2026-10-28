package ui

import (
	"fmt"
	"sort"
	"strconv"
	"strings"

	"envidev/internal/tunnel"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"
)

// TunnelsView renders tunnel management UI.
func TunnelsView(ctx *Context) fyne.CanvasObject {
	header := sectionTitle("Cloudflare Tunnels (isolated)")

	nameEntry := widget.NewEntry()
	nameEntry.SetPlaceHolder("my-tunnel")
	hostEntry := widget.NewEntry()
	hostEntry.SetPlaceHolder("hostname.example.com")
	portEntry := widget.NewEntry()
	portEntry.SetPlaceHolder("80")
	portEntry.SetText("80")
	serviceEntry := widget.NewEntry()
	serviceEntry.SetPlaceHolder(httpURLHelp())
	status := widget.NewLabel("Each tunnel runs its own cloudflared with its own config — no global changes.")
	status.Wrapping = fyne.TextWrapWord

	listBox := container.NewVBox()

	var refresh func()
	type rowData struct {
		t    tunnel.Tunnel
		live string
	}

	// render rebuilds widgets. Main-thread only.
	render := func(rows []rowData) {
		listBox.Objects = nil
		if len(rows) == 0 {
			info := widget.NewLabel("No tunnels yet. Create one above, then Provision (cloudflare-side) before Start.")
			info.Wrapping = fyne.TextWrapWord
			listBox.Add(info)
		}
		for _, r := range rows {
			tt := r.t
			live := r.live
			lbl := widget.NewLabel(fmt.Sprintf("%s → %s (port %d)", tt.Name, tt.Hostname, tt.Port))
			lbl.Wrapping = fyne.TextWrapWord
			sub := widget.NewLabel(fmt.Sprintf("service: %s   live: %s", displayService(tt), live))
			sub.Wrapping = fyne.TextWrapWord
			badge := statusBadge(live)

			startBtn := widget.NewButton("Start", func() {
				name := tt.Name
				setLabel(status, "Starting "+name+"…")
				go func() {
					if err := ctx.Tunnels.Start(name); err != nil {
						setLabel(status, "start error: "+err.Error())
						return
					}
					setLabel(status, "Started "+name)
					refresh()
				}()
			})
			stopBtn := widget.NewButton("Stop", func() {
				name := tt.Name
				go func() {
					_ = ctx.Tunnels.Stop(name)
					setLabel(status, "Stopped "+name)
					refresh()
				}()
			})
			provisionBtn := widget.NewButton("Provision", func() {
				name := tt.Name
				setLabel(status, "Provisioning "+name+" (needs login + network)…")
				go func() {
					if err := ctx.Tunnels.Provision(name); err != nil {
						setLabel(status, "provision error: "+err.Error())
						return
					}
					setLabel(status, "Provisioned "+name)
					refresh()
				}()
			})
			delBtn := widget.NewButton("Delete", func() {
				name := tt.Name
				dialog.ShowConfirm("Delete tunnel", fmt.Sprintf("Delete tunnel %q? Its isolated dir will be removed.", name), func(ok bool) {
					if !ok {
						return
					}
					go func() {
						_ = ctx.Tunnels.Delete(name)
						setLabel(status, "Deleted "+name)
						refresh()
					}()
				}, ctx.Window)
			})
			listBox.Add(container.NewVBox(
				container.NewHBox(lbl, badge),
				sub,
				container.NewHBox(startBtn, stopBtn, provisionBtn, delBtn),
				widget.NewSeparator(),
			))
		}
		listBox.Refresh()
	}

	refresh = func() {
		// Snapshot + liveness off the main thread, render back on it.
		go func() {
			tunnels := ctx.Tunnels.List()
			sort.Slice(tunnels, func(i, j int) bool { return tunnels[i].Name < tunnels[j].Name })
			rows := make([]rowData, 0, len(tunnels))
			for _, t := range tunnels {
				live := "stopped"
				if ctx.Tunnels.IsRunning(t.Name) {
					live = "running"
				} else if t.Status != "" {
					live = t.Status
				}
				rows = append(rows, rowData{t, live})
			}
			fyne.Do(func() { render(rows) })
		}()
	}
	refresh()

	createBtn := widget.NewButton("Create tunnel", func() {
		name := strings.TrimSpace(nameEntry.Text)
		host := strings.TrimSpace(hostEntry.Text)
		if err := tunnel.ValidateTunnelName(name); err != nil {
			status.SetText(err.Error())
			return
		}
		if host == "" {
			status.SetText("Hostname required (e.g. app.example.com).")
			return
		}
		port := 80
		if strings.TrimSpace(portEntry.Text) != "" {
			p, err := strconv.Atoi(strings.TrimSpace(portEntry.Text))
			if err != nil || p < 1 || p > 65535 {
				status.SetText("Port must be 1-65535.")
				return
			}
			port = p
		}
		svc := strings.TrimSpace(serviceEntry.Text)
		if err := ctx.Tunnels.Create(tunnel.Tunnel{
			Name:     name,
			Hostname: host,
			Service:  svc,
			Port:     port,
		}); err != nil {
			status.SetText("create error: " + err.Error())
			return
		}
		status.SetText("created: " + name)
		nameEntry.SetText("")
		hostEntry.SetText("")
		refresh()
	})

	form := widget.NewCard("New tunnel", "", container.NewVBox(
		container.NewGridWithColumns(2,
			widget.NewLabel("Name"), nameEntry,
			widget.NewLabel("Hostname"), hostEntry,
			widget.NewLabel("Local port"), portEntry,
			widget.NewLabel("Upstream (opt)"), serviceEntry,
		),
		container.NewHBox(createBtn),
		status,
	))

	// App-private cert + login: cert.pem lives in <root>\cloudflared and
	// ~/.cloudflared of any other cloudflared install is left untouched.
	certLbl := widget.NewLabel(certStatusText(ctx))
	certLbl.Wrapping = fyne.TextWrapWord
	certPathLbl := widget.NewLabel("cert: " + ctx.Tunnels.CertPath())
	certPathLbl.Wrapping = fyne.TextWrapWord
	loginBtn := widget.NewButton("Login (app-only)", func() {
		status.SetText("Launching login (browser). Cert will be stored in the app folder…")
		go func() {
			out, err := ctx.Tunnels.LoginCapture()
			fyne.Do(func() {
				certLbl.SetText(certStatusText(ctx))
				if err != nil {
					status.SetText("login error: " + err.Error())
					if out != "" {
						dialog.ShowInformation("cloudflared login output", out, ctx.Window)
					}
					return
				}
				status.SetText("login done.")
				if out != "" {
					dialog.ShowInformation("cloudflared login", out, ctx.Window)
				}
			})
		}()
	})
	importBtn := widget.NewButton("Import existing login", func() {
		if err := ctx.Tunnels.ImportCert(); err != nil {
			status.SetText("import error: " + err.Error())
			return
		}
		certLbl.SetText(certStatusText(ctx))
		status.SetText("imported " + tunnel.GlobalCertPath() + " (original file untouched)")
	})
	if ctx.Tunnels.HasCert() || !tunnel.HasGlobalCert() {
		importBtn.Disable()
	}
	refreshBtn := widget.NewButton("Refresh", func() { refresh() })

	authCard := widget.NewCard("Cloudflare auth",
		"cert.pem disimpan di folder aplikasi (bukan ~/.cloudflared). Login/import tidak mengubah setup cloudflared lain di PC.",
		container.NewVBox(
			container.NewHBox(certLbl, loginBtn, importBtn),
			certPathLbl,
		))

	top := container.NewVBox(
		header,
		form,
		authCard,
		container.NewHBox(widget.NewLabelWithStyle("Tunnels", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}), refreshBtn),
	)
	return container.NewBorder(top, nil, nil, nil, container.NewScroll(listBox))
}

func httpURLHelp() string { return "http://… (empty = http://127.0.0.1:port)" }

func displayService(t tunnel.Tunnel) string {
	if strings.HasPrefix(t.Service, "http") {
		return t.Service
	}
	return fmt.Sprintf("http://127.0.0.1:%d", t.Port)
}

func boolStr(b bool) string {
	if b {
		return "yes"
	}
	return "no"
}

// certStatusText describes the app-private cloudflared cert state.
func certStatusText(ctx *Context) string {
	if ctx.Tunnels.HasCert() {
		return "cert.pem: " + boolStr(true) + " (app-only)"
	}
	if tunnel.HasGlobalCert() {
		return "cert.pem: " + boolStr(false) + " — existing login found on this PC (Import or Login)"
	}
	return "cert.pem: " + boolStr(false) + " — login once via browser"
}
