package go2rtc

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestClient(t *testing.T) {
	var got []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = append(got, r.Method+" "+r.URL.RawQuery)
		if r.URL.Query().Get("src") == "bad" {
			http.Error(w, "boom", 500)
		}
	}))
	defer srv.Close()
	c, ctx := New(srv.URL), context.Background()
	if err := c.Put(ctx, "a", "onvif://x?y=1"); err != nil {
		t.Fatal(err)
	}
	if got[0] != "PUT name=a&src=onvif%3A%2F%2Fx%3Fy%3D1" {
		t.Fatal(got[0])
	}
	if err := c.Probe(ctx, "bad"); err == nil {
		t.Fatal("expected error")
	}
	if err := c.Ping(ctx); err != nil {
		t.Fatal(err)
	}
}

func TestList(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"a":{"producers":[]},"b":null}`))
	}))
	defer srv.Close()
	names, err := New(srv.URL).List(context.Background())
	if err != nil || len(names) != 2 {
		t.Fatal(names, err)
	}
}
