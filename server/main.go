package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"cctv/internal/api"
	"cctv/internal/auth"
	"cctv/internal/config"
	"cctv/internal/go2rtc"
	"cctv/internal/health"
	"cctv/internal/strategy"
	_ "cctv/internal/strategy/onvif"
	_ "cctv/internal/strategy/rtsp"
	_ "cctv/internal/strategy/xiaomi"
)

func env(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

func main() {
	if len(os.Args) > 1 && os.Args[1] == "healthcheck" {
		os.Exit(healthcheck())
	}
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	cfg, err := config.Load(env("CONFIG_PATH", "config.yaml"), strategy.Known)
	if err != nil {
		return err
	}
	adminPW, key := os.Getenv("ADMIN_PASSWORD"), os.Getenv("SESSION_KEY")
	if adminPW == "" || len(key) < 16 {
		return errors.New("ADMIN_PASSWORD and SESSION_KEY (16+ chars) must be set")
	}
	target, err := url.Parse(cfg.GO2RTC.URL)
	if err != nil {
		return err
	}

	var cams []health.Camera
	for _, c := range cfg.Cameras {
		src, _ := strategy.Get(c.Strategy)
		u, err := src.URL(c.Options, c.Streams["main"])
		if err != nil {
			return fmt.Errorf("camera %q: %w", c.ID, err)
		}
		cams = append(cams, health.Camera{ID: c.ID, Name: c.Name, Source: u})
		log.Printf("camera %s: %s -> %s", c.ID, c.Strategy, strategy.Redact(u))
	}

	g := go2rtc.New(cfg.GO2RTC.URL)
	mon := health.New(g, health.Backoff{Initial: cfg.Retry.Initial, Max: cfg.Retry.Max, Factor: cfg.Retry.Factor}, cams)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go mon.Run(ctx)
	go prune(ctx, g, cams)

	d := api.Deps{Cameras: cfg.Cameras, Status: mon, Ping: g.Ping, Auth: auth.New(adminPW, key), Go2RTC: target}
	if dir := env("WEB_DIR", "web"); dirExists(dir) {
		d.Web = os.DirFS(dir)
	}
	srv := &http.Server{Addr: net.JoinHostPort(os.Getenv("APP_BIND"), strconv.Itoa(cfg.Server.Port)), Handler: api.New(d), ReadHeaderTimeout: 10 * time.Second}
	go func() {
		<-ctx.Done()
		sc, c := context.WithTimeout(context.Background(), 5*time.Second)
		defer c()
		srv.Shutdown(sc)
	}()
	log.Printf("listening on %s", srv.Addr)
	if err := srv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

// prune deletes go2rtc streams that are not in config (e.g. left over from a renamed camera,
// since go2rtc persists API-added streams). The app owns all streams; none are defined statically.
func prune(ctx context.Context, g *go2rtc.Client, cams []health.Camera) {
	keep := map[string]bool{}
	for _, c := range cams {
		keep[c.ID] = true
	}
	for i := 0; i < 30 && ctx.Err() == nil; i++ {
		names, err := g.List(ctx)
		if err != nil {
			time.Sleep(2 * time.Second) // go2rtc may still be starting
			continue
		}
		for _, n := range names {
			if keep[n] {
				continue
			}
			if err := g.Delete(ctx, n); err != nil {
				log.Printf("prune %s: %v", n, err)
				continue
			}
			log.Printf("pruned stale go2rtc stream %q", n)
		}
		return
	}
}

func dirExists(p string) bool { s, err := os.Stat(p); return err == nil && s.IsDir() }

// healthcheck is for the container HEALTHCHECK (the image has no curl).
func healthcheck() int {
	c := http.Client{Timeout: 3 * time.Second}
	resp, err := c.Get("http://127.0.0.1:" + env("APP_PORT", "8080") + "/healthz")
	if err != nil || resp.StatusCode != 200 {
		return 1
	}
	return 0
}
