package sys

import (
	"os"
	"strings"
)

// ListDrives returns the names of the attached SATA drives.
func ListDrives() []string {
	entries, err := os.ReadDir("/sys/block")
	if err != nil {
		return nil
	}
	var names []string
	for _, e := range entries {
		data, err := os.ReadFile("/sys/block/" + e.Name() + "/device/type")
		if err == nil && strings.TrimSpace(string(data)) == "0" {
			names = append(names, e.Name())
		}
	}
	return names
}
