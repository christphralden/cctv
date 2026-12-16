package auth

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestSessionLifecycle(t *testing.T) {
	a := New("pw", "key")
	if !a.CheckPassword("pw") || a.CheckPassword("nope") {
		t.Fatal("password check")
	}
	rec := httptest.NewRecorder()
	a.SetCookie(rec, httptest.NewRequest("GET", "/", nil))
	req := httptest.NewRequest("GET", "/", nil)
	req.AddCookie(rec.Result().Cookies()[0])
	if !a.Authenticated(req) {
		t.Fatal("fresh cookie rejected")
	}
	a.now = func() time.Time { return time.Now().Add(31 * 24 * time.Hour) }
	if a.Authenticated(req) {
		t.Fatal("expired cookie accepted")
	}
}

func TestRequireAndTamper(t *testing.T) {
	a := New("pw", "key")
	h := a.Require(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {}))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
	if rec.Code != 401 {
		t.Fatal(rec.Code)
	}
	req := httptest.NewRequest("GET", "/", nil)
	req.AddCookie(&http.Cookie{Name: cookieName, Value: "9999999999.forged"})
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != 401 {
		t.Fatal("forged cookie accepted")
	}
	// A cookie signed with another key must fail.
	other := New("pw", "other")
	rec = httptest.NewRecorder()
	other.SetCookie(rec, httptest.NewRequest("GET", "/", nil))
	req = httptest.NewRequest("GET", "/", nil)
	req.AddCookie(rec.Result().Cookies()[0])
	if a.Authenticated(req) {
		t.Fatal("foreign key accepted")
	}
}

func TestCookieSecureOnlyOverHTTPS(t *testing.T) {
	a := New("pw", "key")
	for _, tc := range []struct {
		proto string
		want  bool
	}{{"", false}, {"http", false}, {"https", true}} {
		req := httptest.NewRequest("POST", "/", nil)
		if tc.proto != "" {
			req.Header.Set("X-Forwarded-Proto", tc.proto)
		}
		rec := httptest.NewRecorder()
		a.SetCookie(rec, req)
		if got := rec.Result().Cookies()[0].Secure; got != tc.want {
			t.Errorf("proto %q: Secure=%v want %v", tc.proto, got, tc.want)
		}
	}
}
