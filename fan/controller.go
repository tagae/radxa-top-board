package fan

import (
	"errors"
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
	Speed  int // percent from 0 to 100, when Manual
}

// off is the setting of a fan that was switched off.
var off = Setting{Manual: true}

// ErrUnavailable is returned while there is no fan to drive.
var ErrUnavailable = errors.New("fan unavailable")

// State is what the controller is doing.
type State struct {
	Setting Setting // the one in effect
	Running bool    // whether a speed has been commanded
	Speed   int     // percent commanded
	Drives  []string
	Temps   map[string]float64 // by drive, without the unreadable ones
}

// Controller adjusts the fan to the temperature of the drives. It is safe for
// concurrent use.
type Controller struct {
	cfg    Config
	drives Drives
	temps  func(disks []string) map[string]float64

	mu      sync.Mutex
	out     output  // nil until Run opens the fan
	setting Setting // the one asked for, forgotten on restart
	state   State
	lastDC  float64
}

// NewController creates a controller that reads temperatures with temps.
func NewController(cfg Config, drives Drives, temps func(disks []string) map[string]float64) *Controller {
	return &Controller{cfg: cfg, drives: drives, temps: temps, lastDC: -1}
}

// Set changes how the speed is chosen, and applies it at once within the
// limits of Config.DutyCycle.
func (c *Controller) Set(setting Setting) error {
	c.mu.Lock()
	if c.out == nil {
		c.mu.Unlock()
		return ErrUnavailable
	}
	c.setting = setting
	c.mu.Unlock()

	c.refresh()
	return nil
}

// Toggle switches the fan off, or back to automatic, and applies it at once.
// A fan switched off is also subject to the limits of Config.DutyCycle.
func (c *Controller) Toggle() {
	c.mu.Lock()
	if c.setting == off {
		c.setting = Setting{}
	} else {
		c.setting = off
	}
	c.mu.Unlock()

	c.refresh()
}

// State returns what the controller is doing.
func (c *Controller) State() State {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.state
}

// Run opens the PWM output and then adjusts it every poll interval. It
// returns only if the output cannot be opened.
func (c *Controller) Run() {
	pwm, err := openPWM()
	if err != nil {
		fmt.Fprintf(os.Stderr, "fan init: %v\n", err)
		return
	}
	c.attach(pwm)

	for {
		c.refresh()
		time.Sleep(time.Duration(c.cfg.PollInterval) * time.Second)
	}
}

// attach sets where duty cycles go.
func (c *Controller) attach(out output) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.out = out
}

// refresh looks for drives, reads their temperatures and sets the fan.
func (c *Controller) refresh() {
	// Read the drives without the lock, so that State never waits for them.
	c.drives.Update()
	disks := c.drives.List()
	temps := c.temps(disks)

	c.mu.Lock()
	defer c.mu.Unlock()
	if c.out == nil {
		return
	}
	dc := c.cfg.DutyCycle(c.setting, disks, temps)
	if dc != c.lastDC {
		c.lastDC = dc
		c.out.Write(dc)
	}
	c.state = State{
		Setting: c.setting,
		Running: true,
		Speed:   int(math.Round((1 - dc) * 100)),
		Drives:  disks,
		Temps:   temps,
	}
}
