package fan

import (
	"errors"
	"reflect"
	"slices"
	"testing"
)

type fakeDrives struct{ attached, listed []string }

func (f *fakeDrives) Update()        { f.listed = f.attached }
func (f *fakeDrives) List() []string { return f.listed }

type recorder []float64

func (r *recorder) Write(duty float64) { *r = append(*r, duty) }

func allAt(temp *float64) func([]string) map[string]float64 {
	return func(disks []string) map[string]float64 {
		temps := map[string]float64{}
		for _, disk := range disks {
			temps[disk] = *temp
		}
		return temps
	}
}

func newTestController(drives Drives, temp *float64) *Controller {
	return NewController(Config{OffTemp: 40, FullTemp: 60}, drives, allAt(temp))
}

func TestRefreshLooksForNewDrives(t *testing.T) {
	temp := 50.0
	drives := &fakeDrives{}
	c := newTestController(drives, &temp)
	var out recorder
	c.attach(&out)

	c.refresh() // no drives yet
	drives.attached = []string{"sda"}
	c.refresh() // a drive appeared
	c.refresh() // nothing changed, so nothing is written

	if want := (recorder{1, 0.5}); !slices.Equal(out, want) {
		t.Errorf("duty cycles = %v, want %v", out, want)
	}
}

func TestSettingsApplyAtOnce(t *testing.T) {
	temp := 50.0
	c := newTestController(&fakeDrives{attached: []string{"sda"}}, &temp)
	var out recorder
	c.attach(&out)

	c.Set(Setting{Manual: true, Speed: 25})
	c.Set(Setting{})
	c.Toggle() // off
	c.Toggle() // automatic

	if want := (recorder{0.75, 0.5, 1, 0.5}); !slices.Equal(out, want) {
		t.Errorf("duty cycles = %v, want %v", out, want)
	}
}

func TestAFanSwitchedOffStillCoolsHotDrives(t *testing.T) {
	temp := 50.0
	c := newTestController(&fakeDrives{attached: []string{"sda"}}, &temp)
	var out recorder
	c.attach(&out)

	c.Toggle()
	temp = 60
	c.refresh()
	temp = 59
	c.refresh()

	if want := (recorder{1, 0, 1}); !slices.Equal(out, want) {
		t.Errorf("duty cycles = %v, want %v", out, want)
	}
}

func TestStateDescribesWhatIsCommanded(t *testing.T) {
	temp := 46.0
	c := newTestController(&fakeDrives{attached: []string{"sda"}}, &temp)

	if got := c.State(); got.Running {
		t.Errorf("State() before running = %+v, want not running", got)
	}
	c.attach(&recorder{})
	setting := Setting{Manual: true, Speed: 70}
	c.Set(setting)

	want := State{
		Setting: setting,
		Running: true,
		Speed:   70,
		Drives:  []string{"sda"},
		Temps:   map[string]float64{"sda": 46},
	}
	if got := c.State(); !reflect.DeepEqual(got, want) {
		t.Errorf("State() = %+v, want %+v", got, want)
	}
}

func TestSetNeedsAFan(t *testing.T) {
	temp := 46.0
	c := newTestController(&fakeDrives{}, &temp)

	if err := c.Set(off); !errors.Is(err, ErrUnavailable) {
		t.Errorf("Set() error = %v, want %v", err, ErrUnavailable)
	}
}
