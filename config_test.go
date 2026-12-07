package main

import (
	"os"
	"path/filepath"
	"testing"

	"radxa-penta-sata/fan"
)

func TestLoadConfigReadsFanSection(t *testing.T) {
	path := filepath.Join(t.TempDir(), "test.conf")
	data := []byte("[fan]\noff-temp = 41\nfull-temp = 56\npoll-interval = 30\n")
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}

	got := LoadConfig(path).Fan

	if want := (fan.Config{OffTemp: 41, FullTemp: 56, PollInterval: 30}); got != want {
		t.Errorf("Fan = %+v, want %+v", got, want)
	}
}
