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
	h := &api.Handler{
		Store:   store.New(),
		Limiter: ratelimit.New(20, time.Minute),
	}
	mux := http.NewServeMux()
	mux.Handle("/kv", h)
	mux.Handle("/kv/", h)
	log.Printf("listening on %s", addr)
	log.Fatal(http.ListenAndServe(addr, mux))
}
