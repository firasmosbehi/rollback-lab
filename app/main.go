// Command app is a demo service whose releases can be made faulty on purpose.
package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"math/rand/v2"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"sync/atomic"
	"syscall"
	"time"
)

// version is set at build time with -ldflags "-X main.version=1.2.3".
var version = "dev"

// faultRate parses FAULT_RATE, the share of requests to / that fail.
func faultRate(s string) (float64, error) {
	if s == "" {
		return 0, nil
	}
	f, err := strconv.ParseFloat(s, 64)
	if err != nil || !(f >= 0 && f <= 1) {
		return 0, fmt.Errorf("FAULT_RATE must be between 0 and 1, got %q", s)
	}
	return f, nil
}

func handler(rate float64) http.Handler {
	var ok, failed atomic.Uint64
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, _ *http.Request) {
		if rand.Float64() < rate {
			failed.Add(1)
			http.Error(w, "injected fault", http.StatusInternalServerError)
			return
		}
		ok.Add(1)
		fmt.Fprintf(w, "hello from %s\n", version)
	})
	// Healthy even when faulty: the demo is a release that is ready but broken.
	mux.HandleFunc("GET /healthz", func(http.ResponseWriter, *http.Request) {})
	mux.HandleFunc("GET /version", func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprintln(w, version)
	})
	mux.HandleFunc("GET /metrics", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/plain; version=0.0.4")
		fmt.Fprintf(w, "# TYPE http_requests_total counter\n"+
			"http_requests_total{path=\"/\",code=\"200\"} %d\n"+
			"http_requests_total{path=\"/\",code=\"500\"} %d\n", ok.Load(), failed.Load())
	})
	return mux
}

func main() {
	rate, err := faultRate(os.Getenv("FAULT_RATE"))
	if err != nil {
		log.Fatal(err)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	srv := &http.Server{Addr: ":8080", Handler: handler(rate), ReadHeaderTimeout: 5 * time.Second}
	done := make(chan struct{})
	go func() {
		defer close(done)
		<-ctx.Done()
		timeout, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := srv.Shutdown(timeout); err != nil {
			log.Print(err)
		}
	}()

	log.Printf("version %s listening on %s, fault rate %v", version, srv.Addr, rate)
	if err := srv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
	<-done
}
