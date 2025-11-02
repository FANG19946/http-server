package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
)
// In memory cache to be replaced by ristretto
var (
	store = make(map[string]string)
	mu sync.RWMutex
)

// POST
// /set
func SetHandler(w http.ResponseWriter, r *http.Request){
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

	mu.Lock()
	store[body.Key] = body.Value
	mu.Unlock()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"status": "ok",
		"key": body.Key,
	})

}

// GET
// /get
func GetHandler(w http.ResponseWriter, r *http.Request){
	key := r.URL.Query().Get("key")
	mu.RLock()
	val, ok := store[key]
	mu.RUnlock()
	w.Header().Set("Content-Type", "application/json")
	if !ok {
		http.Error(w, fmt.Sprintf("key `%s` not found", key), http.StatusNotFound)
		return
	}
	json.NewEncoder(w).Encode(map[string]string{
		"key": key,
		"value": val,
	})

}