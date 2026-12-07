// Package client talks to the service over its control socket.
package client

import (
	"bufio"
	"fmt"
	"net"
	"strings"
	"time"

	"radxa-penta-sata/api"
)

// Send asks the service listening on socketPath to run the named command.
func Send(socketPath, name string) error {
	conn, err := net.DialTimeout("unix", socketPath, 2*time.Second)
	if err != nil {
		return fmt.Errorf("connect to service: %w", err)
	}
	defer conn.Close()
	if _, err := fmt.Fprintln(conn, name); err != nil {
		return err
	}
	resp, err := bufio.NewReader(conn).ReadString('\n')
	if err != nil {
		return err
	}
	if reply := strings.TrimSpace(resp); reply != api.ReplyOK {
		return fmt.Errorf("%s", reply)
	}
	return nil
}
