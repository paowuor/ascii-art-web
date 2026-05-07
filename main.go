package main

import (
	"html/template"
	"net/http"

	"ascii-art-web/internal/ascii"
)

type PageData struct {
	Text   string
	Banner string
	Result string
	Error  string
}

var tmpl = template.Must(template.ParseFiles("templates/index.html"))

func home(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	data := PageData{
		Banner: "standard",
	}

if err :=	tmpl.Execute(w, data); err != nil{
	http.Error(w, "500 internal server Error", http.StatusInternalServerError)
}
}

func asciiHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Invalid request method", http.StatusMethodNotAllowed)
		return
	}

	text := r.FormValue("text")
	banner := r.FormValue("banner")

	data := PageData{
		Text:   text,
		Banner: banner,
	}

	if text == "" {
		http.Error(w, "400 Bad Request :empty input",http.StatusBadRequest)//ERROR 400
		return
	}
	if banner != "standard" && banner != "shadow" && banner !="thinkertoy"{
		data.Error = ("Invalid banner selection")
		tmpl.Execute(w, data)
		return 
	}

	result, err := ascii.Generate(text, "banners/"+banner+".txt")
	if err != nil {
		http.Error(w, "500 Internal Server Error", http.StatusInternalServerError)//Error 500 
		return
	}
data.Result = result
tmpl.Execute(w,data)
return
}

func main() {
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request){//Error 404
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return 
		}
		home(w, r)
		
	})
	http.HandleFunc("/ascii-art", asciiHandler)

	http.ListenAndServe(":8080", nil)
}