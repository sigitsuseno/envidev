package ui

import (
	"os"
	"strings"

	"envidev/internal/autostart"
	"envidev/internal/config"
	"envidev/internal/services/nginx"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"
)

var prefsWindow fyne.Window

// ShowPreferences opens the Laragon-style Preferences window (single instance).
func ShowPreferences(ctx *Context) {
	if prefsWindow != nil {
		prefsWindow.Show()
		prefsWindow.RequestFocus()
		return
	}

	w := ctx.App.NewWindow("Preferences — EnvDev")
	w.Resize(fyne.NewSize(760, 620))

	tabs := container.NewAppTabs(
		container.NewTabItem("General", generalTab(ctx, w)),
		container.NewTabItem("Services & Ports", container.NewPadded(portsCard(ctx))),
		container.NewTabItem("Binaries", container.NewPadded(binariesCard(ctx))),
		container.NewTabItem("Runtimes", container.NewPadded(runtimeVersionsCard(ctx))),
		container.NewTabItem("Paths", container.NewPadded(pathsCard(ctx))),
	)
	tabs.SetTabLocation(container.TabLocationTop)

	w.SetContent(container.NewPadded(tabs))
	w.SetOnClosed(func() { prefsWindow = nil })
	w.CenterOnScreen()
	prefsWindow = w
	w.Show()
}

// generalTab mirrors Laragon's Preferences → General page.
func generalTab(ctx *Context, win fyne.Window) fyne.CanvasObject {
	cfg := ctx.Config
	if cfg == nil {
		cfg = config.DefaultConfig()
		ctx.Config = cfg
	}

	runAtLogin := widget.NewCheck("Run EnvDev when Windows starts", nil)
	runAtLogin.SetChecked(cfg.General.RunAtLogin)
	runMinimized := widget.NewCheck("Run minimized", nil)
	runMinimized.SetChecked(cfg.General.RunMinimized)
	startAll := widget.NewCheck("Start All automatically", nil)
	startAll.SetChecked(cfg.General.StartAll)
	autoVHosts := widget.NewCheck("Auto virtual hosts", nil)
	autoVHosts.SetChecked(cfg.General.AutoVHosts)

	suffix := widget.NewEntry()
	suffix.SetText(cfg.General.HostnameSuffix)
	if suffix.Text == "" {
		suffix.SetText(".test")
	}
	suffixRow := container.NewBorder(nil, nil,
		widget.NewLabel("{name}"), nil, suffix)

	docRoot := widget.NewEntry()
	docRoot.SetText(ctx.DocumentRoot())
	docRootRow := container.NewBorder(nil, nil, nil,
		widget.NewButton("…", func() {
			dialog.ShowFolderOpen(func(uri fyne.ListableURI, err error) {
				if err != nil || uri == nil {
					return
				}
				docRoot.SetText(uri.Path())
			}, win)
		}), docRoot)

	dataDir := widget.NewEntry()
	dataDir.SetText(ctx.Paths.Data)
	dataDirRow := container.NewBorder(nil, nil, nil,
		widget.NewButton("…", func() {
			dialog.ShowFolderOpen(func(uri fyne.ListableURI, err error) {
				if err != nil || uri == nil {
					return
				}
				dataDir.SetText(uri.Path())
			}, win)
		}), dataDir)

	status := widget.NewLabel("")
	status.Wrapping = fyne.TextWrapWord

	save := widget.NewButton("Save preferences", func() {
		suffixText := strings.TrimSpace(suffix.Text)
		if suffixText == "" {
			suffixText = ".test"
		}
		if !strings.HasPrefix(suffixText, ".") {
			suffixText = "." + suffixText
		}
		if strings.ContainsAny(suffixText, " /\\") {
			status.SetText("Hostname suffix cannot contain spaces or slashes.")
			return
		}

		cfg.General.RunAtLogin = runAtLogin.Checked
		cfg.General.RunMinimized = runMinimized.Checked
		cfg.General.StartAll = startAll.Checked
		cfg.General.AutoVHosts = autoVHosts.Checked
		cfg.General.HostnameSuffix = suffixText
		cfg.General.DocumentRoot = relToRoot(ctx.Paths.Root, strings.TrimSpace(docRoot.Text))
		cfg.General.DataDir = relToRoot(ctx.Paths.Root, strings.TrimSpace(dataDir.Text))

		if err := config.Save(ctx.Paths.ConfigFile, cfg); err != nil {
			status.SetText("save error: " + err.Error())
			return
		}
		if exe, err := os.Executable(); err == nil {
			if err := autostart.Set(cfg.General.RunAtLogin, exe); err != nil {
				status.SetText("Saved, but could not update Windows autostart: " + err.Error())
				return
			}
		}
		// Document root can be applied live: regenerate nginx.conf.
		if svc, ok := ctx.Services.Get("nginx"); ok {
			if ng, ok := svc.(*nginx.Service); ok {
				if err := ng.SetRoot(ctx.DocumentRoot()); err != nil {
					status.SetText("Saved, but nginx root update failed: " + err.Error())
					return
				}
			}
		}
		status.SetText("Saved. Ports and Data Dir take effect after restarting EnvDev.")
	})

	hint := widget.NewLabel("Virtual hosts use {name}" + suffixTextPreview(cfg) + ". Document Root applies the next time nginx starts; Data Dir applies after restarting EnvDev.")
	hint.Wrapping = fyne.TextWrapWord
	hint.Importance = widget.LowImportance

	form := container.NewVBox(
		runAtLogin,
		runMinimized,
		startAll,
		widget.NewSeparator(),
		widget.NewLabelWithStyle("Document Root:", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		docRootRow,
		widget.NewLabelWithStyle("Data Dir:", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		dataDirRow,
		widget.NewSeparator(),
		autoVHosts,
		container.NewGridWithColumns(2, widget.NewLabel("Hostname:"), suffixRow),
		hint,
		widget.NewSeparator(),
		container.NewHBox(save),
		status,
	)
	return container.NewVScroll(container.NewPadded(form))
}

func suffixTextPreview(cfg *config.Config) string {
	if cfg == nil || cfg.General.HostnameSuffix == "" {
		return ".test"
	}
	return cfg.General.HostnameSuffix
}
