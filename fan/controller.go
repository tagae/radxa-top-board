package fan

import (
	"fmt"
	"math"
	"os"
	"sync"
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

// Setting says how the fan speed is chosen. The zero value is automatic.
type Setting struct {
	Manual bool
	Speed  int // percent, when Manual
}

// off is the setting of a fan that was switched off.
var off = Setting{Manual: true}

// State is what the controller is doing.
type State struct {
	Setting Setting
	Running bool // whether a speed has been commanded
	Speed   int  // percent commanded
	Drives  []string
	Temps   map[string]float64 // by drive, without the unreadable ones
}

// Controller adjusts the fan to the temperature of the drives. It is safe for
// concurrent use.
type Controller struct {
	cfg    Config
	drives Drives
	temps  func(disks []string) map[string]float64

	mu     sync.Mutex
	state  State
	lastDC float64
}

// NewController creates a controller that reads temperatures with temps.
func NewController(cfg Config, drives Drives, temps func(disks []string) map[string]float64) *Controller {
	return &Controller{cfg: cfg, drives: drives, temps: temps, lastDC: -1}
}

// Toggle switches the fan off, or back to temperature control, from the next
// poll on.
func (c *Controller) Toggle() {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.state.Setting == off {
		c.state.Setting = Setting{}
	} else {
		c.state.Setting = off
	}
}

// State returns what the controller is doing, as of the last poll.
func (c *Controller) State() State {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.state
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
	// Read the drives without the lock, so that State never waits for them.
	c.drives.Update()
	disks := c.drives.List()
	temps := c.temps(disks)

	c.mu.Lock()
	defer c.mu.Unlock()
	dc := c.dutyCycle(disks, temps)
	if dc != c.lastDC {
		c.lastDC = dc
		out.Write(dc)
	}
	c.state.Running = true
	c.state.Speed = int(math.Round((1 - dc) * 100))
	c.state.Drives = disks
	c.state.Temps = temps
}

// dutyCycle must be called with the lock held.
func (c *Controller) dutyCycle(disks []string, temps map[string]float64) float64 {
	if c.state.Setting == off {
		return 1
	}
	return c.cfg.DrivesDC(disks, temps)
}
