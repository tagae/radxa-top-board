package server

import (
	"radxa-penta-sata/api"
	"radxa-penta-sata/fan"
)

func (s *Server) status() api.Status {
	state := s.Fan.State()
	status := api.Status{
		Fan:     fanStatus(state),
		Drives:  []api.Drive{},
		Display: s.display(),
	}
	for _, name := range state.Drives {
		drive := api.Drive{Name: name}
		if t, ok := state.Temps[name]; ok {
			drive.Temperature = &t
		}
		status.Drives = append(status.Drives, drive)
	}
	return status
}

func fanStatus(state fan.State) api.Fan {
	status := api.Fan{Mode: api.FanAuto}
	if state.Setting.Manual {
		status.Mode = api.FanManual
		status.Setting = &state.Setting.Speed
	}
	if state.Running {
		status.Speed = &state.Speed
	}
	if hottest, ok := fan.Hottest(state.Temps); ok {
		status.Temperature = &hottest
	}
	return status
}

func (s *Server) display() api.Display {
	if s.Screen == nil {
		return api.Display{}
	}
	return api.Display{Available: true, Enabled: s.Screen.Enabled()}
}
