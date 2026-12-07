package server

import (
	"errors"
	"net"
	"path/filepath"
	"testing"

	"radxa-penta-sata/api"
	"radxa-penta-sata/client"
	"radxa-penta-sata/command"
)

type commandFunc func() error

func (f commandFunc) Execute() error { return f() }

func TestClientRunsCommandsThroughTheSocket(t *testing.T) {
	path := filepath.Join(t.TempDir(), "control.sock")
	ln, err := net.Listen("unix", path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ln.Close() })

	runs := 0
	s := &Server{
		Invoker: &command.Invoker{},
		Commands: map[string]command.Command{
			"works": commandFunc(func() error { runs++; return nil }),
			"fails": commandFunc(func() error { return errors.New("boom") }),
		},
	}
	go s.Serve(ln)

	tests := []struct{ name, wantErr string }{
		{"works", ""},
		{"fails", "error: boom"},
		{"reboot", api.ReplyUnknownCommand},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ""
			if err := client.Send(path, tt.name); err != nil {
				got = err.Error()
			}
			if got != tt.wantErr {
				t.Errorf("Send(%q) error = %q, want %q", tt.name, got, tt.wantErr)
			}
		})
	}
	if runs != 1 {
		t.Errorf("command ran %d times, want 1", runs)
	}
}

func TestListenAndServeReportsAnUnusableSocket(t *testing.T) {
	path := filepath.Join(t.TempDir(), "missing", "control.sock")
	if err := (&Server{}).ListenAndServe(path); err == nil {
		t.Error("ListenAndServe() = nil, want an error")
	}
}
