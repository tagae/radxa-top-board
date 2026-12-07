package main

import (
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"radxa-penta-sata/api"
	"radxa-penta-sata/button"
	"radxa-penta-sata/command"
	"radxa-penta-sata/display"
	"radxa-penta-sata/display/transitions"
	"radxa-penta-sata/fan"
	"radxa-penta-sata/server"
	"radxa-penta-sata/sys"
)

func serve(cfg *Config, drives *sys.Drives, fontDir, socketPath string) error {
	controller := fan.NewController(cfg.Fan, drives, sys.DriveTemps)

	// Try to initialize the display (top board). Skipped when disabled
	// in config, or when init fails (no I2C bus, no display attached);
	// in both cases the service runs in headless mode with fan control only.
	var oled *display.Display
	if cfg.Display.Enabled {
		var err error
		oled, err = display.New(display.Config{
			Rotate:     cfg.Display.Rotate,
			Font:       cfg.Display.Font,
			FontMedium: cfg.Display.FontMedium,
			FontLarge:  cfg.Display.FontLarge,
		}, fontDir)
		if err != nil {
			fmt.Fprintf(os.Stderr, "display init failed (headless mode): %v\n", err)
		}
	}
	if oled == nil {
		// Headless: only run fan control (blocks).
		controller.Run()
		return nil
	}

	slider := newSlider(oled, cfg, drives)
	invoker := &command.Invoker{}

	// The button and the control socket each offer their own commands, so
	// that nothing becomes reachable through the socket by accident.
	buttonActions := map[string]command.Command{ // by name in the config file
		"slider":   command.NextPage{Pager: slider},
		"switch":   command.ToggleFan{Fan: controller},
		"reboot":   command.Reboot{},
		"poweroff": command.PowerOff{},
	}
	control := &server.Server{
		Invoker: invoker,
		Commands: map[string]command.Command{
			api.EnableDisplay:  command.EnableDisplay{Screen: slider},
			api.DisableDisplay: command.DisableDisplay{Screen: slider},
		},
	}

	// Watch the hardware button and run the configured actions.
	events := make(chan string, 10)
	go runButtonActions(events, cfg, buttonActions, invoker)
	go button.Watch(button.Config{
		DoubleClickTime: cfg.Button.DoubleClickTime,
		PressTime:       cfg.Button.PressTime,
	}, events)

	// Control socket for commands.
	go func() {
		if err := control.ListenAndServe(socketPath); err != nil {
			fmt.Fprintf(os.Stderr, "control socket: %v\n", err)
		}
	}()

	// Auto-rotate pages.
	go slider.Auto()

	// Fan thermal control.
	go controller.Run()

	// Wait for termination signal.
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
	<-sig

	oled.Goodbye()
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
