package ui

import (
	"fmt"
	"sort"
	"strings"

	"envidev/internal/services"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// homePanel is the Laragon-style landing page: service cards plus quick links.
type homePanel struct {
	shell   *Shell
	cards   []*homeServiceCard
	docPath *widget.Label
	obj     fyne.CanvasObject
}

type homeServiceCard struct {
	name      string
	svc       services.Service
	statusLbl *widget.Label
	badge     *fyne.Container
	toggle    *widget.Button
	widget    fyne.CanvasObject
	shell     *Shell
}

func newHomePanel(s *Shell) *homePanel {
	p := &homePanel{shell: s}

	heading := canvas.NewText("Welcome to EnvDev", colForeground)
	heading.TextSize = 24
	heading.TextStyle = fyne.TextStyle{Bold: true}
	sub := widget.NewLabel("Your portable local web stack — nginx, PostgreSQL and Redis in one folder.")
	sub.Importance = widget.LowImportance

	names := s.ctx.Services.Names()
	sort.Strings(names)
	serviceCards := make([]fyne.CanvasObject, 0, len(names))
	for _, name := range names {
		svc, ok := s.ctx.Services.Get(name)
		if !ok {
			continue
		}
		card := newHomeServiceCard(s, name, svc)
		p.cards = append(p.cards, card)
		serviceCards = append(serviceCards, card.widget)
	}

	servicesSection := container.NewVBox(
		sectionLabel("Services"),
		container.NewGridWithColumns(3, serviceCards...),
	)

	quickRow := container.NewGridWithColumns(4,
		widget.NewButtonWithIcon("Projects", theme.FolderIcon(), func() {
			s.showPage(func() fyne.CanvasObject { return ProjectsView(s.ctx) })
		}),
		widget.NewButtonWithIcon("Cloudflare tunnels", theme.UploadIcon(), func() {
			s.showPage(func() fyne.CanvasObject { return TunnelsView(s.ctx) })
		}),
		widget.NewButtonWithIcon("Preferences", theme.SettingsIcon(), func() { ShowPreferences(s.ctx) }),
		widget.NewButtonWithIcon("Open EnvDev root", theme.FolderOpenIcon(), func() {
			_ = openFolder(s.ctx.Paths.Root)
		}),
	)

	p.docPath = widget.NewLabel(s.ctx.DocumentRoot())
	p.docPath.TextStyle = fyne.TextStyle{Monospace: true}
	p.docPath.Truncation = fyne.TextTruncateEllipsis
	docRow := container.NewBorder(nil, nil,
		widget.NewLabelWithStyle("Document Root", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		container.NewHBox(
			widget.NewButton("Open", func() { _ = openFolder(s.ctx.DocumentRoot()) }),
			widget.NewButton("Web", s.openWeb),
		),
		p.docPath,
	)
	quick := widget.NewCard("Quick actions", "Projects, tunnels and where your sites live", container.NewVBox(
		quickRow,
		widget.NewSeparator(),
		docRow,
	))

	content := container.NewVBox(
		container.NewVBox(heading, sub),
		servicesSection,
		quick,
	)
	p.obj = container.NewVScroll(content)
	return p
}

func (p *homePanel) view() fyne.CanvasObject {
	if p.docPath != nil {
		p.docPath.SetText(p.shell.ctx.DocumentRoot())
	}
	return p.obj
}

func (p *homePanel) refreshAsync() {
	if p.docPath != nil {
		fyne.Do(func() { p.docPath.SetText(p.shell.ctx.DocumentRoot()) })
	}
	for _, c := range p.cards {
		c.refreshAsync()
	}
}

func newHomeServiceCard(s *Shell, name string, svc services.Service) *homeServiceCard {
	c := &homeServiceCard{
		name:      name,
		svc:       svc,
		statusLbl: widget.NewLabel("Checking…"),
		badge:     container.NewHBox(),
		shell:     s,
	}
	c.toggle = widget.NewButton("Start", func() { c.onToggle() })
	logs := widget.NewButton("Logs", func() {
		s.showPage(func() fyne.CanvasObject { return ServicesView(s.ctx) })
	})

	port := ""
	if s.ctx.Config != nil && s.ctx.Config.Services != nil {
		if sc, ok := s.ctx.Config.Services[name]; ok && sc.Port > 0 {
			port = fmt.Sprintf("port %d", sc.Port)
		}
	}
	title := strings.ToUpper(name[:1]) + name[1:]
	c.widget = widget.NewCard(title, port, container.NewVBox(
		container.NewHBox(c.badge, c.statusLbl),
		container.NewHBox(c.toggle, logs),
	))
	c.refreshAsync()
	return c
}

func (c *homeServiceCard) onToggle() {
	c.toggle.Disable()
	setLabel(c.shell.status, "Working…")
	go func() {
		var err error
		if c.svc.Status() == services.StatusRunning {
			err = c.svc.Stop()
		} else {
			err = c.svc.Start()
		}
		fyne.Do(func() {
			c.toggle.Enable()
			if err != nil {
				c.shell.status.SetText(fmt.Sprintf("%s: %v", c.name, err))
				if c.shell.ctx.Window != nil {
					dialog.ShowError(err, c.shell.ctx.Window)
				}
			} else {
				c.shell.status.SetText(c.name + " updated.")
			}
			c.refreshAsync()
			c.shell.refreshStartAllAsync()
		})
	}()
}

func (c *homeServiceCard) refreshAsync() {
	go func() {
		st := string(c.svc.Status())
		fyne.Do(func() { c.apply(st) })
	}()
}

func (c *homeServiceCard) apply(st string) {
	c.statusLbl.SetText(statusText(st))
	c.badge.Objects = []fyne.CanvasObject{statusDot(st)}
	c.badge.Refresh()
	if st == string(services.StatusRunning) {
		c.toggle.SetText("Stop")
		c.toggle.SetIcon(theme.MediaStopIcon())
		c.toggle.Importance = widget.DangerImportance
	} else {
		c.toggle.SetText("Start")
		c.toggle.SetIcon(theme.MediaPlayIcon())
		c.toggle.Importance = widget.MediumImportance
	}
	c.toggle.Refresh()
}

func sectionLabel(text string) fyne.CanvasObject {
	lbl := canvas.NewText(text, colForeground)
	lbl.TextSize = 16
	lbl.TextStyle = fyne.TextStyle{Bold: true}
	return container.NewVBox(lbl, widget.NewSeparator())
}
