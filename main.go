package main

import (
	"context"
	"http-server/handlers"
	"log"
	"net/http"
	"os"
	"fmt"
	
	"github.com/joho/godotenv"
	"github.com/dgraph-io/ristretto"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	cache *ristretto.Cache
	db *pgxpool.Pool
)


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

func initDB() {
	var err error
	db_access := os.Getenv("DB_ACCESS")
	connStr := fmt.Sprintf("postgres://postgres:%s@localhost:5432/kvdb",db_access)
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

func main(){
	err := godotenv.Load()
    if err != nil {
        log.Fatalf("Error loading .env file: %v", err)
    }

	initCache()
	initDB()
	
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