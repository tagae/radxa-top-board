package sys

import (
	"os"
	"strings"
	"sync"
)

// Drives is the list of attached SATA drives. It is safe for concurrent use,
// and its zero value is an empty list.
type Drives struct {
	mu    sync.Mutex
	names []string
}

// Update looks for attached drives.
func (d *Drives) Update() {
	d.mu.Lock()
	defer d.mu.Unlock()

	entries, err := os.ReadDir("/sys/block")
	if err != nil {
		return
	}
	var names []string
	for _, e := range entries {
		data, err := os.ReadFile("/sys/block/" + e.Name() + "/device/type")
		if err == nil && strings.TrimSpace(string(data)) == "0" {
			names = append(names, e.Name())
		}
	}
	d.names = names
}

// List returns the drives found by the last Update.
func (d *Drives) List() []string {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.names
}
