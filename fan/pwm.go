package fan

import (
	"fmt"
	"os"
	"strconv"
	"sync"
	"time"

	"radxa-penta-sata/pin"

	"github.com/warthog618/go-gpiocdev"
)

// period is the PWM cycle duration in seconds.
const period = 0.013

// PWM drives the fan with software pulse-width modulation on a GPIO line.
type PWM struct {
	line    *gpiocdev.Line
	mu      sync.Mutex
	onTime  float64
	offTime float64
}

// openPWM requests the GPIO line named by FAN_CHIP and FAN_LINE, and starts
// at half speed. Pulses are generated only while the process lives.
func openPWM() (*PWM, error) {
	line, err := requestLine()
	if err != nil {
		return nil, fmt.Errorf("GPIO PWM init: %w", err)
	}
	p := &PWM{line: line, onTime: period / 2, offTime: period / 2}
	go p.run()
	return p, nil
}

func requestLine() (*gpiocdev.Line, error) {
	chipName := pin.ChipName(os.Getenv("FAN_CHIP"))
	lineNum, err := strconv.Atoi(os.Getenv("FAN_LINE"))
	if err != nil {
		return nil, fmt.Errorf("invalid FAN_LINE: %v", err)
	}

	line, err := gpiocdev.RequestLine(chipName, lineNum, gpiocdev.AsOutput(0))
	if err != nil {
		return nil, fmt.Errorf("request fan GPIO %s/%d: %w", chipName, lineNum, err)
	}
	return line, nil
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
