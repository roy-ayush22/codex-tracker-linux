package ipc

import (
	"bufio"
	"codex-usage-monitor/internal/usage"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type Request struct {
	Action string `json:"action"`
}
type Handler func(context.Context, string) (usage.Status, error)
type Server struct {
	path     string
	listener net.Listener
	handler  Handler
}

func SocketPath() string {
	if d := os.Getenv("XDG_RUNTIME_DIR"); d != "" {
		return filepath.Join(d, "codex-usage-monitor", "monitor.sock")
	}
	return filepath.Join(os.TempDir(), "codex-usage-monitor-"+os.Getenv("USER"), "monitor.sock")
}
func Listen(path string, h Handler) (*Server, error) {
	if e := os.MkdirAll(filepath.Dir(path), 0700); e != nil {
		return nil, e
	}
	if e := os.Chmod(filepath.Dir(path), 0700); e != nil {
		return nil, e
	}
	if st, e := os.Lstat(path); e == nil {
		if st.Mode()&os.ModeSocket == 0 {
			return nil, errors.New("refusing to replace non-socket IPC path")
		}
		_ = os.Remove(path)
	}
	l, e := net.Listen("unix", path)
	if e != nil {
		return nil, e
	}
	s := &Server{path: path, listener: l, handler: h}
	go s.accept()
	return s, nil
}
func (s *Server) accept() {
	for {
		c, e := s.listener.Accept()
		if e != nil {
			return
		}
		go s.handle(c)
	}
}
func (s *Server) handle(c net.Conn) {
	defer c.Close()
	_ = c.SetDeadline(time.Now().Add(3 * time.Second))
	r := bufio.NewReader(io.LimitReader(c, 4097))
	line, e := r.ReadBytes('\n')
	if e != nil && len(line) == 0 {
		return
	}
	if len(line) > 4096 {
		return
	}
	var q Request
	d := json.NewDecoder(strings.NewReader(string(line)))
	d.DisallowUnknownFields()
	if d.Decode(&q) != nil {
		return
	}
	var extra any
	if d.Decode(&extra) != io.EOF {
		return
	}
	if q.Action != "get_status" && q.Action != "refresh" {
		return
	}
	ctx := context.Background()
	status, e := s.handler(ctx, q.Action)
	if e != nil {
		status.Error = e.Error()
	}
	_ = json.NewEncoder(c).Encode(status)
}
func (s *Server) Close() error {
	if s == nil {
		return nil
	}
	e := s.listener.Close()
	_ = os.Remove(s.path)
	return e
}
