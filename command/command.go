// Package command holds what the service can be asked to do. Sources such as
// the button and the control socket pick a Command; an Invoker runs it.
package command

import "sync"

// Command is an action the service can carry out.
type Command interface {
	Execute() error
}

// Invoker runs commands one at a time, so that concurrent sources cannot
// interleave them. The zero value is ready to use.
type Invoker struct {
	mu sync.Mutex
}

// Invoke executes cmd once no other command is running.
func (i *Invoker) Invoke(cmd Command) error {
	i.mu.Lock()
	defer i.mu.Unlock()
	return cmd.Execute()
}
