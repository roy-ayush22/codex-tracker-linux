package appserver

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"sync/atomic"
	"time"
)

type message struct {
	ID     uint64          `json:"id"`
	Method string          `json:"method"`
	Params json.RawMessage `json:"params"`
	Result json.RawMessage `json:"result"`
	Error  *struct {
		Message string `json:"message"`
	} `json:"error"`
}
type Client struct {
	cmd     *exec.Cmd
	in      io.WriteCloser
	pending map[uint64]chan message
	mu      sync.Mutex
	writeMu sync.Mutex
	next    atomic.Uint64
	done    chan error
	closed  chan struct{}
}

func Start(ctx context.Context) (*Client, error) {
	c := &Client{pending: map[uint64]chan message{}, done: make(chan error, 1), closed: make(chan struct{})}
	codex, err := findCodexBinary()
	if err != nil {
		return nil, err
	}
	c.cmd = exec.CommandContext(ctx, codex, "app-server", "--stdio")
	stdin, e := c.cmd.StdinPipe()
	if e != nil {
		return nil, e
	}
	stdout, e := c.cmd.StdoutPipe()
	if e != nil {
		return nil, e
	}
	c.cmd.Stderr = io.Discard
	if e = c.cmd.Start(); e != nil {
		return nil, fmt.Errorf("start codex app-server: %w", e)
	}
	c.in = stdin
	go c.read(stdout)
	go func() {
		err := c.cmd.Wait()
		select {
		case c.done <- err:
		default:
		}
		close(c.closed)
	}()
	ctxInit, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	_, e = c.call(ctxInit, "initialize", map[string]any{"clientInfo": map[string]string{"name": "codex_usage_monitor", "title": "Codex Usage Monitor", "version": "0.1.0"}})
	if e != nil {
		c.Close()
		return nil, fmt.Errorf("initialize app-server: %w", e)
	}
	if e = c.notify("initialized", map[string]any{}); e != nil {
		c.Close()
		return nil, e
	}
	return c, nil
}

func findCodexBinary() (string, error) {
	if override := os.Getenv("CODEX_BIN"); override != "" {
		return executable(override)
	}
	if path, err := exec.LookPath("codex"); err == nil {
		return path, nil
	}
	home, err := os.UserHomeDir()
	if err == nil {
		for _, path := range []string{
			filepath.Join(home, ".local", "bin", "codex"),
			filepath.Join(home, ".npm-global", "bin", "codex"),
		} {
			if resolved, statErr := executable(path); statErr == nil {
				return resolved, nil
			}
		}
	}
	return "", errors.New("could not find the Codex CLI; add its directory to PATH, set CODEX_BIN, or install it at ~/.local/bin/codex")
}

func executable(path string) (string, error) {
	resolved, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	info, err := os.Stat(resolved)
	if err != nil {
		return "", err
	}
	if info.IsDir() || info.Mode()&0111 == 0 {
		return "", fmt.Errorf("Codex CLI path %q is not an executable file", resolved)
	}
	return resolved, nil
}

func (c *Client) read(r io.Reader) {
	s := bufio.NewScanner(r)
	s.Buffer(make([]byte, 4096), 1<<20)
	for s.Scan() {
		var m message
		if json.Unmarshal(s.Bytes(), &m) != nil {
			continue
		}
		if m.ID != 0 {
			c.mu.Lock()
			ch := c.pending[m.ID]
			delete(c.pending, m.ID)
			c.mu.Unlock()
			if ch != nil {
				ch <- m
			}
		}
	}
	if e := s.Err(); e != nil {
		select {
		case c.done <- e:
		default:
		}
	}
}
func (c *Client) write(v any) error {
	b, e := json.Marshal(v)
	if e != nil {
		return e
	}
	c.writeMu.Lock()
	defer c.writeMu.Unlock()
	_, e = c.in.Write(append(b, '\n'))
	return e
}
func (c *Client) call(ctx context.Context, method string, params any) (json.RawMessage, error) {
	id := c.next.Add(1)
	ch := make(chan message, 1)
	c.mu.Lock()
	c.pending[id] = ch
	c.mu.Unlock()
	v := map[string]any{"method": method, "id": id}
	if params != nil {
		v["params"] = params
	}
	if e := c.write(v); e != nil {
		return nil, e
	}
	select {
	case m := <-ch:
		if m.Error != nil {
			return nil, errors.New(m.Error.Message)
		}
		return m.Result, nil
	case e := <-c.done:
		return nil, fmt.Errorf("app-server exited: %v", e)
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}
func (c *Client) notify(method string, params any) error {
	return c.write(map[string]any{"method": method, "params": params})
}
func (c *Client) RateLimits(ctx context.Context) (json.RawMessage, error) {
	return c.call(ctx, "account/rateLimits/read", nil)
}
func (c *Client) Close() {
	if c == nil {
		return
	}
	if c.in != nil {
		_ = c.in.Close()
	}
	if c.cmd != nil && c.cmd.Process != nil {
		_ = c.cmd.Process.Kill()
	}
	select {
	case <-c.closed:
	case <-time.After(time.Second):
	}
}
