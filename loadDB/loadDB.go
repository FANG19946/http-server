package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
)

func main() {
	serverURL := "http://localhost:8080/set" 
	numKeys := 500000                         // number of dummy keys to insert

	for i := 1; i <= numKeys; i++ {
		key := fmt.Sprintf("key_%07d", i)
		value := fmt.Sprintf("value_%07d", i)

		body := map[string]string{
			"key":   key,
			"value": value,
		}
		jsonData, _ := json.Marshal(body)

		resp, err := http.Post(serverURL, "application/json", bytes.NewBuffer(jsonData))
		if err != nil {
			fmt.Printf("Error sending key %s: %v\n", key, err)
			continue
		}
		resp.Body.Close()

		if i%1000 == 0 {
			fmt.Printf("Inserted %d keys\n", i)
		}
	}

	fmt.Println("DB load complete!")
}
