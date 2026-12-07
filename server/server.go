// Package server runs the commands received on the control socket.
package server

import (
	"bufio"
	"fmt"
	"net"
	"os"

	"radxa-penta-sata/api"
	"radxa-penta-sata/command"
)

// Server answers each connection by running the command it names. Only the
// commands listed can be run through the socket.
type Server struct {
	Commands map[string]command.Command
	Invoker  *command.Invoker
}

// ListenAndServe serves the Unix socket at path, replacing a stale one. It
// returns an error if the socket cannot be created, and nil once it stops
// accepting connections.
func (s *Server) ListenAndServe(path string) error {
	os.Remove(path)
	ln, err := net.Listen("unix", path)
	if err != nil {
		return err
	}
	defer os.Remove(path)
	defer ln.Close()
	s.Serve(ln)
	return nil
}

// Serve handles the connections accepted by ln until accepting fails.
func (s *Server) Serve(ln net.Listener) {
	for {
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		go s.handle(conn)
	}
}

func (s *Server) handle(conn net.Conn) {
	defer conn.Close()
	scanner := bufio.NewScanner(conn)
	if !scanner.Scan() {
		return
	}
	fmt.Fprintln(conn, s.run(scanner.Text()))
}

// run executes the named command and returns the reply for the client.
func (s *Server) run(name string) string {
	cmd, ok := s.Commands[name]
	if !ok {
		return api.ReplyUnknownCommand
	}
	if err := s.Invoker.Invoke(cmd); err != nil {
		return "error: " + err.Error()
	}
	return api.ReplyOK
}
