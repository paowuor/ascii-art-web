package main
import (
	"fmt"
	"net/http"
)
 
func home(w http.ResponseWriter, r *http.Request) {
	http.ServeFile(w, r, "templates/index.html")
}

func submit(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Bad request", http.StatusMethodNotAllowed)
		return
	}

	name := r.FormValue("name")
	fmt.Fprintf(w, "Your banner is: %s", name)
}

func main() {
	http.HandleFunc("/", home)
	http.HandleFunc("/submit", submit)

	http.ListenAndServe(":8080", nil)
}