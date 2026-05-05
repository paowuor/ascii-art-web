package main
import (
	"fmt"
	"net/http"
)
 
func HandleFunc( w http.ResponseWriter, r *http.Request){
	fmt.Fprintf(w, "welcome to your first server")
}




func main() {
	http.HandleFunc("/", HandleFunc)

	http.ListenAndServe(":8080", nil)
}