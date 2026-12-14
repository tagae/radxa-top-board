// Package button recognises presses of the top board's button.
package button

import (
	"fmt"
	"os"
	"strconv"
	"time"

	"radxa-top-board/pin"

	"github.com/warthog618/go-gpiocdev"
)

// Config sets the timing of the press patterns, in seconds.
type Config struct {
	DoubleClickTime float64
	PressTime       float64
}

// The kernel ignores changes of the line that are shorter than this, which are contact bounce.
const debounce = 20 * time.Millisecond

// Watch continuously monitors the hardware button and sends recognised events
// ("click", "twice", "press") to events. It never returns.
//
// The button pulls the line down when pressed. The kernel wakes Watch only when
// the line changes, and the timing comes from when it changed.
func Watch(cfg Config, events chan<- string) {
	chipName := pin.ChipName(os.Getenv("BUTTON_CHIP"))
	lineNum, err := strconv.Atoi(os.Getenv("BUTTON_LINE"))
	if err != nil {
		fmt.Fprintf(os.Stderr, "Warning: BUTTON_LINE not set or invalid, defaulting to 0\n")
	}

	edges := make(chan edge, 16)
	onEvent := func(e gpiocdev.LineEvent) {
		edges <- edge{at: e.Timestamp, down: e.Type == gpiocdev.LineEventFallingEdge}
	}
	// A busy line may free up, so ask again, and complain once.
	for first := true; ; first = false {
		line, err := gpiocdev.RequestLine(chipName, lineNum,
			gpiocdev.WithConsumer("radxa-top-board"),
			gpiocdev.AsInput,
			gpiocdev.WithPullUp,
			gpiocdev.WithBothEdges,
			gpiocdev.WithDebounce(debounce),
			gpiocdev.WithEventHandler(onEvent),
		)
		if err == nil {
			defer line.Close()
			break
		}
		if first {
			fmt.Fprintf(os.Stderr, "button GPIO %s/%d: %v\n", chipName, lineNum, err)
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
