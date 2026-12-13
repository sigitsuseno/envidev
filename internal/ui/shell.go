package ui

import (
	"fmt"
	"image/color"
	"time"

	"envidev/internal/config"
	"envidev/internal/process"
	"envidev/internal/services"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// Shell is the Laragon-style window chrome: a "Menu" header, a content area
// and the Start All / Web / Database / Terminal / Root action bar.
type Shell struct {
	ctx      *Context
	header   fyne.CanvasObject
	footer   fyne.CanvasObject
	body     *fyne.Container
	startAll *widget.Button
	status   *widget.Label
	home     *homePanel

	current     string
	pageFactory func() fyne.CanvasObject
}

// NewShell builds the main window content.
func NewShell(ctx *Context) *Shell {
	s := &Shell{ctx: ctx}
	s.body = container.NewStack()
	s.status = widget.NewLabel("Ready.")
	s.status.Importance = widget.LowImportance
	s.startAll = widget.NewButtonWithIcon("Start All", theme.MediaPlayIcon(), s.toggleAll)
	s.startAll.Importance = widget.SuccessImportance
	s.home = newHomePanel(s)

	// Header: logo + big "Menu" + right-side quick icons.
	var menu *tappableText
	menu = newTappableText("Menu", 26, func() { s.openMenu(menu) })
	version := widget.NewLabel("EnvDev " + Version)
	version.Importance = widget.LowImportance
	brand := container.NewHBox(brandLogo(46), container.NewVBox(menu, version))

	right := container.NewHBox(
		helperIconButton(theme.HomeIcon(), s.showHome),
		helperIconButton(theme.ViewRefreshIcon(), s.refreshCurrent),
		helperIconButton(theme.HelpIcon(), s.showAbout),
		helperIconButton(theme.SettingsIcon(), func() { ShowPreferences(ctx) }),
	)
	headerBg := canvas.NewRectangle(color.NRGBA{R: 0xFF, G: 0xFF, B: 0xFF, A: 0xFF})
	headerInner := container.NewBorder(nil, nil, brand, right)
	s.header = container.NewVBox(
		container.NewStack(headerBg, container.NewPadded(headerInner)),
		widget.NewSeparator(),
	)

	// Footer: tagline, Laragon-style action row and a status bar.
	tagline := widget.NewLabel("Make each day your masterpiece.")
	tagline.Importance = widget.LowImportance

	webBtn := widget.NewButtonWithIcon("Web", theme.ComputerIcon(), s.openWeb)
	dbBtn := widget.NewButtonWithIcon("Database", theme.StorageIcon(), nil)
	dbBtn.OnTapped = func() { s.openDatabaseMenu(dbBtn) }
	termBtn := widget.NewButtonWithIcon("Terminal", terminalIcon, s.openTerminal)
	rootBtn := widget.NewButtonWithIcon("Root", theme.FolderOpenIcon(), s.openRoot)
	actions := container.NewGridWithColumns(5, s.startAll, webBtn, dbBtn, termBtn, rootBtn)

	info := widget.NewLabel(fmt.Sprintf("EnvDev %s  ·  %s  ·  %s", Version, modeLabel(ctx), LocalIP()))
	info.Importance = widget.LowImportance
	statusBar := container.NewBorder(nil, nil, info, s.status)

	footerBg := canvas.NewRectangle(colBackground)
	s.footer = container.NewVBox(
		container.NewStack(footerBg, container.NewVBox(
			container.NewPadded(tagline),
			container.NewPadded(actions),
		)),
		widget.NewSeparator(),
		container.NewPadded(statusBar),
	)

	s.showHome()

	// Single poll loop keeps the Start/Stop toggle and home cards in sync.
	go func() {
		t := time.NewTicker(3 * time.Second)
		defer t.Stop()
		for range t.C {
			s.refreshStartAllAsync()
			if s.home != nil {
				s.home.refreshAsync()
			}
		}
	}()

	return s
}

// Root returns the complete window content.
func (s *Shell) Root() fyne.CanvasObject {
	return container.NewBorder(s.header, s.footer, nil, nil, s.body)
}

func (s *Shell) showHome() {
	s.current = "home"
	s.pageFactory = nil
	s.setBody(s.home.view())
}

func (s *Shell) showPage(factory func() fyne.CanvasObject) {
	s.current = "page"
	s.pageFactory = factory
	s.setBody(factory())
}

func (s *Shell) setBody(obj fyne.CanvasObject) {
	s.body.Objects = []fyne.CanvasObject{container.NewPadded(obj)}
	s.body.Refresh()
}

func (s *Shell) refreshCurrent() {
	if s.current == "home" {
		s.home.refreshAsync()
		s.refreshStartAllAsync()
		return
	}
	if s.pageFactory != nil {
		s.setBody(s.pageFactory())
	}
}

// openMenu shows the Laragon-style main menu under the "Menu" label.
func (s *Shell) openMenu(anchor fyne.CanvasObject) {
	menu := fyne.NewMenu("",
		fyne.NewMenuItem("Home", s.showHome),
		fyne.NewMenuItem("Services & logs", func() {
			s.showPage(func() fyne.CanvasObject { return ServicesView(s.ctx) })
		}),
		fyne.NewMenuItem("Projects", func() {
			s.showPage(func() fyne.CanvasObject { return ProjectsView(s.ctx) })
		}),
		fyne.NewMenuItem("Cloudflare tunnels", func() {
			s.showPage(func() fyne.CanvasObject { return TunnelsView(s.ctx) })
		}),
		fyne.NewMenuItemSeparator(),
		fyne.NewMenuItem("Preferences…", func() { ShowPreferences(s.ctx) }),
		fyne.NewMenuItem("Open data folder", func() { _ = openFolder(s.ctx.Paths.Data) }),
		fyne.NewMenuItem("Open document root", func() { _ = openFolder(s.ctx.DocumentRoot()) }),
		fyne.NewMenuItemSeparator(),
		fyne.NewMenuItem("About EnvDev", s.showAbout),
		fyne.NewMenuItem("Quit", func() { s.ctx.App.Quit() }),
	)
	pop := widget.NewPopUpMenu(menu, s.ctx.Window.Canvas())
	pos := fyne.CurrentApp().Driver().AbsolutePositionForObject(anchor)
	pos.Y += anchor.Size().Height + 2
	pop.ShowAtPosition(pos)
}

// toggleAll starts every service when idle, otherwise stops them all.
func (s *Shell) toggleAll() {
	s.startAll.Disable()
	setLabel(s.status, "Working…")
	go func() {
		anyRunning := false
		for _, name := range s.ctx.Services.Names() {
			if svc, ok := s.ctx.Services.Get(name); ok && svc.Status() == services.StatusRunning {
				anyRunning = true
				break
			}
		}
		var err error
		if anyRunning {
			err = s.ctx.Services.StopAll()
		} else {
			err = s.ctx.Services.StartAll()
		}
		fyne.Do(func() {
			s.startAll.Enable()
			switch {
			case err != nil:
				s.status.SetText("Error: " + err.Error())
				if s.ctx.Window != nil {
					dialog.ShowError(err, s.ctx.Window)
				}
			case anyRunning:
				s.status.SetText("All services stopped.")
			default:
				s.status.SetText("All services started.")
			}
			s.refreshStartAllAsync()
			if s.home != nil {
				s.home.refreshAsync()
			}
		})
	}()
}

func (s *Shell) refreshStartAllAsync() {
	go func() {
		running := false
		for _, name := range s.ctx.Services.Names() {
			if svc, ok := s.ctx.Services.Get(name); ok && svc.Status() == services.StatusRunning {
				running = true
				break
			}
		}
		fyne.Do(func() {
			if running {
				s.startAll.SetText("Stop All")
				s.startAll.SetIcon(theme.MediaStopIcon())
				s.startAll.Importance = widget.DangerImportance
			} else {
				s.startAll.SetText("Start All")
				s.startAll.SetIcon(theme.MediaPlayIcon())
				s.startAll.Importance = widget.SuccessImportance
			}
			s.startAll.Refresh()
		})
	}()
}

func (s *Shell) openWeb() {
	url := s.ctx.WebURL()
	if err := openURL(url); err != nil {
		showErr(err, s.ctx.Window)
		return
	}
	setLabel(s.status, "Opened "+url)
}

func (s *Shell) openDatabaseMenu(anchor fyne.CanvasObject) {
	pgPort, redisPort := 5432, 6379
	if s.ctx.Config != nil && s.ctx.Config.Services != nil {
		if sc, ok := s.ctx.Config.Services["postgres"]; ok && sc.Port > 0 {
			pgPort = sc.Port
		}
		if sc, ok := s.ctx.Config.Services["redis"]; ok && sc.Port > 0 {
			redisPort = sc.Port
		}
	}
	psql := resolveTool(s.ctx, "psql.exe", "psql")
	if psql == "" {
		psql = "psql"
	}
	redisCli := resolveTool(s.ctx, "redis-cli.exe", "redis-cli")
	if redisCli == "" {
		redisCli = "redis-cli"
	}

	menu := fyne.NewMenu("",
		fyne.NewMenuItem("PostgreSQL (psql)", func() {
			args := []string{"-h", "127.0.0.1", "-p", fmt.Sprint(pgPort), "-U", "postgres"}
			if err := process.OpenConsole(psql, args, s.ctx.Paths.Root); err != nil {
				showErr(err, s.ctx.Window)
			}
		}),
		fyne.NewMenuItem("Redis (redis-cli)", func() {
			args := []string{"-h", "127.0.0.1", "-p", fmt.Sprint(redisPort)}
			if err := process.OpenConsole(redisCli, args, s.ctx.Paths.Root); err != nil {
				showErr(err, s.ctx.Window)
			}
		}),
		fyne.NewMenuItemSeparator(),
		fyne.NewMenuItem("Open data folder", func() { _ = openFolder(s.ctx.Paths.Data) }),
	)
	pop := widget.NewPopUpMenu(menu, s.ctx.Window.Canvas())
	pos := fyne.CurrentApp().Driver().AbsolutePositionForObject(anchor)
	pos.Y += anchor.Size().Height
	pop.ShowAtPosition(pos)
}

func (s *Shell) openTerminal() {
	if err := openTerminal(s.ctx.Paths.Root); err != nil {
		showErr(err, s.ctx.Window)
	}
}

func (s *Shell) openRoot() {
	if err := openFolder(s.ctx.Paths.Root); err != nil {
		showErr(err, s.ctx.Window)
	}
}

func (s *Shell) showAbout() {
	root, data := "", ""
	if s.ctx.Paths != nil {
		root = s.ctx.Paths.Root
		data = s.ctx.Paths.Data
	}
	title := widget.NewLabelWithStyle("EnvDev "+Version, fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	body := widget.NewLabel(
		"Portable local development bundle — nginx, PostgreSQL, Redis, projects and isolated Cloudflare tunnels.\n\n" +
			"Root: " + root + "\n" +
			"Data: " + data + "\n" +
			"Web:  " + s.ctx.WebURL() + "\n" +
			"IP:   " + LocalIP(),
	)
	body.Wrapping = fyne.TextWrapWord
	content := container.NewVBox(title, widget.NewSeparator(), body)
	dialog.ShowCustom("About EnvDev", "Close", content, s.ctx.Window)
}

// resolveTool finds a binary in the portable bin dir, then on PATH.
func resolveTool(ctx *Context, exes ...string) string {
	dir := ""
	if ctx != nil && ctx.Paths != nil {
		dir = ctx.Paths.Bin
	}
	return config.ResolveBinary(dir, exes...)
}
