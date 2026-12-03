package main

import (
	"log"
	"net/http"
	"os"
	"time"

	"az-rev-test/api"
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
				st.Save(snap)
			}
		}
	}()
	h := &api.Handler{
		Store:   st,
		Limiter: ratelimit.New(20, time.Minute),
	}
	mux := http.NewServeMux()
	mux.Handle("/kv", h)
	mux.Handle("/kv/", h)
	log.Printf("listening on %s", addr)
	log.Fatal(http.ListenAndServe(addr, mux))
}
