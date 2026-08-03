package server

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"html/template"
	"net/http"
	"os"
	"os/exec"
)

// render executes a template into a buffer then writes to w.
func (s *Server) render(w http.ResponseWriter, r *http.Request, tpl *template.Template, data any) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	buf := new(bytes.Buffer)
	if err := tpl.Execute(buf, data); err != nil {
		s.logger.Error("template render error", "err", err)
		return
	}
	_, _ = w.Write(buf.Bytes())
}

// Message is the shape of log messages POSTed from JavaScript clients.
type Message struct {
	Command string            `json:"command"`
	Data    map[string]string `json:"data"`
	Error   string            `json:"error"`
}

func (s *Server) LogE(w http.ResponseWriter, r *http.Request) error {
	msg := &Message{}
	if err := json.NewDecoder(r.Body).Decode(msg); err != nil {
		s.logger.Error("body parse error", "err", err)
		return asHTTPError(http.StatusInternalServerError, fmt.Errorf("log|%w", err))
	}
	if level, ok := msg.Data["level"]; ok {
		switch level {
		case "warn":
			s.logger.Warn("log", "message", msg)
		case "err":
			s.logger.Error("log", "message", msg)
		default:
			s.logger.Info("log", "message", msg)
		}
	} else {
		s.logger.Info("log", "message", msg)
	}
	return nil
}

func (s *Server) Log(w http.ResponseWriter, r *http.Request) {
	if err := s.LogE(w, r); err != nil {
		var httpErr *HTTPError
		if errors.As(err, &httpErr) {
			s.httpError(w, httpErr.Err, httpErr.Code)
			return
		}
		s.httpError(w, err, http.StatusInternalServerError)
	}
}

// Logs displays application log files, falling back to systemd journalctl or redirect files.
func (s *Server) Logs(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")

	// 1. Try reading from the configured log file
	if s.cfg != nil && s.cfg.Log.File != "" {
		data, err := os.ReadFile(s.cfg.Log.File)
		if err == nil {
			_, _ = w.Write(data)
			return
		}
	}

	// 2. Try falling back to journalctl if on Linux
	cmd := exec.Command("journalctl", "-u", "pplayer", "-n", "200", "--no-pager")
	if out, err := cmd.Output(); err == nil {
		_, _ = w.Write(out)
		return
	}

	// 3. Fallback: try reading the file from redirection (e.g. sample.log)
	for _, fallbackFile := range []string{"/home/pi/sample.log", "sample.log"} {
		if data, err := os.ReadFile(fallbackFile); err == nil {
			_, _ = w.Write(data)
			return
		}
	}

	// 4. Ultimate fallback message
	if _, err := fmt.Fprintf(w, "No log file configured, journalctl is unavailable, and fallback sample.log was not found.\n"); err != nil {
		s.logger.Error("failed writing logs fallback response", "err", err)
	}
}

// readDir lists non-directory entries in dir, returning an empty slice on error.
func readDir(dir string) []string {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	out := make([]string, 0, len(entries))
	for _, e := range entries {
		if !e.IsDir() {
			out = append(out, e.Name())
		}
	}
	return out
}
