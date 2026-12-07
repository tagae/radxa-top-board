// Package server answers requests on the control socket, turning the ones
// that change something into commands.
package server

import (
	"encoding/json"
	"net"
	"net/http"
	"os"

	"radxa-penta-sata/api"
	"radxa-penta-sata/command"
	"radxa-penta-sata/fan"
)

// Fan is a fan whose setting can be changed, and that tells what it does.
type Fan interface {
	command.SpeedSetter
	State() fan.State
}

// Screen is a display that can be turned on and off, and tells which it is.
type Screen interface {
	command.Screen
	Enabled() bool
}

// Server serves the control API. Only what it routes can be asked for.
type Server struct {
	Invoker *command.Invoker
	Fan     Fan
	Screen  Screen // nil without a display
}

// ListenAndServe serves the Unix socket at path, replacing a stale one. It
// returns only on failure.
func (s *Server) ListenAndServe(path string) error {
	os.Remove(path)
	ln, err := net.Listen("unix", path)
	if err != nil {
		return err
	}
	defer os.Remove(path)
	return http.Serve(ln, s.Handler())
}

// Handler routes the requests of the API.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET "+api.StatusPath, s.getStatus)
	mux.HandleFunc("PUT "+api.FanPath, s.putFan)
	mux.HandleFunc("PUT "+api.DisplayPath, s.putDisplay)
	return mux
}

func (s *Server) getStatus(w http.ResponseWriter, _ *http.Request) {
	reply(w, http.StatusOK, s.status())
}

func (s *Server) putFan(w http.ResponseWriter, r *http.Request) {
	var req api.FanRequest
	err := decode(w, r, &req)
	setting, ok := fanSetting(req)
	if err != nil || !ok {
		refuse(w, http.StatusBadRequest, `expected {"mode": "auto"} or {"mode": "manual", "speed": 0 to 100}`)
		return
	}
	if err := s.Invoker.Invoke(command.SetFan{Fan: s.Fan, Setting: setting}); err != nil {
		refuse(w, http.StatusServiceUnavailable, err.Error())
		return
	}
	reply(w, http.StatusOK, fanStatus(s.Fan.State()))
}

// fanSetting translates a request, if it is a valid one.
func fanSetting(req api.FanRequest) (fan.Setting, bool) {
	switch {
	case req.Mode == api.FanAuto && req.Speed == nil:
		return fan.Setting{}, true
	case req.Mode == api.FanManual && req.Speed != nil && *req.Speed >= 0 && *req.Speed <= 100:
		return fan.Setting{Manual: true, Speed: *req.Speed}, true
	default:
		return fan.Setting{}, false
	}
}

func (s *Server) putDisplay(w http.ResponseWriter, r *http.Request) {
	var req api.DisplayRequest
	if err := decode(w, r, &req); err != nil || req.Enabled == nil {
		refuse(w, http.StatusBadRequest, `expected {"enabled": true or false}`)
		return
	}
	var cmd command.Command = command.Unavailable{Reason: "no display"}
	if s.Screen != nil {
		if *req.Enabled {
			cmd = command.EnableDisplay{Screen: s.Screen}
		} else {
			cmd = command.DisableDisplay{Screen: s.Screen}
		}
	}
	if err := s.Invoker.Invoke(cmd); err != nil {
		refuse(w, http.StatusServiceUnavailable, err.Error())
		return
	}
	reply(w, http.StatusOK, s.display())
}

// decode reads a small JSON body, rejecting unknown fields.
func decode(w http.ResponseWriter, r *http.Request, v any) error {
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024))
	dec.DisallowUnknownFields()
	return dec.Decode(v)
}

func reply(w http.ResponseWriter, code int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(body) //nolint:errcheck // the client is gone
}

func refuse(w http.ResponseWriter, code int, reason string) {
	reply(w, code, api.Error{Error: reason})
}
