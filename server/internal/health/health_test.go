package health

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"
)

type fake struct {
	mu     sync.Mutex
	fail   map[string]bool
	puts   map[string]int
	errMsg string
}

func (f *fake) Put(_ context.Context, n, _ string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.puts[n]++
	return nil
}
func (f *fake) Probe(_ context.Context, n string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.fail[n] {
		return errors.New(f.errMsg)
	}
	return nil
}
func (f *fake) setFail(n string, v bool) { f.mu.Lock(); f.fail[n] = v; f.mu.Unlock() }

func TestBackoffNext(t *testing.T) {
	b := Backoff{2 * time.Second, 10 * time.Second, 2}
	var got []time.Duration
	d := time.Duration(0)
	for range 5 {
		d = b.Next(d)
		got = append(got, d)
	}
	want := []time.Duration{2, 4, 8, 10, 10}
	for i := range want {
		if got[i] != want[i]*time.Second {
			t.Fatalf("%v", got)
		}
	}
}

func TestBackoffRecoverAndIsolation(t *testing.T) {
	f := &fake{fail: map[string]bool{"a": true}, puts: map[string]int{}, errMsg: "refused"}
	m := New(f, Backoff{time.Second, 4 * time.Second, 2}, []Camera{{ID: "a", Name: "A"}, {ID: "b", Name: "B"}})
	m.recheck = 99 * time.Second

	var mu sync.Mutex
	var delays []time.Duration
	tick := make(chan struct{})
	m.wait = func(ctx context.Context, d time.Duration) bool {
		if d == m.recheck { // camera b is healthy: park until shutdown
			<-ctx.Done()
			return false
		}
		mu.Lock()
		delays = append(delays, d)
		mu.Unlock()
		select {
		case tick <- struct{}{}:
			return true
		case <-ctx.Done():
			return false
		}
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { m.Run(ctx); close(done) }()

	for range 4 {
		<-tick
	}
	if s, _ := m.Get("b"); s.Status != "online" {
		t.Fatal("b should be online while a is offline")
	}
	if s, _ := m.Get("a"); s.Status != "offline" {
		t.Fatal("a should be offline")
	}
	f.setFail("a", false)
	for i := 0; ; i++ {
		if s, _ := m.Get("a"); s.Status == "online" {
			break
		}
		if i > 200 {
			t.Fatal("a never recovered")
		}
		select { // drain a pending retry wait, if any
		case <-tick:
		case <-time.After(10 * time.Millisecond):
		}
	}
	cancel()
	<-done
	mu.Lock()
	defer mu.Unlock()
	want := []time.Duration{1, 2, 4, 4}
	for i, w := range want {
		if delays[i] != w*time.Second {
			t.Fatalf("delays %v", delays)
		}
	}
}

func TestErrorRedacted(t *testing.T) {
	f := &fake{fail: map[string]bool{"a": true}, puts: map[string]int{}, errMsg: "x onvif://admin:secret@h:8000?subtype=T"}
	m := New(f, Backoff{time.Second, time.Second, 1}, []Camera{{ID: "a"}})
	m.wait = func(ctx context.Context, _ time.Duration) bool { <-ctx.Done(); return false }
	ctx, cancel := context.WithCancel(context.Background())
	go m.Run(ctx)
	defer cancel()
	for i := 0; i < 200; i++ {
		if s, _ := m.Get("a"); s.Status == "offline" {
			if want := "x onvif://***@h:8000?subtype=***"; s.LastError != want {
				t.Fatal(s.LastError)
			}
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("never offline")
}
