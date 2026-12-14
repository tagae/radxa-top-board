package fan

import (
	"fmt"
	"os"
	"sync"
	"time"

	"github.com/warthog618/go-gpiocdev"
)

// period is the PWM cycle duration in seconds.
const period = 0.013

// The fan is on GPIO 27 of the Raspberry Pi 5 (header pin 13).
const (
	chip = "gpiochip0"
	line = 27
)

// PWM drives the fan with software pulse-width modulation on a GPIO line.
type PWM struct {
	line    *gpiocdev.Line
	mu      sync.Mutex
	onTime  float64
	offTime float64
}

// openPWM requests the GPIO line of the fan, and starts at half speed. Pulses
// are generated only while the process lives.
func openPWM() (*PWM, error) {
	l, err := gpiocdev.RequestLine(chip, line, gpiocdev.AsOutput(0))
	if err != nil {
		return nil, fmt.Errorf("fan GPIO %s/%d: %w", chip, line, err)
	}
	p := &PWM{line: l, onTime: period / 2, offTime: period / 2}
	go p.run()
	return p, nil
}

func (p *PWM) run() {
	for {
		p.mu.Lock()
		on, off := p.onTime, p.offTime
		p.mu.Unlock()

		if err := p.line.SetValue(1); err != nil {
			fmt.Fprintf(os.Stderr, "fan GPIO set high: %v\n", err)
		}
		time.Sleep(time.Duration(on * float64(time.Second)))
		if err := p.line.SetValue(0); err != nil {
			fmt.Fprintf(os.Stderr, "fan GPIO set low: %v\n", err)
		}
		time.Sleep(time.Duration(off * float64(time.Second)))
	}
}

// Write sets the duty cycle.
func (p *PWM) Write(duty float64) {
	p.mu.Lock()
	p.offTime = duty * period
	p.onTime = period - p.offTime
	p.mu.Unlock()
}
