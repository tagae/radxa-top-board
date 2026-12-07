package fan

import (
	"slices"
	"testing"
)

type fakeDrives struct{ attached, listed []string }

func (f *fakeDrives) Update()        { f.listed = f.attached }
func (f *fakeDrives) List() []string { return f.listed }

type recorder []float64

func (r *recorder) Write(duty float64) { *r = append(*r, duty) }

func TestPollFollowsDrivesAndSwitch(t *testing.T) {
	drives := &fakeDrives{}
	allAt50 := func(disks []string) map[string]float64 {
		temps := map[string]float64{}
		for _, disk := range disks {
			temps[disk] = 50
		}
		return temps
	}
	c := NewController(Config{OffTemp: 40, FullTemp: 60}, drives, allAt50)
	var out recorder

	c.poll(&out) // no drives yet
	drives.attached = []string{"sda"}
	c.poll(&out) // a drive appeared
	c.poll(&out) // nothing changed, so nothing is written
	c.Toggle()
	c.poll(&out) // switched off
	c.Toggle()
	c.poll(&out) // switched back on

	if want := (recorder{1, 0.5, 1, 0.5}); !slices.Equal(out, want) {
		t.Errorf("duty cycles = %v, want %v", out, want)
	}
}
