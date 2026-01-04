package main

import (
	"ascii-art-web/Handler"
	"fmt"
	"net/http"
)

func main() {
	http.HandleFunc("/", handel.Home)
	http.HandleFunc("/ascii-art", handel.Ascii_art)
	fmt.Println("http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}
