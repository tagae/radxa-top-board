// Package button recognises presses of the top board's button.
package button

import (
	"fmt"
	"os"
	"time"

	"github.com/warthog618/go-gpiocdev"
)

// The button is on GPIO 17 of the Raspberry Pi 5 (header pin 11).
const (
	chip = "gpiochip0"
	line = 17
)

// Config is the [button] section of the configuration file: the action of each
// press pattern, and their timing in seconds.
type Config struct {
	ClickAction       string  `ini:"click-action"`
	DoubleClickAction string  `ini:"double-click-action"`
	PressAction       string  `ini:"press-action"`
	DoubleClickTime   float64 `ini:"double-click-time"`
	PressTime         float64 `ini:"press-time"`
}

// Action returns the name of the action configured for event, as Watch reports it.
func (c Config) Action(event string) string {
	switch event {
	case click:
		return c.ClickAction
	case twice:
		return c.DoubleClickAction
	case press:
		return c.PressAction
	default:
		return "none"
	}
}

// The kernel ignores changes of the line that are shorter than this, which are contact bounce.
const debounce = 20 * time.Millisecond

// Watch continuously monitors the hardware button and sends recognised events
// ("click", "twice", "press") to events. It never returns.
//
// The button pulls the line down when pressed. The kernel wakes Watch only when
// the line changes, and the timing comes from when it changed.
func Watch(cfg Config, events chan<- string) {
	edges := make(chan edge, 16)
	onEvent := func(e gpiocdev.LineEvent) {
		edges <- edge{at: e.Timestamp, down: e.Type == gpiocdev.LineEventFallingEdge}
	}
	// A busy line may free up, so ask again, and complain once.
	for first := true; ; first = false {
		l, err := gpiocdev.RequestLine(chip, line,
			gpiocdev.WithConsumer("radxa-top-board"),
			gpiocdev.AsInput,
			gpiocdev.WithPullUp,
			gpiocdev.WithBothEdges,
			gpiocdev.WithDebounce(debounce),
			gpiocdev.WithEventHandler(onEvent),
		)
		if err == nil {
			defer l.Close()
			break
		}
		if first {
			fmt.Fprintf(os.Stderr, "button GPIO %s/%d: %v\n", chip, line, err)
		}
		time.Sleep(time.Second)
	}

	recognise(seconds(cfg.DoubleClickTime), seconds(cfg.PressTime), edges, events)
}

func seconds(s float64) time.Duration { return time.Duration(s * float64(time.Second)) }

// recognise reports the patterns that the edges make up. It returns when edges is closed.
func recognise(doubleClick, press time.Duration, edges <-chan edge, events chan<- string) {
	r := newRecognizer(doubleClick, press)
	var last time.Duration // when the latest edge came, which the deadline is counted from

	for {
		var timeout <-chan time.Time // stays silent when no pattern is waiting to be settled
		if due, ok := r.deadline(); ok {
			timeout = time.After(due - last)
		}

		var settled []string
		select {
		case e, ok := <-edges:
			if !ok {
				return
			}
			last = e.at
			settled = r.move(e)
		case <-timeout:
			due, _ := r.deadline()
			last = due
			settled = r.expire(due)
		}
		for _, name := range settled {
			events <- name
		}
	}
}
