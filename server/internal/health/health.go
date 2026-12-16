// Package health keeps each camera's stream registered and tracks its status.
package health

import (
	"context"
	"regexp"
	"sync"
	"time"

	"cctv/internal/strategy"
)

type Streamer interface {
	Put(ctx context.Context, name, src string) error
	Probe(ctx context.Context, name string) error
}

type Camera struct {
	ID, Name, Source string // Source is the go2rtc URL (secret; never exposed)
}

type Status struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Status    string    `json:"status"` // connecting | online | offline
	LastError string    `json:"lastError,omitempty"`
	Since     time.Time `json:"since"`
}

type Backoff struct {
	Initial, Max time.Duration
	Factor       float64
}

func (b Backoff) Next(cur time.Duration) time.Duration {
	if cur <= 0 {
		return b.Initial
	}
	n := time.Duration(float64(cur) * b.Factor)
	if n > b.Max {
		n = b.Max
	}
	return n
}

type Monitor struct {
	s       Streamer
	b       Backoff
	cams    []Camera
	recheck time.Duration
	wait    func(ctx context.Context, d time.Duration) bool // false if ctx done

	mu sync.RWMutex
	st map[string]Status
}

func New(s Streamer, b Backoff, cams []Camera) *Monitor {
	m := &Monitor{s: s, b: b, cams: cams, recheck: b.Max, wait: sleep, st: map[string]Status{}}
	for _, c := range cams {
		m.st[c.ID] = Status{ID: c.ID, Name: c.Name, Status: "connecting", Since: time.Now()}
	}
	return m
}

func sleep(ctx context.Context, d time.Duration) bool {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-t.C:
		return true
	}
}

// Run starts one independent loop per camera and blocks until ctx is done.
func (m *Monitor) Run(ctx context.Context) {
	var wg sync.WaitGroup
	for _, c := range m.cams {
		wg.Add(1)
		go func() { defer wg.Done(); m.loop(ctx, c) }()
	}
	wg.Wait()
}

func (m *Monitor) loop(ctx context.Context, c Camera) {
	var delay time.Duration
	for ctx.Err() == nil {
		err := m.s.Put(ctx, c.ID, c.Source)
		if err == nil {
			err = m.s.Probe(ctx, c.ID)
		}
		if err == nil {
			m.set(c, "online", "")
			delay = 0
			if !m.wait(ctx, m.recheck) {
				return
			}
			continue
		}
		if ctx.Err() != nil {
			return
		}
		m.set(c, "offline", err.Error())
		delay = m.b.Next(delay)
		if !m.wait(ctx, delay) {
			return
		}
	}
}

var urlRe = regexp.MustCompile(`[a-zA-Z][a-zA-Z0-9+.-]*://\S+`)

func (m *Monitor) set(c Camera, status, errMsg string) {
	if errMsg != "" {
		errMsg = urlRe.ReplaceAllStringFunc(errMsg, strategy.Redact)
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	old := m.st[c.ID]
	s := Status{ID: c.ID, Name: c.Name, Status: status, LastError: errMsg, Since: old.Since}
	if old.Status != status {
		s.Since = time.Now()
	}
	m.st[c.ID] = s
}

func (m *Monitor) Statuses() []Status {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]Status, 0, len(m.cams))
	for _, c := range m.cams {
		out = append(out, m.st[c.ID])
	}
	return out
}

func (m *Monitor) Get(id string) (Status, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	s, ok := m.st[id]
	return s, ok
}

// AnyRegistered reports whether at least one camera has been registered and probed.
func (m *Monitor) AnyOnline() bool {
	for _, s := range m.Statuses() {
		if s.Status == "online" {
			return true
		}
	}
	return false
}
