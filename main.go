package main

import (
	"http-server/handlers"
	"log"
	"net/http"
	"github.com/dgraph-io/ristretto"
)

var cache *ristretto.Cache

func initCache() {
	var err error
	cache, err = ristretto.NewCache(&ristretto.Config{
		NumCounters: 1e4,     // number of keys to track frequency of (10k)
		MaxCost:     1 << 20, // maximum cost of cache (1MB)
		BufferItems: 64,      // number of keys per Get buffer
	})
	if err != nil {
		log.Fatalf("Failed to create cache: %v", err)
	}
}


func main(){
	initCache()

	http.HandleFunc("/set", func(w http.ResponseWriter, r *http.Request) {
		handlers.SetHandler(w, r, cache)
	})
	http.HandleFunc("/get", func(w http.ResponseWriter, r *http.Request) {
		handlers.GetHandler(w, r, cache)
	})
	http.HandleFunc("/update", func(w http.ResponseWriter, r *http.Request) {
		handlers.UpdateHandler(w, r, cache)
	})
	http.HandleFunc("/delete", func(w http.ResponseWriter, r *http.Request) {
		handlers.DeleteHandler(w, r, cache)
	})


	addr := ":8080"
	log.Printf("Server runnning on http://localhost%s\n", addr)
	log.Fatal(http.ListenAndServe(addr, nil))
}