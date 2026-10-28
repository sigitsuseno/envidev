package ui

import (
	"envidev/internal/config"
	"envidev/internal/services"
	"envidev/internal/state"
	"envidev/internal/tunnel"

	"fyne.io/fyne/v2"
)

// Context holds shared application state for UI views.
type Context struct {
	Paths    *config.Paths
	Config   *config.Config
	DB       *state.DB
	Services *services.Manager
	Tunnels  *tunnel.Manager
	App      fyne.App
	Window   fyne.Window
}
