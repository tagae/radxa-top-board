package fan

import (
	"fmt"
	"os"
	"sync/atomic"
	"time"
)

// Drives is the set of drives that the fan cools.
type Drives interface {
	Update() // looks for attached drives
	List() []string
}

// output receives the duty cycle chosen by the controller.
type output interface {
	Write(duty float64)
}

// Controller adjusts the fan to the temperature of the drives.
type Controller struct {
	cfg    Config
	drives Drives
	temps  func(disks []string) map[string]float64
	off    atomic.Bool
	lastDC float64
}

// NewController creates a controller that reads temperatures with temps.
func NewController(cfg Config, drives Drives, temps func(disks []string) map[string]float64) *Controller {
	return &Controller{cfg: cfg, drives: drives, temps: temps, lastDC: -1}
}

// Toggle switches the fan off, or back to temperature control, from the next
// poll on. Calls must not overlap.
func (c *Controller) Toggle() {
	c.off.Store(!c.off.Load())
}

// Run opens the PWM output and then adjusts it every poll interval. It
// returns only if the output cannot be opened.
func (c *Controller) Run() {
	pwm, err := OpenPWM()
	if err != nil {
		fmt.Fprintf(os.Stderr, "fan init: %v\n", err)
		return
	}

	for {
		c.poll(pwm)
		time.Sleep(time.Duration(c.cfg.PollInterval) * time.Second)
	}
}

// poll looks for drives and sets the fan according to their temperature.
func (c *Controller) poll(out output) {
	c.drives.Update()
	if dc := c.dutyCycle(); dc != c.lastDC {
		c.lastDC = dc
		out.Write(dc)
	}
}

func (c *Controller) dutyCycle() float64 {
	if c.off.Load() {
		return 1
	}
	disks := c.drives.List()
	return c.cfg.DrivesDC(disks, c.temps(disks))
}
