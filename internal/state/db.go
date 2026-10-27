package state

import (
	"database/sql"
	"time"

	_ "modernc.org/sqlite"
)

// DB wraps a SQLite connection.
type DB struct {
	db *sql.DB
}

// Project is a registered project.
type Project struct {
	ID        int64
	Name      string
	Path      string
	Type      string
	CreatedAt time.Time
}

// Tunnel is a registered Cloudflare tunnel.
type Tunnel struct {
	ID         int64
	Name       string
	Hostname   string
	Service    string
	Port       int
	Status     string
	ConfigPath string
	CredsPath  string
}

// Open opens (or creates) a SQLite database at path and runs migrations.
func Open(path string) (*DB, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	if err := db.Ping(); err != nil {
		db.Close()
		return nil, err
	}
	if err := Migrate(db); err != nil {
		db.Close()
		return nil, err
	}
	return &DB{db: db}, nil
}

func (d *DB) Close() error {
	if d == nil || d.db == nil {
		return nil
	}
	return d.db.Close()
}

// CreateProject inserts a project row.
func (d *DB) CreateProject(p Project) error {
	if p.CreatedAt.IsZero() {
		p.CreatedAt = time.Now().UTC()
	}
	_, err := d.db.Exec(
		`INSERT INTO projects(name, path, type, created_at) VALUES(?,?,?,?)`,
		p.Name, p.Path, p.Type, p.CreatedAt.Format(time.RFC3339),
	)
	return err
}

// ListProjects returns all projects ordered by id.
func (d *DB) ListProjects() ([]Project, error) {
	rows, err := d.db.Query(`SELECT id, name, path, type, created_at FROM projects ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Project
	for rows.Next() {
		var p Project
		var created string
		if err := rows.Scan(&p.ID, &p.Name, &p.Path, &p.Type, &created); err != nil {
			return nil, err
		}
		if t, err := time.Parse(time.RFC3339, created); err == nil {
			p.CreatedAt = t
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

// CreateTunnel inserts a tunnel row.
func (d *DB) CreateTunnel(t Tunnel) error {
	_, err := d.db.Exec(
		`INSERT INTO tunnels(name, hostname, service, port, status, config_path, creds_path) VALUES(?,?,?,?,?,?,?)`,
		t.Name, t.Hostname, t.Service, t.Port, t.Status, t.ConfigPath, t.CredsPath,
	)
	return err
}

// DeleteTunnel removes a tunnel row by name.
func (d *DB) DeleteTunnel(name string) error {
	_, err := d.db.Exec(`DELETE FROM tunnels WHERE name = ?`, name)
	return err
}

// ListTunnels returns all tunnels ordered by id.
func (d *DB) ListTunnels() ([]Tunnel, error) {
	rows, err := d.db.Query(`SELECT id, name, hostname, service, port, status, config_path, creds_path FROM tunnels ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Tunnel
	for rows.Next() {
		var t Tunnel
		if err := rows.Scan(&t.ID, &t.Name, &t.Hostname, &t.Service, &t.Port, &t.Status, &t.ConfigPath, &t.CredsPath); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}
