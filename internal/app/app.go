package app

import (
	"log"
	"path/filepath"

	"envidev/internal/config"
	"envidev/internal/services"
	"envidev/internal/services/nginx"
	"envidev/internal/services/postgres"
	"envidev/internal/services/redis"
	"envidev/internal/state"
	"envidev/internal/tunnel"
	"envidev/internal/ui"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/driver/desktop"
)

// Run starts the EnvDev desktop application.
func Run() {
	paths, err := config.DefaultPaths()
	if err != nil {
		log.Println("paths error:", err)
		return
	}
	cfg, err := config.Load(paths.ConfigFile)
	if err != nil {
		log.Println("config error:", err)
		cfg = config.DefaultConfig()
	}

	db, err := state.Open(filepath.Join(paths.Data, "envidev.db"))
	if err != nil {
		log.Println("db error:", err)
		db = nil
	}

	svcMgr := services.NewManager()

	ngPort := servicePort(cfg, "nginx", 80)
	pgPort := servicePort(cfg, "postgres", 5432)
	rdPort := servicePort(cfg, "redis", 6379)

	ngBin := config.ResolveBinary(paths.Bin, "nginx.exe", "nginx")
	pgInit := config.ResolveBinary(paths.Bin, "initdb.exe", "initdb")
	pgCtl := config.ResolveBinary(paths.Bin, "pg_ctl.exe", "pg_ctl")
	pgPsql := config.ResolveBinary(paths.Bin, "psql.exe", "psql")
	rdBin := config.ResolveBinary(paths.Bin, "redis-server.exe", "redis-server")
	rdCli := config.ResolveBinary(paths.Bin, "redis-cli.exe", "redis-cli")
	cfBin := config.ResolveBinary(paths.Bin, "cloudflared.exe", "cloudflared")
	for _, b := range []struct {
		label, path string
	}{
		{"nginx", ngBin}, {"postgres initdb", pgInit}, {"postgres pg_ctl", pgCtl},
		{"redis-server", rdBin}, {"cloudflared", cfBin},
	} {
		if b.path == "" {
			log.Printf("binary missing: %s (bin dir: %s)", b.label, paths.Bin)
		} else {
			log.Printf("binary: %s -> %s", b.label, b.path)
		}
	}

	ng := nginx.New(nginx.Config{
		Binary:   ngBin,
		ConfPath: filepath.Join(paths.Data, "nginx.conf"),
		Port:     ngPort,
		Root:     filepath.Join(paths.Data, "www"),
	})
	_ = svcMgr.Register(ng)

	// Restore project vhosts so <name>.test keeps working after a restart or
	// after the portable folder was moved to another PC (paths are stored
	// relative to the app root).
	if db != nil {
		if projs, err := db.ListProjects(); err != nil {
			log.Println("list projects:", err)
		} else {
			for _, p := range projs {
				root := p.Path
				if root == "" {
					continue
				}
				if !filepath.IsAbs(root) {
					root = filepath.Join(paths.Root, root)
				}
				_ = ng.AddVHost(nginx.VHost{ServerName: p.Name + ".test", Root: root, Port: ngPort})
			}
		}
	}

	pg := postgres.New(postgres.Config{
		Initdb:  pgInit,
		PgCtl:   pgCtl,
		Psql:    pgPsql,
		DataDir: filepath.Join(paths.Data, "postgres"),
		Port:    pgPort,
	})
	_ = svcMgr.Register(pg)

	rd := redis.New(redis.Config{
		Binary:   rdBin,
		Cli:      rdCli,
		ConfPath: filepath.Join(paths.Data, "redis.conf"),
		DataDir:  filepath.Join(paths.Data, "redis"),
		Port:     rdPort,
	})
	_ = svcMgr.Register(rd)

	tunnelMgr := tunnel.NewManager(tunnel.Config{
		Binary:  cfBin,
		DataDir: paths.Root,
	})
	tunnelMgr.SetDB(db)
	if db != nil {
		if ts, err := db.ListTunnels(); err != nil {
			log.Println("list tunnels:", err)
		} else {
			tunnelMgr.LoadFromDB(ts)
		}
	}

	fyneApp := app.NewWithID("envidev")
	window := fyneApp.NewWindow("EnvDev — local dev bundle")
	window.Resize(fyne.NewSize(1100, 750))
	window.CenterOnScreen()

	ctx := &ui.Context{
		Paths:    paths,
		Config:   cfg,
		DB:       db,
		Services: svcMgr,
		Tunnels:  tunnelMgr,
		App:      fyneApp,
		Window:   window,
	}

	if db == nil {
		dialog.ShowInformation("Database unavailable",
			"Could not open envidev.db. Projects and tunnel persistence are disabled for this session.\nCheck logs / data dir permissions.",
			window)
	}

	tabs := container.NewAppTabs(
		container.NewTabItem("Dashboard", ui.Dashboard(ctx)),
		container.NewTabItem("Services", ui.ServicesView(ctx)),
		container.NewTabItem("Projects", ui.ProjectsView(ctx)),
		container.NewTabItem("Tunnels", ui.TunnelsView(ctx)),
		container.NewTabItem("Settings", ui.SettingsView(ctx)),
	)
	tabs.SetTabLocation(container.TabLocationTop)
	window.SetContent(container.NewPadded(tabs))

	cleanup := func() {
		// Best-effort: stop tunnels first, then services, then close DB.
		for _, t := range tunnelMgr.List() {
			_ = tunnelMgr.Stop(t.Name)
		}
		_ = svcMgr.StopAll()
		if db != nil {
			_ = db.Close()
		}
	}

	window.SetCloseIntercept(func() {
		dialog.ShowConfirm("Quit EnvDev?",
			"Stop all services/tunnels and quit?",
			func(ok bool) {
				if !ok {
					return
				}
				go func() {
					cleanup()
					fyneApp.Quit()
				}()
			}, window)
	})

	if desk, ok := fyneApp.(desktop.App); ok {
		desk.SetSystemTrayMenu(fyne.NewMenu("EnvDev",
			fyne.NewMenuItem("Show", func() { window.Show() }),
			fyne.NewMenuItem("Hide", func() { window.Hide() }),
			fyne.NewMenuItemSeparator(),
			fyne.NewMenuItem("Quit", func() {
				cleanup()
				fyneApp.Quit()
			}),
		))
		window.SetCloseIntercept(func() { window.Hide() })
		// Note: Hide-on-close keeps services running in tray.
		// Explicit Quit from tray/menu runs cleanup above.
	}

	window.ShowAndRun()

	// ShowAndRun returns only on Quit. Ensure everything is stopped
	// and the DB is closed (idempotent; tray Quit already calls cleanup).
	cleanup()
}

func servicePort(cfg *config.Config, name string, def int) int {
	if cfg == nil || cfg.Services == nil {
		return def
	}
	if c, ok := cfg.Services[name]; ok && c.Port >= 1 && c.Port <= 65535 {
		return c.Port
	}
	return def
}
