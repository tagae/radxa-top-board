package main

import (
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"radxa-top-board/button"
	"radxa-top-board/command"
	"radxa-top-board/display"
	"radxa-top-board/display/transitions"
	"radxa-top-board/fan"
	"radxa-top-board/server"
	"radxa-top-board/sys"
)

func serve(cfg *Config, drives *sys.Drives, fontDir, socketPath string) error {
	controller := fan.NewController(cfg.Fan, drives, sys.DriveTemps)

	// Try to initialize the display (top board), whether the config has it
	// start on or off, so that it can be turned on later. When init fails
	// (no I2C bus, no display attached) the service runs in headless mode
	// with fan control only.
	oled, err := display.New(display.Config{
		Rotate:     cfg.Display.Rotate,
		Font:       cfg.Display.Font,
		FontMedium: cfg.Display.FontMedium,
		FontLarge:  cfg.Display.FontLarge,
	}, fontDir)
	if err != nil {
		fmt.Fprintf(os.Stderr, "display init failed (headless mode): %v\n", err)
	}
	invoker := &command.Invoker{}
	control := &server.Server{Invoker: invoker, Fan: controller}
	if oled == nil {
		// Headless: no button or pages, only the socket and fan control
		// (blocks).
		go serveControl(control, socketPath)
		controller.Run()
		return nil
	}

	slider := newSlider(oled, cfg, drives)
	// The config only says how the display starts. Clients of the socket
	// turn it on and off from then on.
	if !cfg.Display.Enabled {
		slider.Disable()
	}
	control.Screen = slider

	// What the button can do is listed here, and what clients of the socket
	// can ask for is routed by the server: neither implies the other.
	buttonActions := map[string]command.Command{ // by name in the config file
		"slider":   command.NextPage{Pager: slider},
		"switch":   command.ToggleFan{Fan: controller},
		"reboot":   command.Reboot{},
		"poweroff": command.PowerOff{},
	}

	// Watch the hardware button and run the configured actions.
	events := make(chan string, 10)
	go runButtonActions(events, cfg, buttonActions, invoker)
	go button.Watch(button.Config{
		DoubleClickTime: cfg.Button.DoubleClickTime,
		PressTime:       cfg.Button.PressTime,
	}, events)

	// Control socket for clients.
	go serveControl(control, socketPath)

	// Auto-rotate pages.
	go slider.Auto()

	// Fan thermal control.
	go controller.Run()

	// Wait for termination signal.
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
	<-sig

	if slider.Enabled() {
		oled.Goodbye()
	}
	oled.Close()
	return nil
}

func newSlider(oled *display.Display, cfg *Config, drives *sys.Drives) *display.Slider {
	slider := display.NewSlider(oled, display.PageConfig{
		FTemp:      cfg.Display.FTemp,
		SliderTime: cfg.Slider.Time,
		GetDisks:   drives.List,
	})
	if out, ok := transitions.Movers[cfg.Slider.TransitionOut]; ok {
		if in, ok := transitions.Movers[cfg.Slider.TransitionIn]; ok {
			slider.WithTransition(out, in,
				cfg.Slider.TransitionSteps,
				time.Duration(cfg.Slider.TransitionFrameMs)*time.Millisecond)
		}
	}
	return slider
}

// serveControl serves the control API on the socket at path, and reports why
// it stops.
func serveControl(s *server.Server, path string) {
	if err := s.ListenAndServe(path); err != nil {
		fmt.Fprintf(os.Stderr, "control socket: %v\n", err)
	}
}

// runButtonActions runs the command configured for each button event. Events
// configured as "none", or as an unknown action, do nothing.
func runButtonActions(events <-chan string, cfg *Config, actions map[string]command.Command, invoker *command.Invoker) {
	for event := range events {
		action, ok := actions[cfg.GetFunc(event)]
		if !ok {
			continue
		}
		if err := invoker.Invoke(action); err != nil {
			fmt.Fprintf(os.Stderr, "button %s: %v\n", event, err)
		}
	}
}
