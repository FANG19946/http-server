package main

import (
	"http-server/handlers"
	"log"
	"net/http"

)

func main(){
	http.HandleFunc("/set", handlers.SetHandler)
	http.HandleFunc("/get", handlers.GetHandler)

	addr := ":8080"
	log.Printf("Server runnning on http://localhost%s\n", addr)
	log.Fatal(http.ListenAndServe(addr, nil))
}