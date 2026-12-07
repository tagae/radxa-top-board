package fan

import (
	"reflect"
	"slices"
	"testing"
)

type fakeDrives struct{ attached, listed []string }

func (f *fakeDrives) Update()        { f.listed = f.attached }
func (f *fakeDrives) List() []string { return f.listed }

type recorder []float64

func (r *recorder) Write(duty float64) { *r = append(*r, duty) }

func allAt(temp float64) func([]string) map[string]float64 {
	return func(disks []string) map[string]float64 {
		temps := map[string]float64{}
		for _, disk := range disks {
			temps[disk] = temp
		}
		return temps
	}
}

func TestPollFollowsDrivesAndSwitch(t *testing.T) {
	drives := &fakeDrives{}
	c := NewController(Config{OffTemp: 40, FullTemp: 60}, drives, allAt(50))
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

func TestStateDescribesTheLastPoll(t *testing.T) {
	drives := &fakeDrives{attached: []string{"sda"}}
	c := NewController(Config{OffTemp: 40, FullTemp: 60}, drives, allAt(46))

	if got := c.State(); got.Running {
		t.Errorf("State() before polling = %+v, want not running", got)
	}
	c.poll(&recorder{})

	want := State{
		Running: true,
		Speed:   30,
		Drives:  []string{"sda"},
		Temps:   map[string]float64{"sda": 46},
	}
	if got := c.State(); !reflect.DeepEqual(got, want) {
		t.Errorf("State() = %+v, want %+v", got, want)
	}
}
