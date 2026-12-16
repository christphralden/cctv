// Package xiaomi emits a xiaomi:// URL (cs2 P2P); the login token lives in go2rtc.
package xiaomi

import (
	"net/url"

	"cctv/internal/strategy"
)

type driver struct{}

func init() { strategy.Register(driver{}) }

func (driver) Name() string { return "xiaomi" }

func (driver) URL(o map[string]any, _ string) (string, error) {
	var v [5]string
	for i, k := range []string{"host", "uid", "region", "did", "model"} {
		s, err := strategy.Str(o, k)
		if err != nil {
			return "", err
		}
		v[i] = s
	}
	u := url.URL{
		Scheme:   "xiaomi",
		User:     url.UserPassword(v[1], v[2]),
		Host:     v[0],
		RawQuery: url.Values{"did": {v[3]}, "model": {v[4]}}.Encode(),
	}
	return u.String(), nil
}
