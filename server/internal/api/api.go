// Package api wires the HTTP surface: /healthz, /readyz, /api/v1 and the SPA.
package api

import (
	"context"
	"encoding/json"
	"io/fs"
	"net/http"
	"net/url"
	"sort"
	"strings"

	"github.com/go-chi/chi/v5"

	"cctv/internal/auth"
	"cctv/internal/config"
	"cctv/internal/health"
	"cctv/internal/proxy"
)

type Status interface {
	Get(id string) (health.Status, bool)
	AnyOnline() bool
}

type Deps struct {
	Cameras []config.Camera
	Status  Status
	Ping    func(context.Context) error // go2rtc reachability
	Auth    *auth.Auth
	Go2RTC  *url.URL
	Web     fs.FS // built SPA; may be nil
}

type cameraJSON struct {
	ID        string   `json:"id"`
	Name      string   `json:"name"`
	Status    string   `json:"status"`
	LastError string   `json:"lastError,omitempty"`
	Streams   []string `json:"streams"`
}

func New(d Deps) http.Handler {
	byID := map[string]config.Camera{}
	for _, c := range d.Cameras {
		byID[c.ID] = c
	}
	view := func(c config.Camera) cameraJSON {
		s, _ := d.Status.Get(c.ID)
		streams := []string{}
		for k := range c.Streams {
			streams = append(streams, k)
		}
		sort.Strings(streams)
		name := c.Name
		if name == "" {
			name = c.ID
		}
		return cameraJSON{ID: c.ID, Name: name, Status: s.Status, LastError: s.LastError, Streams: streams}
	}

	r := chi.NewRouter()
	r.Get("/healthz", func(w http.ResponseWriter, _ *http.Request) { writeJSON(w, 200, map[string]string{"status": "ok"}) })
	r.Get("/readyz", func(w http.ResponseWriter, req *http.Request) {
		if err := d.Ping(req.Context()); err != nil {
			writeJSON(w, 503, map[string]string{"status": "go2rtc unreachable"})
			return
		}
		if !d.Status.AnyOnline() {
			writeJSON(w, 503, map[string]string{"status": "no camera online"})
			return
		}
		writeJSON(w, 200, map[string]string{"status": "ready"})
	})

	r.Route("/api/v1", func(r chi.Router) {
		r.Post("/login", func(w http.ResponseWriter, req *http.Request) {
			var body struct {
				Password string `json:"password"`
			}
			req.Body = http.MaxBytesReader(w, req.Body, 4096)
			if json.NewDecoder(req.Body).Decode(&body) != nil || !d.Auth.CheckPassword(body.Password) {
				writeJSON(w, 401, map[string]string{"error": "invalid credentials"})
				return
			}
			d.Auth.SetCookie(w, req)
			writeJSON(w, 200, map[string]string{"status": "ok"})
		})
		r.Post("/logout", func(w http.ResponseWriter, req *http.Request) {
			d.Auth.ClearCookie(w, req)
			writeJSON(w, 200, map[string]string{"status": "ok"})
		})
		r.Group(func(r chi.Router) {
			r.Use(d.Auth.Require)
			r.Get("/session", func(w http.ResponseWriter, _ *http.Request) { writeJSON(w, 200, map[string]string{"status": "ok"}) })
			r.Get("/cameras", func(w http.ResponseWriter, _ *http.Request) {
				out := make([]cameraJSON, 0, len(d.Cameras))
				for _, c := range d.Cameras {
					out = append(out, view(c))
				}
				writeJSON(w, 200, out)
			})
			r.Get("/cameras/{id}", func(w http.ResponseWriter, req *http.Request) {
				c, ok := byID[chi.URLParam(req, "id")]
				if !ok {
					writeJSON(w, 404, map[string]string{"error": "not found"})
					return
				}
				writeJSON(w, 200, view(c))
			})
			r.Handle("/stream/{id}/{sub}", proxy.Handler(d.Go2RTC,
				func(req *http.Request) (string, bool) { c, ok := byID[chi.URLParam(req, "id")]; return c.ID, ok },
				func(req *http.Request) string { return chi.URLParam(req, "sub") }))
		})
		r.NotFound(func(w http.ResponseWriter, _ *http.Request) {
			writeJSON(w, 404, map[string]string{"error": "not found"})
		})
	})

	if d.Web != nil {
		r.NotFound(spa(d.Web))
	}
	return r
}

// spa serves built files, falling back to index.html for client-side routes.
func spa(web fs.FS) http.HandlerFunc {
	files := http.FileServerFS(web)
	return func(w http.ResponseWriter, req *http.Request) {
		p := strings.TrimPrefix(req.URL.Path, "/")
		if p == "" {
			p = "index.html"
		}
		if f, err := web.Open(p); err == nil {
			f.Close()
			files.ServeHTTP(w, req)
			return
		}
		req.URL.Path = "/"
		files.ServeHTTP(w, req)
	}
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v)
}
