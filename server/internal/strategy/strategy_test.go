package strategy_test

import (
	"strings"
	"testing"

	"cctv/internal/strategy"
	_ "cctv/internal/strategy/onvif"
	_ "cctv/internal/strategy/rtsp"
	_ "cctv/internal/strategy/xiaomi"
)

func url(t *testing.T, name string, o map[string]any, tok string) string {
	t.Helper()
	s, ok := strategy.Get(name)
	if !ok {
		t.Fatal("not registered", name)
	}
	u, err := s.URL(o, tok)
	if err != nil {
		t.Fatal(err)
	}
	return u
}

func TestOnvif(t *testing.T) {
	got := url(t, "onvif", map[string]any{"host": "192.168.1.10", "port": 8000, "user": "admin", "password": "p@ss"}, "PROFILE_1")
	if want := "onvif://admin:p%40ss@192.168.1.10:8000?subtype=PROFILE_1"; got != want {
		t.Fatalf("got %s want %s", got, want)
	}
}

func TestXiaomi(t *testing.T) {
	got := url(t, "xiaomi", map[string]any{"host": "192.168.1.11", "uid": "123", "region": "sg", "did": "99", "model": "mxiang.camera.c301"}, "")
	if want := "xiaomi://123:sg@192.168.1.11?did=99&model=mxiang.camera.c301"; got != want {
		t.Fatalf("got %s want %s", got, want)
	}
}

func TestRTSP(t *testing.T) {
	if got := url(t, "rtsp", map[string]any{"url": "rtsp://h/s"}, ""); got != "rtsp://h/s" {
		t.Fatal(got)
	}
}

func TestMissingOption(t *testing.T) {
	s, _ := strategy.Get("onvif")
	if _, err := s.URL(map[string]any{"host": "x"}, ""); err == nil {
		t.Fatal("expected error")
	}
}

func TestRedact(t *testing.T) {
	for _, u := range []string{
		"onvif://admin:secret@h:8000?subtype=TOK",
		"xiaomi://123:sg@h?did=99&model=m",
	} {
		r := strategy.Redact(u)
		for _, s := range []string{"secret", "123", "TOK", "99", "admin"} {
			if strings.Contains(r, s) {
				t.Errorf("%q leaks %q: %s", u, s, r)
			}
		}
	}
	if got := strategy.Redact("onvif://admin:secret@h:8000?subtype=TOK"); got != "onvif://***@h:8000?subtype=***" {
		t.Fatal(got)
	}
}
