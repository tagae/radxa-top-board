package display

import (
	"image"
	"sync"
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

// Slider cycles through display pages with optional animated transitions. It
// is safe for concurrent use.
type Slider struct {
	d        panel
	cfg      SliderConfig
	pages    PageConfig
	outgoing Mover
	incoming Mover

	mu       sync.Mutex // guards the display and the fields below
	disabled bool
	idx      int
	last     *image.Gray // on the display, when the next page slides in
	timer    *time.Timer // advances the pages, once Auto has started them
	due      time.Time   // when the timer is meant to advance
}

// NewSlider creates a Slider that shows pages on d.
func NewSlider(d panel, cfg SliderConfig, pages PageConfig) *Slider {
	return &Slider{d: d, cfg: cfg, pages: pages, idx: -1}
}

// WithTransition animates the change of pages. out and in are applied to the
// outgoing and incoming images respectively, with the steps and frame time of
// the configuration. Returns the receiver for chaining.
func (s *Slider) WithTransition(out, in Mover) *Slider {
	s.outgoing = out
	s.incoming = in
	return s
}

// Auto shows the first page, unless the slider is disabled, and then advances
// at the configured interval.
func (s *Slider) Auto() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.timer = time.AfterFunc(s.interval(), s.tick)
	if s.disabled {
		s.timer.Stop()
		return
	}
	s.advance()
}

// Next shows the next page, and starts the interval anew. It does nothing while
// the slider is disabled, so that the display stays blank.
func (s *Slider) Next() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.disabled {
		s.advance()
	}
}

// Enable shows a page again after Disable, and resumes advancing.
func (s *Slider) Enable() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.disabled {
		return
	}
	s.disabled = false
	if s.timer != nil {
		s.advance()
	}
}

// Disable stops advancing and clears the display.
func (s *Slider) Disable() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.disabled = true
	if s.timer != nil {
		s.timer.Stop()
	}
	s.d.Clear()
	s.last = nil
}

// Enabled reports whether the slider shows pages.
func (s *Slider) Enabled() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return !s.disabled
}

// tick advances when the interval is up.
func (s *Slider) tick() {
	s.mu.Lock()
	defer s.mu.Unlock()
	// Next or Enable may have advanced while tick waited for the lock.
	if !s.disabled && !time.Now().Before(s.due) {
		s.advance()
	}
}

// advance shows the next page, and restarts the interval if Auto has started.
// The caller must hold s.mu.
func (s *Slider) advance() {
	s.idx = (s.idx + 1) % len(pages)
	img := s.d.RenderImage(pages[s.idx](s.pages))
	if s.outgoing != nil && s.last != nil {
		frame := time.Duration(s.cfg.TransitionFrameMs) * time.Millisecond
		s.d.Animate(s.last, img, s.outgoing, s.incoming, s.cfg.TransitionSteps, frame)
	} else {
		s.d.Show(img)
	}
	s.last = img
	if s.timer != nil {
		s.due = time.Now().Add(s.interval())
		s.timer.Reset(s.interval())
	}
}

func (s *Slider) interval() time.Duration {
	return time.Duration(s.cfg.Time * float64(time.Second))
}
