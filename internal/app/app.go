package app

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"

	"envidev/internal/autostart"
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

	// Preferences → General → Data Dir, applied before opening the DB.
	if err := paths.ApplyDataDir(cfg.General.DataDir); err != nil {
		log.Println("data dir:", err)
	}

	// Preferences → General → Document Root (defaults to <root>\projects).
	docRoot := cfg.General.DocumentRoot
	if docRoot == "" {
		docRoot = paths.Projects
	} else {
		docRoot = paths.ResolvePath(docRoot)
	}
	if err := os.MkdirAll(docRoot, 0755); err != nil {
		log.Println("document root:", err)
	}
	ensureLandingPage(docRoot)

	// Keep the HKCU autostart entry in sync with the portable folder location.
	if cfg.General.RunAtLogin {
		if exe, err := os.Executable(); err == nil {
			if err := autostart.Set(true, exe); err != nil {
				log.Println("autostart:", err)
			}
		}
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
		Root:     docRoot,
	})
	_ = svcMgr.Register(ng)

	// Restore project vhosts so <name><suffix> keeps working after a restart
	// or after the portable folder was moved to another PC (paths are stored
	// relative to the app root).
	if db != nil && cfg.General.AutoVHosts {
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
				_ = ng.AddVHost(nginx.VHost{ServerName: p.Name + cfg.General.HostnameSuffix, Root: root, Port: ngPort})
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
	fyneApp.Settings().SetTheme(ui.LaragonTheme())

	mode := "portable"
	if !paths.Portable {
		mode = "standard"
	}
	window := fyneApp.NewWindow(fmt.Sprintf("EnvDev %s  %s  [%s]", ui.Version, ui.LocalIP(), mode))
	window.Resize(fyne.NewSize(1060, 720))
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

	shell := ui.NewShell(ctx)
	window.SetContent(shell.Root())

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

	if desk, ok := fyneApp.(desktop.App); ok {
		desk.SetSystemTrayMenu(fyne.NewMenu("EnvDev",
			fyne.NewMenuItem("Show", func() { window.Show() }),
			fyne.NewMenuItem("Hide", func() { window.Hide() }),
			fyne.NewMenuItemSeparator(),
			fyne.NewMenuItem("Preferences…", func() { ui.ShowPreferences(ctx) }),
			fyne.NewMenuItemSeparator(),
			fyne.NewMenuItem("Quit", func() {
				cleanup()
				fyneApp.Quit()
			}),
		))
		// Close to tray so services keep running; explicit Quit stops them.
		window.SetCloseIntercept(func() { window.Hide() })
	} else {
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
	}

	if cfg.General.StartAll {
		go func() {
			time.Sleep(700 * time.Millisecond)
			if err := svcMgr.StartAll(); err != nil {
				log.Println("start all:", err)
			}
		}()
	}

	// "Run minimized" starts in the tray: show briefly so the driver and tray
	// icon initialise, then hide the window.
	window.Show()
	if cfg.General.RunMinimized {
		go func() {
			time.Sleep(250 * time.Millisecond)
			fyne.Do(func() { window.Hide() })
		}()
	}
	fyneApp.Run()

	// ShowAndRun returns only on Quit. Ensure everything is stopped
	// and the DB is closed (idempotent; tray Quit already calls cleanup).
	cleanup()
}

// ensureLandingPage writes a small index.html the first time a completely
// empty document root is used, so the Web button has something to show.
func ensureLandingPage(docRoot string) {
	entries, err := os.ReadDir(docRoot)
	if err != nil || len(entries) > 0 {
		return
	}
	const page = `<!doctype html>
<html><head><meta charset="utf-8"><title>EnvDev</title></head>
<body style="font-family:Segoe UI,sans-serif;margin:40px">
<h1>EnvDev is running</h1>
<p>Your document root is ready. Create a project from the EnvDev menu.</p>
</body></html>
`
	_ = os.WriteFile(filepath.Join(docRoot, "index.html"), []byte(page), 0644)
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
