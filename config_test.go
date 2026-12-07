package main

import "testing"

func TestDrivesDC(t *testing.T) {
	cfg := &Config{Fan: FanConfig{OffTemp: 40, FullTemp: 60}}
	disks := []string{"sda", "sdb"}

	tests := []struct {
		name  string
		disks []string
		temps map[string]float64
		want  float64
	}{
		{"no drives", nil, nil, 1},
		{"no temperature readable", disks, map[string]float64{}, 0},
		{"all cool", disks, map[string]float64{"sda": 30, "sdb": 35}, 1},
		{"hottest drive decides", disks, map[string]float64{"sda": 30, "sdb": 50}, 0.5},
		{"too hot", disks, map[string]float64{"sda": 70, "sdb": 30}, 0},
		{"one drive unreadable", disks, map[string]float64{"sda": 50}, 0.5},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := cfg.DrivesDC(tt.disks, tt.temps); got != tt.want {
				t.Errorf("DrivesDC(%v, %v) = %v, want %v", tt.disks, tt.temps, got, tt.want)
			}
		})
	}
}
