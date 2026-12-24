// Command calibrate is a bench tool for finding servo channels and limits.
// It is separate from the robot program and listens on loopback only.
package main

import (
	"context"
	_ "embed"
	"encoding/json"
	"flag"
	"log"
	"net"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"github.com/mattmc/tppv4/robot/internal/hardware/maestro"
)

//go:embed index.html
var page []byte

func main() {
	port := flag.String("port", "", "Maestro command port (required)")
	path := flag.String("file", "servo-calibration.json", "calibration file")
	addr := flag.String("addr", "127.0.0.1:8090", "loopback listen address")
	flag.Parse()
	host, _, err := net.SplitHostPort(*addr)
	if ip := net.ParseIP(host); err != nil || ip == nil || !ip.IsLoopback() {
		log.Fatal("calibrate: -addr must be a loopback IP and port")
	}
	if *port == "" {
		log.Fatal("calibrate: -port is required")
	}
	hw, err := maestro.New(*port)
	if err != nil {
		log.Fatal(err)
	}
	defer hw.Close()
	if _, err := hw.Position(0); err != nil {
		log.Fatalf("calibrate: controller check: %v", err)
	}
	b, err := newBench(hw, *path)
	if err != nil {
		log.Fatal(err)
	}
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM, syscall.SIGHUP)
	defer stop()
	srv := &http.Server{Addr: *addr, Handler: handler(b), ReadHeaderTimeout: 5 * time.Second}
	go func() {
		<-ctx.Done()
		_ = srv.Close()
	}()
	log.Printf("calibrate: http://%s, all channels off", *addr)
	err = srv.ListenAndServe()
	if e := b.off(); e != nil {
		log.Printf("calibrate: %v", e)
	}
	if err != http.ErrServerClosed {
		log.Print(err)
	}
}

func handler(b *bench) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		_, _ = w.Write(page)
	})
	reply := func(w http.ResponseWriter, err error) {
		s := b.state()
		w.Header().Set("Content-Type", "application/json")
		if err != nil {
			s.Error = err.Error()
			w.WriteHeader(http.StatusConflict)
		}
		_ = json.NewEncoder(w).Encode(s)
	}
	mux.HandleFunc("GET /api/state", func(w http.ResponseWriter, r *http.Request) { reply(w, nil) })
	type request struct {
		Channel int     `json:"channel"`
		Epoch   uint64  `json:"epoch"`
		US      float64 `json:"us"`
		Wide    bool    `json:"wide"`
		Servos  []servo `json:"servos"`
	}
	post := func(name string, fn func(request) error) {
		mux.HandleFunc("POST /api/"+name, func(w http.ResponseWriter, r *http.Request) {
			// A custom header forces a CORS preflight, which is never granted.
			if r.Header.Get("X-TPP-Bench") != "1" {
				http.Error(w, "missing bench header", http.StatusForbidden)
				return
			}
			q := request{Channel: -1}
			if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<14)).Decode(&q); err != nil {
				http.Error(w, "bad request", http.StatusBadRequest)
				return
			}
			reply(w, fn(q))
		})
	}
	post("off", func(request) error { return b.off() })
	post("power", func(q request) error { return b.power(q.Channel, q.Epoch) })
	post("move", func(q request) error { return b.move(q.Channel, q.Epoch, q.US, q.Wide) })
	post("save", func(q request) error { return b.save(q.Servos) })
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Reject other hostnames so DNS rebinding cannot reach the servos.
		host, _, err := net.SplitHostPort(r.Host)
		if err != nil || (host != "127.0.0.1" && host != "localhost") {
			http.Error(w, "loopback only", http.StatusForbidden)
			return
		}
		mux.ServeHTTP(w, r)
	})
}
