package services

import (
	"testing"

	"envidev/internal/services"
	"envidev/internal/services/postgres"
)

func TestPostgresServiceInterfaceCompiles(t *testing.T) {
	var _ services.Service = (*postgres.Service)(nil)
}

func TestPostgresStartRequiresDataDir(t *testing.T) {
	svc := postgres.New(postgres.Config{})
	if err := svc.Start(); err == nil {
		t.Fatal("expected error")
	}
}
