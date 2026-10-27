package state

import (
	"path/filepath"
	"testing"
	"time"

	"envidev/internal/state"
)

func TestDBMigrateAndCRUD(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "state.db")
	db, err := state.Open(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	p := state.Project{Name: "demo", Path: "/tmp/demo", Type: "php", CreatedAt: time.Now().UTC()}
	if err := db.CreateProject(p); err != nil {
		t.Fatal(err)
	}
	projects, err := db.ListProjects()
	if err != nil {
		t.Fatal(err)
	}
	if len(projects) != 1 || projects[0].Name != "demo" {
		t.Fatalf("projects = %+v", projects)
	}

	tun := state.Tunnel{Name: "t1", Hostname: "example.com", Service: "nginx", Port: 80, Status: "stopped", ConfigPath: "/c.yml", CredsPath: "/c.json"}
	if err := db.CreateTunnel(tun); err != nil {
		t.Fatal(err)
	}
	tunnels, err := db.ListTunnels()
	if err != nil {
		t.Fatal(err)
	}
	if len(tunnels) != 1 || tunnels[0].Name != "t1" {
		t.Fatalf("tunnels = %+v", tunnels)
	}
}
