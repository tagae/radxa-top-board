package command

import (
	"errors"
	"syscall"

	"radxa-penta-sata/fan"
)

// SpeedSetter lets the way the fan speed is chosen be changed.
type SpeedSetter interface {
	Set(fan.Setting) error
}

// SetFan changes how the fan speed is chosen.
type SetFan struct {
	Fan     SpeedSetter
	Setting fan.Setting
}

func (c SetFan) Execute() error {
	return c.Fan.Set(c.Setting)
}

// Unavailable stands for a request that this machine cannot honour, and
// fails saying why.
type Unavailable struct{ Reason string }

func (c Unavailable) Execute() error {
	return errors.New(c.Reason)
}

// Screen is a display that can be turned on and off.
type Screen interface {
	Enable()
	Disable()
}

// EnableDisplay turns the screen on.
type EnableDisplay struct{ Screen Screen }

func (c EnableDisplay) Execute() error {
	c.Screen.Enable()
	return nil
}

// DisableDisplay turns the screen off.
type DisableDisplay struct{ Screen Screen }

func (c DisableDisplay) Execute() error {
	c.Screen.Disable()
	return nil
}

// Pager shows information one page at a time.
type Pager interface {
	Next()
}

// NextPage advances to the following page.
type NextPage struct{ Pager Pager }

func (c NextPage) Execute() error {
	c.Pager.Next()
	return nil
}

// Toggler can be switched between two states.
type Toggler interface {
	Toggle()
}

// ToggleFan switches the fan off, or back on.
type ToggleFan struct{ Fan Toggler }

func (c ToggleFan) Execute() error {
	c.Fan.Toggle()
	return nil
}

// Reboot restarts the machine.
type Reboot struct{}

func (Reboot) Execute() error {
	return syscall.Reboot(syscall.LINUX_REBOOT_CMD_RESTART)
}

// PowerOff shuts the machine down.
type PowerOff struct{}

func (PowerOff) Execute() error {
	return syscall.Reboot(syscall.LINUX_REBOOT_CMD_POWER_OFF)
}
