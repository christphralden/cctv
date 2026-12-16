// Package onvif emits an onvif:// URL; go2rtc resolves it to RTSP.
package onvif

import (
	"net/url"

	"cctv/internal/strategy"
)

type driver struct{}

func init() { strategy.Register(driver{}) }

func (driver) Name() string { return "onvif" }

func (driver) URL(o map[string]any, token string) (string, error) {
	var v [4]string
	for i, k := range []string{"host", "port", "user", "password"} {
		s, err := strategy.Str(o, k)
		if err != nil {
			return "", err
		}
		v[i] = s
	}
	u := url.URL{Scheme: "onvif", User: url.UserPassword(v[2], v[3]), Host: v[0] + ":" + v[1]}
	if token != "" {
		u.RawQuery = url.Values{"subtype": {token}}.Encode()
	}
	return u.String(), nil
}
