package main

import (
	"context"
	"fmt"
	"http-server/handlers"
	"log"
	"net/http"
	"os"
	"time"
	"github.com/dgraph-io/ristretto"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
)

var (
	cache *ristretto.Cache
	db    *pgxpool.Pool
)

func initCache() {
	var err error
	cache, err = ristretto.NewCache(&ristretto.Config{
		NumCounters: 1e6,   // number of keys to track frequency of (10k)
		MaxCost:     12000, // maximum cost of cache (10K)
		BufferItems: 64,    // number of keys per Get buffer
	})
	if err != nil {
		log.Fatalf("Failed to create cache: %v", err)
	}
}

func initDB() {
	var err error
	db_access := os.Getenv("DB_ACCESS")
	connStr := fmt.Sprintf("postgres://postgres:%s@localhost:5433/kvdb", db_access)
	db, err = pgxpool.New(context.Background(), connStr)
	if err != nil {
		log.Fatalf("Unable to connect to database: %v", err)
	}
	err = db.Ping(context.Background())
	if err != nil {
		log.Fatalf("Database connection test failed: %v", err)
	}

	log.Println("Successfully connected to PostgreSQL!")
}

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Fatalf("Error loading .env file: %v", err)
	}

	initCache()
	initDB()
	// Log cache metrics every 10 seconds
	go func() {
		for {
			time.Sleep(10 * time.Second)
			m := cache.Metrics
			fmt.Printf("[CACHE METRICS] Hits=%d Misses=%d KeysAdded=%d KeysEvicted=%d\n",
				m.Hits(), m.Misses(), m.KeysAdded(), m.KeysEvicted())
		}
	}()

	http.HandleFunc("/set", func(w http.ResponseWriter, r *http.Request) {
		handlers.SetHandler(w, r, cache, db)
	})
	http.HandleFunc("/get", func(w http.ResponseWriter, r *http.Request) {
		handlers.GetHandler(w, r, cache, db)
	})
	http.HandleFunc("/update", func(w http.ResponseWriter, r *http.Request) {
		handlers.UpdateHandler(w, r, cache, db)
	})
	http.HandleFunc("/delete", func(w http.ResponseWriter, r *http.Request) {
		handlers.DeleteHandler(w, r, cache, db)
	})

	addr := ":8080"
	log.Printf("Server runnning on http://localhost%s\n", addr)
	log.Fatal(http.ListenAndServe(addr, nil))
}

// get
// curl -X GET "http://localhost:8080/get?key=soo"

// set
// curl -X POST "http://localhost:8080/set" \
//   -H "Content-Type: application/json" \
//   -d '{"key": "moo", "value": "bar"}'

// del
// curl -X DELETE "http://localhost:8080/delete?key=foo"

// update
// curl -X PUT "http://localhost:8080/update" \
//   -H "Content-Type: application/json" \
//   -d '{"key": "foo", "value": "ba"}'
