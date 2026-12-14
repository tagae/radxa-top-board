package fan

import (
	"errors"
	"reflect"
	"slices"
	"testing"
)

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

// newTestController cools the drives that *attached names when it looks.
func newTestController(attached *[]string, temp *float64) *Controller {
	drives := func() []string { return *attached }
	return NewController(Config{OffTemp: 40, FullTemp: 60}, drives, allAt(temp))
}

func attached(names ...string) *[]string { return &names }

func TestRefreshLooksForNewDrives(t *testing.T) {
	temp := 50.0
	drives := attached()
	c := newTestController(drives, &temp)
	var out recorder
	c.attach(&out)

	c.refresh() // no drives yet
	*drives = []string{"sda"}
	c.refresh() // a drive appeared
	c.refresh() // nothing changed, so nothing is written

	if want := (recorder{1, 0.5}); !slices.Equal(out, want) {
		t.Errorf("duty cycles = %v, want %v", out, want)
	}
}

func TestSettingsApplyAtOnce(t *testing.T) {
	temp := 50.0
	c := newTestController(attached("sda"), &temp)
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
	c := newTestController(attached("sda"), &temp)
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
	c := newTestController(attached("sda"), &temp)

	c.refresh()
	if got := c.State(); got.Running || got.Temps["sda"] != 46 {
		t.Errorf("State() without a fan = %+v, want the drives, and not running", got)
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
	c := newTestController(attached(), &temp)

	if err := c.Set(off); !errors.Is(err, ErrUnavailable) {
		t.Errorf("Set() error = %v, want %v", err, ErrUnavailable)
	}
}
