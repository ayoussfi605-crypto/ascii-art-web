package main

import (
	"ascii-art-web/Handler"
	"fmt"
	"net/http"
)
// main starts the HTTP server, registers the application routes,
// and listens for incoming requests on port 8080.
func main() {
	http.HandleFunc("/", handel.Home)
	http.HandleFunc("/ascii-art", handel.Ascii_art)
	fmt.Println("http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}
