package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"github.com/dgraph-io/ristretto"

)

// In memory cache to be replaced by ristretto
// var (
// 	store = make(map[string]string)
// 	mu sync.RWMutex
// )

// POST
// /set
func SetHandler(w http.ResponseWriter, r *http.Request, cache *ristretto.Cache){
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

	
	// store[body.Key] = body.Value
	cache.Set(body.Key, body.Value, 1); cache.Wait()
	

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"status": "ok",
		"key": body.Key,
	})

}

// GET
// /get
func GetHandler(w http.ResponseWriter, r *http.Request, cache *ristretto.Cache){
	
	if r.Method != http.MethodGet {
        http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
        return
    }
	
	key := r.URL.Query().Get("key")
	
	val, found := cache.Get(key)
	
	w.Header().Set("Content-Type", "application/json")
	if !found {
		http.Error(w, fmt.Sprintf("key `%s` not found", key), http.StatusNotFound)
		return
	}
	json.NewEncoder(w).Encode(map[string]string{
		"key": key,
		"value": val.(string),
	})

}

// PUT 
// /update 
func UpdateHandler(w http.ResponseWriter, r *http.Request, cache *ristretto.Cache) {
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

	
	if _, found := cache.Get(body.Key); !found {
		
		http.Error(w, fmt.Sprintf("key '%s' not found", body.Key), http.StatusNotFound)
		return
	}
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
func DeleteHandler(w http.ResponseWriter, r *http.Request, cache *ristretto.Cache) {
	if r.Method != http.MethodDelete {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	key := r.URL.Query().Get("key")
	if key == "" {
		http.Error(w, "missing key parameter", http.StatusBadRequest)
		return
	}

	
	if _, found := cache.Get(key); !found {
		
		http.Error(w, fmt.Sprintf("key '%s' not found", key), http.StatusNotFound)
		return
	}
	// delete(store, key)
	cache.Del(key)
	

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"status": "deleted",
		"key":    key,
	})
}