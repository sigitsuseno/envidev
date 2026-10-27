package services

import (
	"testing"

	"envidev/internal/services"
)

func TestServiceInterfaceCompiles(t *testing.T) {
	var _ services.Service = (*fakeService)(nil)
}

type fakeService struct{}

func (f *fakeService) Name() string                  { return "fake" }
func (f *fakeService) Start() error                 { return nil }
func (f *fakeService) Stop() error                  { return nil }
func (f *fakeService) Restart() error               { return nil }
func (f *fakeService) Status() services.Status      { return services.StatusStopped }
func (f *fakeService) Health() error                { return nil }
func (f *fakeService) Logs() string                { return "" }

func TestManagerRegisterAndStartAll(t *testing.T) {
	m := services.NewManager()
	if err := m.Register(&fakeService{}); err != nil {
		t.Fatalf("register: %v", err)
	}
	if err := m.Register(&fakeService{}); err == nil {
		t.Fatal("expected duplicate registration error")
	}
	if err := m.StartAll(); err != nil {
		t.Fatalf("start all: %v", err)
	}
	if err := m.StopAll(); err != nil {
		t.Fatalf("stop all: %v", err)
	}
	if len(m.Names()) != 1 {
		t.Fatalf("expected 1 service, got %d", len(m.Names()))
	}
}

