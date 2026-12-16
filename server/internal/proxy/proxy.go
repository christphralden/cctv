// Package proxy forwards allow-listed go2rtc stream endpoints for one camera.
// The browser never learns go2rtc's address, stream names or camera URLs.
package proxy

import (
	"net/http"
	"net/http/httputil"
	"net/url"
)

// routes maps our public sub-path to the go2rtc path (MSE over websocket, MP4 fallback).
var routes = map[string]string{
	"ws":  "/api/ws",
	"mp4": "/api/stream.mp4",
}

// Handler serves /{sub}; camera resolves the request to a go2rtc stream name
// (return false for an unknown camera).
func Handler(target *url.URL, camera func(*http.Request) (string, bool), sub func(*http.Request) string) http.Handler {
	rp := &httputil.ReverseProxy{
		Rewrite: func(pr *httputil.ProxyRequest) {
			pr.SetURL(target)
			pr.Out.URL.Path = pr.Out.Context().Value(pathKey{}).(string)
			pr.Out.URL.RawQuery = url.Values{"src": {pr.Out.Context().Value(srcKey{}).(string)}}.Encode()
			pr.Out.Header.Del("Origin")
			pr.Out.Header.Del("Cookie")
		},
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path, ok := routes[sub(r)]
		name, found := camera(r)
		if !ok || !found {
			http.NotFound(w, r)
			return
		}
		ctx := withTarget(r.Context(), path, name)
		rp.ServeHTTP(w, r.WithContext(ctx))
	})
}
