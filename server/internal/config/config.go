// Package config loads config.yaml, expands ${VAR} in string values and validates it.
package config

import (
	"fmt"
	"os"
	"regexp"
	"time"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Server  Server   `yaml:"server"`
	GO2RTC  GO2RTC   `yaml:"go2rtc"`
	Retry   Retry    `yaml:"retry"`
	Cameras []Camera `yaml:"cameras"`
}

type Server struct {
	Port int `yaml:"port"`
}

type GO2RTC struct {
	URL string `yaml:"url"`
}

type Retry struct {
	Initial time.Duration `yaml:"initial"`
	Max     time.Duration `yaml:"max"`
	Factor  float64       `yaml:"factor"`
}

type Camera struct {
	ID       string            `yaml:"id"`
	Name     string            `yaml:"name"`
	Strategy string            `yaml:"strategy"`
	Options  map[string]any    `yaml:"options"`
	Streams  map[string]string `yaml:"streams"`
}

var envRe = regexp.MustCompile(`\$\{([A-Za-z_][A-Za-z0-9_]*)\}`)

// Load reads path. knownStrategy reports whether a driver name is registered.
func Load(path string, knownStrategy func(string) bool) (*Config, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return Parse(b, os.LookupEnv, knownStrategy)
}

func Parse(b []byte, lookup func(string) (string, bool), knownStrategy func(string) bool) (*Config, error) {
	var root yaml.Node
	if err := yaml.Unmarshal(b, &root); err != nil {
		return nil, fmt.Errorf("config: %w", err)
	}
	if err := expand(&root, lookup); err != nil {
		return nil, err
	}
	var c Config
	if err := root.Decode(&c); err != nil {
		return nil, fmt.Errorf("config: %w", err)
	}
	c.defaults()
	return &c, c.validate(knownStrategy)
}

// expand replaces ${VAR} in scalar values only, so special characters in
// secrets cannot break the YAML structure. A missing variable is an error.
func expand(n *yaml.Node, lookup func(string) (string, bool)) error {
	if n.Kind == yaml.ScalarNode {
		var missing string
		out := envRe.ReplaceAllStringFunc(n.Value, func(m string) string {
			name := envRe.FindStringSubmatch(m)[1]
			v, ok := lookup(name)
			if !ok || v == "" {
				missing = name
			}
			return v
		})
		if missing != "" {
			return fmt.Errorf("config: environment variable %s is not set", missing)
		}
		if out != n.Value {
			n.Value = out
			n.Style = 0
			n.Tag = "" // re-resolve (e.g. "8080" becomes an int)
		}
	}
	for _, c := range n.Content {
		if err := expand(c, lookup); err != nil {
			return err
		}
	}
	return nil
}

func (c *Config) defaults() {
	if c.GO2RTC.URL == "" {
		c.GO2RTC.URL = "http://127.0.0.1:1984"
	}
	if c.Retry.Initial == 0 {
		c.Retry.Initial = 2 * time.Second
	}
	if c.Retry.Max == 0 {
		c.Retry.Max = 60 * time.Second
	}
	if c.Retry.Factor == 0 {
		c.Retry.Factor = 2
	}
}

func (c *Config) validate(known func(string) bool) error {
	if c.Server.Port < 1 || c.Server.Port > 65535 {
		return fmt.Errorf("config: server.port %d out of range", c.Server.Port)
	}
	if c.Retry.Factor < 1 || c.Retry.Max < c.Retry.Initial {
		return fmt.Errorf("config: invalid retry settings")
	}
	if len(c.Cameras) == 0 {
		return fmt.Errorf("config: no cameras defined")
	}
	seen := map[string]bool{}
	for i, cam := range c.Cameras {
		if cam.ID == "" {
			return fmt.Errorf("config: cameras[%d] has no id", i)
		}
		if seen[cam.ID] {
			return fmt.Errorf("config: duplicate camera id %q", cam.ID)
		}
		seen[cam.ID] = true
		if !known(cam.Strategy) {
			return fmt.Errorf("config: camera %q: unknown strategy %q", cam.ID, cam.Strategy)
		}
		if _, ok := cam.Streams["main"]; !ok {
			return fmt.Errorf("config: camera %q: streams.main is required", cam.ID)
		}
	}
	return nil
}
