package main

import (
	"context"
	"log"
	"os"
	"os/exec"
	"os/signal"
	"strconv"
	"sync"
	"syscall"
	"time"

	"codex-usage-monitor/internal/appserver"
	"codex-usage-monitor/internal/config"
	"codex-usage-monitor/internal/ipc"
	"codex-usage-monitor/internal/usage"
)

type monitor struct {
	mu        sync.RWMutex
	status    usage.Status
	client    *appserver.Client
	refreshMu sync.Mutex
	cfg       config.Config
	lastUsage map[string]float64
}

func (m *monitor) get() usage.Status  { m.mu.RLock(); defer m.mu.RUnlock(); return m.status }
func (m *monitor) set(s usage.Status) { m.mu.Lock(); m.status = s; m.mu.Unlock() }
func (m *monitor) refresh(ctx context.Context) error {
	m.refreshMu.Lock()
	defer m.refreshMu.Unlock()
	if m.client == nil {
		c, e := appserver.Start(ctx)
		if e != nil {
			m.fail(e)
			return e
		}
		m.client = c
	}
	callCtx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	raw, e := m.client.RateLimits(callCtx)
	if e != nil {
		m.client.Close()
		m.client = nil
		m.fail(e)
		return e
	}
	bs, e := usage.Normalize(raw, time.Now())
	if e != nil {
		m.fail(e)
		return e
	}
	now := time.Now()
	s := usage.Status{Available: true, Buckets: bs, UpdatedAt: &now}
	m.set(s)
	m.thresholds(bs)
	return nil
}
func (m *monitor) fail(e error) {
	s := m.get()
	if s.Available {
		s.Stale = true
		s.Error = e.Error()
	} else {
		s = usage.Status{Available: false, Buckets: []usage.Bucket{}, Error: e.Error()}
	}
	m.set(s)
}
func (m *monitor) thresholds(bs []usage.Bucket) {
	for _, b := range bs {
		k := b.ID + ":" + timeWindow(b)
		previous, seen := m.lastUsage[k]
		if seen && m.cfg.NotificationsEnabled && len(crossedThresholds(previous, b.UsedPercent, m.cfg.Thresholds)) > 0 {
			msg := b.Label + " usage is " + format(b.UsedPercent) + "%"
			_ = exec.Command("notify-send", "Codex usage", msg).Start()
		}
		m.lastUsage[k] = b.UsedPercent
	}
}
func crossedThresholds(previous, current float64, thresholds []float64) []float64 {
	var crossed []float64
	for _, threshold := range thresholds {
		if previous < threshold && current >= threshold {
			crossed = append(crossed, threshold)
		}
	}
	return crossed
}
func timeWindow(b usage.Bucket) string {
	if b.ResetsAt == nil {
		return "unknown"
	}
	return b.ResetsAt.Format(time.RFC3339)
}
func format(f float64) string { return strconv.FormatFloat(f, 'f', 0, 64) }
func main() {
	log.SetFlags(log.LstdFlags | log.LUTC)
	cfg := config.Load()
	m := &monitor{cfg: cfg, lastUsage: map[string]float64{}, status: usage.Status{Buckets: []usage.Bucket{}, Error: "Waiting for first refresh"}}
	path := ipc.SocketPath()
	server, e := ipc.Listen(path, func(ctx context.Context, action string) (usage.Status, error) {
		if action == "refresh" {
			go func() {
				if err := m.refresh(ctx); err != nil {
					log.Printf("manual refresh failed: %v", err)
				}
			}()
		}
		return m.get(), nil
	})
	if e != nil {
		log.Fatalf("IPC: %v", e)
	}
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	defer server.Close()
	defer func() {
		m.refreshMu.Lock()
		if m.client != nil {
			m.client.Close()
		}
		m.refreshMu.Unlock()
	}()
	log.Printf("Codex usage monitor listening on %s", path)
	_ = m.refresh(ctx)
	ticker := time.NewTicker(cfg.Interval())
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if e := m.refresh(ctx); e != nil {
				log.Printf("refresh failed: %v", e)
			}
		}
	}
}
