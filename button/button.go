// Package button recognises presses of the top board's button.
package button

import (
	"fmt"
	"os"
	"regexp"
	"strconv"
	"time"

	"radxa-penta-sata/pin"

	"github.com/warthog618/go-gpiocdev"
)

// Config sets the timing of the press patterns, in seconds.
type Config struct {
	DoubleClickTime float64
	PressTime       float64
}

// read monitors the button GPIO and returns when a press pattern
// (click, twice, or press) is recognised.
func read(chipName string, lineNum int, patterns map[string]*regexp.Regexp, size int) string {
	line, err := gpiocdev.RequestLine(chipName, lineNum, gpiocdev.AsOutput(1))
	if err != nil {
		fmt.Fprintf(os.Stderr, "button GPIO %s/%d: %v\n", chipName, lineNum, err)
		time.Sleep(time.Second)
		return "none"
	}
	defer line.Close()

	s := ""
	for {
		v, err := line.Value()
		if err != nil {
			fmt.Fprintf(os.Stderr, "button GPIO read: %v\n", err)
		}
		s += strconv.Itoa(v)
		if len(s) > size {
			s = s[len(s)-size:]
		}

		for name, pat := range patterns {
			if pat.MatchString(s) {
				return name
			}
		}

		time.Sleep(100 * time.Millisecond)
	}
}

// Watch continuously monitors the hardware button and sends recognised events
// ("click", "twice", "press") to events, or "none" when the button cannot be
// accessed. It never returns.
func Watch(cfg Config, events chan<- string) {
	size := int(cfg.PressTime * 10)
	wait := int(cfg.DoubleClickTime * 10)

	patterns := map[string]*regexp.Regexp{
		"click": regexp.MustCompile(fmt.Sprintf(`1+0+1{%d,}`, wait)),
		"twice": regexp.MustCompile(`1+0+1+0+1{3,}`),
		"press": regexp.MustCompile(fmt.Sprintf(`1+0{%d,}`, size)),
	}

	chipName := pin.ChipName(os.Getenv("BUTTON_CHIP"))
	lineNum, err := strconv.Atoi(os.Getenv("BUTTON_LINE"))
	if err != nil {
		fmt.Fprintf(os.Stderr, "Warning: BUTTON_LINE not set or invalid, defaulting to 0\n")
	}

	for {
		events <- read(chipName, lineNum, patterns, size)
	}
}
