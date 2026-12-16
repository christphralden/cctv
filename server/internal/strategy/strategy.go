// Package strategy maps a camera config entry to a go2rtc source URL.
// Drivers live in subpackages and register themselves from init().
package strategy

import (
	"fmt"
	"net/url"
	"sort"
	"strings"
)

type Source interface {
	Name() string
	// URL returns the go2rtc source URL for one stream ("main" or "sub").
	// token is the per-stream value from config (e.g. an ONVIF profile token).
	URL(opts map[string]any, token string) (string, error)
}

// Controller is for PTZ and similar. Declared only; no implementation in the MVP.
type Controller interface {
	Name() string
	Move(opts map[string]any, pan, tilt, zoom float64) error
}

var registry = map[string]Source{}

func Register(s Source) { registry[s.Name()] = s }

func Get(name string) (Source, bool) { s, ok := registry[name]; return s, ok }

func Known(name string) bool { _, ok := registry[name]; return ok }

func Names() []string {
	var n []string
	for k := range registry {
		n = append(n, k)
	}
	sort.Strings(n)
	return n
}

// Str reads a required string option; numbers are accepted and formatted.
func Str(opts map[string]any, key string) (string, error) {
	v, ok := opts[key]
	if !ok || v == nil || fmt.Sprint(v) == "" {
		return "", fmt.Errorf("missing option %q", key)
	}
	return fmt.Sprint(v), nil
}

// Redact hides userinfo and query values of any URLs inside s, for logs.
func Redact(s string) string {
	u, err := url.Parse(s)
	if err != nil || u.Scheme == "" {
		return "<unparsable url>"
	}
	if u.User != nil {
		u.User = url.User("***")
	}
	if u.RawQuery != "" {
		q := u.Query()
		for k := range q {
			q.Set(k, "***")
		}
		u.RawQuery = q.Encode()
	}
	return strings.ReplaceAll(u.String(), "%2A%2A%2A", "***")
}
