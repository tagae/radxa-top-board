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
	invoker := &command.Invoker{}
	if oled == nil {
		// Headless: no button or pages, only the socket and fan control
		// (blocks).
		go serveControl(socketPath, invoker, socketCommands(nil))
		controller.Run()
		return nil
	}

	slider := newSlider(oled, cfg, drives)

	// The button and the control socket each offer their own commands, so
	// that nothing becomes reachable through the socket by accident.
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

	// Control socket for commands.
	go serveControl(socketPath, invoker, socketCommands(slider))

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

// socketCommands returns what clients can ask for through the socket. screen
// is nil when there is no display.
func socketCommands(screen command.Screen) map[string]command.Command {
	if screen == nil {
		noDisplay := command.Unavailable{Reason: "no display"}
		return map[string]command.Command{
			api.EnableDisplay:  noDisplay,
			api.DisableDisplay: noDisplay,
		}
	}
	return map[string]command.Command{
		api.EnableDisplay:  command.EnableDisplay{Screen: screen},
		api.DisableDisplay: command.DisableDisplay{Screen: screen},
	}
}

// serveControl serves commands on the socket at path, and reports when the
// socket cannot be created.
func serveControl(path string, invoker *command.Invoker, commands map[string]command.Command) {
	s := &server.Server{Invoker: invoker, Commands: commands}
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
