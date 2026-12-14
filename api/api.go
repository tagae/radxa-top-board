// Package api is the contract of the control socket: HTTP requests over a
// Unix socket, with JSON bodies.
package api

// Paths served by the service.
const (
	StatusPath  = "/status"  // GET returns a Status
	FanPath     = "/fan"     // PUT takes a FanRequest and returns a Fan
	DisplayPath = "/display" // PUT takes a DisplayRequest and returns a Display
)

// Fan modes.
const (
	FanAuto   = "auto"   // the speed follows the drive temperatures
	FanManual = "manual" // the speed is the one in Fan.Setting
)

// Status is what the service is doing.
type Status struct {
	Fan     Fan     `json:"fan"`
	Drives  []Drive `json:"drives"`
	Display Display `json:"display"`
}

// Fan describes the fan of the SATA HAT.
type Fan struct {
	Mode        string   `json:"mode"`
	Setting     *int     `json:"setting,omitempty"`     // percent asked for, in manual mode
	Speed       *int     `json:"speed,omitempty"`       // percent commanded, once the fan runs
	Temperature *float64 `json:"temperature,omitempty"` // of the hottest drive, in °C
}

// Drive is an attached SATA drive.
type Drive struct {
	Name        string   `json:"name"`
	Temperature *float64 `json:"temperature,omitempty"` // in °C, absent when unreadable
}

// Display describes the display of the top board.
type Display struct {
	Available bool `json:"available"` // a display is attached and was set up at startup
	Enabled   bool `json:"enabled"`   // it shows pages, rather than staying blank
}

// FanRequest changes the fan mode. The service may command a higher speed
// than asked for to protect the drives.
type FanRequest struct {
	Mode  string `json:"mode"`
	Speed *int   `json:"speed,omitempty"` // percent from 0 to 100, in manual mode only
}

// DisplayRequest turns the display on or off.
type DisplayRequest struct {
	Enabled *bool `json:"enabled"`
}

// Error is the body of a refused request.
type Error struct {
	Error string `json:"error"`
}
