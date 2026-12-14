package button

import (
	"reflect"
	"testing"
	"time"
)

const (
	doubleClick = 700 * time.Millisecond
	long        = 1800 * time.Millisecond
)

// step is something that happens to the button, at a time in milliseconds.
type step struct {
	at   int
	what string // "down", "up", or "wait": nothing moves, but time passes
}

type happened struct {
	at   int
	name string
}

// play runs the steps. Before each one, it lets the deadlines that fall before it pass, as the
// timer of Watch would.
func play(steps []step, wait int) []happened {
	r := newRecognizer(doubleClick, long)
	var got []happened
	note := func(at int, names []string) {
		for _, name := range names {
			got = append(got, happened{at, name})
		}
	}
	ms := func(n int) time.Duration { return time.Duration(n) * time.Millisecond }
	settle := func(until int) {
		for {
			due, ok := r.deadline()
			if !ok || due > ms(until) {
				return
			}
			note(int(due/time.Millisecond), r.expire(due))
		}
	}
	for _, s := range steps {
		settle(s.at - 1)
		switch s.what {
		case "down":
			note(s.at, r.move(edge{at: ms(s.at), down: true}))
		case "up":
			note(s.at, r.move(edge{at: ms(s.at)}))
		}
	}
	settle(wait)
	return got
}

func TestPatterns(t *testing.T) {
	tests := []struct {
		name  string
		steps []step
		want  []happened
	}{
		{"a short press is a click, once nobody follows it", []step{{0, "down"}, {100, "up"}}, []happened{{800, click}}},
		{"a press that is nearly long is still a click", []step{{0, "down"}, {1700, "up"}}, []happened{{2400, click}}},
		{"two quick presses are a double click, at once", []step{{0, "down"}, {100, "up"}, {400, "down"}, {500, "up"}},
			[]happened{{500, twice}}},
		{"the second press may come just before the wait ends", []step{{0, "down"}, {100, "up"}, {799, "down"}, {900, "up"}},
			[]happened{{900, twice}}},
		{"a second press after the wait is another click", []step{{0, "down"}, {100, "up"}, {1000, "down"}, {1100, "up"}},
			[]happened{{800, click}, {1800, click}}},
		{"holding is a press, as soon as it is long enough", []step{{0, "down"}, {5000, "up"}}, []happened{{1800, press}}},
		{"nothing follows a press that was held and let go", []step{{0, "down"}, {2000, "up"}}, []happened{{1800, press}}},
		{"holding the second press is a press, not a double click", []step{{0, "down"}, {100, "up"}, {300, "down"}, {4000, "up"}},
			[]happened{{2100, press}}},
		{"a click works again after a press", []step{{0, "down"}, {2000, "up"}, {3000, "down"}, {3100, "up"}},
			[]happened{{1800, press}, {3800, click}}},
		{"a click, then a press", []step{{0, "down"}, {100, "up"}, {2000, "down"}, {4000, "up"}},
			[]happened{{800, click}, {3800, press}}},
		{"an edge that changes nothing is left out", []step{{0, "up"}, {10, "down"}, {20, "down"}, {120, "up"}, {130, "up"}},
			[]happened{{820, click}}},
		{"nothing happens without edges", nil, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := play(tt.steps, 10_000)

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("reported %v, want %v", got, tt.want)
			}
		})
	}
}

func TestAnEdgeSettlesWhatWasDueBeforeIt(t *testing.T) {
	ms := func(n int) time.Duration { return time.Duration(n) * time.Millisecond }
	r := newRecognizer(doubleClick, long)
	r.move(edge{at: ms(0), down: true})
	r.move(edge{at: ms(100)})

	// The click was due at 800 ms, but nobody called expire before this press.
	got := r.move(edge{at: ms(900), down: true})

	if want := []string{click}; !reflect.DeepEqual(got, want) {
		t.Errorf("late press reported %v, want %v", got, want)
	}
	r.move(edge{at: ms(1000)})
	if got, want := r.expire(ms(1700)), []string{click}; !reflect.DeepEqual(got, want) {
		t.Errorf("the late press then reported %v, want %v", got, want)
	}
}

func TestNothingIsDueWhenIdle(t *testing.T) {
	r := newRecognizer(doubleClick, long)

	if _, ok := r.deadline(); ok {
		t.Error("deadline while idle")
	}
	if got := r.expire(time.Hour); got != nil {
		t.Errorf("expire while idle = %v, want nothing", got)
	}
}

// recognise has real timers, so its test is the one that waits.
func TestRecogniseReportsWhenTheTimeIsUp(t *testing.T) {
	const shortWait, shortPress = 60 * time.Millisecond, 200 * time.Millisecond
	edges := make(chan edge)
	events := make(chan string, 4)
	go recognise(shortWait, shortPress, edges, events)
	defer close(edges)
	next := func() string {
		t.Helper()
		select {
		case name := <-events:
			return name
		case <-time.After(5 * time.Second):
			t.Fatal("timed out waiting for an event")
			return ""
		}
	}

	start := time.Now()
	edges <- edge{at: 0, down: true}
	edges <- edge{at: 10 * time.Millisecond}
	if got := next(); got != click {
		t.Errorf("event = %q, want %q", got, click)
	}
	if elapsed := time.Since(start); elapsed < shortWait {
		t.Errorf("click came after %v, before the double click wait of %v", elapsed, shortWait)
	}

	start = time.Now()
	edges <- edge{at: time.Second, down: true}
	if got := next(); got != press {
		t.Errorf("event = %q, want %q", got, press)
	}
	if elapsed := time.Since(start); elapsed < shortPress {
		t.Errorf("press came after %v, before the press time of %v", elapsed, shortPress)
	}

	edges <- edge{at: 2 * time.Second}
	edges <- edge{at: 3 * time.Second, down: true}
	edges <- edge{at: 3*time.Second + 50*time.Millisecond}
	edges <- edge{at: 3*time.Second + 100*time.Millisecond, down: true}
	edges <- edge{at: 3*time.Second + 150*time.Millisecond}
	if got := next(); got != twice {
		t.Errorf("event = %q, want %q", got, twice)
	}
}
