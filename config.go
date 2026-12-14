package main

import (
	"fmt"
	"os"

	"radxa-top-board/button"
	"radxa-top-board/display"
	"radxa-top-board/fan"

	"gopkg.in/ini.v1"
)

type Config struct {
	Fan     fan.Config           `ini:"fan"`
	Button  button.Config        `ini:"button"`
	Slider  display.SliderConfig `ini:"slider"`
	Display display.Config       `ini:"display"`
}

// LoadConfig reads the INI-style configuration file.
// If reading fails, sensible defaults are used.
func LoadConfig(path string) *Config {
	cfg := &Config{
		Fan: fan.Config{OffTemp: 35, FullTemp: 50, PollInterval: 60},
		Display: display.Config{
			Enabled:    true,
			Font:       "Lat15-Terminus12x6.psf.gz",
			FontMedium: "Lat15-Terminus16.psf.gz",
			FontLarge:  "Lat15-Terminus28x14.psf.gz",
		},
		Button: button.Config{ClickAction: "slider", DoubleClickAction: "none", PressAction: "none", DoubleClickTime: 0.7, PressTime: 1.8},
		Slider: display.SliderConfig{
			Time:              10,
			TransitionOut:     "slide-down",
			TransitionIn:      "slide-from-top",
			TransitionSteps:   8,
			TransitionFrameMs: 30,
		},
	}

	if err := ini.MapTo(cfg, path); err != nil {
		fmt.Fprintf(os.Stderr, "config: %v, using defaults\n", err)
	}
	return cfg
}
