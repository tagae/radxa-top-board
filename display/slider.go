package display

import (
	"image"
	"sync"
	"sync/atomic"
	"time"
)

// SliderConfig is the [slider] section of the configuration file.
type SliderConfig struct {
	Time              float64 `ini:"time"` // between pages, in seconds
	TransitionOut     string  `ini:"transition-out"`
	TransitionIn      string  `ini:"transition-in"`
	TransitionSteps   int     `ini:"transition-steps"`
	TransitionFrameMs int     `ini:"transition-frame-ms"`
}

// panel is what a Slider needs of a display.
type panel interface {
	RenderImage(Page) *image.Gray
	Show(*image.Gray)
	Animate(old, new *image.Gray, out, in Mover, steps int, frameDelay time.Duration)
	Clear()
}

// Slider cycles through display pages with optional animated transitions.
type Slider struct {
	d          panel
	cfg        SliderConfig
	pages      PageConfig
	mu         sync.Mutex  // guards the display and lastImage
	disabled   atomic.Bool // what was last asked for
	idx        int64
	lastImage  *image.Gray
	outgoing   Mover
	incoming   Mover
	resetTimer chan struct{} // signals Auto to reset its interval timer
	control    chan bool     // true = enable, false = disable
}

// NewSlider creates a Slider that shows pages on d.
func NewSlider(d panel, cfg SliderConfig, pages PageConfig) *Slider {
	return &Slider{
		d:          d,
		cfg:        cfg,
		pages:      pages,
		idx:        -1,
		resetTimer: make(chan struct{}, 1),
		control:    make(chan bool, 1),
	}
}

// WithTransition animates the change of pages. out and in are applied to the
// outgoing and incoming images respectively, with the steps and frame time of
// the configuration. Returns the receiver for chaining.
func (s *Slider) WithTransition(out, in Mover) *Slider {
	s.outgoing = out
	s.incoming = in
	return s
}

// Enable resumes page cycling after a call to Disable.
func (s *Slider) Enable() { s.setControl(true) }

// Disable stops page cycling and clears the display.
func (s *Slider) Disable() { s.setControl(false) }

// Enabled reports whether page cycling was last asked to be on.
func (s *Slider) Enabled() bool { return !s.disabled.Load() }

// setControl sends v to the control channel, replacing any pending value so
// the most recent call always wins.
func (s *Slider) setControl(v bool) {
	s.disabled.Store(!v)
	for {
		select {
		case s.control <- v:
			return
		default:
		}
		// Drop the pending value, unless Auto has just taken it.
		select {
		case <-s.control:
		default:
		}
	}
}

// advance renders and shows the next page. The caller must hold s.mu.
func (s *Slider) advance() {
	p := Build(s.pages)
	idx := int(atomic.AddInt64(&s.idx, 1)) % len(p)
	img := s.d.RenderImage(p[idx])
	if s.outgoing != nil && s.lastImage != nil {
		frame := time.Duration(s.cfg.TransitionFrameMs) * time.Millisecond
		s.d.Animate(s.lastImage, img, s.outgoing, s.incoming, s.cfg.TransitionSteps, frame)
	} else {
		s.d.Show(img)
	}
	s.lastImage = img
}

// Next renders the next page and resets the auto-advance timer (thread-safe).
// It does nothing while the slider is disabled, so that the display stays blank.
func (s *Slider) Next() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.Enabled() {
		return
	}
	s.advance()
	// Signal Auto to reset its timer. If a signal is already pending the
	// timer will be reset regardless, so a simple non-blocking send suffices.
	select {
	case s.resetTimer <- struct{}{}:
	default:
	}
}

// Auto shows the first page immediately, then advances at the configured interval.
// It pauses when Disable is called and resumes when Enable is called. A slider
// that was disabled before Auto started stays blank until it is enabled.
func (s *Slider) Auto() {
	s.mu.Lock()
	if s.Enabled() {
		s.advance()
	}
	s.mu.Unlock()

	d := time.Duration(s.cfg.Time * float64(time.Second))
	timer := time.NewTimer(d)

	for {
		select {
		case <-timer.C:
			s.mu.Lock()
			// If Next ran while we waited for the lock, skip this advance so
			// the page does not change twice in rapid succession.
			select {
			case <-s.resetTimer:
			default:
				s.advance()
			}
			s.mu.Unlock()

		case <-s.resetTimer:
			// Next already advanced; just reset the interval.
			stopTimer(timer)

		case v := <-s.control:
			if !v {
				// Disable: stop the timer and clear the display.
				stopTimer(timer)
				s.mu.Lock()
				s.d.Clear()
				s.lastImage = nil
				s.mu.Unlock()
				// Block until re-enabled.
				for !<-s.control {
				}
				// Re-enabled: show first page and start fresh.
				s.mu.Lock()
				s.advance()
				s.mu.Unlock()
			}
		}

		timer.Reset(d)
	}
}

// stopTimer stops t and drains its channel if it had already fired.
func stopTimer(t *time.Timer) {
	if !t.Stop() {
		select {
		case <-t.C:
		default:
		}
	}
}
