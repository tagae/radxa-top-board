// Package api is the contract of the control socket. A client sends the name
// of a command on one line, and the service answers with one line.
package api

// Command names.
const (
	EnableDisplay  = "enable"
	DisableDisplay = "disable"
)

// Replies. Any reply other than ReplyOK describes an error.
const (
	ReplyOK             = "ok"
	ReplyUnknownCommand = "error: unknown command"
)
