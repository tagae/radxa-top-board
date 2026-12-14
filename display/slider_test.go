package display

import (
	"image"
	"sync"
	"testing"
	"time"

	"radxa-top-board/fan"
)

func TestLatestControlCallWins(t *testing.T) {
	s := NewSlider(newFakePanel(), SliderConfig{}, PageConfig{})

	s.Disable()
	if s.Enabled() {
		t.Error("Enabled() after Disable = true")
	}
	s.Enable()

	if !s.Enabled() {
		t.Error("Enabled() after Enable = false")
	}
}

// fakePanel records what the slider does to a display.
type fakePanel struct {
	shown   chan struct{}
	cleared chan struct{}
	mu      sync.Mutex
	shows   int
}

func newFakePanel() *fakePanel {
	return &fakePanel{shown: make(chan struct{}, 100), cleared: make(chan struct{}, 100)}
}

func (p *fakePanel) RenderImage(Page) *image.Gray { return image.NewGray(image.Rect(0, 0, 128, 32)) }

func (p *fakePanel) Show(*image.Gray) {
	p.mu.Lock()
	p.shows++
	p.mu.Unlock()
	p.shown <- struct{}{}
}

func (p *fakePanel) Animate(_, _ *image.Gray, _, _ Mover, _ int, _ time.Duration) {}

func (p *fakePanel) Clear() { p.cleared <- struct{}{} }

func (p *fakePanel) showCount() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.shows
}

// await fails the test unless something arrives on ch soon.
func await(t *testing.T, ch <-chan struct{}, what string) {
	t.Helper()
	select {
	case <-ch:
	case <-time.After(5 * time.Second):
		t.Fatalf("timed out waiting for %s", what)
	}
}

// A long interval keeps the slider from advancing by itself during a test.
func testSlider(p *fakePanel) *Slider {
	return NewSlider(p, SliderConfig{Time: 3600}, PageConfig{FanState: func() fan.State { return fan.State{} }})
}

func TestNextShowsAPageUnlessDisabled(t *testing.T) {
	p := newFakePanel()
	s := testSlider(p)

	s.Next()
	if got := p.showCount(); got != 1 {
		t.Fatalf("pages shown by Next = %d, want 1", got)
	}

	s.Disable()
	s.Next()
	if got := p.showCount(); got != 1 {
		t.Errorf("pages shown after Disable and Next = %d, want 1", got)
	}
}

func TestAnAlreadyDisabledSliderStaysBlankUntilEnabled(t *testing.T) {
	p := newFakePanel()
	s := testSlider(p)
	s.Disable()

	go s.Auto()
	await(t, p.cleared, "the display to be cleared")
	if got := p.showCount(); got != 0 {
		t.Fatalf("pages shown by a disabled slider = %d, want 0", got)
	}

	s.Enable()
	await(t, p.shown, "a page after Enable")
}

func TestAnEnabledSliderShowsAPageAtOnceAndCanBeSwitchedOffAndOn(t *testing.T) {
	p := newFakePanel()
	s := testSlider(p)

	go s.Auto()
	await(t, p.shown, "the first page")

	s.Disable()
	await(t, p.cleared, "the display to be cleared")
	s.Enable()
	await(t, p.shown, "a page after Enable")
}

func TestPagesAdvanceAtTheIntervalUntilDisabled(t *testing.T) {
	p := newFakePanel()
	s := NewSlider(p, SliderConfig{Time: 0.01}, PageConfig{FanState: func() fan.State { return fan.State{} }})

	go s.Auto()
	await(t, p.shown, "the first page")
	await(t, p.shown, "the second page")

	s.Disable()
	shows := p.showCount()
	time.Sleep(50 * time.Millisecond)
	if got := p.showCount(); got != shows {
		t.Errorf("pages shown after Disable = %d, want none", got-shows)
	}
}
