package main

import (
	"cache-server/api"
	"cache-server/lru"
	"log"
	"net/http"
)

func main() {
	defaultCache := lru.NewLRUCache(20)
	h := api.NewHandler(defaultCache, "LRU")
	mux := http.NewServeMux()

	mux.HandleFunc("GET /cache/{key}", h.GetHandler)
	mux.HandleFunc("PUT /cache", h.PutHandler)
	mux.HandleFunc("DELETE /cache/{key}", h.DeleteHandler)
	mux.HandleFunc("POST /cache/strategy", h.SwitchStrategyHandler)

	if err := http.ListenAndServe(":8080", mux); err != nil {
		log.Fatal(err)
	}
}
