package config

import (
	"strings"
	"testing"
)

func env(m map[string]string) func(string) (string, bool) {
	return func(k string) (string, bool) { v, ok := m[k]; return v, ok }
}

func known(s string) bool { return s == "rtsp" || s == "onvif" }

const good = `
server: { port: "${P}" }
cameras:
  - id: a
    name: A
    strategy: onvif
    options: { password: "${PW}" }
    streams: { main: tok }
`

func TestGood(t *testing.T) {
	c, err := Parse([]byte(good), env(map[string]string{"P": "9090", "PW": `p"a: #s`}), known)
	if err != nil {
		t.Fatal(err)
	}
	if c.Server.Port != 9090 || c.Cameras[0].Options["password"] != `p"a: #s` {
		t.Fatalf("%+v", c)
	}
	if c.Retry.Initial == 0 || c.GO2RTC.URL == "" {
		t.Fatal("defaults missing")
	}
}

func TestErrors(t *testing.T) {
	e := env(map[string]string{"P": "8080", "PW": "x"})
	cases := map[string]struct{ in, want string }{
		"missing env":  {strings.Replace(good, "${PW}", "${NOPE}", 1), "NOPE"},
		"unknown":      {strings.Replace(good, "onvif", "bogus", 1), "unknown strategy"},
		"duplicate id": {good + "  - id: a\n    strategy: rtsp\n    streams: { main: x }\n", "duplicate"},
		"no main":      {strings.Replace(good, "main: tok", "sub: tok", 1), "streams.main"},
	}
	for name, c := range cases {
		_, err := Parse([]byte(c.in), e, known)
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: got %v, want %q", name, err, c.want)
		}
	}
}
