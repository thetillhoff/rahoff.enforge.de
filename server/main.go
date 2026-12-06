package main

import (
	"errors"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"os"
	"strings"
)

type Config struct {
	Addr         string
	DataDir      string
	Origin       string
	ContactEmail string
	IPHashKey    []byte
}

func loadConfig(getenv func(string) string) (Config, error) {
	or := func(key, def string) string {
		if v := getenv(key); v != "" {
			return v
		}
		return def
	}
	cfg := Config{
		Addr:         or("ADDR", ":80"),
		DataDir:      or("DATA_DIR", "/data"),
		Origin:       strings.TrimRight(or("ORIGIN", "https://rahoff.thetillhoff.de"), "/"),
		ContactEmail: or("CONTACT_EMAIL", "rahoff@email.de"),
		IPHashKey:    []byte(getenv("IP_HASH_KEY")),
	}
	u, err := url.Parse(cfg.Origin)
	if err != nil || u.Host == "" {
		return Config{}, fmt.Errorf("invalid ORIGIN %q", cfg.Origin)
	}
	if u.Scheme == "https" && len(cfg.IPHashKey) == 0 {
		return Config{}, errors.New("IP_HASH_KEY is required when ORIGIN is https")
	}
	return cfg, nil
}

type App struct {
	cfg Config
}

func newApp(cfg Config) (*App, error) {
	return &App{cfg: cfg}, nil
}

func healthz(w http.ResponseWriter, _ *http.Request) {
	w.Write([]byte("ok"))
}

func (a *App) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", healthz)
	return mux
}

func main() {
	cfg, err := loadConfig(os.Getenv)
	if err != nil {
		log.Fatal(err)
	}
	app, err := newApp(cfg)
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("listening on %s", cfg.Addr)
	log.Fatal(http.ListenAndServe(cfg.Addr, app.routes()))
}
