package main

import (
	"bytes"
	"fmt"
	"html/template"
	"net/http"
	"os"
	"strings"
)

type Data struct {
	Result string
}

func main() {
	http.HandleFunc("/", Home)
	http.HandleFunc("/ascii-art", ascii_art)
	fmt.Println("http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}

func Home(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "bad request", http.StatusMethodNotAllowed)
		return
	}
	if r.URL.Path != "/" {
		http.Error(w, "ERROR: THAT NOT FOUND", http.StatusNotFound)
		return
	}
	tmpl, err := template.ParseFiles("templates/index.html")
	if err != nil {
		http.Error(w, "internal sever: 500", http.StatusInternalServerError)
		return
	}
	tmpl.Execute(w, nil)
}

func ascii_art(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "bad reauest", http.StatusBadRequest)
		return
	}
	if r.URL.Path != "/ascii-art" {
		http.Error(w, "bad reauest", http.StatusBadRequest)
		return
	}
	text := r.FormValue("text")
	if len(text) > 1024{
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	if text == "" {
		http.Error(w, "bad request1", http.StatusBadRequest)
		return
	}
	text = strings.ReplaceAll(text, "\r\n", "\n")
	if !isValidASCII(text) {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	banner := r.FormValue("banner")
	if banner == "" {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}

	bannerx, err := os.ReadFile("banners/" + banner + ".txt")
	if err != nil {
		http.Error(w, "internal sever: 500", http.StatusInternalServerError)
		return
	}
	result := generateAscii(text, bannerx)
	data := Data{
		Result: result,
	}
	tmpl, err := template.ParseFiles("templates/result.html")
	if err != nil {
		http.Error(w, "template not found", http.StatusInternalServerError)
		return
	}
	var buf bytes.Buffer
	err1 := tmpl.Execute(&buf, data)
	if err1 != nil {
		http.Error(w, "INTERNAL SERVER ERROR", 500)
		return
	}
	w.WriteHeader(200)
	buf.WriteTo(w)
}
