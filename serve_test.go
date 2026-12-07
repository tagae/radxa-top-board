package main

import (
	"testing"

	"radxa-penta-sata/api"
)

func TestSocketWithoutDisplaySaysSo(t *testing.T) {
	commands := socketCommands(nil)

	for _, name := range []string{api.EnableDisplay, api.DisableDisplay} {
		cmd, ok := commands[name]
		if !ok {
			t.Fatalf("no %q command", name)
		}
		if err := cmd.Execute(); err == nil || err.Error() != "no display" {
			t.Errorf("%q: error = %v, want no display", name, err)
		}
	}
}
