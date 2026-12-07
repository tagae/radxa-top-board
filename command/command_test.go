package command

import (
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

type commandFunc func() error

func (f commandFunc) Execute() error { return f() }

func TestInvokerRunsOneCommandAtATime(t *testing.T) {
	var invoker Invoker
	var running atomic.Int32
	var wg sync.WaitGroup

	cmd := commandFunc(func() error {
		if running.Add(1) > 1 {
			t.Error("commands overlapped")
		}
		time.Sleep(time.Millisecond)
		running.Add(-1)
		return nil
	})
	for range 20 {
		wg.Go(func() { invoker.Invoke(cmd) })
	}
	wg.Wait()
}

type spy []string

func (s *spy) Enable()  { *s = append(*s, "enable") }
func (s *spy) Disable() { *s = append(*s, "disable") }
func (s *spy) Next()    { *s = append(*s, "next") }
func (s *spy) Toggle()  { *s = append(*s, "toggle") }

func TestCommandsActOnTheirReceiver(t *testing.T) {
	var got spy
	for _, cmd := range []Command{
		EnableDisplay{&got},
		DisableDisplay{&got},
		NextPage{&got},
		ToggleFan{&got},
	} {
		if err := cmd.Execute(); err != nil {
			t.Fatalf("%T: %v", cmd, err)
		}
	}

	if want := (spy{"enable", "disable", "next", "toggle"}); !slices.Equal(got, want) {
		t.Errorf("receiver got %v, want %v", got, want)
	}
}
