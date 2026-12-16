// Package rtsp passes a plain URL through to go2rtc.
package rtsp

import "cctv/internal/strategy"

type driver struct{}

func init() { strategy.Register(driver{}) }

func (driver) Name() string { return "rtsp" }

func (driver) URL(o map[string]any, _ string) (string, error) {
	return strategy.Str(o, "url")
}
