package ui

import (
	"fmt"
	"os"

	"envidev/internal/projects"
	"envidev/internal/services/nginx"
	"envidev/internal/state"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// ProjectsView renders project scaffolding and list.
func ProjectsView(ctx *Context) fyne.CanvasObject {
	header := sectionTitle("Projects")

	nameEntry := widget.NewEntry()
	nameEntry.SetPlaceHolder("my-app (letters, numbers, - _)")
	typeSelect := widget.NewSelect([]string{"php", "go", "node"}, func(string) {})
	typeSelect.SetSelected("php")

	status := widget.NewLabel("")
	status.Wrapping = fyne.TextWrapWord

	listBox := container.NewVBox()

	var refresh func()
	// render rebuilds the list widgets. Main-thread only.
	render := func(projs []state.Project, listErr error) {
		listBox.Objects = nil
		if listErr != nil {
			setLabel(status, "list error: "+listErr.Error())
			listBox.Refresh()
			return
		}
		if len(projs) == 0 {
			info := widget.NewLabel("No projects yet. Create one above.")
			info.Wrapping = fyne.TextWrapWord
			listBox.Add(info)
		}
		for _, p := range projs {
			pp := p
			// Paths are stored relative to the app root so the portable folder
			// can be moved; older rows may still hold absolute paths.
			abs := ctx.ResolveProjectPath(pp.Path)
			lbl := widget.NewLabel(fmt.Sprintf("%s (%s)", pp.Name, pp.Type))
			lbl.Wrapping = fyne.TextWrapWord
			pathLbl := widget.NewLabel(abs)
			pathLbl.Wrapping = fyne.TextWrapWord
			openBtn := widget.NewButton("Open folder", func() {
				if err := openFolder(abs); err != nil {
					dialog.ShowError(err, ctx.Window)
				}
			})
			delBtn := widget.NewButton("Delete", func() {
				dialog.ShowConfirm("Delete project", fmt.Sprintf("Remove %q from list? Files on disk are kept.", pp.Name), func(ok bool) {
					if !ok {
						return
					}
					// Callback runs on main thread; do IO in background.
					go func() {
						if err := ctx.DB.DeleteProject(pp.Name); err != nil {
							showErr(err, ctx.Window)
							return
						}
						if svc, ok := ctx.Services.Get("nginx"); ok {
							if ng, ok := svc.(*nginx.Service); ok {
								_ = ng.RemoveVHost(ctx.HostnameFor(pp.Name))
							}
						}
						fyne.Do(func() {
							setLabel(status, "Deleted: "+pp.Name)
							refresh()
						})
					}()
				}, ctx.Window)
			})
			card := container.NewVBox(
				lbl,
				pathLbl,
				container.NewHBox(openBtn, delBtn),
				widget.NewSeparator(),
			)
			listBox.Add(card)
		}
		listBox.Refresh()
	}

	refresh = func() {
		if ctx.DB == nil {
			fyne.Do(func() {
				setLabel(status, "Database unavailable.")
				empty := widget.NewLabel("No database — restart the app.")
				empty.Wrapping = fyne.TextWrapWord
				listBox.Objects = nil
				listBox.Add(empty)
				listBox.Refresh()
			})
			return
		}
		// DB query off the main thread; render back on it.
		go func() {
			projs, err := ctx.DB.ListProjects()
			fyne.Do(func() { render(projs, err) })
		}()
	}
	refresh()

	createBtn := widget.NewButton("Create project", func() {
		name := nameEntry.Text
		if err := projects.ValidateName(name); err != nil {
			status.SetText(err.Error())
			return
		}
		if ctx.DB == nil {
			status.SetText("Database unavailable — cannot save project.")
			return
		}
		ptype := projects.Type(typeSelect.Selected)
		status.SetText("Creating " + name + "…")
		go func() {
			path, err := projects.Scaffold(ctx.DocumentRoot(), name, ptype)
			if err != nil {
				setLabel(status, "scaffold error: "+err.Error())
				return
			}
			if err := ctx.DB.CreateProject(state.Project{Name: name, Path: relToRoot(ctx.Paths.Root, path), Type: string(ptype)}); err != nil {
				// Roll back scaffold dir to avoid orphan folders.
				_ = os.RemoveAll(path)
				setLabel(status, "db error: "+err.Error())
				return
			}
			// Best-effort: register nginx vhost <name><suffix> when enabled.
			if ctx.AutoVHosts() {
				if svc, ok := ctx.Services.Get("nginx"); ok {
					if ng, ok := svc.(*nginx.Service); ok {
						_ = ng.AddVHost(nginx.VHost{ServerName: ctx.HostnameFor(name), Root: path, Port: ctx.NginxPort()})
					}
				}
			}
			fyne.Do(func() {
				status.SetText("created: " + path)
				refresh()
			})
		}()
	})

	form := widget.NewCard("New project", "", container.NewVBox(
		container.NewGridWithColumns(2,
			widget.NewLabel("Name"), nameEntry,
			widget.NewLabel("Type"), typeSelect,
		),
		container.NewHBox(createBtn),
		status,
	))

	refreshBtn := widget.NewButton("Refresh", func() { refresh() })

	docPath := widget.NewLabel(ctx.DocumentRoot())
	docPath.TextStyle = fyne.TextStyle{Monospace: true}
	docPath.Wrapping = fyne.TextWrapWord
	docCard := widget.NewCard("Document Root", "New projects are created and served from here", container.NewVBox(
		docPath,
		container.NewHBox(
			widget.NewButtonWithIcon("Open folder", theme.FolderOpenIcon(), func() {
				_ = openFolder(ctx.DocumentRoot())
			}),
			widget.NewButtonWithIcon("Open in browser", theme.ComputerIcon(), func() {
				_ = openURL(ctx.WebURL())
			}),
		),
	))

	top := container.NewVBox(
		header,
		container.NewGridWithColumns(2, form, docCard),
		container.NewHBox(widget.NewLabelWithStyle("Your projects", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}), refreshBtn),
	)
	return container.NewBorder(top, nil, nil, nil, container.NewScroll(listBox))
}
