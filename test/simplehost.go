// Simple static file server for quickly iterating during web UI development.

package main

import (
	"log"
	"net/http"
)

func main() {
	addr := "localhost:8080"
	http.Handle("/", http.FileServer(http.Dir("./web")))
	log.Printf("Listening on http://%s", addr)
	log.Fatalln(http.ListenAndServe(addr, nil))
}
