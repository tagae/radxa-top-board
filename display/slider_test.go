package display

import "testing"

func TestLatestControlCallWins(t *testing.T) {
	s := NewSlider(nil, PageConfig{})

	s.Disable()
	s.Enable()

	if !<-s.control {
		t.Error("pending control = disable, want enable")
	}
}
