package services

import (
	"errors"
	"sync"
)

// ErrAlreadyRegistered is returned when registering a service whose name is
// already in use.
var ErrAlreadyRegistered = errors.New("service already registered")

// Status represents the lifecycle state of a managed service.
type Status string

const (
	StatusStopped Status = "stopped"
	StatusRunning Status = "running"
	StatusError   Status = "error"
)

// Service is the contract every managed service (nginx, postgres, redis, ...)
// implements. Restart is provided as a convenience; default impls may call
// Stop then Start.
type Service interface {
	Name() string
	Start() error
	Stop() error
	Restart() error
	Status() Status
	Health() error
	Logs() string
}

// Manager (a.k.a. supervisor) holds the set of registered services and
// orchestrates StartAll/StopAll. State persistence is added once the SQLite
// store (Task 3) lands; until then it is in-memory only.
type Manager struct {
	mu       sync.RWMutex
	services map[string]Service
}

// NewManager creates an empty service manager.
func NewManager() *Manager {
	return &Manager{services: make(map[string]Service)}
}

// Register adds a service. Returns an error if a service with the same name
// is already registered.
func (m *Manager) Register(s Service) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.services[s.Name()]; ok {
		return ErrAlreadyRegistered
	}
	m.services[s.Name()] = s
	return nil
}

// Get returns a registered service by name.
func (m *Manager) Get(name string) (Service, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	s, ok := m.services[name]
	return s, ok
}

// Names returns the names of all registered services (sorted is not guaranteed).
func (m *Manager) Names() []string {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]string, 0, len(m.services))
	for n := range m.services {
		out = append(out, n)
	}
	return out
}

// StartAll starts every registered service, returning the first error encountered.
// The service list is snapshotted so no lock is held during blocking Start calls.
func (m *Manager) StartAll() error {
	m.mu.RLock()
	svcs := make([]Service, 0, len(m.services))
	for _, s := range m.services {
		svcs = append(svcs, s)
	}
	m.mu.RUnlock()
	for _, s := range svcs {
		if err := s.Start(); err != nil {
			return err
		}
	}
	return nil
}

// StopAll stops every registered service, returning the first error encountered.
func (m *Manager) StopAll() error {
	m.mu.RLock()
	svcs := make([]Service, 0, len(m.services))
	for _, s := range m.services {
		svcs = append(svcs, s)
	}
	m.mu.RUnlock()
	for _, s := range svcs {
		if err := s.Stop(); err != nil {
			return err
		}
	}
	return nil
}
