package main

import (
	"os"
	"path/filepath"
	"testing"

	"radxa-top-board/fan"
)

func TestLoadConfigReadsEverySection(t *testing.T) {
	path := filepath.Join(t.TempDir(), "test.conf")
	data := []byte(`[fan]
off-temp = 41
full-temp = 56
poll-interval = 30
[button]
press-action = reboot
[slider]
time = 5
[display]
rotate = true
`)
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}

	got := LoadConfig(path)

	if want := (fan.Config{OffTemp: 41, FullTemp: 56, PollInterval: 30}); got.Fan != want {
		t.Errorf("Fan = %+v, want %+v", got.Fan, want)
	}
	if got.Button.PressAction != "reboot" || got.Button.ClickAction != "slider" {
		t.Errorf("Button = %+v, want press-action read and click-action defaulted", got.Button)
	}
	if got.Slider.Time != 5 {
		t.Errorf("Slider.Time = %v, want 5", got.Slider.Time)
	}
	if !got.Display.Rotate || !got.Display.Enabled {
		t.Errorf("Display = %+v, want rotate read and enabled defaulted", got.Display)
	}
}
