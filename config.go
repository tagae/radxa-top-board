package main

import (
	"fmt"
	"os"

	"radxa-penta-sata/fan"

	"gopkg.in/ini.v1"
)

type Config struct {
	Fan     fan.Config    `ini:"fan"`
	Button  ButtonConfig  `ini:"button"`
	Slider  SliderConfig  `ini:"slider"`
	Display DisplayConfig `ini:"display"`
}

type ButtonConfig struct {
	ClickAction       string  `ini:"click-action"`
	DoubleClickAction string  `ini:"double-click-action"`
	PressAction       string  `ini:"press-action"`
	DoubleClickTime   float64 `ini:"double-click-time"`
	PressTime         float64 `ini:"press-time"`
}

type SliderConfig struct {
	Time              float64 `ini:"time"`
	TransitionOut     string  `ini:"transition-out"`
	TransitionIn      string  `ini:"transition-in"`
	TransitionSteps   int     `ini:"transition-steps"`
	TransitionFrameMs int     `ini:"transition-frame-ms"`
}

type DisplayConfig struct {
	Enabled    bool   `ini:"enabled"`
	Rotate     bool   `ini:"rotate"`
	FTemp      bool   `ini:"f-temp"`
	Font       string `ini:"font"`
	FontMedium string `ini:"font-medium"`
	FontLarge  string `ini:"font-large"`
}

// LoadConfig reads the INI-style configuration file.
// If reading fails, sensible defaults are used.
func LoadConfig(path string) *Config {
	cfg := &Config{
		Fan: fan.Config{OffTemp: 35, FullTemp: 50, PollInterval: 60},
		Display: DisplayConfig{
			Enabled:    true,
			Font:       "Lat15-Terminus12x6.psf.gz",
			FontMedium: "Lat15-Terminus16.psf.gz",
			FontLarge:  "Lat15-Terminus28x14.psf.gz",
		},
		Button: ButtonConfig{ClickAction: "slider", DoubleClickAction: "none", PressAction: "none", DoubleClickTime: 0.7, PressTime: 1.8},
		Slider: SliderConfig{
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

// GetFunc maps a button event name to the configured action.
func (c *Config) GetFunc(key string) string {
	switch key {
	case "click":
		return c.Button.ClickAction
	case "twice":
		return c.Button.DoubleClickAction
	case "press":
		return c.Button.PressAction
	default:
		return "none"
	}
}
