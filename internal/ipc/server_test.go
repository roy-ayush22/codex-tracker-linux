package ipc

import (
	"bufio"
	"context"
	"encoding/json"
	"net"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"codex-usage-monitor/internal/usage"
)

func TestSocketActionsAndFraming(t *testing.T) {
	path := filepath.Join(t.TempDir(), "monitor.sock")
	s, err := Listen(path, func(_ context.Context, action string) (usage.Status, error) {
		return usage.Status{Available: action == "get_status", Buckets: []usage.Bucket{}}, nil
	})
	if err != nil {
		if strings.Contains(err.Error(), "operation not permitted") {
			t.Skip("sandbox denies Unix socket setup")
		}
		t.Fatal(err)
	}
	defer s.Close()
	conn, err := net.Dial("unix", path)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	_, _ = conn.Write([]byte("{\"action\":\"get_status\"}\n"))
	_ = conn.SetReadDeadline(time.Now().Add(time.Second))
	var got usage.Status
	if err := json.NewDecoder(bufio.NewReader(conn)).Decode(&got); err != nil {
		t.Fatal(err)
	}
	if !got.Available {
		t.Fatal("expected available status")
	}
}

func TestSocketRejectsUnknownActionAndUnknownFields(t *testing.T) {
	path := filepath.Join(t.TempDir(), "monitor.sock")
	s, err := Listen(path, func(_ context.Context, action string) (usage.Status, error) {
		return usage.Status{Available: true}, nil
	})
	if err != nil {
		if strings.Contains(err.Error(), "operation not permitted") {
			t.Skip("sandbox denies Unix socket setup")
		}
		t.Fatal(err)
	}
	defer s.Close()
	for _, request := range []string{"{\"action\":\"run_command\"}\n", "{\"action\":\"get_status\",\"extra\":true}\n"} {
		conn, err := net.Dial("unix", path)
		if err != nil {
			t.Fatal(err)
		}
		_, _ = conn.Write([]byte(request))
		_ = conn.SetReadDeadline(time.Now().Add(150 * time.Millisecond))
		b := make([]byte, 1)
		n, _ := conn.Read(b)
		_ = conn.Close()
		if n != 0 {
			t.Fatalf("unexpected response to %s", strings.TrimSpace(request))
		}
	}
}
