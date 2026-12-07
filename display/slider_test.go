package display

import "testing"

func TestLatestControlCallWins(t *testing.T) {
	s := NewSlider(nil, PageConfig{})

	s.Disable()
	if s.Enabled() {
		t.Error("Enabled() after Disable = true")
	}
	s.Enable()

	if !s.Enabled() {
		t.Error("Enabled() after Enable = false")
	}
	if !<-s.control {
		t.Error("pending control = disable, want enable")
	}
}
