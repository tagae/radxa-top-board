package button

import "time"

// The press patterns that are reported.
const (
	click = "click" // a short press, with no second one soon after
	twice = "twice" // two short presses in a row
	press = "press" // held for a long time
)

// edge is the button going down or up, when the kernel saw it.
type edge struct {
	at   time.Duration
	down bool
}

type state int

const (
	idle      state = iota // up, nothing pending
	held                   // down for the first time, may be a click or a press
	released               // up after one short press, a second one may follow
	heldAgain              // down for the second time, may be a double click or a press
	reported               // down, and already reported as a press
)

// recognizer turns the edges of the button into press patterns. It has no clock:
// the caller says when each edge happened, and when a deadline passes.
type recognizer struct {
	doubleClick time.Duration // how long a second press may take to follow the first
	press       time.Duration // how long a press has to be held
	state       state
	due         time.Duration // when the pattern in progress is settled, in states that have a deadline
}

func newRecognizer(doubleClick, press time.Duration) *recognizer {
	return &recognizer{doubleClick: doubleClick, press: press}
}

// deadline tells when expire has something to report, unless the button moves first.
func (r *recognizer) deadline() (time.Duration, bool) {
	switch r.state {
	case held, released, heldAgain:
		return r.due, true
	default:
		return 0, false
	}
}

// expire reports what is settled by the time `at`, which a deadline has passed.
func (r *recognizer) expire(at time.Duration) []string {
	if due, ok := r.deadline(); !ok || at < due {
		return nil
	}
	switch r.state {
	case released:
		r.state = idle
		return []string{click}
	default: // held, heldAgain
		r.state = reported
		return []string{press}
	}
}

// move takes the button going down or up at `at`, and reports what that settles, with what
// was already due before it.
func (r *recognizer) move(e edge) []string {
	settled := r.expire(e.at)
	switch {
	case e.down && r.state == idle:
		r.state, r.due = held, e.at+r.press
	case e.down && r.state == released:
		r.state, r.due = heldAgain, e.at+r.press
	case !e.down && r.state == held:
		r.state, r.due = released, e.at+r.doubleClick
	case !e.down && r.state == heldAgain:
		r.state = idle
		settled = append(settled, twice)
	case !e.down && r.state == reported:
		r.state = idle
	}
	// An edge that changes nothing, such as going down while down, is left out.
	return settled
}
