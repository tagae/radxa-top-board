package main

import (
	"testing"

	"radxa-penta-sata/api"
)

func TestFanRequest(t *testing.T) {
	if req, err := fanRequest("auto"); err != nil || req.Mode != api.FanAuto || req.Speed != nil {
		t.Errorf(`fanRequest("auto") = %+v, %v`, req, err)
	}
	if req, err := fanRequest("30"); err != nil || req.Mode != api.FanManual || *req.Speed != 30 {
		t.Errorf(`fanRequest("30") = %+v, %v`, req, err)
	}
	for _, arg := range []string{"101", "-1", "fast", ""} {
		if _, err := fanRequest(arg); err == nil {
			t.Errorf("fanRequest(%q) succeeded, want an error", arg)
		}
	}
}

func TestFanLine(t *testing.T) {
	low, full := 30, 100
	tests := []struct {
		fan  api.Fan
		want string
	}{
		{api.Fan{Mode: api.FanAuto}, "Fan: N/A"},
		{api.Fan{Mode: api.FanAuto, Speed: &low}, "Fan: 30%"},
		{api.Fan{Mode: api.FanManual, Setting: &low, Speed: &low}, "Fan: 30% (manual)"},
		{
			api.Fan{Mode: api.FanManual, Setting: &low, Speed: &full},
			"Fan: 100% (set to 30%, overridden to protect the drives)",
		},
	}
	for _, tt := range tests {
		if got := fanLine(tt.fan); got != tt.want {
			t.Errorf("fanLine(%+v) = %q, want %q", tt.fan, got, tt.want)
		}
	}
}
