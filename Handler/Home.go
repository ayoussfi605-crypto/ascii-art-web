package handel

import (
	"net/http"
)

// Home handles GET requests to the root path ("/") and serves the index.html page.
func Home(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}
	if r.URL.Path != "/" {
		http.Error(w, "page not found", http.StatusNotFound)
		return
	}
	http.ServeFile(w, r, "templates/index.html")
}
