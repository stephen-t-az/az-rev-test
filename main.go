// Command az-rev-test is a small HTTP key/value service used to exercise Pulse PR reviews.
// It is a review fixture: several packages carry deliberate bugs.
// Reviews of this fixture should arrive as one GitHub review per round.
// Fix-all runs on this fixture are handled by the Claude Code CLI runner.
package main

import (
	"log"
	"net/http"
	"os"
	"time"

	"az-rev-test/api"
	"az-rev-test/auth"
	"az-rev-test/metrics"
	"az-rev-test/ratelimit"
	"az-rev-test/store"
)

func main() {
	addr := os.Getenv("ADDR")
	if addr == "" {
		addr = ":8080"
	}
	st := store.New()
	snap := os.Getenv("SNAPSHOT_PATH")
	if snap != "" {
		if err := st.Load(snap); err != nil {
			log.Printf("snapshot load failed: %v", err)
		}
	}
	go func() {
		for {
			time.Sleep(30 * time.Second)
			n := st.Sweep()
			log.Printf("swept %d expired keys", n)
			if snap != "" {
				if err := st.Save(snap); err != nil {
					log.Printf("snapshot save failed: %v", err)
				}
			}
		}
	}()
	h := &api.Handler{
		Store:   st,
		Metrics: metrics.New(),
		Limiter: ratelimit.New(20, time.Minute),
	}
	mux := http.NewServeMux()
	token := os.Getenv("API_TOKEN")
	if token == "" {
		log.Fatalf("API_TOKEN must be set for mutating endpoints")
	}
	mux.Handle("/kv", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			h.ServeHTTP(w, r)
		} else {
			auth.RequireToken(token, h).ServeHTTP(w, r)
		}
	}))
	mux.Handle("/kv/", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			h.ServeHTTP(w, r)
		} else {
			auth.RequireToken(token, h).ServeHTTP(w, r)
		}
	}))
	// TODO: Add auth or rate limiting to metrics endpoint to protect it
	mux.Handle("/metrics", h.Metrics.Handler())
	log.Printf("listening on %s", addr)
	log.Fatal(http.ListenAndServe(addr, mux))
}
