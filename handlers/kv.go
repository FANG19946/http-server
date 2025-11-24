package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"github.com/dgraph-io/ristretto"
	"github.com/jackc/pgx/v5/pgxpool"
	"context"


)


// POST
// /set
func SetHandler(w http.ResponseWriter, r *http.Request, cache *ristretto.Cache, db *pgxpool.Pool){
	var body struct{
		Key string `json:"key"`
		Value string `json:"value"`
	}

	if r.Method != http.MethodPost {
        http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
        return
    }

	if err:= json.NewDecoder(r.Body).Decode(&body); err!=nil{
		http.Error(w, "invalid JSON", http.StatusBadRequest)
		return
	}


	// insert into DB
	_, err := db.Exec(r.Context(),
		"INSERT INTO kv_store (key, value) VALUES ($1, $2) ON CONFLICT (key) DO UPDATE SET value = EXCLUDED.value",
		body.Key, body.Value,
	)
	if err != nil {
		http.Error(w, "failed to write to DB", http.StatusInternalServerError)
		return
	}
	
	cache.Set(body.Key, body.Value, 1); cache.Wait()


	

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"status": "ok",
		"key": body.Key,
	})

}

// GET
// /get
func GetHandler(w http.ResponseWriter, r *http.Request, cache *ristretto.Cache, db *pgxpool.Pool){
	
	if r.Method != http.MethodGet {
        http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
        return
    }
	
	key := r.URL.Query().Get("key")
	
	val, found := cache.Get(key)
	
	w.Header().Set("Content-Type", "application/json")
	if !found {
    var dbVal string
	// fmt.Printf("[CACHE MISS] Key: %s\n", key)
    err := db.QueryRow(r.Context(), "SELECT value FROM kv_store WHERE key=$1", key).Scan(&dbVal)
    if err != nil {
		// fmt.Printf("[DB MISS] Key: %s not found in DB\n", key)
        http.Error(w, fmt.Sprintf("key `%s` not found", key), http.StatusNotFound)
        return
    }
    // populate cache for next time
	//  fmt.Printf("[CACHE POPULATE] Key: %s -> %s\n", key, dbVal)
    cache.Set(key, dbVal, 1)
    cache.Wait()
	fmt.Printf("[CACHE POPULATE] Key: %s -> %v\n", key, dbVal)
    val = dbVal
}
	json.NewEncoder(w).Encode(map[string]string{
		"key": key,
		"value": val.(string),
	})

}

// PUT 
// /update 
func UpdateHandler(w http.ResponseWriter, r *http.Request, cache *ristretto.Cache, db *pgxpool.Pool) {
	if r.Method != http.MethodPut {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var body struct {
		Key   string `json:"key"`
		Value string `json:"value"`
	}

	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "invalid JSON", http.StatusBadRequest)
		return
	}

	// check db
	var exists bool
	err := db.QueryRow(context.Background(),
		"SELECT EXISTS(SELECT 1 FROM kv_store WHERE key=$1)", body.Key).Scan(&exists)
	if err != nil {
		http.Error(w, fmt.Sprintf("DB error: %v", err), http.StatusInternalServerError)
		return
	}
	
	if !exists {
		http.Error(w, fmt.Sprintf("key '%s' not found", body.Key), http.StatusNotFound)
		return
	}
	// update db
	_, err = db.Exec(context.Background(),
		"UPDATE kv_store SET value=$1 WHERE key=$2", body.Value, body.Key)
	if err != nil {
		http.Error(w, fmt.Sprintf("failed to update DB: %v", err), http.StatusInternalServerError)
		return
	}

	// if _, found := cache.Get(body.Key); !found {
		
	// 	http.Error(w, fmt.Sprintf("key '%s' not found", body.Key), http.StatusNotFound)
	// 	return
	// }
	// store[body.Key] = body.Value
	cache.Set(body.Key, body.Value, 1); cache.Wait()
	

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"status": "updated",
		"key":    body.Key,
	})
}

// DELETE 
// /delete 
func DeleteHandler(w http.ResponseWriter, r *http.Request, cache *ristretto.Cache, db *pgxpool.Pool) {
	if r.Method != http.MethodDelete {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	key := r.URL.Query().Get("key")
	if key == "" {
		http.Error(w, "missing key parameter", http.StatusBadRequest)
		return
	}
	// check db
	var exists bool
	err := db.QueryRow(context.Background(),
		"SELECT EXISTS(SELECT 1 FROM kv_store WHERE key=$1)", key).Scan(&exists)
	if err != nil {
		http.Error(w, fmt.Sprintf("DB error: %v", err), http.StatusInternalServerError)
		return
	}
	if !exists {
		http.Error(w, fmt.Sprintf("key '%s' not found", key), http.StatusNotFound)
		return
	}
	// del from db
	_, err = db.Exec(context.Background(),
		"DELETE FROM kv_store WHERE key=$1", key)
	if err != nil {
		http.Error(w, fmt.Sprintf("failed to delete from DB: %v", err), http.StatusInternalServerError)
		return
	}

	if _, found := cache.Get(key); found {
    cache.Del(key)
	}
	

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"status": "deleted",
		"key":    key,
	})
}