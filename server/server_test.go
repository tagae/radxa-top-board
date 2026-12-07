package server

import (
	"net"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"radxa-penta-sata/api"
	"radxa-penta-sata/client"
	"radxa-penta-sata/command"
	"radxa-penta-sata/fan"
)

type fakeFan struct{ state fan.State }

func (f *fakeFan) State() fan.State { return f.state }

type fakeScreen struct{ enabled bool }

func (s *fakeScreen) Enable()       { s.enabled = true }
func (s *fakeScreen) Disable()      { s.enabled = false }
func (s *fakeScreen) Enabled() bool { return s.enabled }

// connect serves s on a Unix socket and returns a client for it.
func connect(t *testing.T, s *Server) *client.Client {
	t.Helper()
	path := filepath.Join(t.TempDir(), "control.sock")
	ln, err := net.Listen("unix", path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ln.Close() })
	go http.Serve(ln, s.Handler())
	return client.New(path)
}

func TestStatusReportsFanAndDrives(t *testing.T) {
	c := connect(t, &Server{
		Invoker: &command.Invoker{},
		Fan: &fakeFan{fan.State{
			Running: true,
			Speed:   40,
			Drives:  []string{"sda", "sdb"},
			Temps:   map[string]float64{"sda": 46},
		}},
	})

	got, err := c.Status()
	if err != nil {
		t.Fatal(err)
	}

	speed, temp := 40, 46.0
	want := api.Status{
		Fan:    api.Fan{Mode: api.FanAuto, Speed: &speed, Temperature: &temp},
		Drives: []api.Drive{{Name: "sda", Temperature: &temp}, {Name: "sdb"}},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Status() = %+v, want %+v", got, want)
	}
}

func TestDisplayCanBeSwitched(t *testing.T) {
	screen := &fakeScreen{enabled: true}
	c := connect(t, &Server{Invoker: &command.Invoker{}, Fan: &fakeFan{}, Screen: screen})

	for _, enabled := range []bool{false, true} {
		if err := c.SetDisplay(enabled); err != nil {
			t.Fatal(err)
		}
		status, err := c.Status()
		if err != nil {
			t.Fatal(err)
		}
		if want := (api.Display{Available: true, Enabled: enabled}); status.Display != want {
			t.Errorf("Display = %+v, want %+v", status.Display, want)
		}
	}
}

func TestDisplayRequestsWithoutADisplaySaySo(t *testing.T) {
	c := connect(t, &Server{Invoker: &command.Invoker{}, Fan: &fakeFan{}})

	if err := c.SetDisplay(true); err == nil || err.Error() != "no display" {
		t.Errorf("SetDisplay() error = %v, want no display", err)
	}
}

func TestRequestsOutsideTheContractAreRefused(t *testing.T) {
	handler := (&Server{Invoker: &command.Invoker{}, Fan: &fakeFan{}}).Handler()

	tests := []struct {
		method, path, body string
		want               int
	}{
		{http.MethodPut, api.DisplayPath, `{}`, http.StatusBadRequest},
		{http.MethodPut, api.DisplayPath, `{"enable": true}`, http.StatusBadRequest},
		{http.MethodPost, api.DisplayPath, `{"enabled": true}`, http.StatusMethodNotAllowed},
		{http.MethodPut, "/reboot", ``, http.StatusNotFound},
	}
	for _, tt := range tests {
		resp := httptest.NewRecorder()
		handler.ServeHTTP(resp, httptest.NewRequest(tt.method, tt.path, strings.NewReader(tt.body)))
		if resp.Code != tt.want {
			t.Errorf("%s %s %s: status %d, want %d", tt.method, tt.path, tt.body, resp.Code, tt.want)
		}
	}
}

func TestClientReportsAnUnreachableService(t *testing.T) {
	_, err := client.New(filepath.Join(t.TempDir(), "none.sock")).Status()

	if err == nil || !strings.HasPrefix(err.Error(), "connect to service: ") {
		t.Errorf("Status() error = %v, want a connection error", err)
	}
}

func TestListenAndServeReportsAnUnusableSocket(t *testing.T) {
	path := filepath.Join(t.TempDir(), "missing", "control.sock")
	if err := (&Server{}).ListenAndServe(path); err == nil {
		t.Error("ListenAndServe() = nil, want an error")
	}
}
