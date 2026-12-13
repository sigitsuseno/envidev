package ui

import (
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"envidev/internal/config"
	"envidev/internal/services"
	"envidev/internal/tunnel"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/software"
	"fyne.io/fyne/v2/test"
)

// TestCaptureUI renders the shell to a PNG for manual visual review. It only
// runs when CAPTURE_UI is set to an output path.
func TestCaptureUI(t *testing.T) {
	out := os.Getenv("CAPTURE_UI")
	if out == "" {
		t.Skip("set CAPTURE_UI=<png path> to render a preview")
	}

	app := test.NewApp()
	defer test.NewApp()
	app.Settings().SetTheme(LaragonTheme())

	paths, err := config.NewPaths(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	cfg := config.DefaultConfig()
	cfg.Services["nginx"] = config.ServiceConfig{Port: 8081, Enabled: true}

	mgr := services.NewManager()
	for _, name := range []string{"nginx", "postgres", "redis"} {
		_ = mgr.Register(&fakeService{name: name})
	}

	ctx := &Context{
		Paths:    paths,
		Config:   cfg,
		Services: mgr,
		Tunnels:  tunnel.NewManager(tunnel.Config{DataDir: t.TempDir()}),
		App:      app,
		Window:   test.NewWindow(nil),
	}

	c := software.NewCanvas()
	c.SetContent(NewShell(ctx).Root())
	c.Resize(fyne.NewSize(1060, 720))

	f, err := os.Create(out)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, c.Capture()); err != nil {
		t.Fatal(err)
	}

	// Preferences → General preview next to the main window capture.
	prefs := container.NewAppTabs(
		container.NewTabItem("General", generalTab(ctx, ctx.Window)),
		container.NewTabItem("Services & Ports", container.NewPadded(portsCard(ctx))),
	)
	c2 := software.NewCanvas()
	c2.SetContent(container.NewPadded(prefs))
	c2.Resize(fyne.NewSize(760, 620))
	f2, err := os.Create(filepath.Join(filepath.Dir(out), "ui-prefs.png"))
	if err != nil {
		t.Fatal(err)
	}
	defer f2.Close()
	if err := png.Encode(f2, c2.Capture()); err != nil {
		t.Fatal(err)
	}

	pages := []struct {
		name string
		view fyne.CanvasObject
	}{
		{"ui-services.png", ServicesView(ctx)},
		{"ui-projects.png", ProjectsView(ctx)},
		{"ui-tunnels.png", TunnelsView(ctx)},
	}
	for _, p := range pages {
		pc := software.NewCanvas()
		pc.SetContent(container.NewPadded(p.view))
		pc.Resize(fyne.NewSize(1000, 660))
		pf, err := os.Create(filepath.Join(filepath.Dir(out), p.name))
		if err != nil {
			t.Fatal(err)
		}
		if err := png.Encode(pf, pc.Capture()); err != nil {
			pf.Close()
			t.Fatal(err)
		}
		pf.Close()
	}
}

type fakeService struct{ name string }

func (f *fakeService) Name() string            { return f.name }
func (f *fakeService) Start() error            { return nil }
func (f *fakeService) Stop() error             { return nil }
func (f *fakeService) Restart() error          { return nil }
func (f *fakeService) Status() services.Status { return services.StatusStopped }
func (f *fakeService) Health() error           { return nil }
func (f *fakeService) Logs() string            { return "" }
