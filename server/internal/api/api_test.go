package api

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"testing/fstest"

	"cctv/internal/auth"
	"cctv/internal/config"
	"cctv/internal/health"
)

type fakeStatus struct{ online bool }

func (f fakeStatus) Get(id string) (health.Status, bool) {
	s := "offline"
	if f.online {
		s = "online"
	}
	return health.Status{ID: id, Status: s}, true
}
func (f fakeStatus) AnyOnline() bool { return f.online }

func setup(t *testing.T, pingErr error, online bool) (http.Handler, *httptest.Server, *[]string) {
	var seen []string
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seen = append(seen, r.URL.Path+"?"+r.URL.RawQuery+"|origin="+r.Header.Get("Origin")+"|cookie="+r.Header.Get("Cookie"))
		w.Write([]byte("video"))
	}))
	t.Cleanup(up.Close)
	u, _ := url.Parse(up.URL)
	h := New(Deps{
		Cameras: []config.Camera{{ID: "acome", Name: "A", Streams: map[string]string{"main": "tok"}}},
		Status:  fakeStatus{online},
		Ping:    func(context.Context) error { return pingErr },
		Auth:    auth.New("pw", "key"),
		Go2RTC:  u,
		Web:     fstest.MapFS{"index.html": {Data: []byte("<html>spa</html>")}},
	})
	return h, up, &seen
}

func do(h http.Handler, method, path string, cookie *http.Cookie, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if cookie != nil {
		req.AddCookie(cookie)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func login(t *testing.T, h http.Handler) *http.Cookie {
	rec := do(h, "POST", "/api/v1/login", nil, `{"password":"pw"}`)
	if rec.Code != 200 || len(rec.Result().Cookies()) == 0 {
		t.Fatal("login failed", rec.Code)
	}
	return rec.Result().Cookies()[0]
}

func TestAuthGate(t *testing.T) {
	h, _, _ := setup(t, nil, true)
	for _, p := range []string{"/api/v1/cameras", "/api/v1/cameras/acome", "/api/v1/stream/acome/ws"} {
		if c := do(h, "GET", p, nil, "").Code; c != 401 {
			t.Errorf("%s: %d", p, c)
		}
	}
	if c := do(h, "POST", "/api/v1/login", nil, `{"password":"bad"}`).Code; c != 401 {
		t.Fatal(c)
	}
	if c := do(h, "GET", "/healthz", nil, "").Code; c != 200 {
		t.Fatal(c)
	}
}

func TestCamerasNoSecrets(t *testing.T) {
	h, _, _ := setup(t, nil, true)
	ck := login(t, h)
	rec := do(h, "GET", "/api/v1/cameras", ck, "")
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"status":"online"`) || strings.Contains(rec.Body.String(), "tok") {
		t.Fatal(rec.Code, rec.Body.String())
	}
	if c := do(h, "GET", "/api/v1/cameras/nope", ck, "").Code; c != 404 {
		t.Fatal(c)
	}
}

func TestReadyz(t *testing.T) {
	h, _, _ := setup(t, nil, true)
	if c := do(h, "GET", "/readyz", nil, "").Code; c != 200 {
		t.Fatal(c)
	}
	h, _, _ = setup(t, errors.New("down"), true)
	if c := do(h, "GET", "/readyz", nil, "").Code; c != 503 {
		t.Fatal(c)
	}
	h, _, _ = setup(t, nil, false)
	if c := do(h, "GET", "/readyz", nil, "").Code; c != 503 {
		t.Fatal(c)
	}
}

func TestProxy(t *testing.T) {
	h, _, seen := setup(t, nil, true)
	ck := login(t, h)
	req := httptest.NewRequest("GET", "/api/v1/stream/acome/ws?src=evil", nil)
	req.AddCookie(ck)
	req.Header.Set("Origin", "http://app")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != 200 || rec.Body.String() != "video" {
		t.Fatal(rec.Code, rec.Body.String())
	}
	if got := (*seen)[0]; got != "/api/ws?src=acome|origin=|cookie=" {
		t.Fatal(got)
	}
	if c := do(h, "GET", "/api/v1/stream/acome/config", ck, "").Code; c != 404 {
		t.Fatal("non-allowlisted path proxied:", c)
	}
	if c := do(h, "GET", "/api/v1/stream/other/ws", ck, "").Code; c != 404 {
		t.Fatal("unknown camera proxied:", c)
	}
}

func TestSPAFallback(t *testing.T) {
	h, _, _ := setup(t, nil, true)
	rec := do(h, "GET", "/cameras/acome", nil, "")
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "spa") {
		t.Fatal(rec.Code, rec.Body.String())
	}
	if c := do(h, "GET", "/api/v1/unknown", nil, "").Code; c != 404 {
		t.Fatal(c)
	}
}
