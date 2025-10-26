package main

import (
	"html/template"
	"log"
	"main/handlers"
	"main/models"
	"net/http"
)

var tpl *template.Template
var ApiData *models.APIdata

func main() {
	var err error

	// load all templates
	tpl, err = template.ParseGlob("templates/*.html")
	if err != nil {
		log.Fatal("Error parsing templates:", err)
	}

	// pass template reference to handlers
	handlers.SetTemplates(tpl)
	handlers.SetApiData(ApiData)

	// serve static files (css, js, images) from ./static folder
	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))

	// web app routes
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/", "/home":
			handlers.HomeHandler(w, r)
		default:
			handlers.ErrorPageHandler(w, http.StatusNotFound, "404 - Not Found: "+r.URL.Path)
		}
	})
	http.HandleFunc("/artists", handlers.ArtistsHandler)

	log.Println("Server starting on :8080...")
	http.ListenAndServe(":8080", nil)
}
